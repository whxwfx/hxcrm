package repo

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

type PersonReader interface {
	List(context.Context, spec.AccessScope, spec.DirectoryQuery) (*spec.ListResult[entity.Person], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*spec.PersonView, error)
}

type PersonWriter interface {
	Insert(context.Context, *entity.Person) error
	InsertAffiliation(context.Context, spec.AccessScope, *entity.Affiliation) error
	SetAffiliationEnd(context.Context, spec.AccessScope, uuid.UUID, time.Time) error
	InsertRole(context.Context, spec.AccessScope, *entity.DecisionRole) error
}

type ContactReader interface {
	List(context.Context, spec.AccessScope, spec.ContactQuery) ([]entity.Contact, error)
}

type ContactWriter interface {
	Insert(context.Context, spec.AccessScope, *entity.Contact) error
	UpdatePreference(context.Context, spec.AccessScope, uuid.UUID, spec.PreferenceInput) error
}
