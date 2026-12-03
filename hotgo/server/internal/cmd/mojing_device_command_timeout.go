package cmd

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/service"
)

const mojingDeviceCommandTimeoutSweepInterval = time.Second
const mojingDevicePresenceSweepInterval = time.Minute
const mojingDevicePresenceStaleAfter = 15 * time.Minute
const mojingMQTTInboundRetentionSweepInterval = 24 * time.Hour
const mojingRTCIdleSweepInterval = time.Minute
const mojingRTCIdleAfter = time.Minute

func startMojingDeviceCommandTimeoutWorker(ctx context.Context) func() {
	workerCtx, cancel := context.WithCancel(ctx)
	go func() {
		ticker := time.NewTicker(mojingDeviceCommandTimeoutSweepInterval)
		presenceTicker := time.NewTicker(mojingDevicePresenceSweepInterval)
		rtcIdleTicker := time.NewTicker(mojingRTCIdleSweepInterval)
		retentionTicker := time.NewTicker(mojingMQTTInboundRetentionSweepInterval)
		defer ticker.Stop()
		defer presenceTicker.Stop()
		defer rtcIdleTicker.Stop()
		defer retentionTicker.Stop()
		for {
			select {
			case <-workerCtx.Done():
				return
			case <-ticker.C:
				roomCount, err := service.MojingRTC().ExpireDueRooms(workerCtx, 100)
				if err != nil {
					g.Log().Warningf(workerCtx, "expire Mojing RTC rooms failed: %v", err)
				} else if roomCount > 0 {
					g.Log().Infof(workerCtx, "expired Mojing RTC rooms: count=%d", roomCount)
				}
				count, err := service.MojingDevice().ExpireDeviceCommands(workerCtx, 100)
				if err != nil {
					g.Log().Warningf(workerCtx, "expire Mojing device commands failed: %v", err)
					continue
				}
				if count > 0 {
					g.Log().Infof(workerCtx, "expired Mojing device commands: count=%d", count)
				}
			case <-presenceTicker.C:
				count, err := service.MojingDevice().ExpireDevicePresence(workerCtx, mojingDevicePresenceStaleAfter, 100)
				if err != nil {
					g.Log().Warningf(workerCtx, "expire Mojing device presence failed: %v", err)
					continue
				}
				if count > 0 {
					g.Log().Infof(workerCtx, "expired Mojing device presence: count=%d", count)
				}
			case <-rtcIdleTicker.C:
				roomCount, err := service.MojingRTC().ExpireIdleRooms(workerCtx, mojingRTCIdleAfter, 100)
				if err != nil {
					g.Log().Warningf(workerCtx, "expire idle Mojing RTC rooms failed: %v", err)
					continue
				}
				if roomCount > 0 {
					g.Log().Infof(workerCtx, "expired idle Mojing RTC rooms: count=%d", roomCount)
				}
			case <-retentionTicker.C:
				count, err := service.MojingMQTTInbound().PurgeExpiredInboundEvents(workerCtx, 30, 1000)
				if err != nil {
					g.Log().Warningf(workerCtx, "purge Mojing MQTT inbound events failed: %v", err)
					continue
				}
				if count > 0 {
					g.Log().Infof(workerCtx, "purged Mojing MQTT inbound events: count=%d", count)
				}
			}
		}
	}()
	return cancel
}
