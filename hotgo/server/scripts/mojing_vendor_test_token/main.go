package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	_ "hotgo/internal/logic"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
)

func main() {
	var configDir, configFile, name string
	flag.StringVar(&configDir, "config-dir", "manifest/config", "directory containing HotGo config")
	flag.StringVar(&configFile, "config-file", "config.yaml", "HotGo config filename")
	flag.StringVar(&name, "name", "hardware-vendor-ota-test", "human-readable token name")
	flag.Parse()
	name = strings.TrimSpace(name)
	if name == "" {
		fmt.Fprintln(os.Stderr, "name is required")
		os.Exit(2)
	}
	if os.Getenv("GF_GCFG_PATH") == "" {
		must(os.Setenv("GF_GCFG_PATH", configDir))
	}
	if os.Getenv("GF_GCFG_FILE") == "" {
		must(os.Setenv("GF_GCFG_FILE", configFile))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	must(mojingdb.Configure(ctx))
	must(mojingdb.EnsureSchema(ctx))
	token := "hgv_test_" + shared.RandomToken()
	id := uuid.NewString()
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.vendor_test_tokens (id,name,token_hash) values ($1,$2,$3)
	`, id, name, shared.HashSecret(token))
	must(err)
	fmt.Printf("token_id=%s\n", id)
	fmt.Printf("token=%s\n", token)
	fmt.Println("This token is shown once. Store it securely; HotGo keeps only its hash.")
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
