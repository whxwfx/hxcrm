package service

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func (s *PersonLookup) List(ctx context.Context, a spec.AccessScope, q spec.DirectoryQuery) (*spec.Result[entity.Person], error) {
	q.Search = strings.TrimSpace(q.Search)
	if !validText(q.Search, 200) {
		return nil, invalid()
	}
	list, err := s.reader.List(ctx, a, q)
	return spec.Paginate(list, &q.PageQuery), ecode.Wrap("ListPerson", "", err)
}

func (s *PersonLookup) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID, on *time.Time) (*spec.PersonView, error) {
	v, err := s.reader.Get(ctx, a, id)
	if err == nil && on != nil {
		v.Affiliations, v.Roles = effectiveLinks(v.Affiliations, v.Roles, *on)
	}
	return v, ecode.Wrap("GetPerson", "", err)
}

func (s *PersonEditor) Create(ctx context.Context, a spec.AccessScope, v entity.Person) (uuid.UUID, error) {
	if !required(v.Source, 500) {
		return uuid.Nil, invalid()
	}
	base, err := newRecord(a, v.OrgID, v.Name)
	if err != nil {
		return uuid.Nil, err
	}
	v.DirectoryRecord = base
	return v.ID, ecode.Wrap("CreatePerson", "", s.writer.Insert(ctx, &v))
}

func (s *PersonEditor) Join(ctx context.Context, a spec.AccessScope, v entity.Affiliation) (uuid.UUID, error) {
	v.Title = strings.TrimSpace(v.Title)
	v.Department = strings.TrimSpace(v.Department)
	if !required(v.Title, 100) || !validText(v.Department, 100) {
		return uuid.Nil, invalid()
	}
	if err := initPeriod(&v.Period, a); err != nil {
		return uuid.Nil, err
	}
	return v.ID, ecode.Wrap("Join", "", s.writer.InsertAffiliation(ctx, a, &v))
}

func (s *PersonEditor) Leave(ctx context.Context, a spec.AccessScope, id uuid.UUID, end time.Time) error {
	if end.IsZero() {
		return invalid()
	}
	return ecode.Wrap("Leave", "", s.writer.SetAffiliationEnd(ctx, a, id, end))
}

func (s *PersonEditor) AssignRole(ctx context.Context, a spec.AccessScope, v entity.DecisionRole) (uuid.UUID, error) {
	if !required(v.BusinessLine, 100) || !required(v.Role, 100) || !required(v.Evidence, 500) {
		return uuid.Nil, invalid()
	}
	v.ID, v.ActorID = uuid.New(), a.ActorID
	return v.ID, ecode.Wrap("AssignRole", "", s.writer.InsertRole(ctx, a, &v))
}

func (s *ContactLookup) List(ctx context.Context, a spec.AccessScope, q spec.ContactQuery) ([]entity.Contact, error) {
	if !required(q.Purpose, 100) {
		return nil, invalid()
	}
	q.At = time.Now().UTC()
	rows, err := s.reader.List(ctx, a, q)
	if err != nil {
		return nil, ecode.Wrap("ListContacts", "", err)
	}
	// 返回拒联状态用于提示，但不再给出可联系的值。
	for i := range rows {
		if rows[i].Refused {
			rows[i].Value = ""
		}
	}
	return rows, nil
}

func (s *ContactEditor) Create(ctx context.Context, a spec.AccessScope, v entity.Contact) (uuid.UUID, error) {
	v.Value = strings.TrimSpace(v.Value)
	v.Purpose = strings.TrimSpace(v.Purpose)
	if !slices.Contains([]string{"phone", "sms", "email", "wechat"}, v.Channel) || !required(v.Value, 200) || !required(v.Purpose, 100) || !required(v.Source, 500) || !v.ExpiresAt.After(time.Now()) || v.Preferred && v.Refused {
		return uuid.Nil, invalid()
	}
	v.ID, v.ActorID, v.Version = uuid.New(), a.ActorID, 1
	return v.ID, ecode.Wrap("CreateContact", "", s.writer.Insert(ctx, a, &v))
}

func (s *ContactEditor) Preference(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.PreferenceInput) error {
	if in.Version < 1 || in.Preferred && in.Refused {
		return invalid()
	}
	return ecode.Wrap("Preference", "", s.writer.UpdatePreference(ctx, a, id, in))
}
