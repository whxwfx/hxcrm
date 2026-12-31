package app

import (
	"go.uber.org/fx"

	"github.com/whxwfx/hxgoai-scaffold/config"
)

func ProvideConfigs() fx.Option {
	return fx.Provide(
		func(c *config.Config) *config.ServerConfig { return c.GetServerConfig() },
		func(c *config.Config) *config.CacheConfig { return c.GetCacheConfig() },
		func(c *config.Config) *config.MetricsConfig { return c.GetMetricsConfig() },
		func(c *config.Config) *config.DocsConfig { return c.GetDocsConfig() },
	)
}

func releaseMode(server *config.ServerConfig) bool {
	return server != nil && server.Mode == "release"
}
