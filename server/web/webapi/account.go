package webapi

import (
	"cmp"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/topi314/campfire-tools/server/auth"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

type userView struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	AvatarURL   string `json:"avatarUrl"`
}

type userSettings struct {
	Timezone  string `json:"timezone"`
	HourCycle string `json:"hourCycle"`
	Theme     string `json:"theme"`
}

type currentUser struct {
	User     *userView    `json:"user"`
	Admin    bool         `json:"admin"`
	Settings userSettings `json:"settings"`
	// CartoAPIKey and EsriAPIKey are added to the URLs of the map tiles, see config.MapConfig.
	CartoAPIKey string `json:"cartoApiKey"`
	EsriAPIKey  string `json:"esriApiKey"`
}

func newUserView(user database.DiscordUser) userView {
	return userView{
		ID:          user.ID,
		Username:    user.Username,
		DisplayName: cmp.Or(user.DisplayName, user.Username),
		AvatarURL:   user.AvatarURL,
	}
}

func newUserSettings(settings dbsqlc.GetUserSettingsRow) userSettings {
	return userSettings{
		Timezone:  settings.Timezone,
		HourCycle: settings.HourCycle,
		Theme:     cmp.Or(settings.Theme, "system"),
	}
}

// getMe tells the website who is logged in. Logged-out visitors get a null user, since many tools work without login.
func (h *handler) getMe(w http.ResponseWriter, r *http.Request) {
	session := auth.GetSession(r)
	if session.UserID == "" {
		writeJSON(w, http.StatusOK, currentUser{Settings: userSettings{Theme: "system"}})
		return
	}

	settings, err := h.DB.GetUserSettings(r.Context(), session.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		settings = dbsqlc.GetUserSettingsRow{UserID: session.UserID}
	} else if err != nil {
		writeServerError(w, r, "Failed to load settings", err)
		return
	}

	user := newUserView(session.DiscordUser)
	writeJSON(w, http.StatusOK, currentUser{
		User:        &user,
		Admin:       session.Admin,
		Settings:    newUserSettings(settings),
		CartoAPIKey: h.Cfg.Map.CartoAPIKey,
		EsriAPIKey:  h.Cfg.Map.EsriAPIKey,
	})
}

type timeZoneGroupView struct {
	Name  string         `json:"name"`
	Zones []timeZoneView `json:"zones"`
}

type timeZoneView struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// listTimeZones lists the time zones people can pick in their settings.
func (h *handler) listTimeZones(w http.ResponseWriter, _ *http.Request) {
	groups := make([]timeZoneGroupView, 0, len(timeZoneGroups))
	for _, group := range timeZoneGroups {
		zones := make([]timeZoneView, 0, len(group.Zones))
		for _, zone := range group.Zones {
			zones = append(zones, timeZoneView{ID: zone.ID, Label: zone.Label})
		}
		groups = append(groups, timeZoneGroupView{Name: group.Name, Zones: zones})
	}
	writeJSON(w, http.StatusOK, groups)
}

func (h *handler) saveSettings(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}

	var body userSettings
	if !decodeJSON(w, r, &body) {
		return
	}

	if body.Timezone != "" {
		if _, err := time.LoadLocation(body.Timezone); err != nil || !knownTimeZone(body.Timezone) {
			writeError(w, http.StatusBadRequest, "Choose a time zone from the list.")
			return
		}
	}
	if body.HourCycle != "" && body.HourCycle != "h12" && body.HourCycle != "h23" {
		writeError(w, http.StatusBadRequest, "Choose a clock style from the list.")
		return
	}
	if body.Theme != "system" && body.Theme != "light" && body.Theme != "dark" {
		writeError(w, http.StatusBadRequest, "Choose a theme from the list.")
		return
	}

	settings := dbsqlc.SaveUserSettingsParams{
		UserID:    session.UserID,
		Timezone:  body.Timezone,
		HourCycle: body.HourCycle,
		Theme:     body.Theme,
	}
	if err := h.DB.SaveUserSettings(r.Context(), settings); err != nil {
		writeServerError(w, r, "Could not save settings", err)
		return
	}
	writeJSON(w, http.StatusOK, newUserSettings(dbsqlc.GetUserSettingsRow(settings)))
}

type timeZoneOption struct {
	ID    string
	Label string
}

type timeZoneGroup struct {
	Name  string
	Zones []timeZoneOption
}

var timeZoneGroups = []timeZoneGroup{
	{Name: "UTC", Zones: []timeZoneOption{{ID: "UTC", Label: "UTC"}}},
	{Name: "Africa", Zones: []timeZoneOption{
		{ID: "Africa/Cairo", Label: "Cairo"},
		{ID: "Africa/Johannesburg", Label: "Johannesburg"},
	}},
	{Name: "America", Zones: []timeZoneOption{
		{ID: "America/Los_Angeles", Label: "Los Angeles"},
		{ID: "America/Denver", Label: "Denver"},
		{ID: "America/Chicago", Label: "Chicago"},
		{ID: "America/New_York", Label: "New York"},
		{ID: "America/Toronto", Label: "Toronto"},
		{ID: "America/Mexico_City", Label: "Mexico City"},
		{ID: "America/Sao_Paulo", Label: "São Paulo"},
	}},
	{Name: "Asia", Zones: []timeZoneOption{
		{ID: "Asia/Dubai", Label: "Dubai"},
		{ID: "Asia/Kolkata", Label: "Kolkata"},
		{ID: "Asia/Bangkok", Label: "Bangkok"},
		{ID: "Asia/Singapore", Label: "Singapore"},
		{ID: "Asia/Shanghai", Label: "Shanghai"},
		{ID: "Asia/Tokyo", Label: "Tokyo"},
		{ID: "Asia/Seoul", Label: "Seoul"},
	}},
	{Name: "Australia", Zones: []timeZoneOption{
		{ID: "Australia/Perth", Label: "Perth"},
		{ID: "Australia/Sydney", Label: "Sydney"},
	}},
	{Name: "Europe", Zones: []timeZoneOption{
		{ID: "Europe/London", Label: "London"},
		{ID: "Europe/Dublin", Label: "Dublin"},
		{ID: "Europe/Lisbon", Label: "Lisbon"},
		{ID: "Europe/Madrid", Label: "Madrid"},
		{ID: "Europe/Paris", Label: "Paris"},
		{ID: "Europe/Amsterdam", Label: "Amsterdam"},
		{ID: "Europe/Berlin", Label: "Berlin"},
		{ID: "Europe/Rome", Label: "Rome"},
		{ID: "Europe/Warsaw", Label: "Warsaw"},
		{ID: "Europe/Athens", Label: "Athens"},
		{ID: "Europe/Helsinki", Label: "Helsinki"},
		{ID: "Europe/Istanbul", Label: "Istanbul"},
	}},
	{Name: "Pacific", Zones: []timeZoneOption{
		{ID: "Pacific/Honolulu", Label: "Honolulu"},
		{ID: "Pacific/Auckland", Label: "Auckland"},
	}},
}

func knownTimeZone(id string) bool {
	for _, group := range timeZoneGroups {
		for _, zone := range group.Zones {
			if zone.ID == id {
				return true
			}
		}
	}
	return false
}
