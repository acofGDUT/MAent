package devicemqtt

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/model/mojingconfig"
)

type InboundMessage struct {
	Topic   string
	Payload []byte
	QOS     byte
}

type InboundHandler interface {
	HandleInboundMQTT(ctx context.Context, message InboundMessage) error
}

type InboundHandlerFunc func(ctx context.Context, message InboundMessage) error

func (f InboundHandlerFunc) HandleInboundMQTT(ctx context.Context, message InboundMessage) error {
	return f(ctx, message)
}

type IdentityConflictChecker func(ctx context.Context, backendDeviceKey string) (bool, error)

type BackendSubscriberOption func(*BackendSubscriber)

func WithIdentityConflictChecker(checker IdentityConflictChecker) BackendSubscriberOption {
	return func(s *BackendSubscriber) {
		s.conflictChecker = checker
	}
}

type subscriberConnector interface {
	Connect(ctx context.Context, config mojingconfig.DeviceMQTTConfig, handler InboundHandler) error
	Disconnect()
}

type publisherSubscriberConnector interface {
	Publish(ctx context.Context, message Message) error
}

type subscriberConnectorFactory func(config mojingconfig.DeviceMQTTConfig) subscriberConnector

var (
	subscriberConnectorMu       sync.Mutex
	subscriberConnectorOverride subscriberConnectorFactory
)

func SetSubscriberConnectorForTest(factory subscriberConnectorFactory) func() {
	subscriberConnectorMu.Lock()
	previous := subscriberConnectorOverride
	subscriberConnectorOverride = factory
	subscriberConnectorMu.Unlock()
	return func() {
		subscriberConnectorMu.Lock()
		subscriberConnectorOverride = previous
		subscriberConnectorMu.Unlock()
	}
}

type BackendSubscriber struct {
	config          mojingconfig.DeviceMQTTConfig
	connector       subscriberConnector
	leaseManager    *RegistryLeaseManager
	leaseCancel     context.CancelFunc
	leaseDone       chan struct{}
	conflictChecker IdentityConflictChecker
	status          string
	lastError       string
	connectedKey    string
	connectedConfig mojingconfig.DeviceMQTTConfig
	mu              sync.Mutex
}

func NewBackendSubscriber(config mojingconfig.DeviceMQTTConfig, options ...BackendSubscriberOption) *BackendSubscriber {
	normalizeDeviceMQTTConfig(&config)
	s := &BackendSubscriber{
		config: config,
		status: "idle",
	}
	for _, option := range options {
		option(s)
	}
	return s
}

func ValidateSubscriberConfig(config mojingconfig.DeviceMQTTConfig) error {
	normalizeDeviceMQTTConfig(&config)
	if config.SubscribeQOS < 0 || config.SubscribeQOS > 2 {
		return errors.New("mojing.deviceMqtt.subscribeQos must be 0, 1 or 2")
	}
	if strings.TrimSpace(config.SubscribeTopicPattern) == "" {
		return errors.New("mojing.deviceMqtt.subscribeTopicPattern is empty")
	}
	if identityMode(config) == "registry" {
		if err := validateBrokerConfig(config); err != nil {
			return err
		}
		return ValidateRegistryLeaseConfig(config)
	}
	return validateStaticMQTTIdentity(config)
}

func (s *BackendSubscriber) Start(ctx context.Context, handler InboundHandler) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.config.Enabled {
		s.status = "skipped"
		s.lastError = ErrDisabled.Error()
		return ErrDisabled
	}
	config, err := s.resolveIdentity(ctx)
	if err != nil {
		s.status = "failed"
		s.lastError = err.Error()
		return err
	}
	if s.conflictChecker != nil {
		conflict, err := s.conflictChecker(ctx, config.DeviceKey)
		if err != nil {
			s.status = "failed"
			s.lastError = err.Error()
			return err
		}
		if conflict {
			err := fmt.Errorf("MQTT_BACKEND_IDENTITY_CONFLICT: backend DeviceKey %s is already assigned to hardware", maskDeviceKey(config.DeviceKey))
			s.status = "failed"
			s.lastError = err.Error()
			return err
		}
	}
	connector := newSubscriberConnector(config)
	if err := connector.Connect(ctx, config, handler); err != nil {
		s.status = "failed"
		s.lastError = err.Error()
		return err
	}
	s.connector = connector
	s.connectedKey = config.DeviceKey
	s.connectedConfig = config
	s.startLeaseHeartbeatLocked()
	setRuntimePublisher(s)
	s.status = "connected"
	s.lastError = ""
	return nil
}

func (s *BackendSubscriber) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopLeaseHeartbeatLocked()
	if s.connector != nil {
		s.connector.Disconnect()
		s.connector = nil
	}
	clearRuntimePublisher(s)
	if s.leaseManager != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := s.leaseManager.Release(ctx); err != nil {
			g.Log().Warningf(context.Background(), "device mqtt registry lease release failed: err=%v", err)
		}
		cancel()
	}
	s.status = "stopped"
}

func (s *BackendSubscriber) Publish(ctx context.Context, message Message) error {
	s.mu.Lock()
	connector := s.connector
	status := s.status
	config := s.connectedConfig
	s.mu.Unlock()
	if status != "connected" || connector == nil {
		return errors.New("device mqtt subscriber publisher is not connected")
	}
	if publisher, ok := connector.(publisherSubscriberConnector); ok {
		return publisher.Publish(ctx, message)
	}
	return NewBaiduPublisher(config).Publish(ctx, message)
}

func (s *BackendSubscriber) Check(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status != "connected" || s.connector == nil {
		return errors.New("device mqtt subscriber is not connected")
	}
	return nil
}

func (s *BackendSubscriber) Status() g.Map {
	s.mu.Lock()
	defer s.mu.Unlock()
	return g.Map{
		"subscriber":            s.status,
		"backend_identity_mode": identityMode(s.config),
		"device_key":            maskDeviceKey(s.connectedKey),
		"device_secret":         "",
		"last_error":            s.lastError,
		"subscribe_topic":       s.config.SubscribeTopicPattern,
	}
}

func (s *BackendSubscriber) resolveIdentity(ctx context.Context) (mojingconfig.DeviceMQTTConfig, error) {
	config := s.config
	if identityMode(config) != "registry" {
		return config, (&BaiduPublisher{config: config}).validateConfig()
	}
	if s.leaseManager == nil {
		s.leaseManager = NewRegistryLeaseManager(config)
	}
	lease, err := s.leaseManager.Acquire(ctx)
	if err != nil {
		return config, err
	}
	config.DeviceKey = lease.DeviceKey
	config.DeviceSecret = lease.DeviceSecret
	return config, (&BaiduPublisher{config: config}).validateConfig()
}

func (s *BackendSubscriber) startLeaseHeartbeatLocked() {
	if s.leaseManager == nil || identityMode(s.config) != "registry" {
		return
	}
	s.stopLeaseHeartbeatLocked()
	intervalSeconds := s.config.RegistryLease.HeartbeatIntervalSeconds
	if intervalSeconds <= 0 {
		intervalSeconds = 20
	}
	heartbeatCtx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	s.leaseCancel = cancel
	s.leaseDone = done
	go func() {
		defer close(done)
		ticker := time.NewTicker(time.Duration(intervalSeconds) * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if err := s.leaseManager.Heartbeat(context.Background()); err != nil {
					g.Log().Warningf(context.Background(), "device mqtt registry lease heartbeat failed: err=%v", err)
				}
			case <-heartbeatCtx.Done():
				return
			}
		}
	}()
}

func (s *BackendSubscriber) stopLeaseHeartbeatLocked() {
	if s.leaseCancel == nil {
		return
	}
	s.leaseCancel()
	if s.leaseDone != nil {
		<-s.leaseDone
	}
	s.leaseCancel = nil
	s.leaseDone = nil
}

func newSubscriberConnector(config mojingconfig.DeviceMQTTConfig) subscriberConnector {
	subscriberConnectorMu.Lock()
	override := subscriberConnectorOverride
	subscriberConnectorMu.Unlock()
	if override != nil {
		return override(config)
	}
	return &pahoSubscriberConnector{}
}

type pahoSubscriberConnector struct {
	client mqtt.Client
	config mojingconfig.DeviceMQTTConfig
}

func (c *pahoSubscriberConnector) Connect(ctx context.Context, config mojingconfig.DeviceMQTTConfig, handler InboundHandler) error {
	options := mqtt.NewClientOptions()
	auth := GenerateAuth(config.IoTCoreID, config.DeviceKey, config.DeviceSecret, config.Algorithm)
	options.AddBroker(brokerURL(config))
	options.SetClientID(auth.ClientID)
	options.SetUsername(auth.Username)
	options.SetPassword(auth.Password)
	options.SetCleanSession(config.CleanSession)
	options.SetAutoReconnect(config.AutoReconnect)
	options.SetConnectTimeout(time.Duration(config.ConnectTimeoutSeconds) * time.Second)
	options.SetKeepAlive(time.Duration(config.KeepAliveSeconds) * time.Second)
	options.SetProtocolVersion(4)
	if config.UseTLS || config.Port == 1884 {
		options.SetTLSConfig(&tls.Config{MinVersion: tls.VersionTLS12, ServerName: brokerHost(config)})
	}
	client := mqtt.NewClient(options)
	token := client.Connect()
	timeout := time.Duration(config.ConnectTimeoutSeconds+2) * time.Second
	if !waitToken(ctx, token, timeout) {
		return fmt.Errorf("device mqtt subscriber connect timeout after %s", timeout)
	}
	if err := token.Error(); err != nil {
		return err
	}
	topic := strings.TrimSpace(config.SubscribeTopicPattern)
	if topic == "" {
		topic = "$iot/+/user/+"
	}
	qos := byte(config.SubscribeQOS)
	subToken := client.Subscribe(topic, qos, func(_ mqtt.Client, msg mqtt.Message) {
		if handler == nil {
			return
		}
		if err := handler.HandleInboundMQTT(context.Background(), InboundMessage{
			Topic:   msg.Topic(),
			Payload: append([]byte(nil), msg.Payload()...),
			QOS:     byte(msg.Qos()),
		}); err != nil {
			g.Log().Warningf(context.Background(), "device mqtt inbound handler failed: topic=%s err=%v", msg.Topic(), err)
		}
	})
	subTimeout := time.Duration(config.SubscribeTimeoutSeconds) * time.Second
	if !waitToken(ctx, subToken, subTimeout) {
		client.Disconnect(250)
		return fmt.Errorf("device mqtt subscribe timeout after %s", subTimeout)
	}
	if err := subToken.Error(); err != nil {
		client.Disconnect(250)
		return err
	}
	c.client = client
	c.config = config
	return nil
}

func (c *pahoSubscriberConnector) Disconnect() {
	if c.client != nil && c.client.IsConnected() {
		c.client.Disconnect(250)
	}
	c.client = nil
}

func (c *pahoSubscriberConnector) Publish(ctx context.Context, message Message) error {
	if c.client == nil || !c.client.IsConnected() {
		return errors.New("device mqtt subscriber client is not connected")
	}
	if strings.TrimSpace(message.Topic) == "" {
		return errors.New("device mqtt topic is empty")
	}
	payload, err := json.Marshal(message.Payload)
	if err != nil {
		return err
	}
	timeoutSeconds := c.config.PublishTimeoutSeconds
	if timeoutSeconds <= 0 {
		timeoutSeconds = 8
	}
	token := c.client.Publish(message.Topic, message.QOS, false, payload)
	if !waitToken(ctx, token, time.Duration(timeoutSeconds)*time.Second) {
		return fmt.Errorf("device mqtt publish timeout after %ds", timeoutSeconds)
	}
	return token.Error()
}

func waitToken(ctx context.Context, token mqtt.Token, timeout time.Duration) bool {
	done := make(chan struct{})
	go func() {
		token.Wait()
		close(done)
	}()
	select {
	case <-ctx.Done():
		return false
	case <-done:
		return true
	case <-time.After(timeout):
		return false
	}
}

func normalizeDeviceMQTTConfig(config *mojingconfig.DeviceMQTTConfig) {
	if config.Provider == "" {
		config.Provider = "baidu-iot"
	}
	if config.BackendIdentityMode == "" {
		config.BackendIdentityMode = "static"
	}
	if config.Port == 0 {
		config.Port = 1884
	}
	if config.Algorithm == "" {
		config.Algorithm = "MD5"
	}
	if config.SubscribeTopicPattern == "" {
		config.SubscribeTopicPattern = "$iot/+/user/+"
	}
	if config.ConnectTimeoutSeconds <= 0 {
		config.ConnectTimeoutSeconds = 8
	}
	if config.SubscribeTimeoutSeconds <= 0 {
		config.SubscribeTimeoutSeconds = 8
	}
	if config.KeepAliveSeconds <= 0 {
		config.KeepAliveSeconds = 60
	}
}

func identityMode(config mojingconfig.DeviceMQTTConfig) string {
	mode := strings.ToLower(strings.TrimSpace(config.BackendIdentityMode))
	if mode == "" {
		mode = "static"
	}
	return mode
}

func brokerURL(config mojingconfig.DeviceMQTTConfig) string {
	scheme := "tcp"
	if config.UseTLS || config.Port == 1884 {
		scheme = "ssl"
	}
	return fmt.Sprintf("%s://%s:%d", scheme, brokerHost(config), config.Port)
}

func brokerHost(config mojingconfig.DeviceMQTTConfig) string {
	if strings.TrimSpace(config.Broker) != "" {
		return strings.TrimSpace(config.Broker)
	}
	return fmt.Sprintf("%s.iot.%s.baidubce.com", config.IoTCoreID, config.Region)
}

func maskDeviceKey(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if len(value) <= 6 {
		return value[:1] + "***"
	}
	return value[:3] + "***" + value[len(value)-3:]
}

func (m InboundMessage) JSONMap() (g.Map, error) {
	var out g.Map
	if len(m.Payload) == 0 {
		return nil, errors.New("device mqtt inbound payload is empty")
	}
	if err := json.Unmarshal(m.Payload, &out); err != nil {
		return nil, err
	}
	return out, nil
}
