package service

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

const (
	maxPathDepth  = 3
	maxGraphNodes = 100
	maxGraphEdges = 300
)

type PathLookup struct{ reader repo.GraphReader }

func NewPathLookup(r repo.GraphReader) *PathLookup { return &PathLookup{r} }

type predecessor struct {
	node spec.NodeRef
	edge uuid.UUID
}

// 双向查找引荐路径，但保留每条边的实际方向。每个节点只扩展一次。
func (s *PathLookup) Explore(ctx context.Context, a spec.AccessScope, q spec.PathQuery) (*spec.PathView, error) {
	if !validNode(q.From) || q.To != (spec.NodeRef{}) && (!validNode(q.To) || q.To == q.From) ||
		q.Depth < 1 || q.Depth > maxPathDepth || q.NodeLimit < 2 || q.NodeLimit > maxGraphNodes {
		return nil, invalid()
	}
	if q.On == nil {
		today := time.Now().UTC().Truncate(24 * time.Hour)
		q.On = &today
	}
	required := []spec.NodeRef{q.From}
	if q.To.Type != "" {
		required = append(required, q.To)
	}
	if _, err := s.reader.Nodes(ctx, a, required); err != nil {
		return nil, ecode.Wrap("PathEndpoints", "", err)
	}
	out := &spec.PathView{Path: []uuid.UUID{}, Depth: q.Depth, NodeLimit: q.NodeLimit, EdgeLimit: maxGraphEdges}
	visited := map[spec.NodeRef]predecessor{q.From: {}}
	nodes := []spec.NodeRef{q.From}
	frontier := nodes
	var seen []uuid.UUID
	for level := 0; level < q.Depth && len(frontier) > 0; level++ {
		edges, err := s.reader.Adjacent(ctx, a, q.RelationFilter, frontier, seen, maxGraphEdges-len(seen)+1)
		if err != nil {
			return nil, ecode.Wrap("ReadNeighbors", "", err)
		}
		var next []spec.NodeRef
		for _, edge := range edges {
			if len(seen) == maxGraphEdges {
				out.Truncated = true
				break
			}
			r := edge.Relation
			from, to := spec.NodeRef{Type: r.FromType, ID: r.FromID}, spec.NodeRef{Type: r.ToType, ID: r.ToID}
			if _, ok := visited[from]; !ok {
				from, to = to, from
			}
			if _, ok := visited[to]; !ok {
				if len(nodes) >= q.NodeLimit {
					out.Truncated = true
					break
				}
				visited[to] = predecessor{node: from, edge: r.ID}
				nodes = append(nodes, to)
				next = append(next, to)
			}
			seen = append(seen, r.ID)
			out.Edges = append(out.Edges, edge)
		}
		if out.Truncated {
			break
		}
		frontier = next
	}
	names, err := s.reader.Nodes(ctx, a, nodes)
	if err != nil {
		return nil, ecode.Wrap("PathNames", "", err)
	}
	out.Nodes = names
	if _, ok := visited[q.To]; ok {
		for n := q.To; n != q.From; n = visited[n].node {
			out.Path = append(out.Path, visited[n].edge)
		}
		slices.Reverse(out.Path)
		if q.From.Type == "business" && q.To.Type == "business" {
			out.CommonShareholders = commonShareholders(out.Edges, q.From.ID, q.To.ID)
		}
	}
	return out, nil
}

// 仅比较可见且已核实的直接出资。不能推导控制人或间接持股比例。
func commonShareholders(edges []spec.GraphEdgeView, left, right uuid.UUID) []spec.NodeRef {
	owners := map[spec.NodeRef]uint8{}
	var result []spec.NodeRef
	for _, edge := range edges {
		r := edge.Relation
		if r.Kind != "equity" {
			continue
		}
		owner := spec.NodeRef{Type: r.FromType, ID: r.FromID}
		if owners[owner] == 3 {
			continue
		}
		switch r.ToID {
		case left:
			owners[owner] |= 1
		case right:
			owners[owner] |= 2
		}
		if owners[owner] == 3 {
			result = append(result, owner)
		}
	}
	return result
}
