package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func TestImportFieldProtection(t *testing.T) {
	b := entity.Business{DirectoryRecord: entity.DirectoryRecord{ID: uuid.New(), Name: "测试"}, Code: "AA12", Status: "active", Version: 3}
	for _, tc := range []struct {
		code, name, phone string
		locked            bool
		plan, reason      string
	}{
		{"", "测试", "", false, "review", "missing_code"},
		{"AA12", "更名", "", false, "review", "name_conflict"},
		{" aa12 ", "测试", "100", true, "review", "phone_conflict"},
		{"AA12", "测试", "100", false, "update", "fill_empty"},
		{"AA12", "测试", "", false, "skip", "unchanged"},
		{"AA13", "测试", "", false, "create", "new_code"},
		{"XX", "其他区域", "", false, "review", "unresolved"},
	} {
		b.PhoneLocked = tc.locked
		v := spec.BusinessInput{Code: tc.code, Name: tc.name, Phone: tc.phone}
		if !normalizeBusiness(&v) {
			t.Fatal(v)
		}
		var row entity.ImportRow
		plan, reason := importPlan(v, spec.MatchView{ByCode: map[string]entity.Business{b.Code: b}, Occupied: map[string]bool{"XX": true}}, &row)
		if plan != tc.plan || reason != tc.reason {
			t.Errorf("%+v got %s %s", tc, plan, reason)
		}
		if tc.code == "XX" && row.BusinessID != nil {
			t.Fatal("foreign target ID exposed")
		}
	}
}

type interruptedQueue struct{ wrote bool }

func (q *interruptedQueue) NextChunk(context.Context, int) (*spec.ImportChunk, error) {
	return &spec.ImportChunk{Batch: entity.ImportBatch{OwnerID: uuid.New()}, Source: entity.ImportSource{ExpiresAt: time.Now().Add(time.Hour)}}, nil
}
func (q *interruptedQueue) UpdateChunk(context.Context, entity.ImportBatch, spec.ImportChanges) error {
	q.wrote = true
	return nil
}
func (q *interruptedQueue) Pause(context.Context, entity.ImportBatch, string) error {
	q.wrote = true
	return nil
}
func (q *interruptedQueue) ClearExpired(context.Context) error { return nil }

type unavailablePolicy struct{}

type importMember bool

func (v importMember) IsActive(context.Context, uuid.UUID) (bool, error) { return bool(v), nil }

func TestImportRevokedMember(t *testing.T) {
	q := &interruptedQueue{}
	more, err := NewImportWorker(q, nil, unavailablePolicy{}, importMember(false)).Step(t.Context())
	if !more || err != nil || !q.wrote {
		t.Fatal("revoked app member must pause before reading policy")
	}
}

func (unavailablePolicy) GetPolicy(context.Context, spec.PolicyQuery) (spec.PolicyView, error) {
	return spec.PolicyView{}, errors.New("IAM unavailable")
}

func TestImportWaitsForAuthorization(t *testing.T) {
	q := &interruptedQueue{}
	more, err := NewImportWorker(q, nil, unavailablePolicy{}, importMember(true)).Step(t.Context())
	if err == nil || more || q.wrote {
		t.Fatal("IAM outage must leave cursor and data untouched")
	}
}

func TestEffectivePeriod(t *testing.T) {
	start := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 1)
	p := entity.Period{StartDate: start, EndDate: &end}
	if effective(p, start.AddDate(0, 0, -1)) || !effective(p, start) || effective(p, end) {
		t.Fatal("expected [start,end)")
	}
}
