package logger

import (
	"context"
	"log/slog"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Slog adapts libraries that accept slog.Logger to the same Zap core.
func Slog(log *zap.Logger) *slog.Logger {
	return slog.New(zapHandler{log: log.WithOptions(zap.AddCallerSkip(3))})
}

type zapHandler struct {
	log *zap.Logger
}

func zapLevel(l slog.Level) zapcore.Level {
	switch {
	case l >= slog.LevelError:
		return zap.ErrorLevel
	case l >= slog.LevelWarn:
		return zap.WarnLevel
	case l >= slog.LevelInfo:
		return zap.InfoLevel
	default:
		return zap.DebugLevel
	}
}

func (h zapHandler) Enabled(_ context.Context, l slog.Level) bool {
	return h.log.Core().Enabled(zapLevel(l))
}
func (h zapHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	h.log = h.log.With(slogFields(attrs)...)
	return h
}
func (h zapHandler) WithGroup(name string) slog.Handler {
	if name != "" {
		h.log = h.log.With(zap.Namespace(name))
	}
	return h
}
func slogFields(attrs []slog.Attr) []zap.Field {
	fields := make([]zap.Field, 0, len(attrs))
	for _, a := range attrs {
		v := a.Value.Resolve()
		if v.Kind() != slog.KindGroup {
			if !a.Equal(slog.Attr{}) {
				fields = append(fields, zap.Any(a.Key, v.Any()))
			}
			continue
		}
		group := slogFields(v.Group())
		if a.Key == "" {
			fields = append(fields, group...)
		} else if len(group) > 0 {
			fields = append(fields, zap.Dict(a.Key, group...))
		}
	}
	return fields
}
func (h zapHandler) Handle(ctx context.Context, r slog.Record) error {
	attrs := make([]slog.Attr, 0, r.NumAttrs())
	r.Attrs(func(a slog.Attr) bool { attrs = append(attrs, a); return true })
	FromContext(ctx, h.log).Log(zapLevel(r.Level), r.Message, slogFields(attrs)...)
	return nil
}
