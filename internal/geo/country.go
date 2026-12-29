// Package geo finds the country of a point offline, from the Natural Earth country borders that rgeo embeds.
package geo

import (
	"log/slog"
	"math"
	"sync"

	"github.com/sams96/rgeo"
)

// Country is a country by its ISO 3166-1 alpha-2 code and English name.
type Country struct {
	Code string
	Name string
}

var (
	loadOnce sync.Once
	geocoder *rgeo.Rgeo

	cacheMu sync.RWMutex
	cache   = map[[2]float64]Country{}
)

// Load reads the borders, which takes a second or two. Call it at start so the first lookup doesn't wait for it.
func Load() {
	loadOnce.Do(func() {
		r, err := rgeo.New(rgeo.Countries10)
		if err != nil {
			slog.Error("Failed to load country borders", slog.Any("err", err))
			return
		}
		geocoder = r
	})
}

// fixedCodes are countries Natural Earth has no plain ISO code for.
var fixedCodes = map[string]string{
	"France": "FR",
	"Norway": "NO",
	"Taiwan": "TW",
	"Kosovo": "XK",
}

// probeSteps are the distances in degrees of latitude around a point that are tried when the point itself is in no
// country. Places at a harbour, a river or a coast are often just outside the simplified borders.
var probeSteps = []float64{0.01, 0.03, 0.1}

// CountryAt is the country at the given point, or the one of a point close by. ok is false when there is none, like
// out at sea.
func CountryAt(lat float64, lng float64) (Country, bool) {
	key := [2]float64{lat, lng}
	cacheMu.RLock()
	country, cached := cache[key]
	cacheMu.RUnlock()
	if cached {
		return country, country.Code != ""
	}

	country = lookup(lat, lng)
	cacheMu.Lock()
	cache[key] = country
	cacheMu.Unlock()
	return country, country.Code != ""
}

func lookup(lat float64, lng float64) Country {
	Load()
	if geocoder == nil {
		return Country{}
	}

	if country, ok := countryOf(lat, lng); ok {
		return country
	}
	// Longitude degrees get shorter towards the poles, so they are stretched to keep the probes round.
	stretch := 1 / math.Max(math.Cos(lat*math.Pi/180), 0.1)
	for _, step := range probeSteps {
		for i := range 8 {
			angle := float64(i) * math.Pi / 4
			if country, ok := countryOf(lat+step*math.Sin(angle), lng+step*math.Cos(angle)*stretch); ok {
				return country
			}
		}
	}
	return Country{}
}

func countryOf(lat float64, lng float64) (Country, bool) {
	loc, err := geocoder.ReverseGeocode([]float64{lng, lat})
	if err != nil {
		return Country{}, false
	}
	code := loc.CountryCode2
	if fixed, ok := fixedCodes[loc.Country]; ok {
		code = fixed
	}
	if len(code) != 2 {
		return Country{}, false
	}
	return Country{Code: code, Name: loc.Country}, true
}
