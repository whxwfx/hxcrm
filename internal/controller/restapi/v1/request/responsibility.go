package request

import "github.com/google/uuid"

type ResponsibilityQuery struct {
	OwnerID  string `form:"ownerID" binding:"omitempty,uuid"`
	Status   string `form:"status"`
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
}

type RegisterResponsibility struct {
	ResourceType string    `json:"resourceType" binding:"required" enums:"customer,opportunity,contract,task,cooperation"`
	ResourceID   uuid.UUID `json:"resourceID" binding:"required"`
	OrgID        uuid.UUID `json:"orgID" binding:"required"`
	OwnerID      uuid.UUID `json:"ownerID" binding:"required"`
}

type ReleaseInactive struct {
	OwnerID uuid.UUID `json:"ownerID" binding:"required"`
}

type Transfer struct {
	Version int64     `json:"version" binding:"required,min=1"`
	OrgID   uuid.UUID `json:"orgID" binding:"required"`
	OwnerID uuid.UUID `json:"ownerID" binding:"required"`
}

type Accept struct {
	Version int64 `json:"version" binding:"required,min=1"`
}
