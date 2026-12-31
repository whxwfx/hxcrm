package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

type BrandLookup struct{ reader repo.BrandReader }
type BrandEditor struct{ writer repo.BrandWriter }
type RelationLookup struct{ reader repo.RelationReader }
type RelationEditor struct {
	reader repo.RelationReader
	writer repo.RelationWriter
}
type RelationReview struct {
	reader repo.RelationReader
	writer repo.RelationWriter
}

func NewBrandLookup(r repo.BrandReader) *BrandLookup          { return &BrandLookup{r} }
func NewBrandEditor(w repo.BrandWriter) *BrandEditor          { return &BrandEditor{w} }
func NewRelationLookup(r repo.RelationReader) *RelationLookup { return &RelationLookup{r} }
func NewRelationEditor(r repo.RelationReader, w repo.RelationWriter) *RelationEditor {
	return &RelationEditor{r, w}
}
func NewRelationReview(r repo.RelationReader, w repo.RelationWriter) *RelationReview {
	return &RelationReview{r, w}
}

func (s *BrandLookup) List(ctx context.Context, a spec.AccessScope, q spec.DirectoryQuery) (*spec.Result[entity.Brand], error) {
	q.Search = strings.TrimSpace(q.Search)
	if !validText(q.Search, 200) {
		return nil, invalid()
	}
	items, err := s.reader.List(ctx, a, q)
	return spec.Paginate(items, &q.PageQuery), ecode.Wrap("ListBrands", "", err)
}

func (s *BrandLookup) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (entity.Brand, error) {
	v, err := s.reader.Get(ctx, a, id)
	return v, ecode.Wrap("GetBrand", "", err)
}

func (s *BrandEditor) Create(ctx context.Context, a spec.AccessScope, org uuid.UUID, name string) (uuid.UUID, error) {
	base, err := newRecord(a, org, name)
	if err != nil {
		return uuid.Nil, err
	}
	v := entity.Brand{DirectoryRecord: base, RequestID: a.RequestID}
	return v.ID, ecode.Wrap("CreateBrand", "", s.writer.Insert(ctx, &v))
}

func validNode(n spec.NodeRef) bool {
	return n.ID != uuid.Nil && (n.Type == "business" || n.Type == "person" || n.Type == "brand")
}
func relationTarget(kind string) string {
	switch kind {
	case "holder", "operator", "franchise", "license":
		return "brand"
	case "equity", "control", "association":
		return "business"
	}
	return ""
}

func (s *RelationLookup) List(ctx context.Context, a spec.AccessScope, q spec.RelationQuery) (*spec.Result[entity.Relation], error) {
	if q.Node != (spec.NodeRef{}) && !validNode(q.Node) || q.Kind != "" && relationTarget(q.Kind) == "" {
		return nil, invalid()
	}
	switch q.State {
	case "", "pending", "verified", "rejected":
	default:
		return nil, invalid()
	}
	items, err := s.reader.List(ctx, a, q)
	return spec.Paginate(items, &q.PageQuery), ecode.Wrap("ListRelations", "", err)
}
func (s *RelationLookup) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID, f spec.RelationFilter) (*spec.RelationView, error) {
	v, err := s.reader.Get(ctx, a, id, f)
	return v, ecode.Wrap("GetRelation", "", err)
}

func attachEvidence(c *entity.RelationChange, in spec.EvidenceInput) error {
	if !required(in.Source, 200) || !required(in.Basis, 1000) || in.DiscoveredAt.IsZero() || in.DiscoveredAt.After(time.Now()) || in.Confidence < 0 || in.Confidence > 100 {
		return invalid()
	}
	c.Source, c.Basis = strings.TrimSpace(in.Source), strings.TrimSpace(in.Basis)
	c.Confidence, c.Inferred, c.DiscoveredAt = in.Confidence, in.Inferred, &in.DiscoveredAt
	return nil
}

func (s *RelationEditor) Create(ctx context.Context, a spec.AccessScope, in spec.RelationInput) (uuid.UUID, error) {
	in.ParticipationScope = strings.TrimSpace(in.ParticipationScope)
	if !validNode(in.From) || !validNode(in.To) || in.From == in.To || in.From.Type == "brand" || relationTarget(in.Kind) != in.To.Type ||
		in.StartDate.IsZero() || in.EndDate != nil && !in.EndDate.After(in.StartDate) || !validText(in.ParticipationScope, 200) {
		return uuid.Nil, invalid()
	}
	if in.To.Type == "brand" && in.From.Type != "business" || in.To.Type != "brand" && in.ParticipationScope != "" {
		return uuid.Nil, invalid()
	}
	if in.RatioBPS != nil && (in.Kind != "equity" || *in.RatioBPS <= 0 || *in.RatioBPS > 10000) {
		return uuid.Nil, invalid()
	}
	r := entity.Relation{ID: uuid.New(), OwnerID: a.ActorID, FromType: in.From.Type, FromID: in.From.ID, ToType: in.To.Type, ToID: in.To.ID,
		Kind: in.Kind, RatioBPS: in.RatioBPS, ParticipationScope: in.ParticipationScope, StartDate: in.StartDate, DiscoveredAt: in.Evidence.DiscoveredAt,
		RelationState: entity.RelationState{State: "pending", Version: 1, EndDate: in.EndDate}}
	c := entity.RelationChange{RelationID: r.ID, RelationState: r.RelationState, Action: "register", ActorID: a.ActorID, RequestID: a.RequestID}
	if err := attachEvidence(&c, in.Evidence); err != nil {
		return uuid.Nil, err
	}
	return r.ID, ecode.Wrap("CreateRelation", "", s.writer.Insert(ctx, a, &r, &c))
}

func nextChange(ctx context.Context, reader repo.RelationReader, a spec.AccessScope, id uuid.UUID, version int64, action string) (*entity.RelationChange, []entity.RelationChange, error) {
	if version < 1 {
		return nil, nil, invalid()
	}
	v, err := reader.Get(ctx, a, id, spec.RelationFilter{})
	if err != nil {
		return nil, nil, ecode.Wrap("ReadRelation", "", err)
	}
	if v.Relation.Version != version || v.Relation.State == "rejected" {
		return nil, nil, stale()
	}
	c := &entity.RelationChange{RelationID: id, RelationState: v.Relation.RelationState, ActorID: a.ActorID, RequestID: a.RequestID, Action: action}
	c.Version++
	return c, v.Changes, nil
}
func (s *RelationEditor) AddEvidence(ctx context.Context, a spec.AccessScope, id uuid.UUID, version int64, in spec.EvidenceInput) error {
	c, _, err := nextChange(ctx, s.reader, a, id, version, "evidence")
	if err != nil {
		return err
	}
	if err := attachEvidence(c, in); err != nil {
		return err
	}
	return ecode.Wrap("AddEvidence", "", s.writer.AppendVersion(ctx, a, c))
}

func (s *RelationEditor) End(ctx context.Context, a spec.AccessScope, id uuid.UUID, version int64, end time.Time, note string) error {
	if !required(note, 500) || version < 1 || end.IsZero() {
		return invalid()
	}
	v, err := s.reader.Get(ctx, a, id, spec.RelationFilter{})
	if err != nil {
		return ecode.Wrap("EndRelation", "", err)
	}
	r := v.Relation
	if r.Version != version || r.State == "rejected" || r.EndDate != nil && !end.Before(*r.EndDate) {
		return stale()
	}
	if !end.After(r.StartDate) {
		return invalid()
	}
	r.EndDate = &end
	r.Version++
	c := entity.RelationChange{RelationID: id, Action: "end", Note: note, RelationState: r.RelationState, ActorID: a.ActorID, RequestID: a.RequestID}
	return ecode.Wrap("EndRelation", "", s.writer.AppendVersion(ctx, a, &c))
}

func (s *RelationReview) Review(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.RelationReviewInput) error {
	if !required(in.Note, 500) || (in.Decision != "verify" && in.Decision != "reject") {
		return invalid()
	}
	c, history, err := nextChange(ctx, s.reader, a, id, in.Version, in.Decision)
	if err != nil {
		return err
	}
	c.Note = in.Note
	switch in.Decision {
	case "verify":
		// 只能引用本条事实的直接证据。控制关系不能借用持股证据或推断。
		var direct bool
		for _, v := range history {
			if v.Version == in.ProofVersion && v.DiscoveredAt != nil && !v.Inferred {
				direct = true
				break
			}
		}
		if !direct {
			return invalid()
		}
		if c.ProofVersion != nil && *c.ProofVersion == in.ProofVersion {
			return stale()
		}
		c.State, c.ProofVersion = "verified", &in.ProofVersion
	case "reject":
		if in.ProofVersion != 0 {
			return invalid()
		}
		c.State, c.ProofVersion = "rejected", nil
	}
	return ecode.Wrap("ReviewRelation", "", s.writer.AppendVersion(ctx, a, c))
}
