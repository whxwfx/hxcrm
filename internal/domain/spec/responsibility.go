package spec

import "github.com/google/uuid"

type ResponsibilityQuery struct {
	PageQuery
	OwnerID *uuid.UUID
	Status  string
}

type RegisterResponsibilityInput struct {
	ResourceType string
	ResourceID   uuid.UUID
	OrgID        uuid.UUID
	OwnerID      uuid.UUID
}

type TransferInput struct {
	ID      uuid.UUID
	Version int64
	OrgID   uuid.UUID
	OwnerID uuid.UUID
}
