package mojingconfig

import (
	"context"
	"os"
	"path/filepath"

	"github.com/gogf/gf/v2/frame/g"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Runtime            RuntimeConfig            `json:"runtime" yaml:"runtime"`
	Agent              ServiceEndpointConfig    `json:"agent" yaml:"agent"`
	AliyunBailian      AliyunBailianConfig      `json:"aliyunBailian" yaml:"aliyunBailian"`
	MQ                 MQConfig                 `json:"mq" yaml:"mq"`
	DeviceMQTT         DeviceMQTTConfig         `json:"deviceMqtt" yaml:"deviceMqtt"`
	BaiduIotOpenAPI    BaiduIotOpenAPIConfig    `json:"baiduIotOpenApi" yaml:"baiduIotOpenApi"`
	QWeather           QWeatherConfig           `json:"qweather" yaml:"qweather"`
	DeviceRegistration DeviceRegistrationConfig `json:"deviceRegistration" yaml:"deviceRegistration"`
	DeviceLicense      DeviceLicenseConfig      `json:"deviceLicense" yaml:"deviceLicense"`
	VolcTOS            VolcTOSConfig            `json:"volcTos" yaml:"volcTos"`
	VolcRTC            VolcRTCConfig            `json:"volcRtc" yaml:"volcRtc"`
	Firmware           FirmwareConfig           `json:"firmware" yaml:"firmware"`
	Public             PublicConfig             `json:"public" yaml:"public"`
	HardwareAdmin      HardwareAdminConfig      `json:"hardwareAdmin" yaml:"hardwareAdmin"`
	ExternalServices   ExternalServicesConfig   `json:"externalServices" yaml:"externalServices"`
	Centrifuge         CentrifugeConfig         `json:"centrifuge" yaml:"centrifuge"`
}

type AliyunBailianConfig struct {
	Enabled      bool   `json:"enabled" yaml:"enabled"`
	EndpointPath string `json:"endpointPath" yaml:"endpointPath"`
	APIKey       string `json:"apiKey" yaml:"apiKey"`
}
type RuntimeConfig struct {
	Enabled            bool           `json:"enabled" yaml:"enabled"`
	Only               bool           `json:"only" yaml:"only"`
	SkipGlobalInit     bool           `json:"skipGlobalInit" yaml:"skipGlobalInit"`
	StableMediaBaseURL string         `json:"stableMediaBaseUrl" yaml:"stableMediaBaseUrl"`
	Version            string         `json:"version" yaml:"version"`
	InstanceID         string         `json:"instanceId" yaml:"instanceId"`
	Auth               AuthConfig     `json:"auth" yaml:"auth"`
	Postgres           PostgresConfig `json:"postgres" yaml:"postgres"`
	Redis              RedisConfig    `json:"redis" yaml:"redis"`
}

type AuthConfig struct {
	WechatMiniAppID         string `json:"wechatMiniAppId" yaml:"wechatMiniAppId"`
	WechatMiniAppSecret     string `json:"wechatMiniAppSecret" yaml:"wechatMiniAppSecret"`
	AgentProjectionTokenRef string `json:"agentProjectionTokenRef" yaml:"agentProjectionTokenRef"`
}

type PostgresConfig struct {
	Host     string `json:"host" yaml:"host"`
	Port     string `json:"port" yaml:"port"`
	User     string `json:"user" yaml:"user"`
	Password string `json:"password" yaml:"password"`
	Database string `json:"database" yaml:"database"`
	SSLMode  string `json:"sslMode" yaml:"sslMode"`
	DSN      string `json:"dsn" yaml:"dsn"`
}

type RedisConfig struct {
	Enabled            bool   `json:"enabled" yaml:"enabled"`
	Address            string `json:"address" yaml:"address"`
	DB                 string `json:"db" yaml:"db"`
	Password           string `json:"password" yaml:"password"`
	DialTimeoutSeconds int    `json:"dialTimeoutSeconds" yaml:"dialTimeoutSeconds"`
}

type MQConfig struct {
	Enabled          bool                 `json:"enabled" yaml:"enabled"`
	Driver           string               `json:"driver" yaml:"driver"`
	DLQTopicPrefix   string               `json:"dlqTopicPrefix" yaml:"dlqTopicPrefix"`
	SkinAnalysis     StatusConsumerConfig `json:"skinAnalysis" yaml:"skinAnalysis"`
	SkinVault        StatusConsumerConfig `json:"skinVault" yaml:"skinVault"`
	DeepResearch     StatusConsumerConfig `json:"deepResearch" yaml:"deepResearch"`
	SkinDiary        StatusConsumerConfig `json:"skinDiary" yaml:"skinDiary"`
	HardwareDialogue StatusConsumerConfig `json:"hardwareDialogue" yaml:"hardwareDialogue"`
}

type DeviceMQTTConfig struct {
	Enabled                 bool                `json:"enabled" yaml:"enabled"`
	Provider                string              `json:"provider" yaml:"provider"`
	BackendIdentityMode     string              `json:"backendIdentityMode" yaml:"backendIdentityMode"`
	IoTCoreID               string              `json:"iotcoreId" yaml:"iotcoreId"`
	Region                  string              `json:"region" yaml:"region"`
	Broker                  string              `json:"broker" yaml:"broker"`
	Port                    int                 `json:"port" yaml:"port"`
	UseTLS                  bool                `json:"useTls" yaml:"useTls"`
	DeviceKey               string              `json:"deviceKey" yaml:"deviceKey"`
	DeviceSecret            string              `json:"deviceSecret" yaml:"deviceSecret"`
	Algorithm               string              `json:"algorithm" yaml:"algorithm"`
	SubscribeTopicPattern   string              `json:"subscribeTopicPattern" yaml:"subscribeTopicPattern"`
	SubscribeQOS            int                 `json:"subscribeQos" yaml:"subscribeQos"`
	CleanSession            bool                `json:"cleanSession" yaml:"cleanSession"`
	AutoReconnect           bool                `json:"autoReconnect" yaml:"autoReconnect"`
	ConnectTimeoutSeconds   int                 `json:"connectTimeoutSeconds" yaml:"connectTimeoutSeconds"`
	PublishTimeoutSeconds   int                 `json:"publishTimeoutSeconds" yaml:"publishTimeoutSeconds"`
	SubscribeTimeoutSeconds int                 `json:"subscribeTimeoutSeconds" yaml:"subscribeTimeoutSeconds"`
	KeepAliveSeconds        int                 `json:"keepAliveSeconds" yaml:"keepAliveSeconds"`
	ReadinessConnect        bool                `json:"readinessConnect" yaml:"readinessConnect"`
	RegistryLease           RegistryLeaseConfig `json:"registryLease" yaml:"registryLease"`
}

type RegistryLeaseConfig struct {
	BaseURL                  string `json:"baseUrl" yaml:"baseUrl"`
	InstanceID               string `json:"instanceId" yaml:"instanceId"`
	Env                      string `json:"env" yaml:"env"`
	Zone                     string `json:"zone" yaml:"zone"`
	LeaseTTLSeconds          int    `json:"leaseTtlSeconds" yaml:"leaseTtlSeconds"`
	HeartbeatIntervalSeconds int    `json:"heartbeatIntervalSeconds" yaml:"heartbeatIntervalSeconds"`
	HeartbeatFailThreshold   int    `json:"heartbeatFailThreshold" yaml:"heartbeatFailThreshold"`
	AcquireRetryMinMS        int    `json:"acquireRetryMinMs" yaml:"acquireRetryMinMs"`
	AcquireRetryMaxMS        int    `json:"acquireRetryMaxMs" yaml:"acquireRetryMaxMs"`
}

type BaiduIotOpenAPIConfig struct {
	Enabled          bool   `json:"enabled" yaml:"enabled"`
	Endpoint         string `json:"endpoint" yaml:"endpoint"`
	AccessKeyRef     string `json:"accessKeyRef" yaml:"accessKeyRef"`
	SecretKeyRef     string `json:"secretKeyRef" yaml:"secretKeyRef"`
	IoTCoreID        string `json:"iotcoreId" yaml:"iotcoreId"`
	Region           string `json:"region" yaml:"region"`
	DeviceTemplateID string `json:"deviceTemplateId" yaml:"deviceTemplateId"`
	TimeoutSeconds   int    `json:"timeoutSeconds" yaml:"timeoutSeconds"`
}

type QWeatherConfig struct {
	Enabled         bool   `json:"enabled" yaml:"enabled"`
	APIHost         string `json:"apiHost" yaml:"apiHost"`
	KeyID           string `json:"keyId" yaml:"keyId"`
	ProjectID       string `json:"projectId" yaml:"projectId"`
	DeveloperID     string `json:"developerId" yaml:"developerId"`
	PrivateKey      string `json:"privateKey" yaml:"privateKey"`
	PrivateKeyRef   string `json:"privateKeyRef" yaml:"privateKeyRef"`
	TimeoutSeconds  int    `json:"timeoutSeconds" yaml:"timeoutSeconds"`
	CacheTTLSeconds int    `json:"cacheTtlSeconds" yaml:"cacheTtlSeconds"`
}

type DeviceRegistrationConfig struct {
	Enabled                   bool   `json:"enabled" yaml:"enabled"`
	CodePrefix                string `json:"codePrefix" yaml:"codePrefix"`
	CodeLength                int    `json:"codeLength" yaml:"codeLength"`
	RegistrationSecret        string `json:"registrationSecret" yaml:"registrationSecret"`
	RegistrationSecretRef     string `json:"registrationSecretRef" yaml:"registrationSecretRef"`
	RegistrationSigningKey    string `json:"registrationSigningKey" yaml:"registrationSigningKey"`
	RegistrationSigningKeyRef string `json:"registrationSigningKeyRef" yaml:"registrationSigningKeyRef"`
	FactoryBatchID            string `json:"factoryBatchId" yaml:"factoryBatchId"`
	FactoryManufacturedAtMS   int64  `json:"factoryManufacturedAt" yaml:"factoryManufacturedAt"`
	PairingSessionTTLSeconds  int    `json:"pairingSessionTtlSeconds" yaml:"pairingSessionTtlSeconds"`
	AutoActivate              bool   `json:"autoActivate" yaml:"autoActivate"`
}

type DeviceLicenseConfig struct {
	Enabled                 bool   `json:"enabled" yaml:"enabled"`
	Provider                string `json:"provider" yaml:"provider"`
	ProviderType            string `json:"providerType" yaml:"providerType"`
	LicenseType             string `json:"licenseType" yaml:"licenseType"`
	ProviderDeviceType      string `json:"providerDeviceType" yaml:"providerDeviceType"`
	CredentialStoragePolicy string `json:"credentialStoragePolicy" yaml:"credentialStoragePolicy"`
	RetryMaxAttempts        int    `json:"retryMaxAttempts" yaml:"retryMaxAttempts"`
	RequireForActivation    bool   `json:"requireForActivation" yaml:"requireForActivation"`
}

type VolcTOSConfig struct {
	Enabled           bool   `json:"enabled" yaml:"enabled"`
	Endpoint          string `json:"endpoint" yaml:"endpoint"`
	PublicEndpoint    string `json:"publicEndpoint" yaml:"publicEndpoint"`
	Region            string `json:"region" yaml:"region"`
	PhotoBucket       string `json:"photoBucket" yaml:"photoBucket"`
	FirmwareBucket    string `json:"firmwareBucket" yaml:"firmwareBucket"`
	LicenseBucket     string `json:"licenseBucket" yaml:"licenseBucket"`
	AccessKeyRef      string `json:"accessKeyRef" yaml:"accessKeyRef"`
	SecretKeyRef      string `json:"secretKeyRef" yaml:"secretKeyRef"`
	PresignTTLSeconds int    `json:"presignTtlSeconds" yaml:"presignTtlSeconds"`
	MaxPhotoSizeMB    int    `json:"maxPhotoSizeMb" yaml:"maxPhotoSizeMb"`
}

type VolcRTCConfig struct {
	Enabled                bool   `json:"enabled" yaml:"enabled"`
	AppID                  string `json:"appId" yaml:"appId"`
	AppKeyRef              string `json:"appKeyRef" yaml:"appKeyRef"`
	AccessKeyRef           string `json:"accessKeyRef" yaml:"accessKeyRef"`
	SecretKeyRef           string `json:"secretKeyRef" yaml:"secretKeyRef"`
	APIHost                string `json:"apiHost" yaml:"apiHost"`
	APIVersion             string `json:"apiVersion" yaml:"apiVersion"`
	UseLicense             bool   `json:"useLicense" yaml:"useLicense"`
	ASRAppID               string `json:"asrAppId" yaml:"asrAppId"`
	ASRCluster             string `json:"asrCluster" yaml:"asrCluster"`
	TTSAppID               string `json:"ttsAppId" yaml:"ttsAppId"`
	LLMMode                string `json:"llmMode" yaml:"llmMode"`
	AgentBackendURL        string `json:"agentBackendUrl" yaml:"agentBackendUrl"`
	AgentForwardPublicURL  string `json:"agentForwardPublicUrl" yaml:"agentForwardPublicUrl"`
	CallbackBaseURL        string `json:"callbackBaseUrl" yaml:"callbackBaseUrl"`
	CallbackSignatureRef   string `json:"callbackSignatureRef" yaml:"callbackSignatureRef"`
	MaxRoomDurationSeconds int    `json:"maxRoomDurationSeconds" yaml:"maxRoomDurationSeconds"`
}

type FirmwareConfig struct {
	PublicServerBaseURL string `json:"publicServerBaseUrl" yaml:"publicServerBaseUrl"`
	AutoOTAOnStatus     bool   `json:"autoOtaOnStatus" yaml:"autoOtaOnStatus"`
	StoragePolicy       string `json:"storagePolicy" yaml:"storagePolicy"`
}

type PublicConfig struct {
	Host             string `json:"host" yaml:"host"`
	BaseURL          string `json:"baseUrl" yaml:"baseUrl"`
	AgentForwardPath string `json:"agentForwardPath" yaml:"agentForwardPath"`
	VolcCallbackPath string `json:"volcCallbackPath" yaml:"volcCallbackPath"`
	PhotoUploadPath  string `json:"photoUploadPath" yaml:"photoUploadPath"`
}

type HardwareAdminConfig struct {
	AuditRetentionDays int  `json:"auditRetentionDays" yaml:"auditRetentionDays"`
	RequireReason      bool `json:"requireReason" yaml:"requireReason"`
	CommandReplayLimit int  `json:"commandReplayLimit" yaml:"commandReplayLimit"`
}

type StatusConsumerConfig struct {
	Topic            string   `json:"topic" yaml:"topic"`
	EventPrefix      string   `json:"eventPrefix" yaml:"eventPrefix"`
	Events           []string `json:"events" yaml:"events"`
	Tags             []string `json:"tags" yaml:"tags"` // Deprecated: kept only to read old tag-style config files.
	ConsumerGroup    string   `json:"consumerGroup" yaml:"consumerGroup"`
	RetryMaxAttempts int      `json:"retryMaxAttempts" yaml:"retryMaxAttempts"`
}

type ExternalServicesConfig struct {
	DeepResearch       ServiceEndpointConfig `json:"deepResearch" yaml:"deepResearch"`
	SkinDiary          ServiceEndpointConfig `json:"skinDiary" yaml:"skinDiary"`
	SkinPhotoProcessor ServiceEndpointConfig `json:"skinPhotoProcessor" yaml:"skinPhotoProcessor"`
	SkinProcessor      ServiceEndpointConfig `json:"skinProcessor" yaml:"skinProcessor"`
	SkinVault          ServiceEndpointConfig `json:"skinVault" yaml:"skinVault"`
}

type ServiceEndpointConfig struct {
	BaseURL         string `json:"baseUrl" yaml:"baseUrl"`
	TimeoutSeconds  int    `json:"timeoutSeconds" yaml:"timeoutSeconds"`
	ServiceTokenRef string `json:"serviceTokenRef" yaml:"serviceTokenRef"`
}

func (c StatusConsumerConfig) EventTypes() []string {
	return c.EventTypesWithPrefix("skin_analysis.")
}

func (c StatusConsumerConfig) EventTypesWithPrefix(defaultPrefix string) []string {
	if len(c.Events) > 0 {
		return append([]string(nil), c.Events...)
	}
	prefix := c.EventPrefix
	if prefix == "" {
		prefix = defaultPrefix
	}
	if prefix != "" && prefix[len(prefix)-1:] != "." {
		prefix += "."
	}
	events := make([]string, 0, len(c.Tags))
	for _, tag := range c.Tags {
		if tag == "" {
			continue
		}
		if hasEventPrefix(tag) {
			events = append(events, tag)
			continue
		}
		events = append(events, prefix+tag)
	}
	return events
}

func hasEventPrefix(value string) bool {
	for _, char := range value {
		if char == '.' {
			return true
		}
	}
	return false
}

type CentrifugeConfig struct {
	Enabled               bool   `json:"enabled" yaml:"enabled"`
	APIURL                string `json:"apiUrl" yaml:"apiUrl"`
	APIKey                string `json:"apiKey" yaml:"apiKey"`
	TokenHMACSecretKey    string `json:"tokenHmacSecretKey" yaml:"tokenHmacSecretKey"`
	PublishTimeoutSeconds int    `json:"publishTimeoutSeconds" yaml:"publishTimeoutSeconds"`
	MetricsEnabled        bool   `json:"metricsEnabled" yaml:"metricsEnabled"`
}

func Load(ctx context.Context) (Config, error) {
	var config Config
	cfg := g.Cfg()
	if cfg != nil {
		if err := cfg.MustGet(ctx, "mojing").Scan(&config); err == nil && (config.MQ.Driver != "" || config.Runtime.Enabled || config.Runtime.Postgres.Host != "") {
			return config, nil
		}
	}
	return LoadFromEnvFile()
}

func ParseConfigYAML(data []byte) (Config, error) {
	var root struct {
		Mojing Config `yaml:"mojing"`
	}
	err := yaml.Unmarshal(data, &root)
	return root.Mojing, err
}

func LoadFromEnvFile() (Config, error) {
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
		return Config{}, err
	}
	return ParseConfigYAML(data)
}
