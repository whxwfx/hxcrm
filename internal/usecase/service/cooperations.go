package service

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func (s *CooperationEditor) Create(ctx context.Context, a spec.AccessScope, in spec.CooperationInput) (uuid.UUID, error) {
	if in.CustomerID == uuid.Nil || in.LineID == uuid.Nil || !required(in.Scope, 2000) || !validText(in.Outstanding, 2000) || !uniqueReferences(in.LocationIDs) {
		return uuid.Nil, invalid()
	}
	c := entity.Cooperation{
		ID:          uuid.New(),
		CustomerID:  in.CustomerID,
		LineID:      in.LineID,
		ContractID:  in.ContractID,
		Scope:       in.Scope,
		Outstanding: in.Outstanding,
		State:       "preparing",
		Version:     1,
	}
	v := spec.CooperationView{Cooperation: c}
	for _, id := range in.LocationIDs {
		v.Sites = append(v.Sites, entity.Rollout{CooperationID: c.ID, LocationID: id})
	}
	return c.ID, ecode.Wrap("RegisterCooperation", "", s.db.Insert(ctx, a, &v))
}

func (s *CooperationEditor) Team(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.TeamInput) error {
	if in.UserID == uuid.Nil || in.AssignmentVersion < 1 {
		return invalid()
	}
	if !in.Remove {
		if err := activeRecipient(ctx, s.users, in.UserID); err != nil {
			return err
		}
	}
	return ecode.Wrap("CooperationTeam", "", s.db.SetMember(ctx, a, id, in))
}

func (s *CooperationEditor) Act(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.OperationActionInput) error {
	if in.Version < 1 || !required(in.Note, 1000) || in.Outstanding != nil && !validText(*in.Outstanding, 2000) {
		return invalid()
	}
	v, err := s.db.Get(ctx, a, id)
	if err != nil {
		return ecode.Wrap("LoadCooperation", "", err)
	}
	c := &v.Cooperation
	if c.Version != in.Version || c.State == "terminated" {
		return stale()
	}
	if c.Assignment.OwnerID == nil || *c.Assignment.OwnerID != a.ActorID && !slices.Contains(v.Members, a.ActorID) {
		return denied()
	}
	now := time.Now()
	rollout := in.Action == "install" || in.Action == "train" || in.Action == "live"
	if rollout != (in.LocationID != nil) {
		return invalid()
	}
	switch in.Action {
	case "install", "train", "live":
		if c.State == "paused" {
			return stale()
		}
		i := slices.IndexFunc(v.Sites, func(r entity.Rollout) bool { return r.LocationID == *in.LocationID })
		if i < 0 {
			return invalid()
		}
		if err := progressSite(&v.Sites[i], in.Action, now); err != nil {
			return err
		}
		c.State = operatingState(v.Sites)
	case "pause":
		if in.Outstanding != nil {
			return invalid()
		}
		if c.State == "paused" {
			return stale()
		}
		c.State = "paused"
	case "resume":
		if c.State != "paused" {
			return stale()
		}
		c.State = operatingState(v.Sites)
	case "complaint", "renew":
	case "terminate":
		c.State = "terminated"
		c.EndedAt = &now
	default:
		return invalid()
	}
	if in.Outstanding != nil {
		c.Outstanding = *in.Outstanding
	}
	c.Version++
	return ecode.Wrap("OperationAction", "", s.db.UpdateVersion(ctx, a, v, in.Action, in.Note, in.LocationID))
}

func progressSite(r *entity.Rollout, action string, now time.Time) error {
	switch {
	case action == "install" && r.InstalledAt == nil:
		r.InstalledAt = &now
	case action == "train" && r.InstalledAt != nil && r.TrainedAt == nil:
		r.TrainedAt = &now
	case action == "live" && r.TrainedAt != nil && r.LiveAt == nil:
		r.LiveAt = &now
	default:
		return stale()
	}
	return nil
}

func operatingState(rows []entity.Rollout) string {
	state := "preparing"
	for _, r := range rows {
		if r.LiveAt != nil {
			return "running"
		}
		if r.InstalledAt != nil {
			state = "implementing"
		}
	}
	return state
}
