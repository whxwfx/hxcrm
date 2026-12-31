package clock

import (
	"testing"
	"time"
)

func TestManualClockAdvancesIndependently(t *testing.T) {
	start := time.Date(2026, 12, 18, 8, 0, 0, 0, time.FixedZone("CST", 8*3600))
	clk := NewManual(start)
	if !clk.Now().Equal(start.UTC()) {
		t.Fatalf("now = %s", clk.Now())
	}
	clk.Advance(2 * time.Minute)
	if got := clk.Now(); !got.Equal(start.UTC().Add(2 * time.Minute)) {
		t.Fatalf("advanced = %s", got)
	}
	if (System{}).Now().IsZero() {
		t.Fatal("system clock returned zero")
	}
}
