package service

import (
	"math"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
)

func TestCommerceLatestCompleteRevision(t *testing.T) {
	rows := []entity.MetricEvent{
		{State: "accepted", ExternalID: "x", Revision: 2, Value: 3, Complete: false},
		{State: "accepted", ExternalID: "x", Revision: 1, Value: 100, Complete: true},
		{State: "accepted", ExternalID: "y", Revision: 1, Value: 0, Complete: true},
		{State: "conflict", ExternalID: "y", Revision: 1, Value: 100, Complete: true},
	}
	v, err := summarizedEvents(2, rows)
	if err != nil || v.Total != 0 || v.Current != 1 || v.Missing != 1 || v.Isolated != 1 {
		t.Fatal(v, err)
	}
	rows[0].Complete = true
	rows[2].Value = math.MaxInt64
	if _, err = summarizedEvents(2, rows); err == nil {
		t.Fatal("overflow")
	}
}

func TestCommerceSiteOrder(t *testing.T) {
	r := entity.Rollout{LocationID: uuid.New()}
	now := time.Now()
	for _, action := range []string{"install", "train", "live"} {
		if err := progressSite(&r, action, now); err != nil {
			t.Fatal(err)
		}
		if err := progressSite(&r, action, now); err == nil {
			t.Fatal("重复提交", action)
		}
	}
	if operatingState([]entity.Rollout{r}) != "running" {
		t.Fatal(r)
	}
}

func TestCommerceSummaryUnknownBase(t *testing.T) {
	rows := []entity.MarketRow{{Covered: true, Signed: true, SignedSites: 4, LiveSites: 2, Paused: 1}}
	if v := marketSummary(rows, false); v.Coverage != nil || v.WinRate != nil || v.Conversion != nil || v.Unlocated != 1 {
		t.Fatal(v)
	}
	if v := marketSummary(rows, true); v.Coverage == nil || *v.Coverage != 1 {
		t.Fatal(v)
	}
}
