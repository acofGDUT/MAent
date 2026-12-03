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

var ErrDisabled = errors.New("device mqtt disabled")

type Message struct {
	Topic   string
	QOS     byte
	Payload g.Map
}

type Publisher interface {
	Publish(ctx context.Context, message Message) error
	Check(ctx context.Context) error
}

var (
	overrideMu        sync.Mutex
	overridePublisher Publisher
	runtimePublisher  Publisher
)

func SetPublisherForTest(p Publisher) func() {
	overrideMu.Lock()
	previous := overridePublisher
	overridePublisher = p
	overrideMu.Unlock()
	return func() {
		overrideMu.Lock()
		overridePublisher = previous
		overrideMu.Unlock()
	}
}

func ClearRuntimePublisherForTest() {
	overrideMu.Lock()
	runtimePublisher = nil
	overrideMu.Unlock()
}

func setRuntimePublisher(p Publisher) {
	overrideMu.Lock()
	runtimePublisher = p
	overrideMu.Unlock()
}

func clearRuntimePublisher(p Publisher) {
	overrideMu.Lock()
	if runtimePublisher == p {
		runtimePublisher = nil
	}
	overrideMu.Unlock()
}

func Publish(ctx context.Context, message Message) error {
	return DefaultPublisher(ctx).Publish(ctx, message)
}

func Check(ctx context.Context) error {
	return DefaultPublisher(ctx).Check(ctx)
}

func DefaultPublisher(ctx context.Context) Publisher {
	overrideMu.Lock()
	p := overridePublisher
	runtime := runtimePublisher
	overrideMu.Unlock()
	if p != nil {
		return p
	}
	if runtime != nil {
		return runtime
	}
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return disabledPublisher{err: err}
	}
	return NewBaiduPublisher(config.DeviceMQTT)
}

type disabledPublisher struct {
	err error
}

func (p disabledPublisher) Publish(context.Context, Message) error {
	if p.err != nil {
		return p.err
	}
	return ErrDisabled
}

func (p disabledPublisher) Check(context.Context) error {
	if p.err != nil {
		return p.err
	}
	return ErrDisabled
}

type BaiduPublisher struct {
	config mojingconfig.DeviceMQTTConfig
}

func NewBaiduPublisher(config mojingconfig.DeviceMQTTConfig) *BaiduPublisher {
	if config.Port == 0 {
		config.Port = 1884
	}
	if config.Algorithm == "" {
		config.Algorithm = "MD5"
	}
	if config.ConnectTimeoutSeconds <= 0 {
		config.ConnectTimeoutSeconds = 8
	}
	if config.PublishTimeoutSeconds <= 0 {
		config.PublishTimeoutSeconds = 8
	}
	if config.KeepAliveSeconds <= 0 {
		config.KeepAliveSeconds = 60
	}
	return &BaiduPublisher{config: config}
}

func ValidatePublisherConfig(config mojingconfig.DeviceMQTTConfig) error {
	normalizeDeviceMQTTConfig(&config)
	if identityMode(config) == "registry" {
		if err := validateBrokerConfig(config); err != nil {
			return err
		}
		return ValidateRegistryLeaseConfig(config)
	}
	return (&BaiduPublisher{config: config}).validateConfig()
}

func (p *BaiduPublisher) Publish(ctx context.Context, message Message) error {
	if !p.config.Enabled {
		return ErrDisabled
	}
	if err := p.validateConfig(); err != nil {
		return err
	}
	if strings.TrimSpace(message.Topic) == "" {
		return errors.New("device mqtt topic is empty")
	}
	client, err := p.connect(ctx)
	if err != nil {
		return err
	}
	defer client.Disconnect(250)
	payload, err := json.Marshal(message.Payload)
	if err != nil {
		return err
	}
	timeout := time.Duration(p.config.PublishTimeoutSeconds) * time.Second
	token := client.Publish(message.Topic, message.QOS, false, payload)
	if !token.WaitTimeout(timeout) {
		return fmt.Errorf("device mqtt publish timeout after %s", timeout)
	}
	return token.Error()
}

func (p *BaiduPublisher) Check(ctx context.Context) error {
	if !p.config.Enabled {
		return ErrDisabled
	}
	if err := p.validateConfig(); err != nil {
		return err
	}
	if !p.config.ReadinessConnect {
		return nil
	}
	client, err := p.connect(ctx)
	if err != nil {
		return err
	}
	client.Disconnect(250)
	return nil
}

func (p *BaiduPublisher) ConnectForSmoke(ctx context.Context, onLost func(error)) (mqtt.Client, error) {
	if !p.config.Enabled {
		return nil, ErrDisabled
	}
	if err := p.validateConfig(); err != nil {
		return nil, err
	}
	return p.connectWithLostHandler(ctx, onLost)
}

func (p *BaiduPublisher) connect(ctx context.Context) (mqtt.Client, error) {
	return p.connectWithLostHandler(ctx, nil)
}

func (p *BaiduPublisher) connectWithLostHandler(ctx context.Context, onLost func(error)) (mqtt.Client, error) {
	auth := GenerateAuth(p.config.IoTCoreID, p.config.DeviceKey, p.config.DeviceSecret, p.config.Algorithm)
	options := mqtt.NewClientOptions()
	options.AddBroker(p.brokerURL())
	options.SetClientID(auth.ClientID)
	options.SetUsername(auth.Username)
	options.SetPassword(auth.Password)
	options.SetCleanSession(true)
	options.SetAutoReconnect(false)
	options.SetConnectTimeout(time.Duration(p.config.ConnectTimeoutSeconds) * time.Second)
	options.SetKeepAlive(time.Duration(p.config.KeepAliveSeconds) * time.Second)
	options.SetProtocolVersion(4)
	if p.config.UseTLS || p.config.Port == 1884 {
		options.SetTLSConfig(&tls.Config{MinVersion: tls.VersionTLS12, ServerName: p.brokerHost()})
	}
	if onLost != nil {
		options.SetConnectionLostHandler(func(_ mqtt.Client, err error) {
			onLost(err)
		})
	}
	client := mqtt.NewClient(options)
	token := client.Connect()
	timeout := time.Duration(p.config.ConnectTimeoutSeconds+2) * time.Second
	done := make(chan struct{})
	go func() {
		token.Wait()
		close(done)
	}()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-done:
	case <-time.After(timeout):
		return nil, fmt.Errorf("device mqtt connect timeout after %s", timeout)
	}
	if err := token.Error(); err != nil {
		return nil, err
	}
	return client, nil
}

func (p *BaiduPublisher) validateConfig() error {
	return validateStaticMQTTIdentity(p.config)
}

func validateStaticMQTTIdentity(config mojingconfig.DeviceMQTTConfig) error {
	if err := validateBrokerConfig(config); err != nil {
		return err
	}
	if strings.TrimSpace(config.DeviceKey) == "" {
		return errors.New("mojing.deviceMqtt.deviceKey is empty")
	}
	if strings.TrimSpace(config.DeviceSecret) == "" {
		return errors.New("mojing.deviceMqtt.deviceSecret is empty")
	}
	return nil
}

func validateBrokerConfig(config mojingconfig.DeviceMQTTConfig) error {
	if strings.TrimSpace(config.IoTCoreID) == "" {
		return errors.New("mojing.deviceMqtt.iotcoreId is empty")
	}
	if strings.TrimSpace(config.Region) == "" && strings.TrimSpace(config.Broker) == "" {
		return errors.New("mojing.deviceMqtt.region is empty")
	}
	return nil
}

func (p *BaiduPublisher) brokerURL() string {
	scheme := "tcp"
	if p.config.UseTLS || p.config.Port == 1884 {
		scheme = "ssl"
	}
	return fmt.Sprintf("%s://%s:%d", scheme, p.brokerHost(), p.config.Port)
}

func (p *BaiduPublisher) brokerHost() string {
	broker := strings.TrimSpace(p.config.Broker)
	if broker == "" {
		broker = fmt.Sprintf("%s.iot.%s.baidubce.com", p.config.IoTCoreID, p.config.Region)
	}
	return broker
}
