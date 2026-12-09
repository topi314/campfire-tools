package campfire

import "testing"

func TestErrorPaths(t *testing.T) {
	tests := []struct {
		name      string
		err       Error
		wantEvent bool
		wantClub  bool
	}{
		{"null event", Error{Message: "must not be null", Path: []any{"event"}}, true, false},
		{"club row not found", Error{Message: "row not found", Path: []any{"club"}}, false, true},
		{"nested event field", Error{Message: "must not be null", Path: []any{"event", "club"}}, false, false},
		{"no path", Error{Message: "boom"}, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isEventPath(tt.err); got != tt.wantEvent {
				t.Errorf("isEventPath = %v, want %v", got, tt.wantEvent)
			}
			if got := isClubPath(tt.err); got != tt.wantClub {
				t.Errorf("isClubPath = %v, want %v", got, tt.wantClub)
			}
		})
	}
}
