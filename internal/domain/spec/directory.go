package spec

import (
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
)

type DirectoryQuery struct {
	PageQuery
	Search string
}

type BusinessInput struct {
	OrgID                                uuid.UUID
	Code, Name, Address, Phone, Evidence string
}

type BusinessEditInput struct {
	Version              int64
	Name, Address, Phone *string
	Evidence             string
	Cancel               bool
}

type BusinessView struct {
	Business       entity.Business
	Revisions      []entity.BusinessRevision
	Qualifications []entity.Qualification
	Operations     []entity.Operation
	Affiliations   []entity.Affiliation
	Roles          []entity.DecisionRole
}

type LocationView struct {
	Location   entity.Location
	Operations []entity.Operation
}

type PersonView struct {
	Person       entity.Person
	Affiliations []entity.Affiliation
	Roles        []entity.DecisionRole
}

type PreferenceInput struct {
	Version            int64
	Preferred, Refused bool
}

type ContactQuery struct {
	PersonID      uuid.UUID
	Purpose       string
	AffiliationID *uuid.UUID
	At            time.Time
}
