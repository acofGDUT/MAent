package mojinghealth

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/consts"
	mojingdevice "hotgo/internal/logic/mojing/device"
	"hotgo/internal/logic/mojing/factoryidentity"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/logic/mojinginfra/devicemqtt"
	"hotgo/internal/model/mojingconfig"
	"hotgo/utility/simple"
)

type DBChecker struct {
	Group string
}

func (c DBChecker) Check(context.Context) error {
	if c.Group != "" {
		return g.DB(c.Group).PingMaster()
	}
	return g.DB().PingMaster()
}

type RedisChecker struct{}

func (RedisChecker) Check(ctx context.Context) error {
	_, err := g.Redis().Do(ctx, "PING")
	return err
}

type MQConfigChecker struct {
	Config mojingconfig.MQConfig
}

func (c MQConfigChecker) Check(context.Context) error {
	if c.Config.Driver == "" {
		return errors.New("mojing.mq.driver is empty")
	}
	if c.Config.SkinAnalysis.Topic == "" {
		return errors.New("mojing.mq.skinAnalysis.topic is empty")
	}
	if c.Config.SkinAnalysis.ConsumerGroup == "" {
		return errors.New("mojing.mq.skinAnalysis.consumerGroup is empty")
	}
	return nil
}

type DeviceMQTTConfigChecker struct {
	Config mojingconfig.DeviceMQTTConfig
}

func (c DeviceMQTTConfigChecker) Check(ctx context.Context) error {
	if err := devicemqtt.ValidatePublisherConfig(c.Config); err != nil {
		return err
	}
	if !c.Config.ReadinessConnect {
		return nil
	}
	return devicemqtt.Check(ctx)
}

type DeviceMQTTPublisherConfigChecker struct {
	Config mojingconfig.DeviceMQTTConfig
}

func (c DeviceMQTTPublisherConfigChecker) Check(ctx context.Context) error {
	if err := devicemqtt.ValidatePublisherConfig(c.Config); err != nil {
		return err
	}
	if !c.Config.ReadinessConnect {
		return nil
	}
	return devicemqtt.Check(ctx)
}

type DeviceMQTTSubscriberConfigChecker struct {
	Config mojingconfig.DeviceMQTTConfig
}

func (c DeviceMQTTSubscriberConfigChecker) Check(context.Context) error {
	return devicemqtt.ValidateSubscriberConfig(c.Config)
}

type DeviceMQTTLeaseConfigChecker struct {
	Config mojingconfig.DeviceMQTTConfig
}

func (c DeviceMQTTLeaseConfigChecker) Check(context.Context) error {
	return devicemqtt.ValidateRegistryLeaseConfig(c.Config)
}

type BaiduIotConfigChecker struct {
	Config             mojingconfig.BaiduIotOpenAPIConfig
	ProviderConfigured func() bool
}

func (c BaiduIotConfigChecker) Check(context.Context) error {
	if strings.TrimSpace(c.Config.Endpoint) == "" {
		return errors.New("mojing.baiduIotOpenApi.endpoint is empty")
	}
	if strings.TrimSpace(c.Config.AccessKeyRef) == "" {
		return errors.New("mojing.baiduIotOpenApi.accessKeyRef is empty")
	}
	if strings.TrimSpace(c.Config.SecretKeyRef) == "" {
		return errors.New("mojing.baiduIotOpenApi.secretKeyRef is empty")
	}
	if strings.TrimSpace(c.Config.IoTCoreID) == "" {
		return errors.New("mojing.baiduIotOpenApi.iotcoreId is empty")
	}
	if strings.TrimSpace(c.Config.Region) == "" {
		return errors.New("mojing.baiduIotOpenApi.region is empty")
	}
	if strings.TrimSpace(c.Config.DeviceTemplateID) == "" {
		return errors.New("mojing.baiduIotOpenApi.deviceTemplateId is empty")
	}
	providerConfigured := c.ProviderConfigured
	if providerConfigured == nil {
		providerConfigured = mojingdevice.BaiduProvisionerConfigured
	}
	if !providerConfigured() {
		return errors.New("baidu IoT production provider is not configured")
	}
	return nil
}

type DeviceRegistrationConfigChecker struct {
	Config mojingconfig.DeviceRegistrationConfig
}

type CentrifugeConfigChecker struct {
	Config mojingconfig.CentrifugeConfig
}

func (c CentrifugeConfigChecker) Check(context.Context) error {
	if strings.TrimSpace(c.Config.APIURL) == "" {
		return errors.New("mojing.centrifuge.apiUrl is empty")
	}
	if strings.TrimSpace(c.Config.APIKey) == "" {
		return errors.New("mojing.centrifuge.apiKey is empty")
	}
	if strings.TrimSpace(c.Config.TokenHMACSecretKey) == "" {
		return errors.New("mojing.centrifuge.tokenHmacSecretKey is empty")
	}
	return nil
}

func (c DeviceRegistrationConfigChecker) Check(context.Context) error {
	signedConfigurationPresent := strings.TrimSpace(c.Config.RegistrationSigningKey) != "" ||
		strings.TrimSpace(c.Config.RegistrationSigningKeyRef) != "" ||
		strings.TrimSpace(c.Config.FactoryBatchID) != "" ||
		c.Config.FactoryManufacturedAtMS != 0
	if signedConfigurationPresent {
		signingKey := strings.TrimSpace(c.Config.RegistrationSigningKey)
		if signingKey == "" && strings.HasPrefix(strings.TrimSpace(c.Config.RegistrationSigningKeyRef), "literal://") {
			signingKey = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(c.Config.RegistrationSigningKeyRef), "literal://"))
		}
		if _, _, err := factoryidentity.IssueRegistrationSecret(signingKey, c.Config.FactoryBatchID, c.Config.FactoryManufacturedAtMS); err != nil {
			return err
		}
	} else if strings.TrimSpace(c.Config.RegistrationSecret) == "" && strings.TrimSpace(c.Config.RegistrationSecretRef) == "" {
		return errors.New("mojing.deviceRegistration registration credential is empty")
	}
	if c.Config.CodeLength <= 0 {
		return errors.New("mojing.deviceRegistration.codeLength must be positive")
	}
	return nil
}

type DeviceLicenseConfigChecker struct {
	Config mojingconfig.DeviceLicenseConfig
}

func (c DeviceLicenseConfigChecker) Check(context.Context) error {
	if strings.TrimSpace(c.Config.Provider) == "" {
		return errors.New("mojing.deviceLicense.provider is empty")
	}
	if strings.TrimSpace(c.Config.LicenseType) == "" {
		return errors.New("mojing.deviceLicense.licenseType is empty")
	}
	if strings.TrimSpace(c.Config.ProviderDeviceType) == "" {
		return errors.New("mojing.deviceLicense.providerDeviceType is empty")
	}
	return nil
}

type VolcTOSConfigChecker struct {
	Config mojingconfig.VolcTOSConfig
}

func (c VolcTOSConfigChecker) Check(context.Context) error {
	if strings.TrimSpace(c.Config.Endpoint) == "" {
		return errors.New("mojing.volcTos.endpoint is empty")
	}
	if strings.TrimSpace(c.Config.PublicEndpoint) == "" {
		return errors.New("mojing.volcTos.publicEndpoint is empty")
	}
	if strings.TrimSpace(c.Config.Region) == "" {
		return errors.New("mojing.volcTos.region is empty")
	}
	if strings.TrimSpace(c.Config.PhotoBucket) == "" {
		return errors.New("mojing.volcTos.photoBucket is empty")
	}
	if strings.TrimSpace(c.Config.FirmwareBucket) == "" {
		return errors.New("mojing.volcTos.firmwareBucket is empty")
	}
	if strings.TrimSpace(c.Config.AccessKeyRef) == "" {
		return errors.New("mojing.volcTos.accessKeyRef is empty")
	}
	if strings.TrimSpace(c.Config.SecretKeyRef) == "" {
		return errors.New("mojing.volcTos.secretKeyRef is empty")
	}
	return nil
}

type VolcRTCConfigChecker struct {
	Config mojingconfig.VolcRTCConfig
}

func (c VolcRTCConfigChecker) Check(context.Context) error {
	if strings.TrimSpace(c.Config.AppID) == "" {
		return errors.New("mojing.volcRtc.appId is empty")
	}
	if strings.TrimSpace(c.Config.AppKeyRef) == "" {
		return errors.New("mojing.volcRtc.appKeyRef is empty")
	}
	if strings.TrimSpace(c.Config.AccessKeyRef) == "" {
		return errors.New("mojing.volcRtc.accessKeyRef is empty")
	}
	if strings.TrimSpace(c.Config.SecretKeyRef) == "" {
		return errors.New("mojing.volcRtc.secretKeyRef is empty")
	}
	if strings.TrimSpace(c.Config.AgentBackendURL) == "" {
		return errors.New("mojing.volcRtc.agentBackendUrl is empty")
	}
	agentForwardURL := strings.TrimSpace(c.Config.AgentForwardPublicURL)
	if agentForwardURL == "" {
		return errors.New("mojing.volcRtc.agentForwardPublicUrl is empty")
	}
	parsedAgentForwardURL, err := url.Parse(agentForwardURL)
	if err != nil || !strings.EqualFold(parsedAgentForwardURL.Scheme, "https") || strings.TrimSpace(parsedAgentForwardURL.Host) == "" {
		return errors.New("mojing.volcRtc.agentForwardPublicUrl must use https")
	}
	if strings.TrimSpace(c.Config.CallbackBaseURL) == "" {
		return errors.New("mojing.volcRtc.callbackBaseUrl is empty")
	}
	if strings.TrimSpace(c.Config.CallbackSignatureRef) == "" {
		return errors.New("mojing.volcRtc.callbackSignatureRef is empty")
	}
	return nil
}

func NewDefaultService(ctx context.Context) *Service {
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		config = mojingconfig.Config{}
	}
	dbChecker := DBChecker{}
	if config.Runtime.Only {
		dbChecker.Group = mojingdb.Group
	}
	return NewService(Config{
		ServiceName: simple.AppName(ctx),
		Version:     consts.VersionApp,
		MQ: DependencyConfig{
			Enabled: config.MQ.Enabled,
		},
		DeviceMQTT:           DependencyConfig{Enabled: config.DeviceMQTT.Enabled},
		DeviceMQTTPublisher:  DependencyConfig{Enabled: config.DeviceMQTT.Enabled},
		DeviceMQTTSubscriber: DependencyConfig{Enabled: config.DeviceMQTT.Enabled},
		DeviceMQTTLease:      DependencyConfig{Enabled: config.DeviceMQTT.Enabled && strings.EqualFold(strings.TrimSpace(config.DeviceMQTT.BackendIdentityMode), "registry")},
		DeviceRegistration:   DependencyConfig{Enabled: config.DeviceRegistration.Enabled},
		BaiduIot:             DependencyConfig{Enabled: config.BaiduIotOpenAPI.Enabled},
		DeviceLicense:        DependencyConfig{Enabled: config.DeviceLicense.Enabled},
		VolcTOS:              DependencyConfig{Enabled: config.VolcTOS.Enabled},
		VolcRTC:              DependencyConfig{Enabled: config.VolcRTC.Enabled},
		Centrifuge:           DependencyConfig{Enabled: config.Centrifuge.Enabled},
	}, Checkers{
		DB:                   dbChecker,
		Redis:                RedisChecker{},
		MQ:                   MQConfigChecker{Config: config.MQ},
		DeviceMQTT:           DeviceMQTTConfigChecker{Config: config.DeviceMQTT},
		DeviceMQTTPublisher:  DeviceMQTTPublisherConfigChecker{Config: config.DeviceMQTT},
		DeviceMQTTSubscriber: DeviceMQTTSubscriberConfigChecker{Config: config.DeviceMQTT},
		DeviceMQTTLease:      DeviceMQTTLeaseConfigChecker{Config: config.DeviceMQTT},
		DeviceRegistration:   DeviceRegistrationConfigChecker{Config: config.DeviceRegistration},
		BaiduIot:             BaiduIotConfigChecker{Config: config.BaiduIotOpenAPI},
		DeviceLicense:        DeviceLicenseConfigChecker{Config: config.DeviceLicense},
		VolcTOS:              VolcTOSConfigChecker{Config: config.VolcTOS},
		VolcRTC:              VolcRTCConfigChecker{Config: config.VolcRTC},
		Centrifuge:           CentrifugeConfigChecker{Config: config.Centrifuge},
	})
}
