// Package geo finds the country of a point offline, from the Natural Earth country borders that rgeo embeds.
package geo

import (
	"log/slog"
	"math"
	"sync"
	"time"

	"github.com/sams96/rgeo"
)

// Country is a country by its ISO 3166-1 alpha-2 code and English name.
type Country struct {
	Code string
	Name string
}

// keepLoaded is how long the borders stay in memory after the last lookup. They take about 30 MB and a second or
// two to load, and are only needed when clubs are new or moved.
const keepLoaded = 5 * time.Minute

var (
	geocoderMu   sync.Mutex
	geocoder     *rgeo.Rgeo
	releaseTimer *time.Timer

	cacheMu sync.RWMutex
	cache   = map[[2]float64]Country{}
)

// borders loads the borders if they aren't loaded, and keeps them for keepLoaded from now. nil when they can't load.
func borders() *rgeo.Rgeo {
	geocoderMu.Lock()
	defer geocoderMu.Unlock()
	if geocoder == nil {
		r, err := rgeo.New(rgeo.Countries10)
		if err != nil {
			slog.Error("Failed to load country borders", slog.Any("err", err))
			return nil
		}
		geocoder = r
	}
	if releaseTimer == nil {
		releaseTimer = time.AfterFunc(keepLoaded, releaseBorders)
	} else {
		releaseTimer.Reset(keepLoaded)
	}
	return geocoder
}

func releaseBorders() {
	geocoderMu.Lock()
	defer geocoderMu.Unlock()
	geocoder = nil
	releaseTimer = nil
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
	r := borders()
	if r == nil {
		return Country{}
	}

	if country, ok := countryOf(r, lat, lng); ok {
		return country
	}
	// Longitude degrees get shorter towards the poles, so they are stretched to keep the probes round.
	stretch := 1 / math.Max(math.Cos(lat*math.Pi/180), 0.1)
	for _, step := range probeSteps {
		for i := range 8 {
			angle := float64(i) * math.Pi / 4
			if country, ok := countryOf(r, lat+step*math.Sin(angle), lng+step*math.Cos(angle)*stretch); ok {
				return country
			}
		}
	}
	return Country{}
}

func countryOf(r *rgeo.Rgeo, lat float64, lng float64) (Country, bool) {
	loc, err := r.ReverseGeocode([]float64{lng, lat})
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
