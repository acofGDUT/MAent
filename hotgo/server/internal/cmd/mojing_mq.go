package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"gopkg.in/yaml.v3"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	mqlogic "hotgo/internal/logic/mojingmq"
	"hotgo/internal/logic/mojingpush"
	"hotgo/internal/model/mojingconfig"
)

type queueKafkaRuntimeConfig struct {
	Address          []string `json:"address" yaml:"address"`
	Version          string   `json:"version" yaml:"version"`
	UserName         string   `json:"userName" yaml:"userName"`
	Password         string   `json:"password" yaml:"password"`
	SecurityProtocol string   `json:"securityProtocol" yaml:"securityProtocol"`
	SASLMechanism    string   `json:"saslMechanism" yaml:"saslMechanism"`
	SSLCALocation    string   `json:"sslCaLocation" yaml:"sslCaLocation"`
	SSLVerify        *bool    `json:"sslVerify" yaml:"sslVerify"`
}

type queueKafkaRuntimeConfigYAML struct {
	Address          interface{} `yaml:"address"`
	Version          string      `yaml:"version"`
	UserName         string      `yaml:"userName"`
	Password         string      `yaml:"password"`
	SecurityProtocol string      `yaml:"securityProtocol"`
	SASLMechanism    string      `yaml:"saslMechanism"`
	SSLCALocation    string      `yaml:"sslCaLocation"`
	SSLVerify        *bool       `yaml:"sslVerify"`
}

type mojingStatusWorkers struct {
	workers                []*mqlogic.KafkaStatusWorker
	hardwareDialogueWorker *mqlogic.KafkaHardwareDialogueWorker
}

type mojingServiceStatusWorkerSpec struct {
	Config             mojingconfig.StatusConsumerConfig
	DefaultTopic       string
	DefaultEventPrefix string
	DefaultGroup       string
	ConsumerName       string
	ServiceDomain      string
	TaskType           string
	DisplayName        string
	ChannelPrefix      string
	LogName            string
}

func (w *mojingStatusWorkers) Shutdown(ctx context.Context) error {
	if w == nil {
		return nil
	}
	var lastErr error
	for _, worker := range w.workers {
		if worker == nil {
			continue
		}
		if err := worker.Shutdown(ctx); err != nil {
			lastErr = err
		}
	}
	if w.hardwareDialogueWorker != nil {
		if err := w.hardwareDialogueWorker.Shutdown(ctx); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

func startMojingStatusWorkers(ctx context.Context) (*mojingStatusWorkers, error) {
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return nil, err
	}
	if !config.MQ.Enabled {
		return nil, nil
	}
	if strings.TrimSpace(config.MQ.Driver) != "kafka" {
		return nil, fmt.Errorf("unsupported mojing.mq.driver: %s", config.MQ.Driver)
	}
	if err := mojingdb.Configure(ctx); err != nil {
		return nil, fmt.Errorf("configure Mojing PostgreSQL for status workers: %w", err)
	}

	kafkaConfig, err := loadQueueKafkaRuntimeConfig(ctx)
	if err != nil {
		return nil, err
	}
	group := &mojingStatusWorkers{}
	specs := mojingStatusWorkerSpecs(config.MQ)
	for _, spec := range specs {
		worker, err := startMojingServiceStatusWorker(ctx, kafkaConfig, config.Centrifuge, mojingdb.DB(), spec)
		if err != nil {
			_ = group.Shutdown(ctx)
			return nil, err
		}
		if worker != nil {
			group.workers = append(group.workers, worker)
		}
	}
	hardwareWorker, err := startMojingHardwareDialogueWorker(
		ctx,
		kafkaConfig,
		config.Centrifuge,
		mojingdb.DB(),
		config.MQ.HardwareDialogue,
	)
	if err != nil {
		_ = group.Shutdown(ctx)
		return nil, err
	}
	group.hardwareDialogueWorker = hardwareWorker
	if len(group.workers) == 0 && group.hardwareDialogueWorker == nil {
		return nil, nil
	}
	return group, nil
}

func startMojingHardwareDialogueWorker(
	ctx context.Context,
	kafkaConfig queueKafkaRuntimeConfig,
	centrifugeConfig mojingconfig.CentrifugeConfig,
	db gdb.DB,
	config mojingconfig.StatusConsumerConfig,
) (*mqlogic.KafkaHardwareDialogueWorker, error) {
	topic := strings.TrimSpace(config.Topic)
	if topic == "" {
		return nil, nil
	}
	consumerGroup := firstConfiguredText(config.ConsumerGroup, "hotgo-hardware-dialogue-consumer-local")
	settings := mqlogic.KafkaStatusWorkerSettings{
		Brokers:          kafkaConfig.Address,
		Version:          kafkaConfig.Version,
		ConsumerGroup:    consumerGroup,
		Topic:            topic,
		LogName:          "hardware_dialogue",
		UserName:         kafkaConfig.UserName,
		Password:         kafkaConfig.Password,
		SecurityProtocol: kafkaConfig.SecurityProtocol,
		SASLMechanism:    kafkaConfig.SASLMechanism,
		SSLCALocation:    kafkaConfig.SSLCALocation,
		SSLVerify:        kafkaConfig.SSLVerify,
	}
	publisher, err := mojingStatusPublisher(centrifugeConfig, config.RetryMaxAttempts)
	if err != nil {
		return nil, err
	}
	worker, err := mqlogic.NewKafkaHardwareDialogueWorkerFromSettings(settings, db, publisher)
	if err != nil {
		return nil, err
	}
	if err := worker.Start(ctx); err != nil {
		return nil, err
	}
	g.Log().Infof(ctx, "Mojing hardware_dialogue Kafka worker started: topic=%s group=%s", topic, consumerGroup)
	return worker, nil
}

func mojingStatusWorkerSpecs(config mojingconfig.MQConfig) []mojingServiceStatusWorkerSpec {
	specs := make([]mojingServiceStatusWorkerSpec, 0, 4)
	if strings.TrimSpace(config.SkinAnalysis.Topic) != "" || len(config.SkinAnalysis.Events) > 0 || len(config.SkinAnalysis.Tags) > 0 {
		specs = append(specs, mojingServiceStatusWorkerSpec{
			Config:             config.SkinAnalysis,
			DefaultTopic:       "skin_analysis",
			DefaultEventPrefix: "skin_analysis.",
			DefaultGroup:       "hotgo-consumer-local",
			ConsumerName:       "hotgo-skin-analysis-status-consumer",
			ServiceDomain:      "skin_analysis",
			TaskType:           "analyze_skin",
			DisplayName:        "Skin analysis",
			ChannelPrefix:      "skin_analysis",
			LogName:            "skin_analysis",
		})
	}
	if strings.TrimSpace(config.SkinVault.Topic) != "" || len(config.SkinVault.Events) > 0 || len(config.SkinVault.Tags) > 0 {
		specs = append(specs, mojingServiceStatusWorkerSpec{
			Config:             config.SkinVault,
			DefaultTopic:       "skincare_cabinet",
			DefaultEventPrefix: "skincare_cabinet.",
			DefaultGroup:       "hotgo-skinvault-consumer-local",
			ConsumerName:       "hotgo-skinvault-status-consumer",
			ServiceDomain:      "skinvault",
			TaskType:           "skincare_cabinet",
			DisplayName:        "SkinVault",
			ChannelPrefix:      "skincare_cabinet",
			LogName:            "skincare_cabinet",
		})
	}
	if strings.TrimSpace(config.DeepResearch.Topic) != "" || len(config.DeepResearch.Events) > 0 || len(config.DeepResearch.Tags) > 0 {
		specs = append(specs, mojingServiceStatusWorkerSpec{
			Config:             config.DeepResearch,
			DefaultTopic:       "deep_research",
			DefaultEventPrefix: "deep_research.",
			DefaultGroup:       "hotgo-deepresearch-consumer-local",
			ConsumerName:       "hotgo-deepresearch-status-consumer",
			ServiceDomain:      "deep_research",
			TaskType:           "deep_report",
			DisplayName:        "DeepResearch",
			ChannelPrefix:      "deep_research",
			LogName:            "deep_research",
		})
	}
	if strings.TrimSpace(config.SkinDiary.Topic) != "" || len(config.SkinDiary.Events) > 0 || len(config.SkinDiary.Tags) > 0 {
		specs = append(specs, mojingServiceStatusWorkerSpec{
			Config:             config.SkinDiary,
			DefaultTopic:       "skin_diary",
			DefaultEventPrefix: "skin_diary.",
			DefaultGroup:       "hotgo-skindiary-consumer-local",
			ConsumerName:       "hotgo-skindiary-status-consumer",
			ServiceDomain:      "skin_diary",
			TaskType:           "skin_diary",
			DisplayName:        "SkinDiary",
			ChannelPrefix:      "skin_diary",
			LogName:            "skin_diary",
		})
	}
	return specs
}

func startMojingServiceStatusWorker(
	ctx context.Context,
	kafkaConfig queueKafkaRuntimeConfig,
	centrifugeConfig mojingconfig.CentrifugeConfig,
	db gdb.DB,
	spec mojingServiceStatusWorkerSpec,
) (*mqlogic.KafkaStatusWorker, error) {
	topic := firstConfiguredText(spec.Config.Topic, spec.DefaultTopic)
	if strings.TrimSpace(topic) == "" {
		return nil, nil
	}
	eventPrefix := firstConfiguredText(spec.Config.EventPrefix, spec.DefaultEventPrefix)
	consumerGroup := firstConfiguredText(spec.Config.ConsumerGroup, spec.DefaultGroup)
	events := spec.Config.EventTypesWithPrefix(eventPrefix)
	if len(events) == 0 {
		events = defaultMojingStatusEvents(eventPrefix)
	}
	settings := mqlogic.KafkaStatusWorkerSettings{
		Brokers:          kafkaConfig.Address,
		Version:          kafkaConfig.Version,
		ConsumerGroup:    consumerGroup,
		Topic:            topic,
		Events:           events,
		EventPrefix:      eventPrefix,
		ChannelPrefix:    spec.ChannelPrefix,
		LogName:          spec.LogName,
		UserName:         kafkaConfig.UserName,
		Password:         kafkaConfig.Password,
		SecurityProtocol: kafkaConfig.SecurityProtocol,
		SASLMechanism:    kafkaConfig.SASLMechanism,
		SSLCALocation:    kafkaConfig.SSLCALocation,
		SSLVerify:        kafkaConfig.SSLVerify,
	}
	publisher, err := mojingStatusPublisher(centrifugeConfig, spec.Config.RetryMaxAttempts)
	if err != nil {
		return nil, err
	}
	worker, err := mqlogic.NewKafkaStatusWorkerFromSettings(
		settings,
		mqlogic.NewPostgresStateRecorder(mqlogic.PostgresStateRecorderSettings{
			DB:            db,
			ConsumerName:  spec.ConsumerName,
			ConsumerGroup: settings.ConsumerGroup,
			ServiceDomain: spec.ServiceDomain,
			TaskType:      spec.TaskType,
			DisplayName:   spec.DisplayName,
		}),
		publisher,
	)
	if err != nil {
		return nil, err
	}
	if err := worker.Start(ctx); err != nil {
		return nil, err
	}
	g.Log().Infof(ctx, "Mojing %s status Kafka worker started: topic=%s group=%s events=%s",
		spec.LogName,
		settings.Topic,
		settings.ConsumerGroup,
		strings.Join(settings.Events, ","),
	)
	return worker, nil
}

func mojingStatusPublisher(config mojingconfig.CentrifugeConfig, maxAttempts int) (mojingpush.Publisher, error) {
	if maxAttempts <= 0 {
		maxAttempts = 1
	}
	if !config.Enabled {
		return mojingpush.NewFakeCentrifugePublisher(mojingpush.FakeCentrifugeConfig{MaxAttempts: maxAttempts}), nil
	}
	if strings.TrimSpace(config.APIURL) == "" {
		return nil, fmt.Errorf("mojing.centrifuge.apiUrl is required when centrifuge is enabled")
	}
	if strings.TrimSpace(config.APIKey) == "" {
		return nil, fmt.Errorf("mojing.centrifuge.apiKey is required when centrifuge is enabled")
	}
	timeout := time.Duration(config.PublishTimeoutSeconds) * time.Second
	return mojingpush.NewHTTPCentrifugePublisher(mojingpush.HTTPCentrifugeConfig{
		APIURL:         config.APIURL,
		APIKey:         config.APIKey,
		Timeout:        timeout,
		MaxAttempts:    maxAttempts,
		MetricsEnabled: config.MetricsEnabled,
	}), nil
}

func firstConfiguredText(values ...string) string {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			return value
		}
	}
	return ""
}

func defaultMojingStatusEvents(eventPrefix string) []string {
	eventPrefix = strings.TrimSpace(eventPrefix)
	if eventPrefix != "" && !strings.HasSuffix(eventPrefix, ".") {
		eventPrefix += "."
	}
	statuses := []string{"accepted", "progress", "completed", "failed", "cancelled"}
	events := make([]string, 0, len(statuses))
	for _, status := range statuses {
		events = append(events, eventPrefix+status)
	}
	return events
}

func loadQueueKafkaRuntimeConfig(ctx context.Context) (queueKafkaRuntimeConfig, error) {
	var config queueKafkaRuntimeConfig
	cfg := g.Cfg()
	if cfg != nil {
		if err := cfg.MustGet(ctx, "queue.kafka").Scan(&config); err == nil && len(config.Address) > 0 {
			resolveQueueKafkaRuntimeConfig(&config)
			if len(config.Address) > 0 {
				return config, nil
			}
		}
		addresses := normalizeKafkaRuntimeAddresses(cfg.MustGet(ctx, "queue.kafka.address").Interface())
		if len(addresses) > 0 {
			_ = cfg.MustGet(ctx, "queue.kafka").Scan(&config)
			config.Address = addresses
			resolveQueueKafkaRuntimeConfig(&config)
			if len(config.Address) > 0 {
				return config, nil
			}
		}
	}

	path := os.Getenv("GF_GCFG_PATH")
	file := os.Getenv("GF_GCFG_FILE")
	if file == "" {
		file = "config.yaml"
	}
	if path == "" {
		path = "manifest/config"
	}
	data, err := os.ReadFile(filepath.Join(path, file))
	if err != nil {
		return queueKafkaRuntimeConfig{}, err
	}
	var root struct {
		Queue struct {
			Kafka queueKafkaRuntimeConfigYAML `yaml:"kafka"`
		} `yaml:"queue"`
	}
	if err := yaml.Unmarshal(data, &root); err != nil {
		return queueKafkaRuntimeConfig{}, err
	}
	config = root.Queue.Kafka.toConfig()
	resolveQueueKafkaRuntimeConfig(&config)
	return config, nil
}

func resolveMaybeEnv(value string) string {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "env://") {
		return strings.TrimSpace(os.Getenv(strings.TrimPrefix(value, "env://")))
	}
	return value
}

func resolveQueueKafkaRuntimeConfig(config *queueKafkaRuntimeConfig) {
	if config == nil {
		return
	}
	config.UserName = resolveMaybeEnv(config.UserName)
	config.Password = resolveMaybeEnv(config.Password)
	config.SSLCALocation = resolveMaybeEnv(config.SSLCALocation)
	resolved := make([]string, 0, len(config.Address))
	for _, address := range config.Address {
		expanded := resolveMaybeEnv(address)
		if expanded == "" {
			continue
		}
		resolved = append(resolved, splitKafkaRuntimeAddressList([]string{expanded})...)
	}
	config.Address = resolved
}

func (c queueKafkaRuntimeConfigYAML) toConfig() queueKafkaRuntimeConfig {
	return queueKafkaRuntimeConfig{
		Address:          normalizeKafkaRuntimeAddresses(c.Address),
		Version:          c.Version,
		UserName:         c.UserName,
		Password:         c.Password,
		SecurityProtocol: c.SecurityProtocol,
		SASLMechanism:    c.SASLMechanism,
		SSLCALocation:    c.SSLCALocation,
		SSLVerify:        c.SSLVerify,
	}
}

func normalizeKafkaRuntimeAddresses(value interface{}) []string {
	switch typed := value.(type) {
	case nil:
		return nil
	case []string:
		return splitKafkaRuntimeAddressList(typed)
	case []interface{}:
		addresses := make([]string, 0, len(typed))
		for _, item := range typed {
			addresses = append(addresses, fmt.Sprint(item))
		}
		return splitKafkaRuntimeAddressList(addresses)
	case string:
		return splitKafkaRuntimeAddressList([]string{typed})
	default:
		return splitKafkaRuntimeAddressList([]string{fmt.Sprint(value)})
	}
}

func splitKafkaRuntimeAddressList(values []string) []string {
	addresses := make([]string, 0, len(values))
	for _, value := range values {
		for _, part := range strings.Split(value, ",") {
			part = strings.TrimSpace(part)
			if part != "" {
				addresses = append(addresses, part)
			}
		}
	}
	return addresses
}
