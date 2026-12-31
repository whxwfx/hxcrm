package app

import (
	"fmt"

	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/whxwfx/hxgoai-scaffold/config"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/events"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/events/eventbus"
	"github.com/whxwfx/hxgoai-scaffold/pkg/mq"
)

func ProvideEventBus() fx.Option {
	return fx.Provide(
		func(cfg *config.Config, mqInstance mq.MessageQueue, log *zap.SugaredLogger) (events.EventBus, error) {
			return initEventBus(cfg, mqInstance, log)
		},
		func(bus events.EventBus) events.Publisher {
			if bus == nil {
				return events.DiscardPublisher{}
			}
			return bus
		},
	)
}

func initEventBus(cfg *config.Config, mqInstance mq.MessageQueue, log *zap.SugaredLogger) (events.EventBus, error) {
	if log == nil {
		log = zap.NewNop().Sugar()
	}
	var raw *config.EventBusConfig
	if cfg != nil {
		raw = cfg.GetEventBusConfig()
	}
	eventBusCfg := ConvertToEventBusConfig(raw)
	opts := loggingConfig(cfg)
	eventBusCfg.Journal = &opts
	if mqInstance == nil {
		log.Error("message queue is unavailable, event bus will not start")
		return nil, nil
	}
	bus, err := eventbus.CreateEventBus(eventBusCfg, mqInstance, log.Named("events"))
	if err != nil {
		return nil, fmt.Errorf("failed to create event bus: %w", err)
	}
	return bus, nil
}
