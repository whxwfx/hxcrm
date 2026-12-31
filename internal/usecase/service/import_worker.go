package service

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func addChange(c *spec.ImportChanges, r *entity.ImportRow, b entity.Business, a spec.AccessScope, evidence string) {
	if r.Result == "create" {
		b.Version = 1
		c.Created = append(c.Created, b)
	} else {
		b.Version++
		b.UpdatedAt = time.Now()
		c.Updated = append(c.Updated, b)
	}
	r.BusinessID = &b.ID
	r.WrittenVersion = b.Version
	rev := revision(b, a, evidence)
	rev.BatchID, rev.RowNo = &r.BatchID, &r.RowNo
	c.Revisions = append(c.Revisions, rev)
}

func importedBusiness(batch entity.ImportBatch, v spec.BusinessInput) entity.Business {
	return entity.Business{DirectoryRecord: entity.DirectoryRecord{ID: uuid.New(), OrgID: batch.OrgID, OwnerID: batch.OwnerID, Name: v.Name}, Code: v.Code, Address: v.Address, Phone: v.Phone, Status: "active"}
}

func (s *ImportWorker) Cleanup(ctx context.Context) error {
	return ecode.Wrap("Cleanup", "", s.queue.ClearExpired(ctx))
}

// Step 每次从数据库取一个连续区间。服务凭据实时核验提交人和动作范围，不持久化个人令牌。
func (s *ImportWorker) Step(ctx context.Context) (bool, error) {
	chunk, err := s.queue.NextChunk(ctx, 500)
	if err != nil || chunk == nil {
		return false, ecode.Wrap("NextChunk", "", err)
	}
	b := chunk.Batch
	pause := func(reason string) (bool, error) { return true, ecode.Wrap("Pause", "", s.queue.Pause(ctx, b, reason)) }
	if !chunk.Source.ExpiresAt.After(time.Now()) {
		return pause("source_expired")
	}
	active, err := s.users.IsActive(ctx, b.OwnerID)
	if err != nil {
		return false, ecode.Wrap("ImportMember", "", err)
	}
	if !active {
		return pause("permission_revoked")
	}
	p, err := s.policies.GetPolicy(ctx, importPolicy(b.OwnerID, "commit"))
	if err != nil {
		return false, ecode.Wrap("ImportPolicy", "", err)
	}
	if !p.Allowed || !slices.Contains(p.Scopes, "all") && (!(slices.Contains(p.Scopes, "org") || slices.Contains(p.Scopes, "org_tree")) || !slices.Contains(p.OrgIDs, b.OrgID)) {
		return pause("permission_revoked")
	}
	if len(chunk.Rows) == 0 {
		return pause("missing_rows")
	}
	var mapping map[string]string
	if json.Unmarshal(chunk.Source.Mapping, &mapping) != nil {
		return pause("mapping_invalid")
	}
	inputs := make([]spec.BusinessInput, len(chunk.Rows))
	var codes []string
	for i, r := range chunk.Rows {
		if r.RowNo != b.Processed+i+1 {
			return pause("missing_rows")
		}
		if r.Plan != "create" && r.Plan != "update" {
			continue
		}
		v, err := decodeRow(mapping, r)
		if err != nil {
			return pause("row_unavailable")
		}
		inputs[i] = v
		codes = append(codes, v.Code)
	}
	matches, err := s.matcher.FindCodes(ctx, b.OrgID, codes)
	if err != nil {
		return false, err
	}
	changes := spec.ImportChanges{Rows: chunk.Rows}
	a := spec.AccessScope{ActorID: b.OwnerID, RequestID: b.RequestID}
	for i := range changes.Rows {
		r := &changes.Rows[i]
		r.Result = r.Plan
		if r.Plan != "create" && r.Plan != "update" {
			continue
		}
		in := inputs[i]
		var current entity.ImportRow
		plan, _ := importPlan(in, matches, &current)
		if plan != r.Plan || current.ExpectedVersion != r.ExpectedVersion ||
			r.BusinessID != nil && (current.BusinessID == nil || *current.BusinessID != *r.BusinessID) {
			r.Result, r.Reason = "review", "target_changed"
			continue
		}
		target := matches.ByCode[in.Code]
		if plan == "create" {
			target = importedBusiness(b, in)
		} else {
			if target.Address == "" {
				target.Address = in.Address
			}
			if target.Phone == "" {
				target.Phone = in.Phone
			}
		}
		addChange(&changes, r, target, a, "import")
	}
	err = s.queue.UpdateChunk(ctx, b, changes)
	if err != nil {
		// 竞争导致版本变化时保留游标，下一次按最新目标重新匹配。
		switch ecode.CodeOf(err) {
		case ecode.ErrCodeConflict, ecode.ErrCodeAlreadyExists:
			return true, nil
		}
		if ctx.Err() == nil {
			if _, pauseErr := pause("write_failed"); pauseErr != nil {
				return false, pauseErr
			}
		}
		return false, ecode.Wrap("ImportChunk", "", err)
	}
	return true, nil
}

func (s *ImportReview) Review(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.ReviewInput) error {
	if in.RowNo < 1 || !required(in.Evidence, 500) {
		return invalid()
	}
	view, err := s.reader.GetBatch(ctx, a, id)
	if err != nil {
		return err
	}
	b := view.Batch
	if b.OwnerID == a.ActorID {
		return denied()
	}
	if b.State != "completed" {
		return stale()
	}
	row, err := s.reader.GetRow(ctx, a, id, in.RowNo)
	if err != nil {
		return err
	}
	if row.Result != "review" || row.ReviewedBy != nil {
		return stale()
	}
	src, err := s.sources.GetSource(ctx, a, b.SourceID)
	if err != nil {
		return err
	}
	if !src.ExpiresAt.After(time.Now()) {
		return ecode.E("Review", ecode.ErrCodePrecondition, "", nil)
	}
	var mapping map[string]string
	if json.Unmarshal(src.Mapping, &mapping) != nil {
		return invalid()
	}
	v, err := decodeRow(mapping, *row)
	if err != nil {
		return err
	}
	now := time.Now()
	row.Decision = in.Decision
	row.ReviewedBy, row.ReviewedAt, row.ReviewNote = &a.ActorID, &now, in.Evidence
	changes := spec.ImportChanges{}
	switch in.Decision {
	case "skip":
		row.Result = "skip"
	case "create":
		if in.BusinessID != nil {
			return invalid()
		}
		row.Result = "create"
		addChange(&changes, row, importedBusiness(b, v), a, in.Evidence)
	case "link", "apply":
		if in.BusinessID == nil || in.Version < 1 {
			return invalid()
		}
		target, err := s.matcher.GetTarget(ctx, b.OrgID, *in.BusinessID)
		if err != nil {
			return err
		}
		if target.Version != in.Version || v.Code != "" && target.Code != v.Code {
			return stale()
		}
		row.BusinessID = &target.ID
		row.ExpectedVersion = target.Version
		row.Result = "skip"
		if in.Decision == "apply" {
			target.Name = v.Name
			if v.Phone != "" && v.Phone != target.Phone {
				if target.PhoneLocked {
					return stale()
				}
				target.Phone = v.Phone
			}
			if v.Address != "" && v.Address != target.Address {
				if target.AddressLocked {
					return stale()
				}
				target.Address = v.Address
			}
			row.Result = "update"
			addChange(&changes, row, *target, a, in.Evidence)
		}
	default:
		return invalid()
	}
	changes.Rows = []entity.ImportRow{*row}
	return ecode.Wrap("Review", "", s.writer.UpdateReviewedRow(ctx, a, b, changes))
}
