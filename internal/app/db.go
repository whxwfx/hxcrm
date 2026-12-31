package app

import (
	"fmt"
	"strings"

	"github.com/whxwfx/hxgoai-scaffold/config"
	"github.com/whxwfx/hxgoai-scaffold/pkg/database"
	"gorm.io/gorm"
)

func openDB(cfg *config.Config) (*gorm.DB, error) {
	dbCfg := cfg.GetDatabaseConfig()
	if dbCfg == nil {
		return nil, fmt.Errorf("database config is nil")
	}
	dsn := strings.TrimSpace(dbCfg.DSN)
	if !strings.HasPrefix(dsn, "postgres://") && !strings.HasPrefix(dsn, "postgresql://") && !strings.Contains(dsn, "host=") && !strings.Contains(dsn, "host =") {
		return nil, fmt.Errorf("unsupported database dsn: PostgreSQL required")
	}
	return database.New(
		database.WithDSN(dsn),
		database.WithMaxIdleConns(dbCfg.MaxIdleConns),
		database.WithMaxOpenConns(dbCfg.MaxOpenConns),
		database.WithMaxLifetime(dbCfg.MaxLifetime),
		database.WithDebugSQL(dbCfg.DebugSQLEnabled),
	)
}
