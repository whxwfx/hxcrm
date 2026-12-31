package response

import (
	"time"

	"github.com/google/uuid"
)

type CurrentUser struct {
	DisplayName  string    `json:"displayName"`
	Application  string    `json:"application"`
	ClientID     string    `json:"clientID"`
	AuthzVersion int64     `json:"authzVersion"`
	Permissions  []string  `json:"permissions"`
	UserID       uuid.UUID `json:"userID"`
}

type ResponsibilityID struct {
	ID uuid.UUID `json:"id"`
}

type Released struct {
	Count int64 `json:"count"`
}

type Responsibility struct {
	ID           uuid.UUID  `json:"id"`
	ResourceType string     `json:"resourceType"`
	ResourceID   uuid.UUID  `json:"resourceID"`
	OrgID        uuid.UUID  `json:"orgID"`
	OwnerID      *uuid.UUID `json:"ownerID"`
	CreatedBy    uuid.UUID  `json:"createdBy"`
	Status       string     `json:"status"`
	Version      int64      `json:"version"`
}

type ResponsibilityChange struct {
	Version   int64      `json:"version"`
	Action    string     `json:"action"`
	OrgID     uuid.UUID  `json:"orgID"`
	OwnerID   *uuid.UUID `json:"ownerID"`
	ActorID   uuid.UUID  `json:"actorID"`
	RequestID string     `json:"requestID"`
	CreatedAt time.Time  `json:"createdAt"`
}
