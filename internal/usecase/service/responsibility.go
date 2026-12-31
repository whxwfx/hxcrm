package service

import (
	"context"
	"slices"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

type ResponsibilityLookup struct{ reader repo.ResponsibilityReader }

func NewResponsibilityLookup(r repo.ResponsibilityReader) *ResponsibilityLookup {
	return &ResponsibilityLookup{r}
}

func (s *ResponsibilityLookup) List(ctx context.Context, a spec.AccessScope, q spec.ResponsibilityQuery) (*spec.Result[entity.Responsibility], error) {
	switch q.Status {
	case "", entity.Assigned, entity.PendingReceipt, entity.Unassigned:
	default:
		return nil, ecode.E("List", ecode.ErrCodeInvalidRequest, "", nil)
	}
	result, err := s.reader.List(ctx, a, q)
	if err != nil {
		return nil, ecode.Wrap("List", "", err)
	}
	return spec.Paginate(result, &q.PageQuery), nil
}

func (s *ResponsibilityLookup) History(ctx context.Context, a spec.AccessScope, id uuid.UUID, q spec.PageQuery) (*spec.Result[entity.ResponsibilityChange], error) {
	result, err := s.reader.ListChanges(ctx, a, id, q)
	if err != nil {
		return nil, ecode.Wrap("History", "", err)
	}
	if result.Total == 0 {
		return nil, ecode.E("History", ecode.ErrCodeNotFound, "", nil)
	}
	return spec.Paginate(result, &q), nil
}

type ResponsibilityManagement struct {
	writer repo.ResponsibilityWriter
	users  repo.UserStatusReader
}

func NewResponsibilityManagement(w repo.ResponsibilityWriter, users repo.UserStatusReader) *ResponsibilityManagement {
	return &ResponsibilityManagement{w, users}
}

// 校验目标部门。原部门的约束在写入 SQL 中与版本检查一起执行。
func (s *ResponsibilityManagement) checkTarget(ctx context.Context, a spec.AccessScope, org, owner uuid.UUID) error {
	if org == uuid.Nil || owner == uuid.Nil {
		return ecode.E("checkTarget", ecode.ErrCodeInvalidRequest, "", nil)
	}
	if !a.All && !slices.Contains(a.OrgIDs, org) {
		return ecode.E("checkTarget", ecode.ErrCodeForbidden, "", nil)
	}
	active, err := s.users.IsActive(ctx, owner)
	if err != nil {
		return ecode.Wrap("checkTarget", "", err)
	}
	if !active {
		return ecode.E("checkTarget", ecode.ErrCodeOwnerInactive, "", nil)
	}
	return nil
}

func (s *ResponsibilityManagement) Register(ctx context.Context, a spec.AccessScope, in spec.RegisterResponsibilityInput) (uuid.UUID, error) {
	switch in.ResourceType {
	case "customer", "opportunity", "contract", "task", "cooperation":
	default:
		return uuid.Nil, ecode.E("Register", ecode.ErrCodeInvalidRequest, "", nil)
	}
	if in.ResourceID == uuid.Nil {
		return uuid.Nil, ecode.E("Register", ecode.ErrCodeInvalidRequest, "", nil)
	}
	if err := s.checkTarget(ctx, a, in.OrgID, in.OwnerID); err != nil {
		return uuid.Nil, err
	}
	row := entity.Responsibility{ID: uuid.New(), ResourceType: in.ResourceType, ResourceID: in.ResourceID,
		OrgID: in.OrgID, OwnerID: &in.OwnerID, CreatedBy: a.ActorID, Status: entity.Assigned, Version: 1}
	if err := s.writer.Insert(ctx, a, &row); err != nil {
		return uuid.Nil, ecode.Wrap("Register", "", err)
	}
	return row.ID, nil
}

func (s *ResponsibilityManagement) ReleaseInactive(ctx context.Context, a spec.AccessScope, owner uuid.UUID) (int64, error) {
	if owner == uuid.Nil {
		return 0, ecode.E("ReleaseInactive", ecode.ErrCodeInvalidRequest, "", nil)
	}
	active, err := s.users.IsActive(ctx, owner)
	if err != nil {
		return 0, ecode.Wrap("ReleaseInactive", "", err)
	}
	if active {
		return 0, ecode.E("ReleaseInactive", ecode.ErrCodeOwnerActive, "", nil)
	}
	count, err := s.writer.ClearOwner(ctx, a, owner)
	return count, ecode.Wrap("ReleaseInactive", "", err)
}

func (s *ResponsibilityManagement) Transfer(ctx context.Context, a spec.AccessScope, in spec.TransferInput) error {
	if in.Version < 1 || in.ID == uuid.Nil {
		return ecode.E("Transfer", ecode.ErrCodeInvalidRequest, "", nil)
	}
	if err := s.checkTarget(ctx, a, in.OrgID, in.OwnerID); err != nil {
		return err
	}
	return ecode.Wrap("Transfer", "", s.writer.SetOwnerByVersion(ctx, a, in))
}

type Receipt struct{ writer repo.ResponsibilityWriter }

func NewReceipt(w repo.ResponsibilityWriter) *Receipt { return &Receipt{w} }

func (s *Receipt) Accept(ctx context.Context, a spec.AccessScope, id uuid.UUID, version int64) error {
	if version < 1 || id == uuid.Nil {
		return ecode.E("Accept", ecode.ErrCodeInvalidRequest, "", nil)
	}
	return ecode.Wrap("Accept", "", s.writer.SetAssignedByVersion(ctx, a, id, version))
}
