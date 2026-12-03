package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	_ "hotgo/internal/logic"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/service"
)

func main() {
	var (
		configDir     string
		configFile    string
		hardwareModel string
		channel       string
		versionName   string
		releaseNotes  string
		artifactPath  string
		deviceID      string
		releaseID     string
		reason        string
		traceID       string
		actor         string
		versionCode   int
		list          bool
		status        bool
		ota           bool
	)
	flag.StringVar(&configDir, "config-dir", "manifest/config", "directory containing HotGo config")
	flag.StringVar(&configFile, "config-file", "config.yaml", "HotGo config filename")
	flag.StringVar(&hardwareModel, "hardware-model", "", "target hardware model")
	flag.StringVar(&channel, "channel", "", "firmware channel")
	flag.StringVar(&versionName, "version-name", "", "firmware version name")
	flag.IntVar(&versionCode, "version-code", 0, "positive firmware version code")
	flag.StringVar(&releaseNotes, "release-notes", "", "release notes")
	flag.StringVar(&artifactPath, "artifact", "", "local firmware artifact to upload")
	flag.StringVar(&deviceID, "device-id", "", "device UUID")
	flag.StringVar(&releaseID, "release-id", "", "firmware release UUID")
	flag.StringVar(&reason, "reason", "", "audit reason")
	flag.StringVar(&traceID, "trace-id", "", "trace id")
	flag.StringVar(&actor, "actor", "", "audit actor")
	flag.BoolVar(&list, "list", false, "list released firmware for a model and channel")
	flag.BoolVar(&status, "status", false, "read device OTA status")
	flag.BoolVar(&ota, "ota", false, "send one firmware_update for a release")
	flag.Parse()

	action, err := selectedAction(list, status, ota, artifactPath != "")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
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

	var result any
	switch action {
	case actionList:
		result, err = listReleases(ctx, hardwareModel, channel)
	case actionStatus:
		result, err = deviceStatus(ctx, deviceID)
	case actionOTA:
		result, err = startOTA(ctx, deviceID, releaseID, reason, traceID, actor)
	case actionArtifact:
		result, err = publishArtifact(ctx, artifactPath, hardwareModel, channel, versionName, versionCode, releaseNotes, reason, traceID, actor)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := writeJSON(result); err != nil {
		fmt.Fprintf(os.Stderr, "encode result: %v\n", err)
		os.Exit(1)
	}
}

func publishArtifact(ctx context.Context, path, hardwareModel, channel, versionName string, versionCode int, releaseNotes, reason, traceID, actor string) (g.Map, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return service.MojingAdminOps().PublishFirmwareRelease(ctx, g.Map{
		"artifact_content": content,
		"filename":         path,
		"hardware_model":   hardwareModel,
		"firmware_channel": channel,
		"version_name":     versionName,
		"version_code":     versionCode,
		"release_notes":    releaseNotes,
		"set_latest":       false,
		"reason":           reason,
		"trace_id":         traceID,
		"actor_admin_id":   actor,
	})
}

func writeJSON(v any) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetEscapeHTML(false)
	return encoder.Encode(v)
}
