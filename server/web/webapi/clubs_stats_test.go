package webapi

import (
	"testing"
	"time"
)

func TestDigitalCodeCount(t *testing.T) {
	june := time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC)
	july := time.Date(2026, time.July, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		date     time.Time
		checkIns int
		want     int
	}{
		{june, 0, 0},
		{june, 400, 100},
		{june, 1000, 250},
		{june, 4000, 250},
		{july, 400, 140},
		{july, 800, 280},
		{july, 1132, 300},
	}
	for _, tt := range tests {
		if got := digitalCodeCount(tt.date, tt.checkIns); got != tt.want {
			t.Errorf("digitalCodeCount(%s, %d) = %d, want %d", tt.date.Format("2006-01"), tt.checkIns, got, tt.want)
		}
	}
}
