package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/service"
)

type Communications interface {
	Identify(context.Context, spec.AccessScope, spec.CallerInput) ([]spec.CallerView, error)
	Receive(context.Context, spec.AccessScope, spec.CommunicationInput) (*entity.Communication, error)
	Dial(context.Context, spec.AccessScope, spec.CommunicationInput) (*entity.Communication, error)
	Reply(context.Context, spec.AccessScope, spec.CommunicationInput) (*entity.Communication, error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*entity.Communication, error)
	List(context.Context, spec.AccessScope) ([]entity.Communication, error)
	Review(context.Context, spec.AccessScope, uuid.UUID, spec.PilotDecisionInput) (*entity.Communication, error)
	Stop(context.Context, spec.AccessScope, uuid.UUID, spec.PilotDecisionInput) (*entity.Communication, error)
}

func NewCommunications(c repo.CommunicationStore, b repo.ChannelBridge) Communications {
	return service.NewCommunications(c, b)
}

type Delivery interface {
	Send(context.Context, spec.AccessScope, uuid.UUID, spec.PilotDecisionInput) (*entity.Communication, error)
	Reconcile(context.Context, spec.AccessScope, uuid.UUID, spec.PilotDecisionInput) (*entity.Communication, error)
}

func NewDelivery(c repo.CommunicationStore, p repo.PolicyReader, b repo.ChannelBridge, r repo.RuleStore) Delivery {
	return service.NewDelivery(c, p, b, r)
}

type CallRecords interface {
	Record(context.Context, spec.AccessScope, uuid.UUID, spec.RecordingInput) (*spec.RecordingView, error)
	Transcript(context.Context, spec.AccessScope, uuid.UUID, spec.TranscriptInput) (*spec.RecordingView, error)
	Play(context.Context, spec.AccessScope, uuid.UUID) (*spec.RecordingView, error)
	Export(context.Context, spec.AccessScope, uuid.UUID) (*spec.RecordingView, error)
	Erase(context.Context, spec.AccessScope, uuid.UUID, spec.PilotDecisionInput) (*spec.RecordingView, error)
	Draft(context.Context, spec.AccessScope, uuid.UUID, spec.SummaryInput) (*entity.CallSummary, error)
	Summary(context.Context, spec.AccessScope, uuid.UUID) (*entity.CallSummary, error)
	Decide(context.Context, spec.AccessScope, uuid.UUID, spec.SummaryDecisionInput) (*entity.CallSummary, error)
}

func NewCallRecords(c repo.CommunicationStore, m repo.CallStore, p repo.PolicyReader, b repo.ChannelBridge) CallRecords {
	return service.NewCallRecords(c, m, p, b)
}

type Automation interface {
	Create(context.Context, spec.AccessScope, spec.RuleInput) (*entity.AutomationRule, error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*entity.AutomationRule, error)
	Simulate(context.Context, spec.AccessScope, uuid.UUID, spec.PilotDecisionInput) (*spec.RuleFactView, error)
	Review(context.Context, spec.AccessScope, uuid.UUID, spec.PilotDecisionInput) (*entity.AutomationRule, error)
	Activate(context.Context, spec.AccessScope, uuid.UUID, spec.PilotDecisionInput) (*entity.AutomationRule, error)
	Stop(context.Context, spec.AccessScope, uuid.UUID, spec.PilotDecisionInput) (*entity.AutomationRule, error)
}

func NewAutomation(r repo.RuleStore, p repo.PolicyReader, b repo.ChannelBridge) Automation {
	return service.NewAutomation(r, p, b)
}

type RuleExecution interface {
	Run(context.Context, spec.AccessScope, uuid.UUID) (*entity.RuleRun, error)
	Runs(context.Context, spec.AccessScope, uuid.UUID) ([]entity.RuleRun, error)
	Compensate(context.Context, spec.AccessScope, uuid.UUID, spec.PilotDecisionInput) (*entity.RuleRun, error)
}

func NewRuleExecution(r repo.RuleStore, p repo.PolicyReader, b repo.ChannelBridge) RuleExecution {
	return service.NewRuleExecution(r, p, b)
}

type PilotWorker interface {
	Tick(context.Context) error
}

func NewPilotWorker(q repo.PilotQueue, p repo.PolicyReader, u repo.UserStatusReader, d Delivery, x RuleExecution) PilotWorker {
	return service.NewPilotWorker(q, p, u, d, x)
}
