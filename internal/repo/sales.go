package repo

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

type SalesLineStore interface {
	List(context.Context, spec.AccessScope, spec.PageQuery) (*spec.ListResult[entity.SalesLine], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (entity.SalesLine, error)
	Insert(context.Context, *entity.SalesLine) error
}

type LeadStore interface {
	List(context.Context, spec.AccessScope, spec.SalesQuery) (*spec.ListResult[entity.SalesLead], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*spec.LeadView, error)
	Insert(context.Context, spec.AccessScope, *entity.SalesLead) error
	UpdateVersion(context.Context, spec.AccessScope, entity.SalesLead, string, string) error
}

type OpportunityStore interface {
	List(context.Context, spec.AccessScope, spec.SalesQuery) (*spec.ListResult[entity.Opportunity], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*spec.OpportunityView, error)
	Insert(context.Context, spec.AccessScope, *entity.Opportunity, *entity.SalesLead) (uuid.UUID, error)
	UpdateVersion(context.Context, spec.AccessScope, entity.Opportunity, string, string) error
}

type CustomerStore interface {
	List(context.Context, spec.AccessScope, spec.SalesQuery) (*spec.ListResult[entity.Customer], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*spec.CustomerView, error)
	Insert(context.Context, spec.AccessScope, *entity.Customer, *entity.CustomerLine) error
	UpdateVersion(context.Context, spec.AccessScope, entity.Customer, *entity.CustomerLine, string, string) error
}

type SalesMemberStore interface {
	SetMember(context.Context, spec.AccessScope, uuid.UUID, spec.CollaborationInput) error
}

type ActivityStore interface {
	List(context.Context, spec.AccessScope, spec.SalesQuery) (*spec.ListResult[spec.ActivityView], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*spec.ActivityView, error)
	Insert(context.Context, spec.AccessScope, *entity.Activity, []uuid.UUID, *uuid.UUID) error
}

type AttachmentStore interface {
	Insert(context.Context, spec.AccessScope, *entity.SalesAttachment) error
	Get(context.Context, spec.AccessScope, uuid.UUID) (entity.SalesAttachment, error)
	DeleteExpired(context.Context, time.Time) error
}

type SalesTaskStore interface {
	List(context.Context, spec.AccessScope, spec.SalesQuery) (*spec.ListResult[entity.SalesTask], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*spec.SalesTaskView, error)
	Insert(context.Context, spec.AccessScope, *entity.SalesTask) error
	UpdateVersion(context.Context, spec.AccessScope, entity.SalesTask, string, string) error
}

type WorkbenchStore interface {
	Counts(context.Context, spec.AccessScope, time.Time, time.Time, time.Time) (spec.WorkbenchView, error)
	GetSetting(context.Context, uuid.UUID) (entity.ReminderSetting, error)
	SaveSetting(context.Context, *entity.ReminderSetting) error
}

type NoticeStore interface {
	List(context.Context, spec.AccessScope, spec.PageQuery) (*spec.ListResult[entity.SalesNotice], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (entity.SalesNotice, error)
	SetRead(context.Context, spec.AccessScope, uuid.UUID) error
}

type ReminderStore interface {
	Owners(context.Context, time.Time) ([]uuid.UUID, error)
	InsertDue(context.Context, spec.AccessScope, time.Time, string, time.Time) (int64, error)
}
