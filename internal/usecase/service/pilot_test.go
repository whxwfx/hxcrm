package service

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func TestPilotExtractPromise(t *testing.T) {
	call := &entity.Communication{OwnerID: uuid.New(), PersonID: uuid.New()}
	var in spec.SummaryInput
	if !extractPromise(&in, "坐席承诺：演示｜2030-01-01T10:00:00+08:00", call) || in.DueAt == nil || *in.PromisorID != call.OwnerID || in.Promise != "演示" {
		t.Fatal(in)
	}
	for _, text := range []string{"下周见", "客户承诺：下周演示\n坐席承诺：跟进"} {
		if extractPromise(&spec.SummaryInput{}, text, call) {
			t.Fatal(text)
		}
	}
}
func TestPilotWindow(t *testing.T) {
	now := time.Now()
	r := entity.AutomationRule{StartsAt: now, EndsAt: now.Add(time.Hour), Trigger: "decline", Threshold: 10, DelayMinutes: 5}
	f := spec.RuleFactView{EventID: uuid.New(), Complete: true, OccurredAt: now, Previous: 30, Value: 20}
	f.Evaluate(r, now)
	if f.Matched || f.Reason != "waiting" {
		t.Fatal(f)
	}
	f.Evaluate(r, now.Add(5*time.Minute))
	if !f.Matched {
		t.Fatal(f)
	}
	f.Evaluate(r, r.EndsAt)
	if f.Matched || f.Reason != "outside_window" {
		t.Fatal(f)
	}
}
