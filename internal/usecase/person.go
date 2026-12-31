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

type PersonLookup interface {
	List(context.Context, spec.AccessScope, spec.DirectoryQuery) (*spec.Result[entity.Person], error)
	Get(context.Context, spec.AccessScope, uuid.UUID, *time.Time) (*spec.PersonView, error)
}

func NewPersonLookup(reader repo.PersonReader) PersonLookup { return service.NewPersonLookup(reader) }

type PersonEditor interface {
	Create(context.Context, spec.AccessScope, entity.Person) (uuid.UUID, error)
	Join(context.Context, spec.AccessScope, entity.Affiliation) (uuid.UUID, error)
	Leave(context.Context, spec.AccessScope, uuid.UUID, time.Time) error
	AssignRole(context.Context, spec.AccessScope, entity.DecisionRole) (uuid.UUID, error)
}

func NewPersonEditor(writer repo.PersonWriter) PersonEditor { return service.NewPersonEditor(writer) }

type ContactLookup interface {
	List(context.Context, spec.AccessScope, spec.ContactQuery) ([]entity.Contact, error)
}

func NewContactLookup(reader repo.ContactReader) ContactLookup {
	return service.NewContactLookup(reader)
}

type ContactEditor interface {
	Create(context.Context, spec.AccessScope, entity.Contact) (uuid.UUID, error)
	Preference(context.Context, spec.AccessScope, uuid.UUID, spec.PreferenceInput) error
}

func NewContactEditor(writer repo.ContactWriter) ContactEditor {
	return service.NewContactEditor(writer)
}
