package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/logic/mojinginfra/devicemqtt"
	"hotgo/internal/model/mojingconfig"
	"hotgo/internal/service"
)

func startMojingDeviceMQTTSubscriber(ctx context.Context, config mojingconfig.Config) (func(), error) {
	if !config.DeviceMQTT.Enabled {
		return func() {}, nil
	}
	subscriber := devicemqtt.NewBackendSubscriber(
		config.DeviceMQTT,
		devicemqtt.WithIdentityConflictChecker(mojingMQTTBackendIdentityConflict),
	)
	if err := subscriber.Start(ctx, service.MojingMQTTInbound()); err != nil {
		return nil, fmt.Errorf("start Mojing device MQTT subscriber: %w", err)
	}
	g.Log().Infof(ctx, "Mojing device MQTT subscriber started: %#v", subscriber.Status())
	return subscriber.Stop, nil
}

func mojingMQTTBackendIdentityConflict(ctx context.Context, backendDeviceKey string) (bool, error) {
	backendDeviceKey = strings.TrimSpace(backendDeviceKey)
	if backendDeviceKey == "" {
		return false, nil
	}
	value, err := mojingdb.DB().GetValue(ctx, `
		select exists(
		  select 1
		  from backend.device_mqtt_credentials
		  where mqtt_device_key = $1 and credential_status = 'active' and deleted = false
		)
	`, backendDeviceKey)
	if err != nil {
		return false, err
	}
	return value.Bool(), nil
}
