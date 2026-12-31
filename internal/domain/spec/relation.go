package spec

import (
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
)

type NodeRef struct {
	Type string
	ID   uuid.UUID
}
type EvidenceInput struct {
	Source, Basis string
	Confidence    int
	Inferred      bool
	DiscoveredAt  time.Time
}
type RelationInput struct {
	From, To                 NodeRef
	Kind, ParticipationScope string
	RatioBPS                 *int
	StartDate                time.Time
	EndDate                  *time.Time
	Evidence                 EvidenceInput
}
type RelationReviewInput struct {
	Version, ProofVersion int64
	Decision, Note        string
}
type RelationFilter struct {
	On, AsOf, DiscoveredBy *time.Time
}
type RelationQuery struct {
	PageQuery
	RelationFilter
	Node        NodeRef
	Kind, State string
}
type RelationView struct {
	Relation entity.Relation
	Changes  []entity.RelationChange
}
type PathQuery struct {
	RelationFilter
	From, To         NodeRef
	Depth, NodeLimit int
}
type GraphNodeView struct {
	NodeRef
	Name string
}
type GraphEdgeView struct {
	Relation entity.Relation
	Proof    entity.RelationChange
}
type PathView struct {
	Nodes                       []GraphNodeView
	Edges                       []GraphEdgeView
	Path                        []uuid.UUID
	CommonShareholders          []NodeRef
	Depth, NodeLimit, EdgeLimit int
	Truncated                   bool
}
