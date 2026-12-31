package service

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func invalid() error { return ecode.E("directory", ecode.ErrCodeInvalidRequest, "", nil) }

func denied() error { return ecode.E("directory", ecode.ErrCodeForbidden, "", nil) }

func stale() error { return ecode.E("directory", ecode.ErrCodeConflict, "", nil) }

func validText(v string, n int) bool {
	return utf8.ValidString(v) && utf8.RuneCountInString(v) <= n && !strings.ContainsRune(v, 0)
}

func required(v string, n int) bool { return strings.TrimSpace(v) != "" && validText(v, n) }

func newRecord(a spec.AccessScope, org uuid.UUID, name string) (entity.DirectoryRecord, error) {
	if org == uuid.Nil || !required(name, 200) {
		return entity.DirectoryRecord{}, invalid()
	}
	if !a.All && !slices.Contains(a.OrgIDs, org) {
		return entity.DirectoryRecord{}, denied()
	}
	return entity.DirectoryRecord{ID: uuid.New(), OrgID: org, OwnerID: a.ActorID, Name: strings.TrimSpace(name)}, nil
}

// 支持多种登记号。统一去首尾空白、转大写，缺码不以名称代替。
var registrationPattern = regexp.MustCompile("^[A-Z0-9][A-Z0-9-]{1,63}$")

func normalizeBusiness(in *spec.BusinessInput) bool {
	in.Code = strings.ToUpper(strings.TrimSpace(in.Code))
	in.Name = strings.TrimSpace(in.Name)
	in.Address = strings.TrimSpace(in.Address)
	in.Phone = strings.TrimSpace(in.Phone)
	return (in.Code == "" || registrationPattern.MatchString(in.Code)) && required(in.Name, 200) && validText(in.Address, 500) && validText(in.Phone, 64)
}

func revision(b entity.Business, a spec.AccessScope, evidence string) entity.BusinessRevision {
	return entity.BusinessRevision{BusinessID: b.ID, Version: b.Version, Name: b.Name, Phone: b.Phone, Address: b.Address, Status: b.Status, ActorID: a.ActorID, RequestID: a.RequestID, Evidence: evidence}
}

func (s *BusinessLookup) List(ctx context.Context, a spec.AccessScope, q spec.DirectoryQuery) (*spec.Result[entity.Business], error) {
	q.Search = strings.TrimSpace(q.Search)
	if !validText(q.Search, 200) {
		return nil, invalid()
	}
	list, err := s.reader.List(ctx, a, q)
	return spec.Paginate(list, &q.PageQuery), ecode.Wrap("ListBusiness", "", err)
}

func (s *BusinessLookup) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID, on *time.Time) (*spec.BusinessView, error) {
	v, err := s.reader.Get(ctx, a, id)
	if err == nil && on != nil {
		v.Qualifications = slices.DeleteFunc(v.Qualifications, func(q entity.Qualification) bool {
			return q.ValidFrom.After(*on) || q.ValidUntil != nil && q.ValidUntil.Before(*on)
		})
		v.Operations = slices.DeleteFunc(v.Operations, func(op entity.Operation) bool { return !effective(op.Period, *on) })
		v.Affiliations, v.Roles = effectiveLinks(v.Affiliations, v.Roles, *on)
	}
	return v, ecode.Wrap("GetBusiness", "", err)
}

func (s *BusinessEditor) Create(ctx context.Context, a spec.AccessScope, in spec.BusinessInput) (uuid.UUID, error) {
	if !normalizeBusiness(&in) || !required(in.Evidence, 500) {
		return uuid.Nil, invalid()
	}
	base, err := newRecord(a, in.OrgID, in.Name)
	if err != nil {
		return uuid.Nil, err
	}
	b := entity.Business{DirectoryRecord: base, Code: in.Code, Address: in.Address, Phone: in.Phone, PhoneLocked: in.Phone != "", AddressLocked: in.Address != "", Status: "active", Version: 1}
	r := revision(b, a, in.Evidence)
	return b.ID, ecode.Wrap("CreateBusiness", "", s.writer.Insert(ctx, &b, &r))
}

func (s *BusinessEditor) Edit(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.BusinessEditInput) error {
	if in.Version < 1 || !required(in.Evidence, 500) {
		return invalid()
	}
	v, err := s.reader.Get(ctx, a, id)
	if err != nil {
		return ecode.Wrap("EditBusiness", "", err)
	}
	b := v.Business
	if b.Version != in.Version || b.Status != "active" {
		return stale()
	}
	if in.Cancel {
		if in.Name != nil || in.Phone != nil || in.Address != nil {
			return invalid()
		}
		b.Status = "cancelled"
	} else {
		if in.Name != nil {
			b.Name = strings.TrimSpace(*in.Name)
		}
		if in.Address != nil {
			b.AddressLocked = true
			b.Address = strings.TrimSpace(*in.Address)
		}
		if in.Phone != nil {
			b.PhoneLocked = true
			b.Phone = strings.TrimSpace(*in.Phone)
		}
		if !required(b.Name, 200) || !validText(b.Address, 500) || !validText(b.Phone, 64) || b == v.Business {
			return invalid()
		}
	}
	b.Version++
	return ecode.Wrap("EditBusiness", "", s.writer.UpdateVersion(ctx, a, b, revision(b, a, in.Evidence)))
}

func (s *BusinessEditor) Qualify(ctx context.Context, a spec.AccessScope, v entity.Qualification) (uuid.UUID, error) {
	if !required(v.Kind, 100) || !required(v.Number, 100) || !required(v.Evidence, 500) || v.ValidFrom.IsZero() || v.ValidUntil != nil && v.ValidUntil.Before(v.ValidFrom) {
		return uuid.Nil, invalid()
	}
	v.ID, v.ActorID = uuid.New(), a.ActorID
	return v.ID, ecode.Wrap("Qualify", "", s.writer.InsertQualification(ctx, a, &v))
}

func (s *LocationLookup) List(ctx context.Context, a spec.AccessScope, q spec.DirectoryQuery) (*spec.Result[entity.Location], error) {
	q.Search = strings.TrimSpace(q.Search)
	if !validText(q.Search, 200) {
		return nil, invalid()
	}
	list, err := s.reader.List(ctx, a, q)
	return spec.Paginate(list, &q.PageQuery), ecode.Wrap("ListLocation", "", err)
}

func (s *LocationLookup) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID, on *time.Time) (*spec.LocationView, error) {
	v, err := s.reader.Get(ctx, a, id)
	if err == nil && on != nil {
		v.Operations = slices.DeleteFunc(v.Operations, func(op entity.Operation) bool { return !effective(op.Period, *on) })
	}
	return v, ecode.Wrap("GetLocation", "", err)
}

func (s *LocationEditor) Create(ctx context.Context, a spec.AccessScope, v entity.Location) (uuid.UUID, error) {
	if !required(v.Address, 500) {
		return uuid.Nil, invalid()
	}
	base, err := newRecord(a, v.OrgID, v.Name)
	if err != nil {
		return uuid.Nil, err
	}
	v.DirectoryRecord = base
	return v.ID, ecode.Wrap("CreateLocation", "", s.writer.Insert(ctx, &v))
}

func initPeriod(p *entity.Period, a spec.AccessScope) error {
	if p.BusinessID == uuid.Nil || p.StartDate.IsZero() || p.EndDate != nil && !p.EndDate.After(p.StartDate) || !required(p.Evidence, 500) {
		return invalid()
	}
	p.ID, p.ActorID = uuid.New(), a.ActorID
	return nil
}

func (s *LocationEditor) Open(ctx context.Context, a spec.AccessScope, v entity.Operation) (uuid.UUID, error) {
	if err := initPeriod(&v.Period, a); err != nil {
		return uuid.Nil, err
	}
	return v.ID, ecode.Wrap("OpenOperation", "", s.writer.InsertOperation(ctx, a, &v))
}

func (s *LocationEditor) End(ctx context.Context, a spec.AccessScope, id uuid.UUID, end time.Time) error {
	if end.IsZero() {
		return invalid()
	}
	return ecode.Wrap("EndOperation", "", s.writer.SetOperationEnd(ctx, a, id, end))
}

func effective(p entity.Period, day time.Time) bool {
	return !day.Before(p.StartDate) && (p.EndDate == nil || day.Before(*p.EndDate))
}

func effectiveLinks(links []entity.Affiliation, roles []entity.DecisionRole, day time.Time) ([]entity.Affiliation, []entity.DecisionRole) {
	active := map[uuid.UUID]bool{}
	links = slices.DeleteFunc(links, func(link entity.Affiliation) bool {
		if !effective(link.Period, day) {
			return true
		}
		active[link.ID] = true
		return false
	})
	roles = slices.DeleteFunc(roles, func(role entity.DecisionRole) bool { return !active[role.AffiliationID] })
	return links, roles
}
