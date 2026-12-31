package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
	gormlog "gorm.io/gorm/logger"

	"github.com/whxwfx/hxgoai-scaffold/config"
	"github.com/whxwfx/hxgoai-scaffold/pkg/logger"
)

// LogStartupError handles failures before the normal logger is available.
// The failure value can contain a DSN or path, so it is written only to the
// configured log files. If those files cannot be opened, stderr gets a fixed
// diagnostic and not the original error.
func LogStartupError(err error) {
	files := fileLogPaths(os.Getenv("LOGGER_OUTPUT_PATHS"))
	if len(files) > 0 {
		closeLog, openErr := logger.Install(logger.Config{Level: "error", Encoding: "json", OutputPaths: files})
		if openErr == nil {
			slog.Error("启动配置失败", "error", err)
			_ = closeLog()
			return
		}
	}
	fmt.Fprintln(os.Stderr, "应用启动失败，无法写入日志，请检查日志目录和权限")
}

func fileLogPaths(raw string) []string {
	var files []string
	for _, path := range strings.Split(raw, ",") {
		path = strings.TrimSpace(path)
		switch strings.ToLower(path) {
		case "", "stdout", "stderr":
			continue
		default:
			files = append(files, path)
		}
	}
	return files
}

func loggingConfig(cfg *config.Config) logger.Config {
	var opts logger.Config
	if cfg == nil {
		return opts
	}
	if c := cfg.GetLoggerConfig(); c != nil {
		opts = logger.Config{Level: c.Level, Encoding: c.Encoding, OutputPaths: c.OutputPaths, MaxSizeMB: c.MaxSizeMB, MaxAge: logger.ParseMaxAgeDays(os.Getenv("LOGGER_MAX_AGE_DAYS"))}
	}
	return opts
}

func startLogging(cfg *config.Config) (func() error, error) {
	closeLog, err := logger.Install(loggingConfig(cfg))
	if err != nil {
		LogStartupError(err)
		return nil, err
	}

	// Install before Fx constructs the HTTP engine and opens any database.
	oldOut, oldErr, oldDB := gin.DefaultWriter, gin.DefaultErrorWriter, gormlog.Default
	gin.DefaultWriter = slog.NewLogLogger(slog.Default().Handler(), slog.LevelDebug).Writer()
	gin.DefaultErrorWriter = slog.NewLogLogger(slog.Default().Handler(), slog.LevelError).Writer()
	gormlog.Default = gormlog.NewSlogLogger(slog.Default(), gormlog.Config{
		LogLevel: gormlog.Warn, SlowThreshold: 200 * time.Millisecond,
		ParameterizedQueries: true, IgnoreRecordNotFoundError: true,
	})
	setupDriverLogs()
	return func() error {
		gin.DefaultWriter, gin.DefaultErrorWriter, gormlog.Default = oldOut, oldErr, oldDB
		return closeLog()
	}, nil
}

// These driver hooks are process-wide and resolve the current logger per call.
var setupDriverLogs = sync.OnceFunc(func() {
	redis.SetLogger(driverLog{})
	_ = mysql.SetLogger(driverLog{})
})

type driverLog struct{}

func (driverLog) Printf(ctx context.Context, format string, args ...any) {
	slog.WarnContext(ctx, "redis", "message", fmt.Sprintf(format, args...))
}

func (driverLog) Print(args ...any) {
	slog.Error("mysql", "message", fmt.Sprint(args...))
}
