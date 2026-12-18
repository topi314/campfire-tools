package tracker

import (
	"cmp"
	"net/http"
	"time"

	"github.com/topi314/campfire-tools/server/auth"
	"github.com/topi314/campfire-tools/server/database"
)

type webUser struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	AvatarURL   string `json:"avatarUrl"`
}

type webSettings struct {
	Timezone  string `json:"timezone"`
	HourCycle string `json:"hourCycle"`
	Theme     string `json:"theme"`
}

type webMe struct {
	User     *webUser    `json:"user"`
	Admin    bool        `json:"admin"`
	Settings webSettings `json:"settings"`
}

func newWebUser(user database.DiscordUser) webUser {
	return webUser{
		ID:          user.ID,
		Username:    user.Username,
		DisplayName: cmp.Or(user.DisplayName, user.Username),
		AvatarURL:   user.AvatarURL,
	}
}

func newWebSettings(settings database.UserSettings) webSettings {
	return webSettings{
		Timezone:  settings.Timezone,
		HourCycle: settings.HourCycle,
		Theme:     cmp.Or(settings.Theme, "system"),
	}
}

// WebMe tells the website who is logged in. Logged-out visitors get a null user, since many tools work without login.
func (h *handler) WebMe(w http.ResponseWriter, r *http.Request) {
	session := auth.GetSession(r)
	if session.UserID == "" {
		writeJSON(w, http.StatusOK, webMe{Settings: webSettings{Theme: "system"}})
		return
	}

	settings, err := h.DB.GetUserSettings(r.Context(), session.UserID)
	if err != nil {
		writeServerError(w, r, "Failed to load settings", err)
		return
	}

	user := newWebUser(session.DiscordUser)
	writeJSON(w, http.StatusOK, webMe{
		User:     &user,
		Admin:    session.Admin,
		Settings: newWebSettings(settings),
	})
}

type webTimeZoneGroup struct {
	Name  string            `json:"name"`
	Zones []webTimeZoneItem `json:"zones"`
}

type webTimeZoneItem struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// WebTimeZones lists the time zones people can pick in their settings.
func (h *handler) WebTimeZones(w http.ResponseWriter, _ *http.Request) {
	groups := make([]webTimeZoneGroup, 0, len(timeZoneGroups))
	for _, group := range timeZoneGroups {
		zones := make([]webTimeZoneItem, 0, len(group.Zones))
		for _, zone := range group.Zones {
			zones = append(zones, webTimeZoneItem{ID: zone.ID, Label: zone.Label})
		}
		groups = append(groups, webTimeZoneGroup{Name: group.Name, Zones: zones})
	}
	writeJSON(w, http.StatusOK, groups)
}

func (h *handler) WebSaveSettings(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}

	var body webSettings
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

	settings := database.UserSettings{
		UserID:    session.UserID,
		Timezone:  body.Timezone,
		HourCycle: body.HourCycle,
		Theme:     body.Theme,
	}
	if err := h.DB.SaveUserSettings(r.Context(), settings); err != nil {
		writeServerError(w, r, "Could not save settings", err)
		return
	}
	writeJSON(w, http.StatusOK, newWebSettings(settings))
}

// Logout ends the session and forgets the session cookie.
func (h *handler) Logout(w http.ResponseWriter, r *http.Request) {
	session := auth.GetSession(r)
	if session.Session.ID != "" {
		if err := h.DB.DeleteSession(r.Context(), session.Session.ID); err != nil {
			writeServerError(w, r, "Failed to log out", err)
			return
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		SameSite: http.SameSiteLaxMode,
		HttpOnly: true,
	})
	w.WriteHeader(http.StatusNoContent)
}
