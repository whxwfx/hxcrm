package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/whxwfx/hxgoai-scaffold/config"
	"github.com/whxwfx/hxgoai-scaffold/internal/app/migrates"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/middleware"
	v1 "github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo/persistent/store"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo/webapi"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/events"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/scheduler"
	"github.com/whxwfx/hxgoai-scaffold/pkg/cache"
	"github.com/whxwfx/hxgoai-scaffold/pkg/httpserver"
	"github.com/whxwfx/hxgoai-scaffold/pkg/metrics"
	"github.com/whxwfx/hxgoai-scaffold/pkg/mq"
)

type Container struct {
	app         *fx.App
	server      *httpserver.GinServer
	cleanupOnce sync.Once
	db          *gorm.DB
	cache       cache.Cache
}

func newContainer(startup context.Context, cfg *config.Config) *Container {
	c := &Container{}
	c.app = fx.New(fx.Options(
		fx.WithLogger(func() fxevent.Logger {
			l := &fxevent.ZapLogger{Logger: zap.L().Named("fx")}
			l.UseLogLevel(zap.DebugLevel)
			return l
		}),
		fxModules(startup, cfg, c),
		fx.Invoke(func(server *httpserver.GinServer) { c.server = server }),
	))
	return c
}

func fxModules(startup context.Context, cfg *config.Config, c *Container) fx.Option {
	return fx.Options(
		fx.Provide(func() context.Context { return startup }),
		fx.Provide(func() *config.Config { return cfg }),
		ProvideConfigs(),
		ProvideServices(),
		fx.Provide(func() (*gorm.DB, error) {
			db, err := openDB(cfg)
			if err == nil {
				c.db = db
			}
			return db, err
		}),
		fx.Provide(fx.Annotate(store.NewScheduledTaskStore, fx.As(new(repo.ScheduledTaskRepo)))),
		fx.Provide(fx.Annotate(store.NewCatalogStore, fx.As(new(repo.CatalogReader)))),
		ProvideEventBus(),
		ProvideTaskScheduler(),
		fx.Provide(newAppMetrics),
		fx.Provide(fx.Annotate(usecase.NewEvent, fx.ResultTags("", `name:"eventHealth"`))),
		fx.Provide(usecase.NewTask),
		fx.Provide(func(entries repo.CatalogReader, pub events.Publisher) usecase.CatalogUseCase {
			return usecase.NewCatalog(entries, pub)
		}),
		provideCRM(),
		provideDirectory(),
		provideRelations(),
		provideSales(),
		provideCommerce(),
		provideIntelligence(),
		fx.Provide(assistantModel), provideAssistant(),
		fx.Provide(fx.Annotate(webapi.NewChannelBridge, fx.As(new(repo.ChannelBridge)))), providePilot(), fx.Invoke(registerPilot),
		fx.Provide(v1.New),
		fx.Decorate(func(s cache.Cache) cache.Cache { c.cache = s; return s }),
		fx.Provide(newHTTPServer),
		fx.Invoke(func(db *gorm.DB) error { return runMigrate(db.WithContext(startup)) }),
		fx.Invoke(applySchedulerMethodContributors),
		fx.Invoke(registerRoutes),
		fx.Invoke(registerLifecycle),
		fx.Invoke(registerMetrics),
	)
}

func (c *Container) Err() error {
	if c == nil || c.app == nil {
		return nil
	}
	return c.app.Err()
}

func (c *Container) start(ctx context.Context) error {
	if err := c.Err(); err != nil {
		return err
	}
	return c.app.Start(ctx)
}

func (c *Container) stop(ctx context.Context) error {
	if c == nil || c.app == nil {
		return nil
	}
	err := c.app.Stop(ctx)
	c.cleanupOnce.Do(func() {
		if closer, ok := c.cache.(interface{ Close() error }); ok {
			err = errors.Join(err, closer.Close())
		}
		if c.db != nil {
			pool, dbErr := c.db.DB()
			if dbErr == nil {
				dbErr = pool.Close()
			}
			err = errors.Join(err, dbErr)
		}
	})
	return err
}

func newHTTPServer(cfg *config.Config) (*httpserver.GinServer, error) {
	server := cfg.GetServerConfig()
	opts := []httpserver.Option{httpserver.WithAddress(server.Addr())}
	if server != nil {
		opts = append(opts, httpserver.WithGinMode(server.Mode))
		if server.ReadTimeout > 0 {
			opts = append(opts, httpserver.WithReadTimeout(server.ReadTimeout))
		}
		if server.WriteTimeout > 0 {
			opts = append(opts, httpserver.WithWriteTimeout(server.WriteTimeout))
		}
		if server.IdleTimeout > 0 {
			opts = append(opts, httpserver.WithIdleTimeout(server.IdleTimeout))
		}
		if server.ShutdownTimeout > 0 {
			opts = append(opts, httpserver.WithShutdownTimeout(server.ShutdownTimeout))
		}
	} else {
		return nil, errors.New("server config is required")
	}
	srv := httpserver.New(opts...)
	if err := srv.Engine.SetTrustedProxies(splitCSV(server.TrustedProxies)); err != nil {
		return nil, fmt.Errorf("server.trusted_proxies: %w", err)
	}
	return srv, nil
}

func runMigrate(db *gorm.DB) error {
	if err := migrates.Migrate(db); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	return nil
}

func registerRoutes(server *httpserver.GinServer, ctrl *v1.V1, mt *metrics.Metrics, db *gorm.DB, queue mq.MQLifecycle, engine scheduler.Engine, docs *config.DocsConfig) {
	if mt != nil {
		server.Engine.Use(mt.Gin())
	}
	server.Engine.Use(middleware.CORS())
	server.Engine.Use(middleware.Locale())
	server.Engine.GET("/healthz", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	server.Engine.GET("/readyz", func(c *gin.Context) {
		pool, err := db.DB()
		health := queue.HealthCheck()
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		running := engine != nil && engine.Health().Running
		if err != nil || health.Closed || health.AvailableConnections < 1 || !running || pool.PingContext(ctx) != nil {
			c.Status(503)
			return
		}
		c.JSON(200, gin.H{"status": "ready"})
	})
	restapi.NewRouter(server.Engine, ctrl)
	restapi.MountDocs(server.Engine, docs != nil && docs.Enabled)
}

func splitCSV(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
