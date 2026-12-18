package webapi

import (
	"net/http"
	"strings"
)

// legacyRedirects sends the URLs of the old server-rendered pages to the pages of the website, so bookmarks and shared
// links (raffles, checklists, clubs) keep working. The query string is kept, it has the filters.
func legacyRedirects(mux *http.ServeMux) {
	redirects := map[string]string{
		"/tracker":                          "/",
		"/tracker/clubs":                    "/clubs",
		"/tracker/club/import":              "/clubs/import",
		"/tracker/club/{a}":                 "/clubs/{a}",
		"/tracker/club/{a}/stats":           "/clubs/{a}/stats",
		"/tracker/club/{a}/events":          "/clubs/{a}/events",
		"/tracker/club/{a}/members":         "/clubs/{a}/members",
		"/tracker/club/{a}/member/{b}":      "/clubs/{a}/members/{b}",
		"/tracker/club/{a}/raffle":          "/clubs/{a}?tool=raffle",
		"/tracker/club/{a}/checklist":       "/clubs/{a}?tool=checklist",
		"/tracker/club/{a}/export":          "/clubs/{a}?tool=export",
		"/tracker/club/{a}/wrapped":         "/clubs/{a}/wrapped",
		"/tracker/members":                  "/members",
		"/tracker/members/{a}":              "/members/{a}",
		"/tracker/event-stats":              "/event-stats",
		"/tracker/event/import":             "/events/import",
		"/tracker/event/{a}":                "/events/{a}",
		"/tracker/rewards":                  "/rewards",
		"/tracker/rewards/new":              "/rewards/new",
		"/tracker/rewards/{a}":              "/rewards/{a}",
		"/tracker/rewards/{a}/edit":         "/rewards/{a}/edit",
		"/tracker/rewards/{a}/codes":        "/rewards/{a}/hand-out",
		"/tracker/rewards/{a}/codes/{b}/qr": "/api/web/rewards/{a}/codes/{b}/qr",
		"/tracker/rewards/{a}/codes/{b}":    "/rewards/{a}",
		"/tracker/wrapped":                  "/wrapped",
		"/raffle":                           "/raffles",
		"/raffle/blocked":                   "/raffles/blocked",
		"/raffle/{a}":                       "/raffles/{a}",
		"/raffle/{a}/share":                 "/raffles/{a}/join",
		"/raffle/{a}/events":                "/raffles/{a}",
		"/checklist":                        "/checklists",
		"/checklist/share/{a}":              "/checklists/{a}/join",
		"/checklist/{a}":                    "/checklists/{a}",
		"/checklist/{a}/events/manage":      "/checklists/{a}",
		"/event":                            "/lookup",
		"/event/{a}":                        "/lookup/{a}",
		"/api/docs":                         "/api-docs",
	}
	for from, to := range redirects {
		mux.Handle("GET "+from, redirectTo(to))
	}

	// The fonts, music and pictures of Wrapped moved from /static into the website, and exported projects may still
	// link to them there.
	mux.HandleFunc("GET /static/{path...}", func(w http.ResponseWriter, r *http.Request) {
		file := r.PathValue("path")
		if name, ok := strings.CutPrefix(file, "wrapped/creatures/"); ok {
			file = "creatures/" + name
		}
		http.Redirect(w, r, "/"+file, http.StatusMovedPermanently)
	})
}

func redirectTo(target string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		to := target
		for _, name := range []string{"a", "b"} {
			to = strings.ReplaceAll(to, "{"+name+"}", urlPathSegment(r.PathValue(name)))
		}
		if r.URL.RawQuery != "" {
			if strings.Contains(to, "?") {
				to += "&" + r.URL.RawQuery
			} else {
				to += "?" + r.URL.RawQuery
			}
		}
		http.Redirect(w, r, to, http.StatusMovedPermanently)
	})
}

// urlPathSegment escapes a path value back into one segment, so it can't add path parts of its own.
func urlPathSegment(value string) string {
	return strings.NewReplacer("/", "%2F", "?", "%3F", "#", "%23").Replace(value)
}
