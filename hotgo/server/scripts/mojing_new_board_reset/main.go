package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/adapter/baiduiot"
	_ "hotgo/internal/logic"
	mojingdevice "hotgo/internal/logic/mojing/device"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/model/mojingconfig"
	"hotgo/internal/service"
)

const (
	toolVersion      = "new-board-reset-v4"
	resetEnvironment = "test"
	resetNamespace   = "test"
)

func assertTestEnvironment() {
	if strings.ToLower(strings.TrimSpace(os.Getenv("MOJING_RESET_ENV"))) != resetEnvironment {
		fmt.Fprintf(os.Stderr, "new-board-reset is test-only; MOJING_RESET_ENV=%s is required\n", resetEnvironment)
		os.Exit(2)
	}
	if namespace := strings.ToLower(strings.TrimSpace(os.Getenv("MOJING_RESET_NAMESPACE"))); namespace != "" && namespace != resetNamespace {
		fmt.Fprintf(os.Stderr, "new-board-reset is test-only; MOJING_RESET_NAMESPACE=%s is required\n", resetNamespace)
		os.Exit(2)
	}
}

func configureBaiduIotProvider(ctx context.Context) error {
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return fmt.Errorf("load Mojing config: %w", err)
	}
	if !config.BaiduIotOpenAPI.Enabled {
		return fmt.Errorf("Baidu IoT provider is disabled")
	}
	provider, err := baiduiot.New(config.BaiduIotOpenAPI, config.DeviceMQTT)
	if err != nil {
		return fmt.Errorf("configure Baidu IoT provider: %w", err)
	}
	mojingdevice.ConfigureBaiduProvisioner(provider)
	mojingdevice.ConfigureBaiduDeviceRevoker(provider)
	return nil
}

func main() {
	var configDir, configFile, sn, reason, traceID string
	var inspect, showVersion bool
	flag.StringVar(&configDir, "config-dir", "manifest/config", "directory containing HotGo config")
	flag.StringVar(&configFile, "config-file", "config.yaml", "HotGo config filename")
	flag.StringVar(&sn, "sn", "", "device SN")
	flag.StringVar(&reason, "reason", "new-board-reset", "audit reason")
	flag.StringVar(&traceID, "trace-id", "new-board-reset", "trace id")
	flag.BoolVar(&inspect, "inspect", false, "lookup only; do not mutate")
	flag.BoolVar(&showVersion, "version", false, "print tool version and exit")
	flag.Parse()
	assertTestEnvironment()

	if showVersion {
		fmt.Println(toolVersion)
		return
	}

	sn = strings.ToUpper(strings.TrimSpace(sn))
	if sn == "" {
		fmt.Fprintln(os.Stderr, "device SN required (-sn)")
		os.Exit(2)
	}

	if os.Getenv("GF_GCFG_PATH") == "" {
		_ = os.Setenv("GF_GCFG_PATH", configDir)
	}
	if os.Getenv("GF_GCFG_FILE") == "" {
		_ = os.Setenv("GF_GCFG_FILE", configFile)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	if err := mojingdb.Configure(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "database configure failed: %v\n", err)
		os.Exit(1)
	}

	if inspect {
		devices, err := mojingdb.DB().GetAll(ctx, `
			select id::text as device_id, device_code, lifecycle_status,
			       coalesce(hardware_public_key,'') <> '' as has_public_key
			from backend.devices
			where device_sn = $1 and deleted = false
			order by created_at asc
		`, sn)
		if err != nil {
			fmt.Fprintf(os.Stderr, "inspect query failed: %v\n", err)
			os.Exit(1)
		}
		if len(devices) == 0 {
			res := g.Map{
				"device_sn":    sn,
				"cloud_device": "absent",
				"matches":      0,
			}
			bytes, _ := json.Marshal(res)
			fmt.Printf("inspect_ok %s\n", string(bytes))
			return
		}
		if len(devices) != 1 {
			fmt.Fprintf(os.Stderr, "device SN is not unique: sn=%s matches=%d\n", sn, len(devices))
			os.Exit(1)
		}
		deviceID := devices[0]["device_id"].String()
		deviceCode := devices[0]["device_code"].String()
		hasPublicKey := devices[0]["has_public_key"].Bool()
		lifecycleStatus := devices[0]["lifecycle_status"].String()

		activeBindings, _ := mojingdb.DB().GetOne(ctx, `
			select count(*)::int as c from backend.user_device_bindings
			where device_id = $1 and status = 'active' and deleted = false
		`, deviceID)
		activeMQTT, _ := mojingdb.DB().GetOne(ctx, `
			select count(*)::int as c from backend.device_mqtt_credentials
			where device_id = $1 and credential_status = 'active' and deleted = false
		`, deviceID)
		activeTokens, _ := mojingdb.DB().GetOne(ctx, `
			select count(*)::int as c from backend.device_tokens
			where device_id = $1 and revoked_at is null and deleted = false
		`, deviceID)
		licenseStatus, _ := mojingdb.DB().GetValue(ctx, `
			select coalesce(license_status,'') from backend.device_licenses
			where device_id = $1 and deleted = false order by updated_at desc limit 1
		`, deviceID)
		openPairing, _ := mojingdb.DB().GetOne(ctx, `
			select count(*)::int as c from backend.device_pairing_sessions
			where device_id = $1 and deleted = false and status not in ('success','timeout','cancelled','failed')
		`, deviceID)
		runtime, _ := mojingdb.DB().GetOne(ctx, `
			select coalesce(online_state,'unknown') as online_state,
			       coalesce(mqtt_state,'unknown') as mqtt_state
			from backend.device_state_current
			where device_id = $1 and deleted = false
			order by updated_at desc limit 1
		`, deviceID)

		res := g.Map{
			"device_sn":        sn,
			"device_id":        deviceID,
			"device_code":      deviceCode,
			"cloud_device":     "present",
			"has_public_key":   hasPublicKey,
			"lifecycle_status": lifecycleStatus,
			"license_status":   licenseStatus.String(),
			"active_bindings":  activeBindings["c"].Int(),
			"active_mqtt":      activeMQTT["c"].Int(),
			"active_tokens":    activeTokens["c"].Int(),
			"open_pairing":     openPairing["c"].Int(),
			"online_state":     runtime["online_state"].String(),
			"mqtt_state":       runtime["mqtt_state"].String(),
			"matches":          len(devices),
		}
		bytes, _ := json.Marshal(res)
		fmt.Printf("inspect_ok %s\n", string(bytes))
		return
	}

	// Reset path. Validate the stable cloud identity before any mutation.
	devices, err := mojingdb.DB().GetAll(ctx, `
		select id::text as device_id
		from backend.devices
		where device_sn = $1 and deleted = false
		order by created_at asc
	`, sn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "device identity lookup failed: %v\n", err)
		os.Exit(1)
	}
	if len(devices) != 1 {
		fmt.Fprintf(os.Stderr, "device SN is not unique: sn=%s matches=%d\n", sn, len(devices))
		os.Exit(1)
	}
	deviceID := devices[0]["device_id"].String()
	licenseStatus, err := mojingdb.DB().GetValue(ctx, `
		select coalesce(license_status,'')
		from backend.device_licenses
		where device_id = $1 and deleted = false
		order by updated_at desc
		limit 1
	`, deviceID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "License lookup failed: %v\n", err)
		os.Exit(1)
	}
	if strings.TrimSpace(licenseStatus.String()) == "" {
		fmt.Fprintf(os.Stderr, "cloud License missing: sn=%s\n", sn)
		os.Exit(1)
	}
	if err := configureBaiduIotProvider(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Baidu IoT provider initialization failed: %v\n", err)
		os.Exit(1)
	}

	// The service acquires the device lock and clears the old public key inside the
	// same transaction as the cloud reset, so a failed or interrupted reset cannot
	// leave a transient key state visible to registration.
	result, err := service.MojingDevice().ResetDeviceToUnpairedAndClearPublicKey(ctx, sn, reason, traceID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ResetDeviceToUnpairedAndClearPublicKey failed: %v\n", err)
		os.Exit(1)
	}
	if g.NewVar(result["cloud_device"]).String() != "present" || !g.NewVar(result["uuid_preserved"]).Bool() {
		bytes, _ := json.Marshal(result)
		fmt.Fprintf(os.Stderr, "cloud identity preservation failed: %s\n", string(bytes))
		os.Exit(1)
	}
	deviceID = g.NewVar(result["device_id"]).String()
	if deviceID == "" {
		fmt.Fprintln(os.Stderr, "cloud reset response missing device UUID")
		os.Exit(1)
	}

	post, err := mojingdb.DB().GetOne(ctx, `
		select
		  (select count(*) from backend.user_device_bindings where device_id=$1 and status='active' and deleted=false) as active_bindings,
		  (select count(*) from backend.device_tokens where device_id=$1 and revoked_at is null and deleted=false) as active_tokens,
		  (select count(*) from backend.device_mqtt_credentials where device_id=$1 and credential_status='active' and deleted=false) as active_mqtt,
		  (select count(*) from backend.device_pairing_sessions where device_id=$1 and deleted=false and status not in ('success','timeout','cancelled','failed')) as open_pairing,
		  (select coalesce(online_state,'unknown') from backend.device_state_current where device_id=$1 and deleted=false order by updated_at desc limit 1) as online_state,
		  (select coalesce(mqtt_state,'unknown') from backend.device_state_current where device_id=$1 and deleted=false order by updated_at desc limit 1) as mqtt_state,
		  (select coalesce(hardware_public_key,'') <> '' from backend.devices where id=$1 and deleted=false) as has_public_key,
		  (select coalesce(license_status,'') from backend.device_licenses where device_id=$1 and deleted=false order by updated_at desc limit 1) as license_status
	`, deviceID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "post-reset verification query failed: %v\n", err)
		os.Exit(1)
	}
	result["post_active_bindings"] = post["active_bindings"].Int()
	result["post_active_tokens"] = post["active_tokens"].Int()
	result["post_active_mqtt"] = post["active_mqtt"].Int()
	result["post_open_pairing"] = post["open_pairing"].Int()
	result["post_online_state"] = post["online_state"].String()
	result["post_mqtt_state"] = post["mqtt_state"].String()
	result["post_has_public_key"] = post["has_public_key"].Bool()
	result["post_license_status"] = post["license_status"].String()
	if post["active_bindings"].Int() != 0 || post["active_tokens"].Int() != 0 ||
		post["active_mqtt"].Int() != 0 || post["open_pairing"].Int() != 0 ||
		post["online_state"].String() != "offline" || post["mqtt_state"].String() != "disconnected" ||
		post["has_public_key"].Bool() || strings.TrimSpace(post["license_status"].String()) == "" {
		bytes, _ := json.Marshal(result)
		fmt.Fprintf(os.Stderr, "post-reset verification failed: %s\n", string(bytes))
		os.Exit(1)
	}
	bytes, _ := json.Marshal(result)
	fmt.Printf("reset_ok %s\n", string(bytes))
}
