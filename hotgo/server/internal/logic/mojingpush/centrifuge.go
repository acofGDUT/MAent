package mojingpush

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

type PublishMessage struct {
	Channel   string
	TraceID   string
	TaskID    string
	EventType string
	Status    string
	Data      map[string]interface{}
}

type RealtimeEvent struct {
	EventID    string
	EventType  string
	UserID     string
	SourceType string
	SourceID   string
	TraceID    string
	OccurredAt string
	Data       map[string]interface{}
}

type PublishMetrics struct {
	Attempts  int
	Retries   int
	Failures  int
	Successes int
}

type Publisher interface {
	Publish(ctx context.Context, message PublishMessage) error
	Metrics() PublishMetrics
}

type HTTPCentrifugeConfig struct {
	APIURL         string
	APIKey         string
	Timeout        time.Duration
	MaxAttempts    int
	MetricsEnabled bool
}

type HTTPCentrifugePublisher struct {
	apiURL      string
	apiKey      string
	client      *http.Client
	maxAttempts int

	mu      sync.Mutex
	metrics PublishMetrics
}

func NewUserEvent(userID string, channelKind string, event RealtimeEvent) PublishMessage {
	userID = strings.TrimSpace(userID)
	event.UserID = firstNonEmpty(event.UserID, userID)
	if event.Data == nil {
		event.Data = map[string]interface{}{}
	}
	payload := map[string]interface{}{
		"event_id":    event.EventID,
		"event_type":  event.EventType,
		"user_id":     event.UserID,
		"source_type": event.SourceType,
		"source_id":   event.SourceID,
		"trace_id":    event.TraceID,
		"occurred_at": event.OccurredAt,
		"data":        event.Data,
	}
	return PublishMessage{
		Channel:   UserChannel(userID, channelKind),
		TraceID:   event.TraceID,
		TaskID:    taskIDFromEvent(event),
		EventType: event.EventType,
		Status:    stringFromData(event.Data, "status"),
		Data:      payload,
	}
}

func UserChannel(userID string, channelKind string) string {
	return "user:" + strings.TrimSpace(userID) + ":" + strings.TrimSpace(channelKind)
}

func NewHTTPCentrifugePublisher(config HTTPCentrifugeConfig) *HTTPCentrifugePublisher {
	if config.Timeout <= 0 {
		config.Timeout = 3 * time.Second
	}
	if config.MaxAttempts <= 0 {
		config.MaxAttempts = 1
	}
	return &HTTPCentrifugePublisher{
		apiURL:      strings.TrimSpace(config.APIURL),
		apiKey:      config.APIKey,
		client:      &http.Client{Timeout: config.Timeout},
		maxAttempts: config.MaxAttempts,
	}
}

func (p *HTTPCentrifugePublisher) Publish(ctx context.Context, message PublishMessage) error {
	if p == nil {
		return nil
	}
	if p.apiURL == "" {
		return fmt.Errorf("centrifuge api url is required")
	}
	if p.apiKey == "" {
		return fmt.Errorf("centrifuge api key is required")
	}
	body, err := json.Marshal(map[string]interface{}{
		"method": "publish",
		"params": map[string]interface{}{
			"channel": message.Channel,
			"data":    message.Data,
		},
	})
	if err != nil {
		return err
	}
	var lastErr error
	for attempt := 1; attempt <= p.maxAttempts; attempt++ {
		p.recordAttempt(attempt)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.apiURL, bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "apikey "+p.apiKey)
		resp, err := p.client.Do(req)
		if err != nil {
			lastErr = err
			p.recordFailure()
			continue
		}
		err = decodeCentrifugeResponse(resp)
		if err != nil {
			lastErr = err
			p.recordFailure()
			continue
		}
		p.recordSuccess()
		return nil
	}
	return fmt.Errorf("centrifuge publish failed after %d attempts: %w", p.maxAttempts, lastErr)
}

func (p *HTTPCentrifugePublisher) Metrics() PublishMetrics {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.metrics
}

type FakeCentrifugeConfig struct {
	MaxAttempts int
}

type FakeCentrifugePublisher struct {
	mu          sync.Mutex
	maxAttempts int
	failNext    int
	published   []PublishMessage
	metrics     PublishMetrics
}

func NewFakeCentrifugePublisher(config FakeCentrifugeConfig) *FakeCentrifugePublisher {
	if config.MaxAttempts <= 0 {
		config.MaxAttempts = 1
	}
	return &FakeCentrifugePublisher{maxAttempts: config.MaxAttempts}
}

func decodeCentrifugeResponse(resp *http.Response) error {
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("centrifuge api status: %s", resp.Status)
	}
	var body struct {
		Error *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return err
	}
	if body.Error != nil {
		return fmt.Errorf("centrifuge api error %d: %s", body.Error.Code, body.Error.Message)
	}
	return nil
}

func (p *HTTPCentrifugePublisher) recordAttempt(attempt int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.metrics.Attempts++
	if attempt > 1 {
		p.metrics.Retries++
	}
}

func (p *HTTPCentrifugePublisher) recordFailure() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.metrics.Failures++
}

func (p *HTTPCentrifugePublisher) recordSuccess() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.metrics.Successes++
}

func taskIDFromEvent(event RealtimeEvent) string {
	if event.SourceType == "task" {
		return event.SourceID
	}
	return stringFromData(event.Data, "task_id")
}

func stringFromData(data map[string]interface{}, key string) string {
	if data == nil {
		return ""
	}
	value, _ := data[key].(string)
	return value
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			return value
		}
	}
	return ""
}

func (p *FakeCentrifugePublisher) FailNext(count int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.failNext = count
}

func (p *FakeCentrifugePublisher) Publish(_ context.Context, message PublishMessage) error {
	for attempt := 1; attempt <= p.maxAttempts; attempt++ {
		p.mu.Lock()
		p.metrics.Attempts++
		if attempt > 1 {
			p.metrics.Retries++
		}
		if p.failNext > 0 {
			p.failNext--
			p.metrics.Failures++
			p.mu.Unlock()
			if attempt == p.maxAttempts {
				return fmt.Errorf("centrifuge publish failed after %d attempts", p.maxAttempts)
			}
			continue
		}

		p.metrics.Successes++
		p.published = append(p.published, message)
		p.mu.Unlock()
		return nil
	}
	return fmt.Errorf("centrifuge publish failed after %d attempts", p.maxAttempts)
}

func (p *FakeCentrifugePublisher) Metrics() PublishMetrics {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.metrics
}

func (p *FakeCentrifugePublisher) Published() []PublishMessage {
	p.mu.Lock()
	defer p.mu.Unlock()
	published := make([]PublishMessage, len(p.published))
	copy(published, p.published)
	return published
}
