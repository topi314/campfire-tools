package geo

import "testing"

func TestCountryAt(t *testing.T) {
	tests := []struct {
		name     string
		lat, lng float64
		want     string
	}{
		{"Hamburg", 53.58489627216871, 10.077638733558834, "DE"},
		{"Paris", 48.8566, 2.3522, "FR"},
		{"Stavanger harbour", 58.97289673615279, 5.735425419288598, "NO"},
		{"Taipei", 25.033, 121.5654, "TW"},
		{"Copenhagen harbour", 55.685601766482186, 12.581599390072181, "DK"},
		{"Malta", 35.862582816141924, 14.554212477685828, "MT"},
		{"Atlantic", 30, -40, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			country, _ := CountryAt(tt.lat, tt.lng)
			if country.Code != tt.want {
				t.Errorf("CountryAt(%v, %v) = %q, want %q", tt.lat, tt.lng, country.Code, tt.want)
			}
		})
	}
}

func TestBordersReleased(t *testing.T) {
	if borders() == nil {
		t.Fatal("borders didn't load")
	}
	releaseBorders()
	geocoderMu.Lock()
	released := geocoder == nil
	geocoderMu.Unlock()
	if !released {
		t.Fatal("borders weren't released")
	}
	// They load again on the next lookup.
	if country, ok := CountryAt(52.52, 13.405); !ok || country.Code != "DE" {
		t.Fatalf("CountryAt after release = %v, %v", country, ok)
	}
}
