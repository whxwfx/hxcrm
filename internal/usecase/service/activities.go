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

func (s *ActivityLookup) List(ctx context.Context, a spec.AccessScope, q spec.SalesQuery) (*spec.Result[spec.ActivityView], error) {
	list, err := s.activities.List(ctx, a, q)
	return spec.Paginate(list, &q.PageQuery), ecode.Wrap("ListActivities", "", err)
}
func (s *ActivityLookup) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.ActivityView, error) {
	v, err := s.activities.Get(ctx, a, id)
	return v, ecode.Wrap("GetActivity", "", err)
}
func uniqueReferences(ids []uuid.UUID) bool {
	if len(ids) > 50 {
		return false
	}
	for i, id := range ids {
		if id == uuid.Nil || slices.Contains(ids[:i], id) {
			return false
		}
	}
	return true
}
func (s *ActivityEditor) Create(ctx context.Context, a spec.AccessScope, in spec.ActivityInput) (uuid.UUID, error) {
	switch in.Kind {
	case "meeting", "visit", "call", "message", "note":
	default:
		return uuid.Nil, invalid()
	}
	if in.BusinessID == uuid.Nil || !uniqueReferences(in.Participants) || !uniqueReferences(in.OpportunityIDs) || !required(in.Summary, 4000) || !validText(in.Objection, 2000) || in.OccurredAt.IsZero() || in.OccurredAt.After(time.Now()) {
		return uuid.Nil, invalid()
	}
	row := entity.Activity{ID: uuid.New(), OwnerID: a.ActorID, BusinessID: in.BusinessID, Kind: in.Kind, OccurredAt: in.OccurredAt, Summary: in.Summary, Objection: in.Objection, Participants: in.Participants, RequestID: a.RequestID}
	if row.Participants == nil {
		row.Participants = []uuid.UUID{}
	}
	return row.ID, ecode.Wrap("CreateActivity", "", s.activities.Insert(ctx, a, &row, in.OpportunityIDs, in.CustomerID))
}

func (s *AttachmentAccess) Add(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.AttachmentInput) (uuid.UUID, error) {
	if !required(in.Name, 180) || strings.ContainsAny(in.Name, "/\\\r\n") || !required(in.Purpose, 200) || !in.ExpiresAt.After(time.Now()) || len(in.Content) == 0 || len(in.Content) > 2<<20 {
		return uuid.Nil, invalid()
	}
	v := entity.SalesAttachment{ID: uuid.New(), ActivityID: id, Name: in.Name, Content: in.Content, Purpose: in.Purpose, ExpiresAt: in.ExpiresAt, ActorID: a.ActorID, RequestID: a.RequestID}
	return v.ID, ecode.Wrap("Attach", "", s.attachments.Insert(ctx, a, &v))
}
func (s *AttachmentAccess) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (entity.SalesAttachment, error) {
	v, err := s.attachments.Get(ctx, a, id)
	return v, ecode.Wrap("ReadAttachment", "", err)
}

func (s *SalesTaskLookup) List(ctx context.Context, a spec.AccessScope, q spec.SalesQuery) (*spec.Result[entity.SalesTask], error) {
	list, err := s.tasks.List(ctx, a, q)
	return spec.Paginate(list, &q.PageQuery), ecode.Wrap("ListActions", "", err)
}
func (s *SalesTaskLookup) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.SalesTaskView, error) {
	v, err := s.tasks.Get(ctx, a, id)
	return v, ecode.Wrap("GetAction", "", err)
}
func (s *SalesTaskEditor) Create(ctx context.Context, a spec.AccessScope, in spec.SalesTaskInput) (uuid.UUID, error) {
	switch in.Kind {
	case "commitment", "visit", "todo", "contact":
	default:
		return uuid.Nil, invalid()
	}
	if in.BusinessID == uuid.Nil || in.DueAt.IsZero() || !required(in.Title, 500) || in.Kind == "commitment" && in.ActivityID == nil {
		return uuid.Nil, invalid()
	}
	if in.Kind == "contact" {
		if in.ContactID == nil || !required(in.Purpose, 200) {
			return uuid.Nil, invalid()
		}
	} else if in.ContactID != nil || in.Purpose != "" {
		return uuid.Nil, invalid()
	}
	if in.RemindAt == nil {
		in.RemindAt = &in.DueAt
	}
	if in.RemindAt.IsZero() || in.RemindAt.After(in.DueAt) {
		return uuid.Nil, invalid()
	}
	v := entity.SalesTask{ID: uuid.New(), BusinessID: in.BusinessID, Kind: in.Kind, Title: in.Title, ActivityID: in.ActivityID, ContactID: in.ContactID, Purpose: in.Purpose, DueAt: in.DueAt, RemindAt: *in.RemindAt, State: "open", Version: 1}
	return v.ID, ecode.Wrap("CreateAction", "", s.tasks.Insert(ctx, a, &v))
}
func (s *SalesTaskEditor) Act(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.TaskActionInput) error {
	if in.Version < 1 || !validText(in.Note, 500) {
		return invalid()
	}
	v, err := s.tasks.Get(ctx, a, id)
	if err != nil {
		return ecode.Wrap("TaskAction", "", err)
	}
	t := v.Task
	if t.Version != in.Version || t.State == "done" || t.State == "cancelled" {
		return stale()
	}
	if t.Assignment.OwnerID == nil || *t.Assignment.OwnerID != a.ActorID {
		return denied()
	}
	switch in.Action {
	case "start":
		if t.State != "open" {
			return stale()
		}
		t.State = "doing"
	case "complete":
		t.State = "done"
	case "cancel":
		if !required(in.Note, 500) {
			return invalid()
		}
		t.State = "cancelled"
	default:
		return invalid()
	}
	t.Version++
	return ecode.Wrap("TaskAction", "", s.tasks.UpdateVersion(ctx, a, t, in.Action, in.Note))
}
