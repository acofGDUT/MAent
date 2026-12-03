package db

import (
	"context"
	"strings"
	"sync"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/model/mojingconfig"
)

const Group = "mojing"

var configureMu sync.Mutex

// Configure registers the Mojing PostgreSQL connection as a GoFrame DB group.
func Configure(ctx context.Context) error {
	configureMu.Lock()
	defer configureMu.Unlock()

	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return err
	}
	postgres := config.Runtime.Postgres
	if strings.TrimSpace(postgres.DSN) != "" {
		if err := gdb.SetConfigGroup(Group, gdb.ConfigGroup{{
			Type: "pgsql",
			Link: postgres.DSN,
		}}); err != nil {
			return err
		}
		return EnsureSchema(ctx)
	}
	if err := gdb.SetConfigGroup(Group, gdb.ConfigGroup{{
		Type:  "pgsql",
		Host:  firstText(postgres.Host, "127.0.0.1"),
		Port:  firstText(postgres.Port, "5432"),
		User:  firstText(postgres.User, "gczn2025"),
		Pass:  postgres.Password,
		Name:  firstText(postgres.Database, "Mojing"),
		Extra: sslModeExtra(postgres.SSLMode),
	}}); err != nil {
		return err
	}
	return EnsureSchema(ctx)
}

func DB() gdb.DB {
	return g.DB(Group)
}

func firstText(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func sslModeExtra(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		value = "disable"
	}
	return "sslmode=" + value
}
