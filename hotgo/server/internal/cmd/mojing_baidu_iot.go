package cmd

import (
	"fmt"

	"hotgo/internal/adapter/baiduiot"
	mojingdevice "hotgo/internal/logic/mojing/device"
	"hotgo/internal/model/mojingconfig"
)

func configureBaiduIotProvisioner(config mojingconfig.Config) error {
	if !config.BaiduIotOpenAPI.Enabled {
		mojingdevice.ConfigureBaiduProvisioner(nil)
		mojingdevice.ConfigureBaiduDeviceRevoker(nil)
		return nil
	}
	provider, err := baiduiot.New(config.BaiduIotOpenAPI, config.DeviceMQTT)
	if err != nil {
		mojingdevice.ConfigureBaiduProvisioner(nil)
		mojingdevice.ConfigureBaiduDeviceRevoker(nil)
		return fmt.Errorf("configure baidu IoT provider: %w", err)
	}
	mojingdevice.ConfigureBaiduProvisioner(provider)
	mojingdevice.ConfigureBaiduDeviceRevoker(provider)
	return nil
}
