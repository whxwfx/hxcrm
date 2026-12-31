// Package logger routes process-wide Go and Zap logging to rotating files.
package logger

import (
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Config struct {
	Level       string
	Encoding    string
	OutputPaths []string
	MaxSizeMB   int64
	// MaxAge 是滚动文件的保留时长。为零时不清理，事件日志复用同一个值。
	MaxAge time.Duration
}

// ParseMaxAgeDays 解析 LOGGER_MAX_AGE_DAYS。空值、零和非法值表示不清理。
func ParseMaxAgeDays(raw string) time.Duration {
	days, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || days <= 0 {
		return 0
	}
	return time.Duration(days) * 24 * time.Hour
}

// filePaths 返回文件输出。没有文件路径时回退到默认文件，供事件日志决定存放位置。
func filePaths(paths []string) []string {
	files, _ := splitOutputs(paths)
	if len(files) == 0 {
		return []string{"logs/app.log"}
	}
	return files
}

// splitOutputs 把 stdout、stderr 和文件路径分开。两者可以同时使用。
func splitOutputs(paths []string) (files []string, console []string) {
	seen := make(map[string]bool)
	for _, path := range paths {
		path = strings.TrimSpace(path)
		switch strings.ToLower(path) {
		case "":
			continue
		case "stdout", "stderr":
			name := strings.ToLower(path)
			if !seen[name] {
				console = append(console, name)
				seen[name] = true
			}
			continue
		}
		path = filepath.Clean(path)
		if !seen[path] {
			files = append(files, path)
			seen[path] = true
		}
	}
	return files, console
}

// consoleSyncer 忽略 Sync。标准输出不支持 fsync，同步失败不应冒充日志错误。
type consoleSyncer struct{ io.Writer }

func (consoleSyncer) Sync() error { return nil }

func consoleWriter(name string) io.Writer {
	if name == "stderr" {
		return os.Stderr
	}
	return os.Stdout
}

// Install must run once before starting workers. Call the returned function
// after all workers have stopped to restore the previous loggers and close files.
func Install(cfg Config) (func() error, error) {
	level, err := zapcore.ParseLevel(cfg.Level)
	if err != nil {
		return nil, err
	}
	if cfg.MaxSizeMB == 0 {
		cfg.MaxSizeMB = 100
	}
	if cfg.MaxSizeMB < 0 || cfg.MaxSizeMB > math.MaxInt64>>20 {
		return nil, fmt.Errorf("invalid log max_size_mb: %d", cfg.MaxSizeMB)
	}
	enc := zap.NewProductionEncoderConfig()
	enc.TimeKey = slog.TimeKey
	enc.EncodeTime = zapcore.RFC3339NanoTimeEncoder
	enc.EncodeLevel = zapcore.CapitalLevelEncoder
	var encoder zapcore.Encoder
	switch cfg.Encoding {
	case "", "json":
		encoder = zapcore.NewJSONEncoder(enc)
	case "console", "text":
		encoder = zapcore.NewConsoleEncoder(enc)
	default:
		return nil, fmt.Errorf("unknown log encoding %q", cfg.Encoding)
	}

	var outputs []zapcore.WriteSyncer
	var files []*rotatingFile
	closeFiles := func() error {
		var err error
		for _, f := range files {
			err = errors.Join(err, f.Close())
		}
		return err
	}
	fileOutputs, console := splitOutputs(cfg.OutputPaths)
	if len(fileOutputs) == 0 && len(console) == 0 {
		fileOutputs = []string{"logs/app.log"}
	}
	for _, name := range console {
		outputs = append(outputs, consoleSyncer{consoleWriter(name)})
	}
	for _, path := range fileOutputs {
		f, err := openFile(path, cfg.MaxSizeMB<<20, cfg.MaxAge, time.Now)
		if err != nil {
			return nil, errors.Join(err, closeFiles())
		}
		files = append(files, f)
		outputs = append(outputs, f)
	}
	out := zapcore.NewMultiWriteSyncer(outputs...)
	previous, writer, flags := slog.Default(), log.Writer(), log.Flags()
	z := zap.New(zapcore.NewCore(encoder, out, level), zap.ErrorOutput(out), zap.AddCaller())
	slog.SetDefault(Slog(z))
	restoreZap := zap.ReplaceGlobals(z)
	return func() error {
		restoreZap()
		slog.SetDefault(previous)
		log.SetOutput(writer)
		log.SetFlags(flags)
		return closeFiles()
	}, nil
}
