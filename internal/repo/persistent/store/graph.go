package store

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func groupNodes(refs []spec.NodeRef) map[string][]uuid.UUID {
	groups := map[string][]uuid.UUID{}
	for _, v := range refs {
		groups[v.Type] = append(groups[v.Type], v.ID)
	}
	return groups
}

func (s *GraphReaderStore) Nodes(ctx context.Context, a spec.AccessScope, refs []spec.NodeRef) ([]spec.GraphNodeView, error) {
	db := s.db.WithContext(ctx)
	groups := groupNodes(refs)
	var nodes []spec.GraphNodeView
	for _, kind := range []string{"business", "person", "brand"} {
		ids := groups[kind]
		if len(ids) == 0 {
			continue
		}
		var rows []entity.DirectoryRecord
		if err := graphNode(db, a, kind).Where("id IN ?", ids).Select("id,name").Order("id").Find(&rows).Error; err != nil {
			return nil, directoryError(err)
		}
		for _, n := range rows {
			nodes = append(nodes, spec.GraphNodeView{NodeRef: spec.NodeRef{Type: kind, ID: n.ID}, Name: n.Name})
		}
	}
	if len(refs) != len(nodes) {
		return nil, directoryError(gorm.ErrRecordNotFound)
	}
	return nodes, nil
}

func (s *GraphReaderStore) Adjacent(ctx context.Context, a spec.AccessScope, f spec.RelationFilter, frontier []spec.NodeRef, seen []uuid.UUID, limit int) ([]spec.GraphEdgeView, error) {
	db := s.db.WithContext(ctx)
	neighbors := db.Where("FALSE")
	for kind, ids := range groupNodes(frontier) {
		neighbors = neighbors.Or("(from_type=? AND from_id IN ?)", kind, ids).Or("(to_type=? AND to_id IN ?)", kind, ids)
	}
	q := relationSnapshot(db, a, f).Where("state='verified'").Where(neighbors)
	if len(seen) > 0 {
		q = q.Where("id NOT IN ?", seen)
	}
	var edges []entity.Relation
	if err := q.Order("id").Limit(limit).Find(&edges).Error; err != nil {
		return nil, directoryError(err)
	}
	if len(edges) == 0 {
		return nil, nil
	}
	keys := make([][]any, 0, len(edges))
	for _, r := range edges {
		if r.ProofVersion == nil {
			return nil, conflict()
		}
		keys = append(keys, []any{r.ID, *r.ProofVersion})
	}
	var proofs []entity.RelationChange
	if err := db.Where("(relation_id,version) IN ?", keys).Find(&proofs).Error; err != nil {
		return nil, directoryError(err)
	}
	byID := map[uuid.UUID]entity.RelationChange{}
	for _, proof := range proofs {
		byID[proof.RelationID] = proof
	}
	result := make([]spec.GraphEdgeView, 0, len(edges))
	for _, r := range edges {
		proof, ok := byID[r.ID]
		if !ok || proof.DiscoveredAt == nil || proof.Inferred {
			return nil, conflict()
		}
		result = append(result, spec.GraphEdgeView{Relation: r, Proof: proof})
	}
	return result, nil
}
