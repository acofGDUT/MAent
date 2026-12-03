package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	_ "hotgo/internal/logic"
	"hotgo/internal/logic/mojing/license"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
)

const maxLicenseBytes = 1 << 20

func main() {
	var configDir, configFile, artifactPath, expectedSHA256 string
	var deviceID, provider, productNo, providerDeviceID, licenseType, providerDeviceType, source, traceID string
	flag.StringVar(&configDir, "config-dir", "manifest/config", "directory containing HotGo config")
	flag.StringVar(&configFile, "config-file", "config.yaml", "HotGo config filename")
	flag.StringVar(&artifactPath, "artifact", "", "existing raw License credential to import")
	flag.StringVar(&expectedSHA256, "expected-sha256", "", "required SHA-256 of the raw credential")
	flag.StringVar(&deviceID, "device-id", "", "HotGo device UUID")
	flag.StringVar(&provider, "provider", "volc_rtc", "License provider")
	flag.StringVar(&productNo, "product-no", "", "original provider ProductNo")
	flag.StringVar(&providerDeviceID, "provider-device-id", "", "provider hardware DeviceId; defaults to device fingerprint")
	flag.StringVar(&licenseType, "license-type", "release", "provider License type")
	flag.StringVar(&providerDeviceType, "provider-device-type", "aigcBasic", "provider device type")
	flag.StringVar(&source, "source", "", "required migration provenance label")
	flag.StringVar(&traceID, "trace-id", "", "migration trace id")
	flag.Parse()
	if artifactPath == "" || expectedSHA256 == "" || deviceID == "" || source == "" {
		fmt.Fprintln(os.Stderr, "artifact, expected-sha256, device-id and source are required")
		os.Exit(2)
	}
	info, err := os.Stat(artifactPath)
	must(err)
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxLicenseBytes {
		fmt.Fprintln(os.Stderr, "License artifact size is invalid")
		os.Exit(2)
	}
	content, err := os.ReadFile(artifactPath)
	must(err)
	if os.Getenv("GF_GCFG_PATH") == "" {
		must(os.Setenv("GF_GCFG_PATH", configDir))
	}
	if os.Getenv("GF_GCFG_FILE") == "" {
		must(os.Setenv("GF_GCFG_FILE", configFile))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	must(mojingdb.Configure(ctx))
	status, err := license.ImportExistingCredential(ctx, license.ExistingCredentialImportInput{
		DeviceID:           deviceID,
		Provider:           provider,
		ProductNo:          productNo,
		ProviderDeviceID:   providerDeviceID,
		LicenseType:        licenseType,
		ProviderDeviceType: providerDeviceType,
		Source:             source,
		TraceID:            traceID,
		ExpectedSHA256:     expectedSHA256,
		Content:            content,
	})
	must(err)
	delivery, err := license.New().LicenseCredential(ctx, deviceID, provider)
	must(err)
	delivered, err := base64.StdEncoding.DecodeString(g.NewVar(delivery["credential_base64"]).String())
	must(err)
	expectedSize := g.NewVar(delivery["credential_size"]).Int()
	if len(delivered) != expectedSize {
		must(fmt.Errorf("delivered License size mismatch: got %d, want %d", len(delivered), expectedSize))
	}
	deliveryDigest := sha256.Sum256(delivered)
	status["delivery_check"] = map[string]interface{}{
		"credential_size":   len(delivered),
		"credential_sha256": hex.EncodeToString(deliveryDigest[:]),
	}
	encoded, err := json.MarshalIndent(status, "", "  ")
	must(err)
	fmt.Println(string(encoded))
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
