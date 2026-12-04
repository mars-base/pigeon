package mcpsrv

import (
	"testing"
	"time"
)

func TestParseDateBound(t *testing.T) {
	start := time.Date(2026, 3, 5, 0, 0, 0, 0, time.Local).Unix()
	end := time.Date(2026, 3, 5, 23, 59, 59, 0, time.Local).Unix()

	cases := []struct {
		name     string
		value    string
		endOfDay bool
		want     int64
		wantErr  bool
	}{
		{name: "empty", value: "", want: 0},
		{name: "date start", value: "2026-03-05", want: start},
		{name: "date end of day", value: "2026-03-05", endOfDay: true, want: end},
		{name: "padded date", value: " 2026-03-05 ", want: start},
		{name: "rfc3339", value: "2026-03-05T12:30:00Z", want: time.Date(2026, 3, 5, 12, 30, 0, 0, time.UTC).Unix()},
		{name: "rfc3339 ignores endOfDay", value: "2026-03-05T12:30:00Z", endOfDay: true, want: time.Date(2026, 3, 5, 12, 30, 0, 0, time.UTC).Unix()},
		{name: "invalid", value: "05.03.2026", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseDateBound(tc.value, tc.endOfDay)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("parseDateBound(%q) = %d, want error", tc.value, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseDateBound(%q): %v", tc.value, err)
			}
			if got != tc.want {
				t.Fatalf("parseDateBound(%q) = %d, want %d", tc.value, got, tc.want)
			}
		})
	}
}
