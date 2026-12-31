package service

import (
	"context"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

var salesStages = []string{"needs", "demo", "negotiation", "signing"}

func (s *LineCatalog) List(ctx context.Context, a spec.AccessScope, q spec.PageQuery) (*spec.Result[entity.SalesLine], error) {
	list, err := s.lines.List(ctx, a, q)
	return spec.Paginate(list, &q), ecode.Wrap("ListLines", "", err)
}
func (s *LineCatalog) Create(ctx context.Context, a spec.AccessScope, in spec.LineInput) (uuid.UUID, error) {
	if !a.All && !slices.Contains(a.OrgIDs, in.OrgID) {
		return uuid.Nil, denied()
	}
	if in.OrgID == uuid.Nil || !required(in.Name, 100) || len(in.Sources) == 0 || len(in.Sources) > 50 {
		return uuid.Nil, invalid()
	}
	for i, v := range in.Sources {
		v = strings.TrimSpace(v)
		if !required(v, 100) || slices.Contains(in.Sources[:i], v) {
			return uuid.Nil, invalid()
		}
		in.Sources[i] = v
	}
	if len(in.Stages) == 0 {
		in.Stages = salesStages
	}
	if in.Stages[0] != "needs" || in.Stages[len(in.Stages)-1] != "signing" {
		return uuid.Nil, invalid()
	}
	prev := -1
	for _, stage := range in.Stages {
		n := slices.Index(salesStages, stage)
		if n <= prev {
			return uuid.Nil, invalid()
		}
		prev = n
	}
	v := entity.SalesLine{ID: uuid.New(), OrgID: in.OrgID, Name: strings.TrimSpace(in.Name), Stages: in.Stages, Sources: in.Sources, ActorID: a.ActorID, RequestID: a.RequestID}
	return v.ID, ecode.Wrap("CreateLine", "", s.lines.Insert(ctx, &v))
}
func (s *LeadLookup) List(ctx context.Context, a spec.AccessScope, q spec.SalesQuery) (*spec.Result[entity.SalesLead], error) {
	list, err := s.leads.List(ctx, a, q)
	return spec.Paginate(list, &q.PageQuery), ecode.Wrap("ListLeads", "", err)
}
func (s *LeadLookup) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.LeadView, error) {
	v, err := s.leads.Get(ctx, a, id)
	return v, ecode.Wrap("GetLead", "", err)
}
func (s *LeadEditor) Create(ctx context.Context, a spec.AccessScope, in spec.LeadInput) (uuid.UUID, error) {
	if in.BusinessID == uuid.Nil || in.LineID == uuid.Nil || (in.BatchID == nil) != (in.RowNo == nil) || in.RowNo != nil && *in.RowNo < 1 {
		return uuid.Nil, invalid()
	}
	line, err := s.lines.Get(ctx, a, in.LineID)
	if err != nil {
		return uuid.Nil, ecode.Wrap("LeadLine", "", err)
	}
	if !slices.Contains(line.Sources, in.Source) {
		return uuid.Nil, invalid()
	}
	if in.BatchID != nil {
		grant, err := salesGrant(ctx, s.policies, importPolicy(a.ActorID, "read"))
		if err != nil {
			return uuid.Nil, err
		}
		// 导入按组织授权，销售可见主体本身不能作为读取原始行的依据。
		if !grant.All && !slices.Contains(grant.OrgIDs, line.OrgID) {
			return uuid.Nil, denied()
		}
	}
	v := entity.SalesLead{ID: uuid.New(), BusinessID: in.BusinessID, LineID: line.ID, OrgID: line.OrgID, Source: in.Source, BatchID: in.BatchID, RowNo: in.RowNo, State: "open", Version: 1, Round: 1}
	return v.ID, ecode.Wrap("CreateLead", "", s.leads.Insert(ctx, a, &v))
}
func (s *LeadEditor) Act(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.LeadActionInput) error {
	if in.Version < 1 || !validText(in.Note, 1000) || !validText(in.ResumeWhen, 500) {
		return invalid()
	}
	v, err := s.leads.Get(ctx, a, id)
	if err != nil {
		return ecode.Wrap("ActLead", "", err)
	}
	l := v.Lead
	if l.Version != in.Version {
		return stale()
	}
	if in.Action != "claim" && (l.OwnerID == nil || *l.OwnerID != a.ActorID) {
		return denied()
	}
	switch in.Action {
	case "claim":
		if l.State != "open" || l.OwnerID != nil {
			return stale()
		}
		l.OwnerID = &a.ActorID
		l.State = "claimed"
	case "assess":
		if l.State != "claimed" && l.State != "assessing" {
			return stale()
		}
		if !required(in.Note, 1000) {
			return invalid()
		}
		l.State = "assessing"
		l.Assessment = in.Note
	case "defer", "invalidate":
		if l.State != "claimed" && l.State != "assessing" {
			return stale()
		}
		if !required(in.Note, 1000) {
			return invalid()
		}
		if in.Action == "defer" {
			if !required(in.ResumeWhen, 500) {
				return invalid()
			}
			l.State = "deferred"
			l.ResumeWhen = in.ResumeWhen
		} else {
			l.State = "invalid"
		}
	case "resume":
		if l.State != "deferred" || !required(in.Note, 1000) {
			return invalid()
		}
		l.State = "claimed"
		l.Round++
		l.Assessment = ""
		l.ResumeWhen = ""
	default:
		return invalid()
	}
	l.Version++
	return ecode.Wrap("ActLead", "", s.leads.UpdateVersion(ctx, a, l, in.Action, in.Note))
}
func (s *LeadEditor) Allocate(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.AllocateInput) error {
	if in.Version < 1 || !required(in.Note, 500) {
		return invalid()
	}
	v, err := s.leads.Get(ctx, a, id)
	if err != nil {
		return ecode.Wrap("AllocateLead", "", err)
	}
	l := v.Lead
	if !a.All && !slices.Contains(a.OrgIDs, l.OrgID) {
		return denied()
	}
	if l.Version != in.Version || l.State == "converted" || l.State == "invalid" {
		return stale()
	}
	action := "recycle"
	if in.OwnerID != nil {
		if err := activeRecipient(ctx, s.users, *in.OwnerID); err != nil {
			return err
		}
		if l.OwnerID != nil && *l.OwnerID == *in.OwnerID {
			return stale()
		}
		action = "assign"
		l.State = "claimed"
	} else {
		if l.OwnerID == nil {
			return stale()
		}
		l.State = "open"
	}
	if l.OwnerID != nil {
		l.Round++
	}
	l.OwnerID = in.OwnerID
	l.Version++
	l.ResumeWhen = ""
	l.Assessment = ""
	return ecode.Wrap("AllocateLead", "", s.leads.UpdateVersion(ctx, a, l, action, in.Note))
}
