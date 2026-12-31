package app

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/redis/go-redis/v9"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/whxwfx/hxgoai-scaffold/config"
	"github.com/whxwfx/hxgoai-scaffold/pkg/cache"
	"github.com/whxwfx/hxgoai-scaffold/pkg/mq"
)

func ProvideServices() fx.Option {
	return fx.Provide(
		zap.L,
		func(log *zap.Logger) *zap.SugaredLogger { return log.Sugar() },
		provideCache,
		provideMQ,
	)
}

func cacheOptions(c *config.CacheConfig) []cache.Option {
	if c == nil {
		return []cache.Option{cache.WithEnabled("memory")}
	}
	return []cache.Option{
		cache.WithEnabled(c.Enabled),
		cache.WithCircuitBreaker(c.CbMaxRequests, c.CbInterval, c.CbTimeout),
		cache.WithPassword(c.Password),
		cache.WithDatabase(c.Db),
		cache.WithTLS(c.TLS),
		cache.WithStandaloneAddr(c.Host, c.Port),
	}
}

func standaloneClient(client redis.UniversalClient) (*redis.Client, error) {
	if client == nil {
		return nil, nil
	}
	rdb, ok := client.(*redis.Client)
	if !ok {
		return nil, fmt.Errorf("standalone redis is required")
	}
	return rdb, nil
}

func provideCache(lc fx.Lifecycle, cfg *config.Config) (cache.Cache, *redis.Client, error) {
	opened, err := cache.Open(cacheOptions(cfg.GetCacheConfig())...)
	if err != nil {
		return nil, nil, err
	}
	rdb, err := standaloneClient(opened.Redis)
	if err != nil {
		_ = opened.Close()
		return nil, nil, err
	}
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error { return opened.Cache.Ping(ctx) },
		OnStop:  func(context.Context) error { return opened.Close() },
	})
	return opened.Cache, rdb, nil
}

func provideMQ(cfg *config.Config, log *zap.SugaredLogger) (mq.MessageQueue, mq.MQLifecycle, error) {
	mqCfg := cfg.GetMQConfig()
	url := ""
	if mqCfg != nil {
		url = strings.TrimSpace(mqCfg.URL)
	}
	if url == "" || strings.EqualFold(url, "memory") {
		mem := mq.NewMemory()
		lc, _ := mem.(mq.MQLifecycle)
		if log != nil {
			log.Info("mq: using in-memory message queue")
		}
		return mem, lc, nil
	}

	mqSvc, err := mq.NewMQ(ConvertToMQConfig(mqCfg))
	if err != nil {
		if log != nil {
			log.Errorw("failed to initialize MQ", "error", err)
		}
		return nil, nil, err
	}
	lc, ok := mqSvc.(mq.MQLifecycle)
	if !ok {
		if log != nil {
			log.Error("MQ implementation missing MQLifecycle")
		}
		return nil, nil, errors.New("queue lifecycle is required")
	}
	return mqSvc, lc, nil
}
