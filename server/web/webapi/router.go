package webapi

import (
	"log/slog"
	"net/http"
	"net/url"

	"github.com/topi314/campfire-tools/frontend"
	"github.com/topi314/campfire-tools/internal/middlewares"
	"github.com/topi314/campfire-tools/server"
	"github.com/topi314/campfire-tools/server/web/api"
)

type handler struct {
	*server.Server
	// claims limits how fast people behind one address claim codes of a hand-out session.
	claims *claimLimiter
}

// Routes serves the tracker site: the website, its API under /api/web, the public token API under /api, the login and
// the image proxy.
func Routes(srv *server.Server) http.Handler {
	h := &handler{Server: srv, claims: newClaimLimiter()}

	mux := http.NewServeMux()

	// Login with Discord. The callback path is registered with Discord, so it keeps its old place.
	mux.HandleFunc("GET /tracker/login", h.login)
	mux.HandleFunc("GET /tracker/login/callback", h.loginCallback)
	mux.HandleFunc("POST /auth/logout", h.logout)
	h.devLoginRoutes(mux)

	// The public API, with API tokens. The website API under /api/web/ is more specific and stays here.
	mux.Handle("/api/", api.Handler(srv))

	mux.HandleFunc("GET /images/{image_id}", h.getImage)
	mux.HandleFunc("GET /images/live/{name...}", h.getLiveImage)

	h.apiRoutes(mux)
	legacyRedirects(mux)

	// Everything else is a page of the website.
	website := websiteHandler()
	mux.Handle("/", website)
	mux.Handle("GET /{$}", h.rewardsHome(website))

	return middlewares.CORS(middlewares.GzipJSON(h.loadSession(h.sameOrigin(mux))))
}

// apiRoutes registers the API of the website, all of it under /api/web.
func (h *handler) apiRoutes(mux *http.ServeMux) {
	// Account
	mux.HandleFunc("GET /api/web/me", h.getMe)
	mux.HandleFunc("GET /api/web/settings/timezones", h.listTimeZones)
	mux.HandleFunc("PUT /api/web/settings", h.saveSettings)

	// Clubs
	mux.HandleFunc("GET /api/web/clubs", h.listClubs)
	mux.HandleFunc("GET /api/web/clubs/pinned", h.listPinnedClubs)
	mux.HandleFunc("PUT /api/web/clubs/pinned", h.orderPinnedClubs)
	mux.HandleFunc("GET /api/web/clubs/{club_id}", h.getClub)
	mux.HandleFunc("PATCH /api/web/clubs/{club_id}", h.updateClub)
	mux.HandleFunc("POST /api/web/clubs/{club_id}/refresh", h.refreshClub)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/overview", h.getClubOverview)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/filters", h.getClubFilters)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/stats", h.getClubStats)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/stats/members", h.getClubMemberStats)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/stats/member-counts", h.getClubMemberCounts)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/stats/digital-codes", h.getClubDigitalCodes)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/stats/league-goals", h.getClubLeagueGoals)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/events", h.listClubEvents)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/event-options", h.listClubEventOptions)
	mux.HandleFunc("POST /api/web/clubs/{club_id}/export", h.exportClubEvents)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/members", h.listClubMembers)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/members/{member_id}", h.getClubMember)
	mux.HandleFunc("GET /api/web/club-imports", h.listClubImports)
	mux.HandleFunc("POST /api/web/club-imports", h.importClub)
	mux.HandleFunc("POST /api/web/club-imports/{job_id}/retry", h.retryClubImport)

	// Events and members
	mux.HandleFunc("POST /api/web/events/import", h.importEvents)
	mux.HandleFunc("GET /api/web/events/{event_id}", h.getEvent)
	mux.HandleFunc("GET /api/web/events/{event_id}/members", h.listEventMembers)
	mux.HandleFunc("PUT /api/web/events/{event_id}/category", h.setEventCategory)
	mux.HandleFunc("POST /api/web/events/{event_id}/share-link", h.createEventShareLink)
	mux.HandleFunc("POST /api/web/events/{event_id}/refresh", h.refreshEvent)
	mux.HandleFunc("GET /api/web/event-stats", h.getEventStats)
	mux.HandleFunc("GET /api/web/lookup", h.lookupEvent)
	mux.HandleFunc("GET /api/web/lookup/{event_id}", h.lookupEvent)
	mux.HandleFunc("POST /api/web/export", h.exportEvents)
	mux.HandleFunc("GET /api/web/members", h.searchMembers)
	mux.HandleFunc("GET /api/web/members/{member_id}", h.getMember)

	// Raffles
	mux.HandleFunc("GET /api/web/raffles", h.listRaffles)
	mux.HandleFunc("POST /api/web/raffles", h.createRaffle)
	mux.HandleFunc("GET /api/web/raffles/{token}", h.getRaffle)
	mux.HandleFunc("PATCH /api/web/raffles/{token}", h.updateRaffle)
	mux.HandleFunc("POST /api/web/raffles/{token}/join", h.joinRaffle)
	mux.HandleFunc("POST /api/web/raffles/{token}/events", h.addRaffleEvents)
	mux.HandleFunc("POST /api/web/raffles/{token}/events/remove", h.removeRaffleEvents)
	mux.HandleFunc("POST /api/web/raffles/{token}/draw", h.drawRaffle)
	mux.HandleFunc("GET /api/web/raffles/{token}/winners", h.getRaffleWinners)
	mux.HandleFunc("POST /api/web/raffles/{token}/winners/{member_id}/confirm", h.confirmRaffleWinner)
	mux.HandleFunc("POST /api/web/raffles/{token}/winners/{member_id}/unconfirm", h.unconfirmRaffleWinner)
	mux.HandleFunc("POST /api/web/raffles/{token}/block/{member_id}", h.blockRaffleMember)
	mux.HandleFunc("POST /api/web/raffles/{token}/unblock/{member_id}", h.unblockRaffleMember)
	mux.HandleFunc("GET /api/web/raffle-blocklist", h.getBlocklist)
	mux.HandleFunc("GET /api/web/raffle-blocklist/search", h.searchBlocklist)
	mux.HandleFunc("POST /api/web/raffle-blocklist", h.addToBlocklist)
	mux.HandleFunc("DELETE /api/web/raffle-blocklist/{member_id}", h.removeFromBlocklist)

	// Checklists
	mux.HandleFunc("GET /api/web/checklists", h.listChecklists)
	mux.HandleFunc("POST /api/web/checklists", h.createChecklist)
	mux.HandleFunc("GET /api/web/checklists/{checklist_id}", h.getChecklist)
	mux.HandleFunc("PATCH /api/web/checklists/{checklist_id}", h.updateChecklist)
	mux.HandleFunc("POST /api/web/checklists/{checklist_id}/join", h.joinChecklist)
	mux.HandleFunc("POST /api/web/checklists/{checklist_id}/entries/{member_id}", h.toggleChecklistEntry)
	mux.HandleFunc("POST /api/web/checklists/{checklist_id}/events", h.addChecklistEvents)
	mux.HandleFunc("POST /api/web/checklists/{checklist_id}/events/remove", h.removeChecklistEvents)

	// Rewards
	mux.HandleFunc("GET /api/web/rewards", h.listRewards)
	mux.HandleFunc("POST /api/web/rewards", h.createReward)
	mux.HandleFunc("GET /api/web/rewards/{id}", h.getReward)
	mux.HandleFunc("PATCH /api/web/rewards/{id}", h.updateReward)
	mux.HandleFunc("DELETE /api/web/rewards/{id}", h.deleteReward)
	mux.HandleFunc("POST /api/web/rewards/{id}/archive", h.archiveReward)
	mux.HandleFunc("POST /api/web/rewards/{id}/unarchive", h.unarchiveReward)
	mux.HandleFunc("GET /api/web/rewards/{id}/hand-out", h.getRewardHandOut)
	mux.HandleFunc("POST /api/web/rewards/{id}/codes/{code_id}/mark-used", h.markRewardCodeUsed)
	mux.HandleFunc("POST /api/web/rewards/{id}/codes/{code_id}/mark-unused", h.markRewardCodeUnused)
	mux.HandleFunc("DELETE /api/web/rewards/{id}/codes/{code_id}", h.deleteRewardCode)
	// The QR code is a picture, the website shows it with an <img>.
	mux.Handle("GET /api/web/rewards/{id}/codes/{code_id}/qr", middlewares.Cache(http.HandlerFunc(h.getRewardCodeQR)))
	// The redeem page is public; people open it by scanning the QR code of a reward.
	mux.HandleFunc("GET /api/web/redeem", h.redeem)

	// Hand-out sessions
	mux.HandleFunc("GET /api/web/handout-sessions", h.listHandoutSessions)
	mux.HandleFunc("POST /api/web/handout-sessions", h.createHandoutSession)
	mux.HandleFunc("GET /api/web/handout-sessions/{id}", h.getHandoutSession)
	mux.HandleFunc("PATCH /api/web/handout-sessions/{id}", h.updateHandoutSession)
	mux.HandleFunc("DELETE /api/web/handout-sessions/{id}", h.deleteHandoutSession)
	mux.HandleFunc("POST /api/web/handout-sessions/{id}/stop", h.stopHandoutSession)
	mux.HandleFunc("POST /api/web/handout-sessions/{id}/pause", h.pauseHandoutSession)
	mux.HandleFunc("POST /api/web/handout-sessions/{id}/resume", h.resumeHandoutSession)
	mux.HandleFunc("POST /api/web/handout-sessions/{id}/extend", h.extendHandoutSession)
	mux.HandleFunc("GET /api/web/handout-sessions/{id}/link", h.getHandoutSessionLink)
	mux.HandleFunc("GET /api/web/handout-sessions/{id}/qr", h.getHandoutSessionQR)
	// The claim page is public; people open it by scanning the QR code of a session.
	mux.HandleFunc("POST /api/web/claim/{code}/status", h.getClaim)
	mux.HandleFunc("POST /api/web/claim/{code}", h.claimHandoutSession)

	// Wrapped
	mux.HandleFunc("GET /api/web/wrapped", h.listWrapped)
	mux.HandleFunc("GET /api/web/wrapped/music/{name}", h.getWrappedMusic)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/wrapped/info", h.getWrappedInfo)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/wrapped/data", h.getWrappedData)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/wrapped/member/{member_id}", h.getWrappedMember)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/wrapped/poster", h.getWrappedPoster)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/wrapped/saved", h.getSavedWrapped)
	mux.HandleFunc("PUT /api/web/clubs/{club_id}/wrapped/saved", h.saveWrapped)
	mux.HandleFunc("DELETE /api/web/clubs/{club_id}/wrapped/saved", h.deleteWrapped)

	// Admin
	mux.HandleFunc("GET /api/web/admin", h.getAdmin)
	mux.HandleFunc("POST /api/web/admin/api-tokens", h.createAPIToken)
	mux.HandleFunc("POST /api/web/admin/api-tokens/{id}/regenerate", h.regenerateAPIToken)
	mux.HandleFunc("POST /api/web/admin/api-tokens/{id}/revoke", h.revokeAPIToken)
	mux.HandleFunc("POST /api/web/admin/whitelist", h.addWhitelistedUser)
	mux.HandleFunc("DELETE /api/web/admin/whitelist/{user_id}", h.removeWhitelistedUser)
	mux.HandleFunc("POST /api/web/admin/event-categories/fix", h.fixEventCategories)
	mux.HandleFunc("GET /api/web/admin/event-resync", h.getEventResync)
	mux.HandleFunc("POST /api/web/admin/event-resync", h.startEventResync)
	mux.HandleFunc("POST /api/web/admin/event-resync/stop", h.stopEventResync)
	mux.HandleFunc("POST /api/web/admin/campfire-tokens", h.addCampfireToken)

	// Unknown API paths get a JSON 404 instead of the website.
	mux.HandleFunc("/api/web/", notFound)
}

// rewardsHome sends visitors of the rewards domain from its start page to the redeem page, which is all they need
// there. Other visitors get the start page of the website.
func (h *handler) rewardsHome(website http.Handler) http.Handler {
	rewards, _ := url.Parse(h.Cfg.Server.PublicRewardsURL)
	tracker, _ := url.Parse(h.Cfg.Server.PublicTrackerURL)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rewards != nil && rewards.Host != "" && (tracker == nil || rewards.Host != tracker.Host) && r.Host == rewards.Host {
			http.Redirect(w, r, "/redeem", http.StatusFound)
			return
		}
		website.ServeHTTP(w, r)
	})
}

func notFound(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusNotFound, "Not found")
}

// websiteHandler serves the embedded Nuxt website. Paths that aren't files get the app shell, and the website shows
// the page for them.
func websiteHandler() http.Handler {
	handler, err := frontend.Handler()
	if err != nil {
		slog.Error("Failed to load the embedded website", slog.Any("err", err))
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "The website is not available", http.StatusInternalServerError)
		})
	}
	return handler
}
