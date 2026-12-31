package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/service"
)

type LineCatalog interface {
	List(context.Context, spec.AccessScope, spec.PageQuery) (*spec.Result[entity.SalesLine], error)
	Create(context.Context, spec.AccessScope, spec.LineInput) (uuid.UUID, error)
}

func NewLineCatalog(lines repo.SalesLineStore) LineCatalog { return service.NewLineCatalog(lines) }

type LeadLookup interface {
	List(context.Context, spec.AccessScope, spec.SalesQuery) (*spec.Result[entity.SalesLead], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*spec.LeadView, error)
}

func NewLeadLookup(leads repo.LeadStore) LeadLookup { return service.NewLeadLookup(leads) }

type LeadEditor interface {
	Create(context.Context, spec.AccessScope, spec.LeadInput) (uuid.UUID, error)
	Act(context.Context, spec.AccessScope, uuid.UUID, spec.LeadActionInput) error
	Allocate(context.Context, spec.AccessScope, uuid.UUID, spec.AllocateInput) error
}

func NewLeadEditor(leads repo.LeadStore, lines repo.SalesLineStore, users repo.UserStatusReader, policies repo.PolicyReader) LeadEditor {
	return service.NewLeadEditor(leads, lines, users, policies)
}

type OpportunityLookup interface {
	List(context.Context, spec.AccessScope, spec.SalesQuery) (*spec.Result[entity.Opportunity], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*spec.OpportunityView, error)
}

func NewOpportunityLookup(opps repo.OpportunityStore) OpportunityLookup {
	return service.NewOpportunityLookup(opps)
}

type OpportunityCreation interface {
	Create(context.Context, spec.AccessScope, spec.OpportunityInput) (uuid.UUID, error)
	Convert(context.Context, spec.AccessScope, uuid.UUID, spec.ConvertInput) (uuid.UUID, error)
	Restart(context.Context, spec.AccessScope, uuid.UUID, spec.ConvertInput) (uuid.UUID, error)
}

func NewOpportunityCreation(opps repo.OpportunityStore, leads repo.LeadStore, lines repo.SalesLineStore) OpportunityCreation {
	return service.NewOpportunityCreation(opps, leads, lines)
}

type OpportunityEditor interface {
	Act(context.Context, spec.AccessScope, uuid.UUID, spec.OpportunityActionInput) error
	Win(context.Context, spec.AccessScope, uuid.UUID, spec.WinInput) error
}

func NewOpportunityEditor(opps repo.OpportunityStore, lines repo.SalesLineStore) OpportunityEditor {
	return service.NewOpportunityEditor(opps, lines)
}

type CustomerLookup interface {
	List(context.Context, spec.AccessScope, spec.SalesQuery) (*spec.Result[entity.Customer], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*spec.CustomerView, error)
}

func NewCustomerLookup(customers repo.CustomerStore) CustomerLookup {
	return service.NewCustomerLookup(customers)
}

type CustomerEditor interface {
	Create(context.Context, spec.AccessScope, spec.CustomerInput) (uuid.UUID, error)
	Act(context.Context, spec.AccessScope, uuid.UUID, spec.CustomerActionInput) error
}

func NewCustomerEditor(customers repo.CustomerStore, users repo.UserStatusReader, policies repo.PolicyReader) CustomerEditor {
	return service.NewCustomerEditor(customers, users, policies)
}

type SalesCollaboration interface {
	Set(context.Context, spec.AccessScope, uuid.UUID, spec.CollaborationInput) error
}

func NewSalesCollaboration(members repo.SalesMemberStore, users repo.UserStatusReader) SalesCollaboration {
	return service.NewSalesCollaboration(members, users)
}

type ActivityLookup interface {
	List(context.Context, spec.AccessScope, spec.SalesQuery) (*spec.Result[spec.ActivityView], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*spec.ActivityView, error)
}

func NewActivityLookup(activities repo.ActivityStore) ActivityLookup {
	return service.NewActivityLookup(activities)
}

type ActivityEditor interface {
	Create(context.Context, spec.AccessScope, spec.ActivityInput) (uuid.UUID, error)
}

func NewActivityEditor(activities repo.ActivityStore) ActivityEditor {
	return service.NewActivityEditor(activities)
}

type AttachmentAccess interface {
	Add(context.Context, spec.AccessScope, uuid.UUID, spec.AttachmentInput) (uuid.UUID, error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (entity.SalesAttachment, error)
}

func NewAttachmentAccess(attachments repo.AttachmentStore) AttachmentAccess {
	return service.NewAttachmentAccess(attachments)
}

type SalesTaskLookup interface {
	List(context.Context, spec.AccessScope, spec.SalesQuery) (*spec.Result[entity.SalesTask], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*spec.SalesTaskView, error)
}

func NewSalesTaskLookup(tasks repo.SalesTaskStore) SalesTaskLookup {
	return service.NewSalesTaskLookup(tasks)
}

type SalesTaskEditor interface {
	Create(context.Context, spec.AccessScope, spec.SalesTaskInput) (uuid.UUID, error)
	Act(context.Context, spec.AccessScope, uuid.UUID, spec.TaskActionInput) error
}

func NewSalesTaskEditor(tasks repo.SalesTaskStore) SalesTaskEditor {
	return service.NewSalesTaskEditor(tasks)
}

type Workbench interface {
	Get(context.Context, spec.AccessScope, spec.SalesQuery) (*spec.WorkbenchView, error)
	Settings(context.Context, spec.AccessScope) (entity.ReminderSetting, error)
	Configure(context.Context, spec.AccessScope, spec.SettingInput) error
}

func NewWorkbench(desk repo.WorkbenchStore, tasks repo.SalesTaskStore) Workbench {
	return service.NewWorkbench(desk, tasks)
}

type Inbox interface {
	List(context.Context, spec.AccessScope, spec.PageQuery) (*spec.Result[entity.SalesNotice], error)
	Open(context.Context, spec.AccessScope, uuid.UUID) (*spec.SalesTaskView, error)
	Read(context.Context, spec.AccessScope, uuid.UUID) error
}

func NewInbox(notices repo.NoticeStore, tasks repo.SalesTaskStore) Inbox {
	return service.NewInbox(notices, tasks)
}

type ReminderWorker interface {
	Run(context.Context, time.Time) (int64, error)
}

func NewReminderWorker(queue repo.ReminderStore, desk repo.WorkbenchStore, users repo.UserStatusReader, policies repo.PolicyReader, attachments repo.AttachmentStore) ReminderWorker {
	return service.NewReminderWorker(queue, desk, users, policies, attachments)
}
