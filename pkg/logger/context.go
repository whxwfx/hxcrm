package logger

import (
	"context"
	"regexp"

	"go.uber.org/zap"
)

type requestIDKey struct{}

var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{8,64}$`)

// WithRequestID validates IDs received from HTTP or a queue before logging.
func WithRequestID(ctx context.Context, id string) context.Context {
	if !requestIDPattern.MatchString(id) {
		return ctx
	}
	return context.WithValue(ctx, requestIDKey{}, id)
}

func RequestID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

type traceIDKey struct{}

// WithTraceID 只接受本服务生成或调用方传来的、符合请求号字符集的追踪号。
func WithTraceID(ctx context.Context, id string) context.Context {
	if !requestIDPattern.MatchString(id) {
		return ctx
	}
	return context.WithValue(ctx, traceIDKey{}, id)
}

func TraceID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	id, _ := ctx.Value(traceIDKey{}).(string)
	return id
}

type executionIDKey struct{}

func WithExecutionID(ctx context.Context, id string) context.Context {
	if !requestIDPattern.MatchString(id) {
		return ctx
	}
	return context.WithValue(ctx, executionIDKey{}, id)
}

func ExecutionID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	id, _ := ctx.Value(executionIDKey{}).(string)
	return id
}

// FromContext attaches only validated correlation IDs.
func FromContext(ctx context.Context, log *zap.Logger) *zap.Logger {
	if log == nil {
		log = zap.L()
	}
	if id := RequestID(ctx); id != "" {
		log = log.With(zap.String("request_id", id))
	}
	if id := TraceID(ctx); id != "" {
		log = log.With(zap.String("trace_id", id))
	}
	if id := ExecutionID(ctx); id != "" {
		log = log.With(zap.String("execution_id", id))
	}
	return log
}
