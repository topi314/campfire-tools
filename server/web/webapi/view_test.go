package webapi

import (
	"testing"
	"time"
)

func TestCalcCAProjectedCheckIns(t *testing.T) {
	from := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC).Add(-time.Second)

	tests := []struct {
		name          string
		now           time.Time
		checkIns      int
		wantProjected int
		wantRemaining int
	}{
		{"first day, no check-ins", time.Date(2027, 1, 1, 0, 5, 0, 0, time.UTC), 0, 0, 30},
		{"first day", time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC), 10, 310, 30},
		{"middle", time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC), 100, 310, 21},
		{"last day", time.Date(2027, 1, 31, 12, 0, 0, 0, time.UTC), 300, 300, 0},
		{"after", time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC), 300, 300, 0},
		{"before", time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC), 0, 0, 31},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			projected, days, remaining := calcCAProjectedCheckIns(from, to, tt.checkIns, tt.now)
			if projected != tt.wantProjected || days != 31 || remaining != tt.wantRemaining {
				t.Errorf("got projected %d, days %d, remaining %d; want %d, 31, %d", projected, days, remaining, tt.wantProjected, tt.wantRemaining)
			}
		})
	}
}
