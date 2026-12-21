package campfire

import (
	"encoding/json"
	"strconv"
	"strings"
)

// ParseLocation parses Campfire's location string as [longitude, latitude].
func ParseLocation(location string) (lat float64, lng float64, ok bool) {
	location = strings.TrimSpace(location)
	if location == "" {
		return 0, 0, false
	}

	// Campfire stores location as [longitude, latitude].
	var coords []float64
	if err := json.Unmarshal([]byte(location), &coords); err == nil && len(coords) >= 2 {
		return coords[1], coords[0], true
	}

	trimmed := strings.Trim(location, "[]() ")
	parts := strings.Split(trimmed, ",")
	if len(parts) < 2 {
		return 0, 0, false
	}

	lng, errLng := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	lat, errLat := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if errLat != nil || errLng != nil {
		return 0, 0, false
	}
	return lat, lng, true
}
