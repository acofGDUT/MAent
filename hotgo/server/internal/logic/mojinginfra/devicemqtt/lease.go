package devicemqtt

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"hotgo/internal/model/mojingconfig"
)

type RegistryLease struct {
	KeyID           string
	DeviceKey       string
	DeviceSecret    string
	InstanceID      string
	Env             string
	Zone            string
	LeaseTTLSeconds int
	ExpireAt        string
	Reused          bool
}

type RegistryLeaseManager struct {
	config             mojingconfig.DeviceMQTTConfig
	client             *registryHTTPClient
	current            *RegistryLease
	heartbeatFailCount int
	mu                 sync.Mutex
}

func NewRegistryLeaseManager(config mojingconfig.DeviceMQTTConfig) *RegistryLeaseManager {
	if config.RegistryLease.HeartbeatFailThreshold <= 0 {
		config.RegistryLease.HeartbeatFailThreshold = 3
	}
	if config.RegistryLease.LeaseTTLSeconds <= 0 {
		config.RegistryLease.LeaseTTLSeconds = 60
	}
	return &RegistryLeaseManager{
		config: config,
		client: newRegistryHTTPClient(config.RegistryLease),
	}
}

func ValidateRegistryLeaseConfig(config mojingconfig.DeviceMQTTConfig) error {
	if identityMode(config) != "registry" {
		return nil
	}
	if strings.TrimSpace(config.RegistryLease.BaseURL) == "" {
		return errors.New("mojing.deviceMqtt.registryLease.baseUrl is empty")
	}
	if config.RegistryLease.HeartbeatFailThreshold < 0 {
		return errors.New("mojing.deviceMqtt.registryLease.heartbeatFailThreshold must not be negative")
	}
	if config.RegistryLease.LeaseTTLSeconds < 0 {
		return errors.New("mojing.deviceMqtt.registryLease.leaseTtlSeconds must not be negative")
	}
	return nil
}

func (m *RegistryLeaseManager) Acquire(ctx context.Context) (RegistryLease, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	lease, err := m.client.acquire(ctx, m.instanceID(), m.env(), m.zone())
	if err != nil {
		return RegistryLease{}, err
	}
	m.current = &lease
	m.heartbeatFailCount = 0
	return lease, nil
}

func (m *RegistryLeaseManager) Heartbeat(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.current == nil {
		lease, err := m.client.acquire(ctx, m.instanceID(), m.env(), m.zone())
		if err != nil {
			return err
		}
		m.current = &lease
		m.heartbeatFailCount = 0
		return nil
	}
	ok, err := m.client.heartbeat(ctx, m.current.InstanceID, m.current.KeyID)
	if err == nil && ok {
		m.heartbeatFailCount = 0
		return nil
	}
	m.heartbeatFailCount++
	if m.heartbeatFailCount < m.config.RegistryLease.HeartbeatFailThreshold {
		return nil
	}
	lease, acquireErr := m.client.acquire(ctx, m.instanceID(), m.env(), m.zone())
	if acquireErr != nil {
		if err != nil {
			return fmt.Errorf("mqtt registry heartbeat failed: %w; reacquire failed: %v", err, acquireErr)
		}
		return acquireErr
	}
	m.current = &lease
	m.heartbeatFailCount = 0
	return nil
}

func (m *RegistryLeaseManager) Release(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.current == nil {
		return nil
	}
	ok, err := m.client.release(ctx, m.current.InstanceID, m.current.KeyID)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("mqtt registry release returned not ok")
	}
	m.current = nil
	return nil
}

func (m *RegistryLeaseManager) Current() *RegistryLease {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.current == nil {
		return nil
	}
	lease := *m.current
	return &lease
}

func (m *RegistryLeaseManager) instanceID() string {
	return firstLeaseText(m.config.RegistryLease.InstanceID, "hotgo-local")
}

func (m *RegistryLeaseManager) env() string {
	return firstLeaseText(m.config.RegistryLease.Env, "default")
}

func (m *RegistryLeaseManager) zone() string {
	return strings.TrimSpace(m.config.RegistryLease.Zone)
}

type registryHTTPClient struct {
	config mojingconfig.RegistryLeaseConfig
	client *http.Client
}

func newRegistryHTTPClient(config mojingconfig.RegistryLeaseConfig) *registryHTTPClient {
	timeout := 5 * time.Second
	if config.AcquireRetryMaxMS > 0 {
		timeout = time.Duration(config.AcquireRetryMaxMS) * time.Millisecond
	}
	return &registryHTTPClient{
		config: config,
		client: &http.Client{Timeout: timeout},
	}
}

func (c *registryHTTPClient) acquire(ctx context.Context, instanceID, env, zone string) (RegistryLease, error) {
	var resp struct {
		OK           bool   `json:"ok"`
		KeyID        string `json:"keyId"`
		DeviceKey    string `json:"deviceKey"`
		DeviceSecret string `json:"deviceSecret"`
		LeaseTTLSec  int    `json:"leaseTtlSec"`
		ExpireAt     string `json:"expireAt"`
		Reused       bool   `json:"reused"`
		Error        string `json:"error"`
		Detail       string `json:"detail"`
	}
	if err := c.post(ctx, "/v1/mqtt-keys/acquire", map[string]string{
		"instanceId": instanceID,
		"env":        env,
		"zone":       zone,
	}, &resp); err != nil {
		return RegistryLease{}, err
	}
	if !resp.OK {
		return RegistryLease{}, fmt.Errorf("mqtt registry acquire failed: %s", firstLeaseText(resp.Detail, resp.Error, "not ok"))
	}
	if strings.TrimSpace(resp.KeyID) == "" || strings.TrimSpace(resp.DeviceKey) == "" || strings.TrimSpace(resp.DeviceSecret) == "" {
		return RegistryLease{}, errors.New("mqtt registry acquire returned incomplete identity")
	}
	if resp.LeaseTTLSec <= 0 {
		resp.LeaseTTLSec = c.config.LeaseTTLSeconds
	}
	return RegistryLease{
		KeyID:           resp.KeyID,
		DeviceKey:       resp.DeviceKey,
		DeviceSecret:    resp.DeviceSecret,
		InstanceID:      instanceID,
		Env:             env,
		Zone:            zone,
		LeaseTTLSeconds: resp.LeaseTTLSec,
		ExpireAt:        resp.ExpireAt,
		Reused:          resp.Reused,
	}, nil
}

func (c *registryHTTPClient) heartbeat(ctx context.Context, instanceID, keyID string) (bool, error) {
	var resp struct {
		OK bool `json:"ok"`
	}
	if err := c.post(ctx, "/v1/mqtt-keys/heartbeat", map[string]string{
		"instanceId": instanceID,
		"keyId":      keyID,
	}, &resp); err != nil {
		return false, err
	}
	return resp.OK, nil
}

func (c *registryHTTPClient) release(ctx context.Context, instanceID, keyID string) (bool, error) {
	var resp struct {
		OK bool `json:"ok"`
	}
	if err := c.post(ctx, "/v1/mqtt-keys/release", map[string]string{
		"instanceId": instanceID,
		"keyId":      keyID,
	}, &resp); err != nil {
		return false, err
	}
	return resp.OK, nil
}

func (c *registryHTTPClient) post(ctx context.Context, path string, body map[string]string, out interface{}) error {
	baseURL := strings.TrimRight(strings.TrimSpace(c.config.BaseURL), "/")
	if baseURL == "" {
		return errors.New("mojing.deviceMqtt.registryLease.baseUrl is empty")
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("mqtt registry %s returned HTTP %d", path, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return err
	}
	return nil
}

func firstLeaseText(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
