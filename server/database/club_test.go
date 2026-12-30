package database

import "testing"

func TestClubCountry(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{"Frankfurt", `{"location":"[8.6821, 50.1109]"}`, "DE"},
		{"Copenhagen harbour", `{"location":"[12.581599390072181, 55.685601766482186]"}`, "DK"},
		{"Stavanger", `{"location":"[5.735425419288598, 58.97289673615279]"}`, "NO"},
		{"no location", `{"location":""}`, ""},
		{"no location field", `{}`, ""},
		{"broken JSON", `{`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ClubCountry([]byte(tt.raw)); got != tt.want {
				t.Errorf("ClubCountry(%s) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}
