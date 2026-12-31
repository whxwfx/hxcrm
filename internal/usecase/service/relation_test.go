package service

import (
	"context"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

type relationPolicy struct {
	user      uuid.UUID
	directory spec.PolicyView
}

func (p relationPolicy) GetSession(context.Context, string, spec.ClientMeta) (spec.SessionView, error) {
	return spec.SessionView{UserID: p.user, Active: true}, nil
}
func (p relationPolicy) GetPolicy(_ context.Context, q spec.PolicyQuery) (spec.PolicyView, error) {
	if q.UserID == p.user && q.Action == "read" {
		if q.Object == "crm.relationship" && slices.Contains(q.Fields, "evidence") && slices.Contains(q.Fields, "history") {
			return spec.PolicyView{Allowed: true, Scopes: []string{"all"}}, nil
		}
		if q.Object == "crm.directory" && slices.Equal(q.Fields, []string{"id", "name"}) {
			return p.directory, nil
		}
	}
	return spec.PolicyView{}, nil
}

func TestRelationRequiresDirectoryRead(t *testing.T) {
	for _, policy := range []spec.PolicyView{{}, {Allowed: true}, {Allowed: true, Scopes: []string{"org"}}, {Allowed: true, Scopes: []string{"self"}}} {
		p := relationPolicy{user: uuid.New(), directory: policy}
		a, err := NewAccess(p, p).Authorize(t.Context(), "token", spec.ClientMeta{}, "crm.relationship", "read")
		if slices.Contains(policy.Scopes, "self") {
			if err != nil || !a.All || a.Directory == nil || !a.Directory.Self || a.Directory.All || a.Directory.ActorID != p.user {
				t.Fatal(a, err)
			}
		} else if ecode.CodeOf(err) != ecode.ErrCodeForbidden {
			t.Fatalf("missing directory grant passed: %+v %v", policy, err)
		}
	}
}

type sampleGraph struct {
	edges    []spec.GraphEdgeView
	expanded map[spec.NodeRef]int
}

func (g sampleGraph) Nodes(_ context.Context, _ spec.AccessScope, refs []spec.NodeRef) ([]spec.GraphNodeView, error) {
	out := make([]spec.GraphNodeView, len(refs))
	for i, n := range refs {
		out[i].NodeRef = n
	}
	return out, nil
}
func (g sampleGraph) Adjacent(_ context.Context, _ spec.AccessScope, _ spec.RelationFilter, frontier []spec.NodeRef, seen []uuid.UUID, limit int) ([]spec.GraphEdgeView, error) {
	for _, n := range frontier {
		g.expanded[n]++
	}
	var edges []spec.GraphEdgeView
	for _, edge := range g.edges {
		r := edge.Relation
		if slices.Contains(seen, r.ID) {
			continue
		}
		if slices.Contains(frontier, spec.NodeRef{Type: r.FromType, ID: r.FromID}) || slices.Contains(frontier, spec.NodeRef{Type: r.ToType, ID: r.ToID}) {
			edges = append(edges, edge)
			if len(edges) == limit {
				break
			}
		}
	}
	return edges, nil
}

func TestRelationShortestPathAndCycle(t *testing.T) {
	g := sampleGraph{expanded: map[spec.NodeRef]int{}}
	node := func() spec.NodeRef { return spec.NodeRef{Type: "business", ID: uuid.New()} }
	a, b, c, d := node(), node(), node(), node()
	connect := func(from, to spec.NodeRef) uuid.UUID {
		id := uuid.New()
		g.edges = append(g.edges, spec.GraphEdgeView{Relation: entity.Relation{ID: id, FromType: from.Type, FromID: from.ID, ToType: to.Type, ToID: to.ID, Kind: "equity"}})
		return id
	}
	connect(a, b)
	connect(b, c)
	first := connect(c, a)
	second := connect(c, d)
	q := spec.PathQuery{From: a, To: d, Depth: 3, NodeLimit: 100}
	out, err := NewPathLookup(g).Explore(t.Context(), spec.AccessScope{}, q)
	if err != nil || len(out.Nodes) != 4 || len(out.Edges) != 4 || !slices.Equal(out.Path, []uuid.UUID{first, second}) || out.Truncated {
		t.Fatal(out, err)
	}
	for n, count := range g.expanded {
		if count != 1 {
			t.Errorf("expanded %v %d times", n, count)
		}
	}
	for range 300 {
		connect(a, b)
	}
	out, err = NewPathLookup(g).Explore(t.Context(), spec.AccessScope{}, q)
	if err != nil || !out.Truncated || len(out.Edges) != 300 || len(out.Path) != 0 {
		t.Fatal("edge cap", err)
	}
}
