package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	_ "hotgo/internal/logic"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/service"
)

const maxFirmwareBytes = 64 << 20

func main() {
	var configDir, configFile, artifactPath, hardwareModel, channel, versionName, releaseNotes string
	var versionCode int
	var setLatest bool
	flag.StringVar(&configDir, "config-dir", "manifest/config", "directory containing HotGo config")
	flag.StringVar(&configFile, "config-file", "config.yaml", "HotGo config filename")
	flag.StringVar(&artifactPath, "artifact", "", "local firmware artifact to upload")
	flag.StringVar(&hardwareModel, "hardware-model", "", "target hardware model")
	flag.StringVar(&channel, "channel", "stable", "firmware channel")
	flag.StringVar(&versionName, "version-name", "", "firmware version name")
	flag.IntVar(&versionCode, "version-code", 0, "positive firmware version code")
	flag.StringVar(&releaseNotes, "release-notes", "", "release notes")
	flag.BoolVar(&setLatest, "set-latest", false, "mark this release latest for its model and channel")
	flag.Parse()
	if artifactPath == "" || hardwareModel == "" || versionName == "" || versionCode <= 0 {
		fmt.Fprintln(os.Stderr, "artifact, hardware-model, version-name and positive version-code are required")
		os.Exit(2)
	}
	info, err := os.Stat(artifactPath)
	must(err)
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxFirmwareBytes {
		fmt.Fprintln(os.Stderr, "firmware artifact size is invalid")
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
	release, err := service.MojingFirmware().PublishArtifact(ctx, g.Map{
		"hardware_model": hardwareModel, "firmware_channel": channel,
		"version_name": versionName, "version_code": versionCode,
		"filename": filepath.Base(artifactPath), "artifact_content": content,
		"release_notes": releaseNotes, "set_latest": setLatest,
	})
	must(err)
	encoded, err := json.MarshalIndent(release, "", "  ")
	must(err)
	fmt.Println(string(encoded))
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
