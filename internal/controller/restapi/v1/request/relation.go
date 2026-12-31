package request

import (
	"time"

	"github.com/google/uuid"
)

type Brand struct {
	OrgID uuid.UUID `json:"orgID" binding:"required"`
	Name  string    `json:"name" binding:"required"`
}
type NodeRef struct {
	Type string    `json:"type" binding:"required" enums:"business,person,brand"`
	ID   uuid.UUID `json:"id" binding:"required"`
}
type RelationEvidence struct {
	Source       string    `json:"source" binding:"required"`
	Basis        string    `json:"basis" binding:"required"`
	Confidence   *int      `json:"confidence" binding:"required" minimum:"0" maximum:"100"`
	Inferred     *bool     `json:"inferred" binding:"required"`
	DiscoveredAt time.Time `json:"discoveredAt" binding:"required"`
}
type CreateRelation struct {
	From               NodeRef          `json:"from" binding:"required"`
	To                 NodeRef          `json:"to" binding:"required"`
	Kind               string           `json:"kind" binding:"required" enums:"holder,operator,franchise,license,equity,control,association"`
	RatioBPS           *int             `json:"ratioBPS" minimum:"1" maximum:"10000"`
	ParticipationScope string           `json:"participationScope"`
	StartDate          string           `json:"startDate" binding:"required" format:"date"`
	EndDate            *string          `json:"endDate" format:"date"`
	Evidence           RelationEvidence `json:"evidence" binding:"required"`
}
type AddRelationEvidence struct {
	Version  int64            `json:"version" binding:"required"`
	Evidence RelationEvidence `json:"evidence" binding:"required"`
}
type ReviewRelation struct {
	Version      int64  `json:"version" binding:"required"`
	Decision     string `json:"decision" binding:"required" enums:"verify,reject"`
	ProofVersion int64  `json:"proofVersion"`
	Note         string `json:"note" binding:"required"`
}
type EndRelation struct {
	Version int64  `json:"version" binding:"required"`
	EndDate string `json:"endDate" binding:"required" format:"date"`
	Note    string `json:"note" binding:"required"`
}
