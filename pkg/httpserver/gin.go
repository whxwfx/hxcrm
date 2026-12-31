package httpserver

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"runtime/debug"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// GinServer 是基于 Gin 框架的 HTTP 服务器实现
type GinServer struct {
	Engine          *gin.Engine
	httpServer      *http.Server
	notify          chan error
	shutdownTimeout time.Duration
	once            sync.Once // 确保 notify 只关闭一次
}

// New 创建并配置服务器
func New(opts ...Option) *GinServer {
	cfg := &OptionConfig{
		Addr:            ":8080",
		ReadTimeout:     5 * time.Second,
		WriteTimeout:    5 * time.Second,
		IdleTimeout:     120 * time.Second,
		ShutdownTimeout: 3 * time.Second,
		GinMode:         gin.ReleaseMode,
	}
	for _, opt := range opts {
		opt(cfg)
	}

	gin.SetMode(cfg.GinMode)
	engine := gin.New()
	_ = engine.SetTrustedProxies(nil)
	engine.Use(RequestID, AccessLog)
	// Gin's default debug recovery dumps request headers and query parameters.
	engine.Use(gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, _ any) {
		slog.ErrorContext(c.Request.Context(), "HTTP handler panic",
			"method", c.Request.Method, "route", c.FullPath(), "stack", string(debug.Stack()))
		c.AbortWithStatus(http.StatusInternalServerError)
	}))

	return &GinServer{
		Engine: engine,
		notify: make(chan error, 1),
		httpServer: &http.Server{
			Addr:         cfg.Addr,
			Handler:      engine,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
			IdleTimeout:  cfg.IdleTimeout,
		},
		shutdownTimeout: cfg.ShutdownTimeout,
	}
}

// Start 启动服务器
func (s *GinServer) Start() {
	if err := s.Listen(); err != nil {
		s.once.Do(func() {
			s.notify <- err
			close(s.notify)
		})
	}
}

// Listen binds the configured address before starting the serving goroutine.
func (s *GinServer) Listen() error {
	listener, err := net.Listen("tcp", s.httpServer.Addr)
	if err != nil {
		return err
	}
	go func() {
		defer s.once.Do(func() { close(s.notify) })
		err := s.httpServer.Serve(listener)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		s.notify <- err
	}()
	return nil
}

// Notify 返回服务器停止时接收错误的通道
func (s *GinServer) Notify() <-chan error {
	return s.notify
}

// Shutdown 优雅地关闭服务器，等待活动连接完成或超时
func (s *GinServer) Shutdown() error {
	return s.ShutdownContext(context.Background())
}

func (s *GinServer) ShutdownContext(ctx context.Context) error {
	grace, cancel := context.WithTimeout(ctx, s.shutdownTimeout)
	defer cancel()
	if err := s.httpServer.Shutdown(grace); err != nil {
		return errors.Join(err, s.httpServer.Close())
	}
	return nil
}
