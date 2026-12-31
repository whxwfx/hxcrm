package response

import (
	"time"

	"github.com/google/uuid"
)

type Brand struct {
	ID        uuid.UUID `json:"id"`
	OrgID     uuid.UUID `json:"orgID"`
	OwnerID   uuid.UUID `json:"ownerID"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
}
type NodeRef struct {
	Type string    `json:"type"`
	ID   uuid.UUID `json:"id"`
}
type RelationState struct {
	Version      int64   `json:"version"`
	State        string  `json:"state"`
	EndDate      *string `json:"endDate" format:"date"`
	ProofVersion *int64  `json:"proofVersion"`
}
type Relation struct {
	ID                 uuid.UUID `json:"id"`
	OrgID              uuid.UUID `json:"orgID"`
	OwnerID            uuid.UUID `json:"ownerID"`
	From               NodeRef   `json:"from"`
	To                 NodeRef   `json:"to"`
	Kind               string    `json:"kind"`
	RatioBPS           *int      `json:"ratioBPS"`
	ParticipationScope string    `json:"participationScope"`
	StartDate          string    `json:"startDate" format:"date"`
	DiscoveredAt       time.Time `json:"discoveredAt"`
	CreatedAt          time.Time `json:"createdAt"`
	RelationState
}
type RelationEvidence struct {
	Source       string    `json:"source"`
	Basis        string    `json:"basis"`
	Confidence   int       `json:"confidence"`
	Inferred     bool      `json:"inferred"`
	DiscoveredAt time.Time `json:"discoveredAt"`
}
type RelationChange struct {
	RelationState
	Action    string            `json:"action"`
	Note      string            `json:"note"`
	Evidence  *RelationEvidence `json:"evidence,omitempty"`
	ActorID   uuid.UUID         `json:"actorID"`
	RequestID string            `json:"requestID"`
	CreatedAt time.Time         `json:"createdAt"`
}
type RelationView struct {
	Relation Relation         `json:"relation"`
	Changes  []RelationChange `json:"changes"`
}
type GraphNode struct {
	NodeRef
	Name string `json:"name"`
}
type GraphEdge struct {
	Relation Relation         `json:"relation"`
	Proof    RelationEvidence `json:"proof"`
}
type PathView struct {
	Nodes              []GraphNode `json:"nodes"`
	Edges              []GraphEdge `json:"edges"`
	Path               []uuid.UUID `json:"path"`
	CommonShareholders []NodeRef   `json:"commonShareholders"`
	Depth              int         `json:"depth"`
	NodeLimit          int         `json:"nodeLimit"`
	EdgeLimit          int         `json:"edgeLimit"`
	Truncated          bool        `json:"truncated"`
}
