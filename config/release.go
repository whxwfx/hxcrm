package config

import (
	"errors"
	"net/url"
	"strings"
)

func validateRelease(cfg *Config) error {
	if cfg.Database.DebugSQLEnabled {
		return errors.New("database SQL debugging is disabled in release mode")
	}
	for _, raw := range []string{cfg.Database.DSN, cfg.MQ.URL, cfg.Database.Password, cfg.Cache.Password} {
		decoded, _ := url.PathUnescape(raw)
		for _, invalid := range []string{"hxgoai_pg_123", "hxgoai_mq_123", "CHANGE_ME"} {
			if strings.Contains(raw, invalid) || strings.Contains(decoded, invalid) {
				return errors.New("release requires non-example service credentials")
			}
		}
	}
	return nil
}
