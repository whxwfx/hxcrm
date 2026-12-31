package authorized

import (
	"time"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/request"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func evidenceInput(v request.RelationEvidence) spec.EvidenceInput {
	return spec.EvidenceInput{Source: v.Source, Basis: v.Basis, Confidence: *v.Confidence, Inferred: *v.Inferred, DiscoveredAt: v.DiscoveredAt}
}
func toBrand(b entity.Brand) response.Brand {
	return response.Brand{ID: b.ID, OrgID: b.OrgID, OwnerID: b.OwnerID, Name: b.Name, CreatedAt: b.CreatedAt}
}
func toRelationState(s entity.RelationState) response.RelationState {
	return response.RelationState{Version: s.Version, State: s.State, EndDate: optionalDay(s.EndDate), ProofVersion: s.ProofVersion}
}
func toRelation(r entity.Relation) response.Relation {
	return response.Relation{ID: r.ID, OrgID: r.OrgID, OwnerID: r.OwnerID,
		From: response.NodeRef{Type: r.FromType, ID: r.FromID}, To: response.NodeRef{Type: r.ToType, ID: r.ToID},
		Kind: r.Kind, RatioBPS: r.RatioBPS, ParticipationScope: r.ParticipationScope, StartDate: r.StartDate.Format(time.DateOnly),
		DiscoveredAt: r.DiscoveredAt, CreatedAt: r.CreatedAt, RelationState: toRelationState(r.RelationState)}
}
func toRelationEvidence(c entity.RelationChange) response.RelationEvidence {
	return response.RelationEvidence{Source: c.Source, Basis: c.Basis, Confidence: c.Confidence, Inferred: c.Inferred, DiscoveredAt: *c.DiscoveredAt}
}
func toRelationChange(c entity.RelationChange) response.RelationChange {
	v := response.RelationChange{RelationState: toRelationState(c.RelationState), Action: c.Action, Note: c.Note, ActorID: c.ActorID, RequestID: c.RequestID, CreatedAt: c.CreatedAt}
	if c.DiscoveredAt != nil {
		e := toRelationEvidence(c)
		v.Evidence = &e
	}
	return v
}
func toPath(v *spec.PathView) response.PathView {
	return response.PathView{
		Nodes: project(v.Nodes, func(n spec.GraphNodeView) response.GraphNode {
			return response.GraphNode{NodeRef: response.NodeRef(n.NodeRef), Name: n.Name}
		}),
		Edges: project(v.Edges, func(e spec.GraphEdgeView) response.GraphEdge {
			return response.GraphEdge{Relation: toRelation(e.Relation), Proof: toRelationEvidence(e.Proof)}
		}),
		CommonShareholders: project(v.CommonShareholders, func(n spec.NodeRef) response.NodeRef { return response.NodeRef(n) }),
		Path:               v.Path, Depth: v.Depth, NodeLimit: v.NodeLimit, EdgeLimit: v.EdgeLimit, Truncated: v.Truncated}
}
