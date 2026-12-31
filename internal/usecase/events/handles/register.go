package handles

import (
	"context"

	"go.uber.org/zap"

	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/events"
)

// RegisterAll 集中注册事件处理器。依赖由 App 装配。
func RegisterAll(registry events.Subscriber, log *zap.SugaredLogger) error {
	return RegisterEventHandler[map[string]any](registry, events.EventTypeCatalogRead, events.HandlerFunc(func(ctx context.Context, event events.Event) error {
		if log != nil {
			log.Infow("catalog read", "payload", event.Payload())
		}
		return nil
	}))
}
