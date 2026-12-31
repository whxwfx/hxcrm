package repo

import (
	"context"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

type BrandReader interface {
	List(context.Context, spec.AccessScope, spec.DirectoryQuery) (*spec.ListResult[entity.Brand], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (entity.Brand, error)
}
type BrandWriter interface {
	Insert(context.Context, *entity.Brand) error
}
type RelationReader interface {
	List(context.Context, spec.AccessScope, spec.RelationQuery) (*spec.ListResult[entity.Relation], error)
	Get(context.Context, spec.AccessScope, uuid.UUID, spec.RelationFilter) (*spec.RelationView, error)
}
type RelationWriter interface {
	Insert(context.Context, spec.AccessScope, *entity.Relation, *entity.RelationChange) error
	AppendVersion(context.Context, spec.AccessScope, *entity.RelationChange) error
}
type GraphReader interface {
	Nodes(context.Context, spec.AccessScope, []spec.NodeRef) ([]spec.GraphNodeView, error)
	Adjacent(context.Context, spec.AccessScope, spec.RelationFilter, []spec.NodeRef, []uuid.UUID, int) ([]spec.GraphEdgeView, error)
}
