package mojingmq

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/IBM/sarama"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/xdg-go/scram"

	"hotgo/internal/logic/mojingpush"
)

var defaultSkinAnalysisStatusEvents = []string{
	"skin_analysis.requested",
	"skin_analysis.accepted",
	"skin_analysis.progress",
	"skin_analysis.completed",
	"skin_analysis.failed",
	"skin_analysis.cancelled",
}

type KafkaConsumerGroup interface {
	Consume(context.Context, []string, sarama.ConsumerGroupHandler) error
	Errors() <-chan error
	Close() error
}

type KafkaStatusWorkerSettings struct {
	Brokers          []string
	Version          string
	ConsumerGroup    string
	Topic            string
	Events           []string
	EventPrefix      string
	ChannelPrefix    string
	LogName          string
	ClientID         string
	UserName         string
	Password         string
	SecurityProtocol string
	SASLMechanism    string
	SSLCALocation    string
	SSLVerify        *bool
}

type KafkaStatusWorker struct {
	mu       sync.Mutex
	consumer KafkaConsumerGroup
	ingress  *SkinAnalysisStateIngress
	topic    string
	events   map[string]struct{}
	logName  string
	cancel   context.CancelFunc
}

func NewKafkaStatusWorker(
	consumer KafkaConsumerGroup,
	recorder StateRecorder,
	topic string,
	events []string,
	publisher ...mojingpush.Publisher,
) *KafkaStatusWorker {
	return NewKafkaStatusWorkerForService(
		consumer,
		recorder,
		topic,
		events,
		ServiceStatusIngressSettings{
			EventPrefix:   skinAnalysisEventPrefix,
			ChannelPrefix: skinAnalysisChannelPrefix,
		},
		"skin_analysis",
		publisher...,
	)
}

func NewKafkaStatusWorkerForService(
	consumer KafkaConsumerGroup,
	recorder StateRecorder,
	topic string,
	events []string,
	ingressSettings ServiceStatusIngressSettings,
	logName string,
	publisher ...mojingpush.Publisher,
) *KafkaStatusWorker {
	eventPrefix := normalizeEventPrefix(ingressSettings.EventPrefix, skinAnalysisEventPrefix)
	return &KafkaStatusWorker{
		consumer: consumer,
		ingress: NewServiceStatusIngress(
			recorder,
			ServiceStatusIngressSettings{
				EventPrefix:   eventPrefix,
				ChannelPrefix: ingressSettings.ChannelPrefix,
			},
			publisher...,
		),
		topic:   topic,
		events:  eventSet(events, eventPrefix),
		logName: normalizeLogName(logName, eventPrefix),
	}
}

func NewKafkaStatusWorkerFromSettings(
	settings KafkaStatusWorkerSettings,
	recorder StateRecorder,
	publisher ...mojingpush.Publisher,
) (*KafkaStatusWorker, error) {
	if len(settings.Brokers) == 0 {
		return nil, fmt.Errorf("kafka brokers are required")
	}
	if strings.TrimSpace(settings.ConsumerGroup) == "" {
		return nil, fmt.Errorf("%s consumer group is required", statusWorkerLogName(settings))
	}
	if strings.TrimSpace(settings.Topic) == "" {
		return nil, fmt.Errorf("%s topic is required", statusWorkerLogName(settings))
	}
	config, err := newKafkaSaramaConfig(settings)
	if err != nil {
		return nil, err
	}
	client, err := sarama.NewConsumerGroup(settings.Brokers, settings.ConsumerGroup, config)
	if err != nil {
		return nil, err
	}
	return NewKafkaStatusWorkerForService(
		client,
		recorder,
		settings.Topic,
		settings.Events,
		ServiceStatusIngressSettings{
			EventPrefix:   settings.EventPrefix,
			ChannelPrefix: settings.ChannelPrefix,
		},
		settings.LogName,
		publisher...,
	), nil
}

func newKafkaSaramaConfig(settings KafkaStatusWorkerSettings) (*sarama.Config, error) {
	version := settings.Version
	if strings.TrimSpace(version) == "" {
		version = "2.0.0"
	}
	kafkaVersion, err := sarama.ParseKafkaVersion(version)
	if err != nil {
		return nil, err
	}

	config := sarama.NewConfig()
	config.ClientID = strings.TrimSpace(settings.ClientID)
	if config.ClientID == "" {
		config.ClientID = "hotgo-mojing-" + strings.ReplaceAll(statusWorkerLogName(settings), "_", "-") + "-status"
	}
	config.Version = kafkaVersion
	config.Consumer.Return.Errors = true
	config.Consumer.Offsets.Initial = sarama.OffsetNewest
	config.Consumer.Group.Rebalance.Strategy = sarama.BalanceStrategyRange

	securityProtocol := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(settings.SecurityProtocol), "-", "_"))
	if securityProtocol == "" {
		if strings.TrimSpace(settings.UserName) != "" {
			securityProtocol = "SASL_PLAINTEXT"
		} else {
			securityProtocol = "PLAINTEXT"
		}
	}
	if strings.Contains(securityProtocol, "SSL") {
		tlsConfig, err := kafkaTLSConfig(settings)
		if err != nil {
			return nil, err
		}
		config.Net.TLS.Enable = true
		config.Net.TLS.Config = tlsConfig
	}
	if strings.Contains(securityProtocol, "SASL") || strings.TrimSpace(settings.UserName) != "" || strings.TrimSpace(settings.SASLMechanism) != "" {
		mechanism, err := kafkaSASLMechanism(settings.SASLMechanism)
		if err != nil {
			return nil, err
		}
		config.Net.SASL.Enable = true
		config.Net.SASL.User = settings.UserName
		config.Net.SASL.Password = settings.Password
		config.Net.SASL.Mechanism = mechanism
		switch mechanism {
		case sarama.SASLTypeSCRAMSHA256:
			config.Net.SASL.SCRAMClientGeneratorFunc = func() sarama.SCRAMClient {
				return &xdgSCRAMClient{hashGenerator: scram.SHA256}
			}
		case sarama.SASLTypeSCRAMSHA512:
			config.Net.SASL.SCRAMClientGeneratorFunc = func() sarama.SCRAMClient {
				return &xdgSCRAMClient{hashGenerator: scram.SHA512}
			}
		}
	}
	return config, nil
}

func kafkaTLSConfig(settings KafkaStatusWorkerSettings) (*tls.Config, error) {
	verify := true
	if settings.SSLVerify != nil {
		verify = *settings.SSLVerify
	}
	config := &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: !verify, // Supports Kafka deployments that terminate TLS with private/self-signed certs.
	}
	caLocation := strings.TrimSpace(settings.SSLCALocation)
	if caLocation == "" {
		return config, nil
	}
	certPool, err := x509.SystemCertPool()
	if err != nil || certPool == nil {
		certPool = x509.NewCertPool()
	}
	pem, err := os.ReadFile(caLocation)
	if err != nil {
		return nil, err
	}
	if ok := certPool.AppendCertsFromPEM(pem); !ok {
		return nil, fmt.Errorf("failed to append Kafka SSL CA certificate: %s", caLocation)
	}
	config.RootCAs = certPool
	return config, nil
}

func kafkaSASLMechanism(value string) (sarama.SASLMechanism, error) {
	mechanism := strings.ToUpper(strings.TrimSpace(value))
	if mechanism == "" {
		return sarama.SASLTypePlaintext, nil
	}
	switch mechanism {
	case string(sarama.SASLTypePlaintext):
		return sarama.SASLTypePlaintext, nil
	case string(sarama.SASLTypeSCRAMSHA256), "SCRAM_SHA_256":
		return sarama.SASLTypeSCRAMSHA256, nil
	case string(sarama.SASLTypeSCRAMSHA512), "SCRAM_SHA_512":
		return sarama.SASLTypeSCRAMSHA512, nil
	default:
		return "", fmt.Errorf("unsupported kafka sasl mechanism: %s", value)
	}
}

type xdgSCRAMClient struct {
	hashGenerator scram.HashGeneratorFcn
	conversation  *scram.ClientConversation
}

func (x *xdgSCRAMClient) Begin(userName, password, authzID string) error {
	client, err := x.hashGenerator.NewClient(userName, password, authzID)
	if err != nil {
		return err
	}
	x.conversation = client.NewConversation()
	return nil
}

func (x *xdgSCRAMClient) Step(challenge string) (string, error) {
	if x.conversation == nil {
		return "", fmt.Errorf("scram conversation has not begun")
	}
	return x.conversation.Step(challenge)
}

func (x *xdgSCRAMClient) Done() bool {
	return x.conversation != nil && x.conversation.Done()
}

func (w *KafkaStatusWorker) Start(ctx context.Context) error {
	if w.consumer == nil {
		return fmt.Errorf("kafka consumer is required")
	}
	if strings.TrimSpace(w.topic) == "" {
		return fmt.Errorf("%s topic is required", w.logName)
	}
	workerCtx, cancel := context.WithCancel(ctx)
	w.mu.Lock()
	w.cancel = cancel
	w.mu.Unlock()
	handler := &kafkaStatusHandler{worker: w}
	go func() {
		for {
			if err := w.consumer.Consume(workerCtx, []string{w.topic}, handler); err != nil {
				if workerCtx.Err() != nil {
					return
				}
				g.Log().Errorf(workerCtx, "Mojing %s Kafka consumer error: %+v", w.logName, err)
			}
			if workerCtx.Err() != nil {
				return
			}
		}
	}()
	go func() {
		for err := range w.consumer.Errors() {
			g.Log().Warningf(workerCtx, "Mojing %s Kafka consumer async error: %+v", w.logName, err)
		}
	}()
	return nil
}

func (w *KafkaStatusWorker) Shutdown(_ context.Context) error {
	if w.consumer == nil {
		return nil
	}
	w.mu.Lock()
	if w.cancel != nil {
		w.cancel()
		w.cancel = nil
	}
	w.mu.Unlock()
	return w.consumer.Close()
}

func (w *KafkaStatusWorker) shouldConsumeEvent(eventType string) bool {
	if len(w.events) == 0 {
		return true
	}
	_, ok := w.events[eventType]
	return ok
}

func (w *KafkaStatusWorker) handleKafkaMessage(ctx context.Context, message *sarama.ConsumerMessage) error {
	if message == nil {
		return nil
	}
	meta := parseKafkaStatusLogMeta(message)
	if strings.TrimSpace(meta.EventType) == "" {
		return fmt.Errorf("event_type header or envelope field is required")
	}
	if !w.shouldConsumeEvent(meta.EventType) {
		g.Log().Debugf(ctx, "Mojing %s Kafka event ignored: topic=%s event_type=%s task_id=%s",
			w.logName,
			message.Topic,
			meta.EventType,
			meta.TaskID,
		)
		return nil
	}
	if err := w.ingress.HandleWithMeta(ctx, message.Value, SkinAnalysisIngressMeta{
		BrokerMessageID: fmt.Sprintf("kafka:%s:%d:%d", message.Topic, message.Partition, message.Offset),
	}); err != nil {
		return err
	}
	g.Log().Infof(
		ctx,
		"Mojing %s status consumed: topic=%s partition=%d offset=%d event_type=%s task_id=%s",
		w.logName,
		message.Topic,
		message.Partition,
		message.Offset,
		meta.EventType,
		meta.TaskID,
	)
	return nil
}

type kafkaStatusHandler struct {
	worker *KafkaStatusWorker
}

func (h *kafkaStatusHandler) Setup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *kafkaStatusHandler) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *kafkaStatusHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for message := range claim.Messages() {
		if err := h.worker.handleKafkaMessage(context.Background(), message); err != nil {
			meta := parseKafkaStatusLogMeta(message)
			g.Log().Warningf(
				context.Background(),
				"Mojing %s Kafka message not committed after handler error: topic=%s partition=%d offset=%d event_type=%s task_id=%s err=%+v",
				h.worker.logName,
				message.Topic,
				message.Partition,
				message.Offset,
				meta.EventType,
				meta.TaskID,
				err,
			)
			continue
		}
		session.MarkMessage(message, "")
	}
	return nil
}

type statusLogMeta struct {
	EventType string
	TaskID    string
}

func parseKafkaStatusLogMeta(message *sarama.ConsumerMessage) statusLogMeta {
	if message == nil {
		return statusLogMeta{}
	}
	meta := parseStatusLogMeta(message.Value)
	for _, header := range message.Headers {
		key := string(header.Key)
		value := string(header.Value)
		switch key {
		case "event_type":
			meta.EventType = value
		case "task_id":
			meta.TaskID = value
		}
	}
	return meta
}

func parseStatusLogMeta(body []byte) statusLogMeta {
	var envelope struct {
		EventType string `json:"event_type"`
		TaskID    string `json:"task_id"`
		Payload   struct {
			TaskID string `json:"task_id"`
		} `json:"payload"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return statusLogMeta{}
	}
	taskID := envelope.TaskID
	if taskID == "" {
		taskID = envelope.Payload.TaskID
	}
	return statusLogMeta{EventType: envelope.EventType, TaskID: taskID}
}

func eventSet(events []string, eventPrefix ...string) map[string]struct{} {
	normalized := normalizeStatusEvents(events, eventPrefix...)
	set := make(map[string]struct{}, len(normalized))
	for _, event := range normalized {
		set[event] = struct{}{}
	}
	return set
}

func normalizeStatusEvents(events []string, eventPrefix ...string) []string {
	prefix := skinAnalysisEventPrefix
	if len(eventPrefix) > 0 {
		prefix = normalizeEventPrefix(eventPrefix[0], skinAnalysisEventPrefix)
	}
	if len(events) == 0 {
		events = defaultStatusEvents(prefix)
	}
	normalized := make([]string, 0, len(events))
	seen := make(map[string]struct{}, len(events))
	for _, event := range events {
		event = strings.TrimSpace(event)
		if event == "" {
			continue
		}
		if !strings.Contains(event, ".") {
			event = prefix + event
		}
		if _, ok := seen[event]; ok {
			continue
		}
		seen[event] = struct{}{}
		normalized = append(normalized, event)
	}
	return normalized
}

func defaultStatusEvents(eventPrefix string) []string {
	eventPrefix = normalizeEventPrefix(eventPrefix, skinAnalysisEventPrefix)
	events := make([]string, 0, len(defaultSkinAnalysisStatusEvents))
	for _, status := range []string{"requested", "accepted", "progress", "completed", "failed", "cancelled"} {
		events = append(events, eventPrefix+status)
	}
	return events
}

func statusWorkerLogName(settings KafkaStatusWorkerSettings) string {
	return normalizeLogName(settings.LogName, settings.EventPrefix)
}

func normalizeLogName(logName string, eventPrefix string) string {
	logName = strings.TrimSpace(logName)
	if logName != "" {
		return logName
	}
	return strings.TrimSuffix(normalizeEventPrefix(eventPrefix, skinAnalysisEventPrefix), ".")
}
