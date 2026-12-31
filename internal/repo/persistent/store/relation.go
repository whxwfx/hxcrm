package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

type BrandReaderStore struct{ db *gorm.DB }
type BrandWriterStore struct{ db *gorm.DB }
type RelationReaderStore struct{ db *gorm.DB }
type RelationWriterStore struct{ db *gorm.DB }
type GraphReaderStore struct{ db *gorm.DB }

func NewBrandReader(db *gorm.DB) *BrandReaderStore       { return &BrandReaderStore{db} }
func NewBrandWriter(db *gorm.DB) *BrandWriterStore       { return &BrandWriterStore{db} }
func NewRelationReader(db *gorm.DB) *RelationReaderStore { return &RelationReaderStore{db} }
func NewRelationWriter(db *gorm.DB) *RelationWriterStore { return &RelationWriterStore{db} }
func NewGraphReader(db *gorm.DB) *GraphReaderStore       { return &GraphReaderStore{db} }

func (s *BrandReaderStore) List(ctx context.Context, a spec.AccessScope, q spec.DirectoryQuery) (*spec.ListResult[entity.Brand], error) {
	db := visible[entity.Brand](s.db.WithContext(ctx), a)
	if q.Search != "" {
		db = db.Where("strpos(lower(name),lower(?))>0", q.Search)
	}
	return page[entity.Brand](db, q.PageQuery, "id")
}
func (s *BrandReaderStore) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (entity.Brand, error) {
	var v entity.Brand
	err := visible[entity.Brand](s.db.WithContext(ctx), a).Where("id=?", id).Take(&v).Error
	return v, directoryError(err)
}
func (s *BrandWriterStore) Insert(ctx context.Context, v *entity.Brand) error {
	return directoryError(s.db.WithContext(ctx).Create(v).Error)
}

func graphBounds(q *gorm.DB, a spec.AccessScope) *gorm.DB {
	for _, g := range a.GraphBounds {
		if g != nil {
			q = scoped(q, *g)
		}
	}
	return q
}

func graphNode(db *gorm.DB, a spec.AccessScope, kind string) *gorm.DB {
	var q *gorm.DB
	switch kind {
	case "brand":
		return graphBounds(visible[entity.Brand](db, a), a)
	case "business":
		q = businesses(db, a)
	case "person":
		q = visible[entity.Person](db, a)
	default:
		return db.Model(&entity.Business{}).Where("FALSE")
	}
	if a.Directory == nil {
		return q.Where("FALSE")
	}
	return graphBounds(scoped(q, *a.Directory), a)
}

// 先过滤两端再排序、计数和限量。隐藏的关系不能改变路径截断标志。
func relations(db *gorm.DB, a spec.AccessScope) *gorm.DB {
	q := graphBounds(visible[entity.Relation](db, a), a)
	for _, end := range []struct{ column, kind string }{
		{"from_business", "business"}, {"from_person", "person"}, {"to_business", "business"}, {"to_brand", "brand"},
	} {
		column := "crm_relations." + end.column
		node := graphNode(db, a, end.kind).Select("1").Where("id=" + column)
		q = q.Where("("+column+" IS NULL OR EXISTS (?))", node)
	}
	return q
}

func relationSnapshot(db *gorm.DB, a spec.AccessScope, f spec.RelationFilter) *gorm.DB {
	q := relations(db, a)
	if f.AsOf != nil || f.DiscoveredBy != nil {
		// 只对历史查询回放版本。当前查询直接使用主表，避免逐边加载整个证据链。
		versions := db.Model(&entity.RelationChange{}).Select("state,version,proof_version,end_date").
			Where("relation_id=crm_relations.id").Order("version DESC").Limit(1)
		if f.AsOf != nil {
			versions = versions.Where("created_at<=?", *f.AsOf)
		}
		if f.DiscoveredBy != nil {
			// 证据用发现时间，核实与结束用登记时间。只重放连续版本，不能越过当时未知的依据。
			later := db.Model(&entity.RelationChange{}).Select("version").Where("relation_id=crm_relations.id AND COALESCE(discovered_at,created_at)>?", *f.DiscoveredBy)
			versions = versions.Where("version < ALL (?)", later)
		}
		history := q.Joins("JOIN LATERAL (?) AS snapshot ON true", versions).
			Select("crm_relations.id,org_id,owner_id,from_type,from_id,to_type,to_id,kind,ratio_bps,participation_scope,start_date,discovered_at,created_at,snapshot.*")
		q = db.Model(&entity.Relation{}).Table("(?) AS crm_relations", history)
	}

	if f.On != nil {
		q = q.Where("start_date<=? AND (end_date IS NULL OR end_date>?)", *f.On, *f.On)
	}
	return q
}

func (s *RelationReaderStore) List(ctx context.Context, a spec.AccessScope, q spec.RelationQuery) (*spec.ListResult[entity.Relation], error) {
	db := relationSnapshot(s.db.WithContext(ctx), a, q.RelationFilter)
	if q.Kind != "" {
		db = db.Where("kind=?", q.Kind)
	}
	if q.State != "" {
		db = db.Where("state=?", q.State)
	}
	if q.Node.Type != "" {
		db = db.Where("((from_type=? AND from_id=?) OR (to_type=? AND to_id=?))", q.Node.Type, q.Node.ID, q.Node.Type, q.Node.ID)
	}
	return page[entity.Relation](db, q.PageQuery, "id")
}

func (s *RelationReaderStore) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID, f spec.RelationFilter) (*spec.RelationView, error) {
	db := s.db.WithContext(ctx)
	var v spec.RelationView
	if err := relationSnapshot(db, a, f).Where("id=?", id).Take(&v.Relation).Error; err != nil {
		return nil, directoryError(err)
	}
	err := db.Where("relation_id=? AND version<=?", id, v.Relation.Version).Order("version").Find(&v.Changes).Error
	return &v, directoryError(err)
}

func (s *RelationWriterStore) Insert(ctx context.Context, a spec.AccessScope, r *entity.Relation, c *entity.RelationChange) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 双向持股也按稳定顺序锁主体，与注销、回退和并发登记串行。
		nodes := []spec.NodeRef{{Type: r.FromType, ID: r.FromID}, {Type: r.ToType, ID: r.ToID}}
		if nodes[1].ID.String() < nodes[0].ID.String() {
			nodes[0], nodes[1] = nodes[1], nodes[0]
		}
		for _, ref := range nodes {
			q := graphNode(tx, a, ref.Type).Where("id=?", ref.ID)
			if ref.Type == "business" {
				q = q.Where("status='active'").Clauses(clause.Locking{Strength: "UPDATE"})
			}
			if r.OrgID != uuid.Nil {
				q = q.Where("org_id=?", r.OrgID)
			}
			var node entity.DirectoryRecord
			if err := q.Select("id,org_id").Take(&node).Error; err != nil {
				return err
			}
			r.OrgID = node.OrgID
		}
		same := tx.Model(&entity.Relation{}).Where("from_type=? AND from_id=? AND to_type=? AND to_id=? AND kind=? AND participation_scope=?", r.FromType, r.FromID, r.ToType, r.ToID, r.Kind, r.ParticipationScope).
			Where("state<>'rejected' AND (end_date IS NULL OR end_date>?)", r.StartDate)
		if err := insertPeriod(tx, same, r.EndDate, r); err != nil {
			return err
		}
		return tx.Create(c).Error
	}))
}

func appendRelationChange(tx *gorm.DB, c *entity.RelationChange) error {
	result := tx.Model(&entity.Relation{}).Where("id=? AND version=?", c.RelationID, c.Version-1).
		Select("version", "state", "end_date", "proof_version").Updates(&c.RelationState)
	if err := changed(result); err != nil {
		return err
	}
	return tx.Create(c).Error
}

func (s *RelationWriterStore) AppendVersion(ctx context.Context, a spec.AccessScope, c *entity.RelationChange) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var r entity.Relation
		if err := relations(tx, a).Where("id=?", c.RelationID).Clauses(clause.Locking{Strength: "UPDATE"}).Take(&r).Error; err != nil {
			return err
		}
		if r.Version != c.Version-1 {
			return conflict()
		}
		return appendRelationChange(tx, c)
	}))
}

func closeBusinessRelations(tx *gorm.DB, a spec.AccessScope, id uuid.UUID, day time.Time) error {
	var rows []entity.Relation
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("((from_type='business' AND from_id=?) OR (to_type='business' AND to_id=?))", id, id).
		Where("state<>'rejected' AND (end_date IS NULL OR end_date>?)", day).Order("id").Find(&rows).Error
	if err != nil {
		return err
	}
	for _, r := range rows {
		if !day.After(r.StartDate) {
			return conflict()
		}
		r.EndDate = &day
		r.Version++
		c := entity.RelationChange{RelationID: r.ID, RelationState: r.RelationState, Action: "cancel", Note: "主体注销", ActorID: a.ActorID, RequestID: a.RequestID}
		if err := appendRelationChange(tx, &c); err != nil {
			return err
		}
	}
	return nil
}
