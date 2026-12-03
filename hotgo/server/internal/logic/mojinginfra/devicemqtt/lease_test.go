package devicemqtt

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"hotgo/internal/model/mojingconfig"
)

func TestRegistryLeaseManagerAcquiresHeartbeatsAndReleasesBackendIdentity(t *testing.T) {
	ctx := context.Background()
	var calls []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.URL.Path)
		var body map[string]string
		if r.Body != nil {
			_ = json.NewDecoder(r.Body).Decode(&body)
		}
		switch r.URL.Path {
		case "/v1/mqtt-keys/acquire":
			if body["instanceId"] != "hotgo-node-1" || body["env"] != "dev" || body["zone"] != "gz-a" {
				t.Fatalf("acquire body = %#v", body)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"ok":            true,
				"keyId":         "pool-001",
				"deviceKey":     "backend_service_1",
				"deviceSecret":  "super-secret",
				"leaseTtlSec":   60,
				"expireAt":      "2026-07-08T12:00:00Z",
				"unexpectedLog": "must-not-be-used",
			})
		case "/v1/mqtt-keys/heartbeat", "/v1/mqtt-keys/release":
			if body["instanceId"] != "hotgo-node-1" || body["keyId"] != "pool-001" {
				t.Fatalf("%s body = %#v", r.URL.Path, body)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"ok": true})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	manager := NewRegistryLeaseManager(mojingconfig.DeviceMQTTConfig{
		BackendIdentityMode: "registry",
		RegistryLease: mojingconfig.RegistryLeaseConfig{
			BaseURL:                  server.URL,
			InstanceID:               "hotgo-node-1",
			Env:                      "dev",
			Zone:                     "gz-a",
			HeartbeatFailThreshold:   3,
			LeaseTTLSeconds:          60,
			HeartbeatIntervalSeconds: 20,
		},
	})

	lease, err := manager.Acquire(ctx)
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	if lease.KeyID != "pool-001" || lease.DeviceKey != "backend_service_1" || lease.DeviceSecret != "super-secret" {
		t.Fatalf("lease = %#v", lease)
	}
	if err := manager.Heartbeat(ctx); err != nil {
		t.Fatalf("Heartbeat: %v", err)
	}
	if err := manager.Release(ctx); err != nil {
		t.Fatalf("Release: %v", err)
	}
	want := []string{"/v1/mqtt-keys/acquire", "/v1/mqtt-keys/heartbeat", "/v1/mqtt-keys/release"}
	if len(calls) != len(want) {
		t.Fatalf("calls = %#v, want %#v", calls, want)
	}
	for i := range want {
		if calls[i] != want[i] {
			t.Fatalf("calls = %#v, want %#v", calls, want)
		}
	}
}

func TestRegistryLeaseManagerReacquiresAfterHeartbeatFailureThreshold(t *testing.T) {
	ctx := context.Background()
	acquireCount := 0
	heartbeatCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/mqtt-keys/acquire":
			acquireCount++
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"ok":           true,
				"keyId":        "pool-00" + string(rune('0'+acquireCount)),
				"deviceKey":    "backend_service_reacquired",
				"deviceSecret": "secret-after-reacquire",
				"leaseTtlSec":  60,
			})
		case "/v1/mqtt-keys/heartbeat":
			heartbeatCount++
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"ok": false})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	manager := NewRegistryLeaseManager(mojingconfig.DeviceMQTTConfig{
		BackendIdentityMode: "registry",
		RegistryLease: mojingconfig.RegistryLeaseConfig{
			BaseURL:                server.URL,
			InstanceID:             "hotgo-node-2",
			Env:                    "dev",
			HeartbeatFailThreshold: 2,
		},
	})
	if _, err := manager.Acquire(ctx); err != nil {
		t.Fatalf("initial Acquire: %v", err)
	}
	if err := manager.Heartbeat(ctx); err != nil {
		t.Fatalf("first Heartbeat: %v", err)
	}
	if acquireCount != 1 {
		t.Fatalf("acquireCount after first heartbeat = %d, want 1", acquireCount)
	}
	if err := manager.Heartbeat(ctx); err != nil {
		t.Fatalf("second Heartbeat: %v", err)
	}
	if acquireCount != 2 {
		t.Fatalf("acquireCount after threshold = %d, want 2", acquireCount)
	}
	if heartbeatCount != 2 {
		t.Fatalf("heartbeatCount = %d, want 2", heartbeatCount)
	}
}
