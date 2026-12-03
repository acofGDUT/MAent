package realtime

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	"hotgo/internal/logic/mojingpush"
	"hotgo/internal/model/mojingconfig"
)

func Publish(ctx context.Context, userID, channelKind, eventType, sourceType, sourceID, traceID string, data g.Map) {
	config, err := mojingconfig.Load(ctx)
	if err != nil || !config.Centrifuge.Enabled || strings.TrimSpace(userID) == "" {
		return
	}
	timeout := time.Duration(config.Centrifuge.PublishTimeoutSeconds) * time.Second
	publisher := mojingpush.NewHTTPCentrifugePublisher(mojingpush.HTTPCentrifugeConfig{
		APIURL:         config.Centrifuge.APIURL,
		APIKey:         config.Centrifuge.APIKey,
		Timeout:        timeout,
		MaxAttempts:    2,
		MetricsEnabled: config.Centrifuge.MetricsEnabled,
	})
	if data == nil {
		data = g.Map{}
	}
	eventID := "evt_" + uuid.NewString()
	if traceID == "" {
		traceID = "trace-" + eventID
	}
	if err := publisher.Publish(ctx, mojingpush.NewUserEvent(userID, channelKind, mojingpush.RealtimeEvent{
		EventID:    eventID,
		EventType:  eventType,
		SourceType: sourceType,
		SourceID:   sourceID,
		TraceID:    traceID,
		OccurredAt: time.Now().UTC().Format(time.RFC3339Nano),
		Data:       map[string]interface{}(data),
	})); err != nil {
		g.Log().Warningf(ctx, "publish Mojing realtime event failed: event_type=%s source_type=%s source_id=%s err=%v", eventType, sourceType, sourceID, err)
	}
}
