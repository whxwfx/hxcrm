package app

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"go.uber.org/fx"
	"gorm.io/gorm"

	"github.com/whxwfx/hxgoai-scaffold/config"
	"github.com/whxwfx/hxgoai-scaffold/pkg/metrics"
	"github.com/whxwfx/hxgoai-scaffold/pkg/observe"
)

func newAppMetrics(p struct {
	fx.In
	Metrics *config.MetricsConfig
	Server  *config.ServerConfig
}) (*metrics.Metrics, error) {
	addr, token := metricsListen(p.Metrics)
	if releaseMode(p.Server) && addr != "" && token == "" && !loopbackAddr(addr) {
		return nil, errors.New("metrics: addr on a non-loopback address requires token in release mode")
	}
	m := metrics.New()
	observe.SetAudit(m.AuditEvent)
	observe.SetLogin(m.LoginAttempt)
	return m, nil
}

func metricsListen(m *config.MetricsConfig) (addr, token string) {
	if m == nil {
		return "", ""
	}
	return strings.TrimSpace(m.Addr), m.Token
}

func loopbackAddr(addr string) bool {
	host := addr
	if h, _, err := net.SplitHostPort(addr); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func registerMetrics(lc fx.Lifecycle, m *metrics.Metrics, metricsCfg *config.MetricsConfig, db *gorm.DB) {
	if m == nil {
		return
	}
	if db != nil {
		if sqlDB, err := db.DB(); err == nil {
			m.RegisterDB(sqlDB)
		}
	}
	addr, token := metricsListen(metricsCfg)
	if addr == "" {
		return
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           m.Handler(token),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
	}
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			ln, err := net.Listen("tcp", addr)
			if err != nil {
				return err
			}
			go func() { _ = srv.Serve(ln) }()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return srv.Shutdown(ctx)
		},
	})
}
