package service

import (
	"testing"
	"time"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
)

func TestSalesReminderCycle(t *testing.T) {
	p := entity.ReminderSetting{Frequency: "hourly", OffsetMinutes: 480, QuietStart: 22 * 60, QuietEnd: 8 * 60}
	for _, tc := range []struct{ at, want string }{
		{"2026-05-01T14:00:00Z", ""}, {"2026-05-01T23:59:00Z", ""}, {"2026-05-02T00:00:00Z", "2026-05-02T08"}, {"2026-05-02T00:59:00Z", "2026-05-02T08"},
	} {
		at, err := time.Parse(time.RFC3339, tc.at)
		if err != nil {
			t.Fatal(err)
		}
		if got := reminderCycle(p, at); got != tc.want {
			t.Errorf("%s got %q want %q", tc.at, got, tc.want)
		}
	}
	p.QuietStart, p.QuietEnd = 9*60, 10*60
	if got := reminderCycle(p, time.Date(2026, 5, 2, 1, 12, 0, 0, time.UTC)); got != "" {
		t.Fatal(got)
	}
}
