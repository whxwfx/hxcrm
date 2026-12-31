package request

import (
	"time"

	"github.com/google/uuid"
)

type IntelSourceInput struct {
	OrgID     uuid.UUID  `json:"orgID" binding:"required"`
	Name      string     `json:"name" binding:"required"`
	Host      string     `json:"host" binding:"required"`
	Kind      string     `json:"kind" binding:"required" enums:"official,reference"`
	License   string     `json:"license" binding:"required"`
	ExpiresAt *time.Time `json:"expiresAt" format:"date-time"`
}

type IntelSubscriptionInput struct {
	OrgID    uuid.UUID  `json:"orgID" binding:"required"`
	LineID   uuid.UUID  `json:"lineID" binding:"required"`
	SourceID *uuid.UUID `json:"sourceID"`
	Region   string     `json:"region" binding:"required"`
	Industry string     `json:"industry" binding:"required"`
	Keywords []string   `json:"keywords" binding:"required"`
}

type IntelArticleInput struct {
	SourceID    uuid.UUID  `json:"sourceID" binding:"required"`
	ExternalID  string     `json:"externalID" binding:"required"`
	Issuer      string     `json:"issuer" binding:"required"`
	DocumentNo  string     `json:"documentNo" binding:"required"`
	Link        string     `json:"link" binding:"required"`
	Title       string     `json:"title" binding:"required"`
	Body        string     `json:"body" binding:"required"`
	Kind        string     `json:"kind" binding:"required" enums:"formal,consultation"`
	Original    *bool      `json:"original" binding:"required"`
	Revision    int64      `json:"revision" binding:"required"`
	LineID      uuid.UUID  `json:"lineID" binding:"required"`
	Region      string     `json:"region" binding:"required"`
	Keywords    []string   `json:"keywords" binding:"required"`
	PublishedAt time.Time  `json:"publishedAt" binding:"required" format:"date-time"`
	EffectiveAt *time.Time `json:"effectiveAt" format:"date-time"`
}

type IntelTargetInput struct {
	OpportunityID      uuid.UUID `json:"opportunityID" binding:"required"`
	OpportunityVersion int64     `json:"opportunityVersion" binding:"required"`
	AssignmentVersion  int64     `json:"assignmentVersion" binding:"required"`
	BusinessVersion    int64     `json:"businessVersion" binding:"required"`
}

type IntelDecisionInput struct {
	Version int64              `json:"version" binding:"required"`
	Action  string             `json:"action" binding:"required" enums:"publish,reject,withdraw"`
	Note    string             `json:"note" binding:"required"`
	Targets []IntelTargetInput `json:"targets"`
}
