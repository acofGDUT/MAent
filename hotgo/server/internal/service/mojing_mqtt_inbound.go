package service

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/logic/mojinginfra/devicemqtt"
)

type IMojingMQTTInbound interface {
	HandleInboundMQTT(ctx context.Context, message devicemqtt.InboundMessage) error
	ProcessInboundMQTT(ctx context.Context, message devicemqtt.InboundMessage) (g.Map, error)
	PurgeExpiredInboundEvents(ctx context.Context, retentionDays, limit int) (int, error)
}

var localMojingMQTTInbound IMojingMQTTInbound

func MojingMQTTInbound() IMojingMQTTInbound {
	if localMojingMQTTInbound == nil {
		panic("implement not found for interface IMojingMQTTInbound, forgot register?")
	}
	return localMojingMQTTInbound
}

func RegisterMojingMQTTInbound(i IMojingMQTTInbound) {
	localMojingMQTTInbound = i
}
