package repo

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

type CommunicationStore interface {
	Candidates(context.Context, spec.AccessScope, spec.CallerInput) ([]spec.CallerView, error)
	Insert(context.Context, spec.AccessScope, *entity.Communication) error
	Get(context.Context, spec.AccessScope, uuid.UUID) (*entity.Communication, error)
	List(context.Context, spec.AccessScope) ([]entity.Communication, error)
	UpdateVersion(context.Context, spec.AccessScope, *entity.Communication, string, string) error
	Reserve(context.Context, spec.PilotScope, *entity.Communication) (*spec.DeliveryInput, error)
}
type ChannelBridge interface {
	Settings() spec.ChannelSettings
	Send(context.Context, spec.DeliveryInput) spec.DeliveryView
	Lookup(context.Context, uuid.UUID) spec.DeliveryView
}
type CallStore interface {
	Insert(context.Context, spec.AccessScope, *entity.CallRecording) error
	Recording(context.Context, spec.AccessScope, uuid.UUID) (*entity.CallRecording, error)
	UpdateVersion(context.Context, spec.AccessScope, *entity.CallRecording, string) error
	InsertSummary(context.Context, spec.AccessScope, *entity.CallSummary) error
	Summary(context.Context, spec.AccessScope, uuid.UUID) (*entity.CallSummary, error)
	UpdateSummary(context.Context, spec.PilotScope, *entity.CallSummary, *entity.SalesTask, string) error
}
type RuleStore interface {
	Insert(context.Context, spec.PilotScope, *entity.AutomationRule) error
	Get(context.Context, spec.AccessScope, uuid.UUID) (*entity.AutomationRule, error)
	UpdateVersion(context.Context, spec.PilotScope, *entity.AutomationRule, string, string) (*spec.RuleFactView, error)
	InsertRun(context.Context, spec.PilotScope, *entity.AutomationRule, *entity.RuleRun) (*entity.RuleRun, error)
	Runs(context.Context, spec.AccessScope, uuid.UUID) ([]entity.RuleRun, error)
	GetRun(context.Context, spec.AccessScope, uuid.UUID) (*entity.RuleRun, error)
	UpdateRun(context.Context, spec.PilotScope, *entity.RuleRun, string) error
}
type PilotQueue interface {
	Due(context.Context, time.Time) ([]spec.PilotWork, error)
	Purge(context.Context, time.Time) error
}
