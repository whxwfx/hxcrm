package request

import "testing"

func TestPageFromValues(t *testing.T) {
	cases := []struct {
		page, size     string
		wantPage, want int
		bad            bool
	}{
		{"", "", 1, 20, false},
		{"0", "0", 1, 20, false},
		{"-1", "-4", 1, 20, false},
		{"2", "20", 2, 20, false},
		{"10000", "100", 10000, 100, false},
		{"20000", "20", 0, 0, true},
		{"1", "500", 0, 0, true},
		{"abc", "20", 0, 0, true},
		{"1", "nope", 0, 0, true},
	}
	for _, tc := range cases {
		got, err := PageFromValues(tc.page, tc.size)
		if tc.bad {
			if err == nil {
				t.Errorf("%s %s accepted", tc.page, tc.size)
			}
			continue
		}
		if err != nil || got.Page != tc.wantPage || got.PageSize != tc.want {
			t.Errorf("%s %s -> %+v %v", tc.page, tc.size, got, err)
		}
		applied, aerr := ApplyPage(got.Page, got.PageSize)
		if aerr != nil || applied != got {
			t.Errorf("apply drifted %+v %+v %v", applied, got, aerr)
		}
	}
}

func TestAuditLimitKeepsCurrentBounds(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want int
	}{
		{"", 50}, {"0", 50}, {"-1", 50}, {"abc", 50}, {"201", 50}, {"1", 1}, {"50", 50}, {"200", 200},
	} {
		if got := AuditLimit(tc.raw); got != tc.want {
			t.Errorf("%q -> %d, want %d", tc.raw, got, tc.want)
		}
	}
}
