package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func (s *SourceSetup) Create(ctx context.Context, a spec.AccessScope, in spec.SourceInput) (uuid.UUID, error) {
	base, err := newRecord(a, in.OrgID, in.Name)
	if err != nil {
		return uuid.Nil, err
	}
	if !required(in.Permission, 500) || !required(in.Purpose, 200) || !in.ExpiresAt.After(time.Now()) || in.Mapping["name"] == "" {
		return uuid.Nil, invalid()
	}
	used := map[string]bool{}
	for field, col := range in.Mapping {
		if !slices.Contains([]string{"code", "name", "address", "phone"}, field) || !required(col, 100) || used[col] {
			return uuid.Nil, invalid()
		}
		used[col] = true
	}
	data, err := json.Marshal(in.Mapping)
	if err != nil {
		return uuid.Nil, invalid()
	}
	src := entity.ImportSource{DirectoryRecord: base, Permission: in.Permission, Purpose: in.Purpose, Mapping: data, ExpiresAt: in.ExpiresAt}
	return src.ID, ecode.Wrap("CreateSource", "", s.writer.InsertSource(ctx, &src))
}

func (s *ImportLookup) Sources(ctx context.Context, a spec.AccessScope, q spec.PageQuery) (*spec.Result[entity.ImportSource], error) {
	list, err := s.sources.ListSources(ctx, a, q)
	return spec.Paginate(list, &q), ecode.Wrap("Sources", "", err)
}

func (s *ImportLookup) Batches(ctx context.Context, a spec.AccessScope, q spec.PageQuery) (*spec.Result[entity.ImportBatch], error) {
	list, err := s.reader.ListBatches(ctx, a, q)
	return spec.Paginate(list, &q), ecode.Wrap("Batches", "", err)
}

func (s *ImportLookup) Batch(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.ImportView, error) {
	v, err := s.reader.GetBatch(ctx, a, id)
	return v, ecode.Wrap("Batch", "", err)
}

func (s *ImportLookup) Rows(ctx context.Context, a spec.AccessScope, q spec.ImportRowQuery) (*spec.Result[entity.ImportRow], error) {
	if !slices.Contains([]string{"", "create", "update", "skip", "review", "failed", "rollback_review"}, q.Result) {
		return nil, invalid()
	}
	list, err := s.reader.ListRows(ctx, a, q)
	return spec.Paginate(list, &q.PageQuery), ecode.Wrap("Rows", "", err)
}

func (s *ImportSubmission) Commit(ctx context.Context, a spec.AccessScope, id uuid.UUID) error {
	return ecode.Wrap("Commit", "", s.writer.SetState(ctx, a, id, "processing"))
}

func (s *ImportSubmission) Cancel(ctx context.Context, a spec.AccessScope, id uuid.UUID) error {
	return ecode.Wrap("Cancel", "", s.writer.SetState(ctx, a, id, "paused"))
}

func (s *ImportRecovery) Impact(ctx context.Context, a spec.AccessScope, id uuid.UUID) (spec.RollbackView, error) {
	v, err := s.store.CountReferences(ctx, a, id)
	return v, ecode.Wrap("Impact", "", err)
}

func (s *ImportRecovery) Rollback(ctx context.Context, a spec.AccessScope, id uuid.UUID) (spec.RollbackView, error) {
	v, err := s.store.RestoreVersions(ctx, a, id)
	return v, ecode.Wrap("Rollback", "", err)
}

func mapped(m, raw map[string]string) spec.BusinessInput {
	return spec.BusinessInput{Name: raw[m["name"]], Code: raw[m["code"]], Address: raw[m["address"]], Phone: raw[m["phone"]]}
}

func decodeRow(mapping map[string]string, row entity.ImportRow) (spec.BusinessInput, error) {
	var raw map[string]string
	if err := json.Unmarshal(row.Raw, &raw); err != nil {
		return spec.BusinessInput{}, invalid()
	}
	v := mapped(mapping, raw)
	if !normalizeBusiness(&v) {
		return v, invalid()
	}
	return v, nil
}

func importPlan(in spec.BusinessInput, matches spec.MatchView, r *entity.ImportRow) (string, string) {
	if in.Code == "" {
		return "review", "missing_code"
	}
	if matches.Occupied[in.Code] {
		return "review", "unresolved"
	}
	b, found := matches.ByCode[in.Code]
	if !found {
		return "create", "new_code"
	}
	r.BusinessID = &b.ID
	r.ExpectedVersion = b.Version
	switch {
	case b.Status != "active":
		return "review", "inactive"
	case b.Name != in.Name:
		return "review", "name_conflict"
	case in.Phone != "" && in.Phone != b.Phone && (b.Phone != "" || b.PhoneLocked):
		return "review", "phone_conflict"
	case in.Address != "" && in.Address != b.Address && (b.Address != "" || b.AddressLocked):
		return "review", "address_conflict"
	case in.Phone != "" && b.Phone == "" || in.Address != "" && b.Address == "":
		return "update", "fill_empty"
	default:
		return "skip", "unchanged"
	}
}

func (s *ImportSubmission) Preview(ctx context.Context, a spec.AccessScope, in spec.PreviewInput) (uuid.UUID, error) {
	if len(in.Rows) == 0 || len(in.Rows) > 20000 || in.CollectedAt.IsZero() || in.CollectedAt.After(time.Now()) {
		return uuid.Nil, invalid()
	}
	src, err := s.sources.GetSource(ctx, a, in.SourceID)
	if err != nil {
		return uuid.Nil, ecode.Wrap("Preview", "", err)
	}
	if !src.ExpiresAt.After(time.Now()) {
		return uuid.Nil, ecode.E("Preview", ecode.ErrCodePrecondition, "", nil)
	}
	var mapping map[string]string
	if json.Unmarshal(src.Mapping, &mapping) != nil {
		return uuid.Nil, invalid()
	}
	allowed := map[string]bool{}
	for _, col := range mapping {
		allowed[col] = true
	}
	b := entity.ImportBatch{ID: uuid.New(), OrgID: src.OrgID, OwnerID: a.ActorID, SourceID: src.ID, CollectedAt: in.CollectedAt, State: "preview", Total: len(in.Rows), RequestID: a.RequestID}
	fingerprint := sha256.New()
	rows := make([]entity.ImportRow, len(in.Rows))
	candidates := make([]spec.BusinessInput, len(in.Rows))
	seen := map[string]int{}
	codes := make([]string, 0, len(rows))
	for i, raw := range in.Rows {
		if err := ctx.Err(); err != nil {
			return uuid.Nil, err
		}
		// 禁止把未授权列（包括证件、病历等）写入原始行。
		for key, value := range raw {
			if !allowed[key] || strings.ContainsRune(value, 0) {
				return uuid.Nil, invalid()
			}
		}
		data, err := json.Marshal(raw)
		if err != nil {
			return uuid.Nil, invalid()
		}
		sum := sha256.Sum256(data)
		fingerprint.Write(sum[:])
		r := &rows[i]
		*r = entity.ImportRow{BatchID: b.ID, RowNo: i + 1, Raw: data, Fingerprint: hex.EncodeToString(sum[:])}
		v := mapped(mapping, raw)
		if !normalizeBusiness(&v) {
			r.Plan, r.Reason = "failed", "invalid_fields"
			continue
		}
		candidates[i] = v
		if v.Code == "" {
			continue
		}
		if first, ok := seen[v.Code]; ok {
			if candidates[first] == v {
				r.Plan, r.Reason = "skip", "duplicate_row"
			} else {
				r.Plan, r.Reason = "review", "batch_conflict"
				rows[first].Plan, rows[first].Reason = "review", "batch_conflict"
			}
			continue
		}
		seen[v.Code] = i
		codes = append(codes, v.Code)
	}
	matches, err := s.matcher.FindCodes(ctx, b.OrgID, codes)
	if err != nil {
		return uuid.Nil, ecode.Wrap("Preview", "", err)
	}
	for i := range rows {
		if rows[i].Plan == "" {
			rows[i].Plan, rows[i].Reason = importPlan(candidates[i], matches, &rows[i])
		}
	}
	b.Fingerprint = hex.EncodeToString(fingerprint.Sum(nil))
	return b.ID, ecode.Wrap("Preview", "", s.writer.InsertBatch(ctx, &b, rows))
}
