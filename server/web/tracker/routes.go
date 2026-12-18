package tracker

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/topi314/campfire-tools/internal/middlewares"
	"github.com/topi314/campfire-tools/server"
)

type handler struct {
	*server.Server
	clubStatsCache *clubStatsCache
}

func Routes(srv *server.Server) http.Handler {
	h := &handler{
		Server:         srv,
		clubStatsCache: newClubStatsCache(),
	}

	fs := staticFiles(http.FileServer(h.StaticFS), srv.Reloader.CacheMiddleware)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", h.Index)

	mux.HandleFunc("GET /tracker", h.TrackerIndex)

	mux.HandleFunc("GET /admin", h.Admin)
	mux.HandleFunc("POST /admin/tokens", h.AdminTokens)
	mux.HandleFunc("POST /admin/api-tokens", h.AdminCreateAPIToken)
	mux.HandleFunc("POST /admin/api-tokens/regenerate", h.AdminRegenerateAPIToken)
	mux.HandleFunc("POST /admin/api-tokens/revoke", h.AdminRevokeAPIToken)
	mux.HandleFunc("POST /admin/whitelist", h.AdminAddWhitelistedUser)
	mux.HandleFunc("POST /admin/whitelist/remove", h.AdminRemoveWhitelistedUser)
	mux.HandleFunc("POST /admin/event-categories", h.AdminFixEventCategories)
	mux.HandleFunc("POST /admin/event-resync", h.AdminStartEventResync)
	mux.HandleFunc("POST /admin/event-resync/stop", h.AdminStopEventResync)

	mux.HandleFunc("GET /settings", h.Settings)
	mux.HandleFunc("POST /settings", h.SaveSettings)

	mux.HandleFunc("GET  /event", h.Event)
	mux.HandleFunc("POST /event", h.ShowEvent)
	mux.HandleFunc("GET  /event/{event_id}", h.GetEvent)

	mux.HandleFunc("GET  /raffle", h.Raffle)
	mux.HandleFunc("POST /raffle", h.RunRaffle)
	mux.HandleFunc("GET  /raffle/blocked", h.RaffleBlocked)
	mux.HandleFunc("POST /raffle/blocked", h.PostRaffleBlocked)
	mux.HandleFunc("POST /raffle/blocked/remove", h.PostRaffleBlockedRemove)
	mux.HandleFunc("POST /raffle/{raffle_id}", h.RerunRaffle)
	mux.HandleFunc("POST /raffle/{raffle_id}/title", h.PostRaffleTitle)
	mux.HandleFunc("GET  /raffle/{raffle_id}", h.GetRaffle)
	mux.HandleFunc("GET  /raffle/{raffle_id}/share", h.RaffleShare)
	mux.HandleFunc("GET  /raffle/{raffle_id}/winners/poll", h.RaffleWinnersPoll)
	mux.HandleFunc("GET  /raffle/{raffle_id}/events", h.AddRaffleEvents)
	mux.HandleFunc("POST /raffle/{raffle_id}/events", h.PostAddRaffleEvents)
	mux.HandleFunc("POST /raffle/{raffle_id}/events/remove", h.PostRemoveRaffleEvents)
	mux.HandleFunc("POST /raffle/{raffle_id}/confirm/{member_id}", h.ConfirmRaffleWinner)
	mux.HandleFunc("POST /raffle/{raffle_id}/unconfirm/{member_id}", h.UnconfirmRaffleWinner)
	mux.HandleFunc("POST /raffle/{raffle_id}/block/{member_id}", h.PostRaffleBlockMember)
	mux.HandleFunc("POST /raffle/{raffle_id}/unblock/{member_id}", h.PostRaffleUnblockMember)

	mux.HandleFunc("GET  /checklist", h.ChecklistIndex)
	mux.HandleFunc("POST /checklist", h.CreateChecklist)
	mux.HandleFunc("GET  /checklist/share/{token}", h.ChecklistShare)
	mux.HandleFunc("GET  /checklist/{checklist_id}", h.GetChecklist)
	mux.HandleFunc("GET  /checklist/{checklist_id}/entries/poll", h.ChecklistEntries)
	mux.HandleFunc("POST /checklist/{checklist_id}/toggle/{member_id}", h.PostChecklistToggle)
	mux.HandleFunc("POST /checklist/{checklist_id}/title", h.PostChecklistTitle)
	mux.HandleFunc("GET  /checklist/{checklist_id}/events/manage", h.GetChecklistEvents)
	mux.HandleFunc("POST /checklist/{checklist_id}/events", h.PostChecklistEvents)
	mux.HandleFunc("POST /checklist/{checklist_id}/events/remove", h.PostChecklistEventsRemove)

	mux.HandleFunc("GET  /export", h.Export)
	mux.HandleFunc("POST /export", h.DoExport)

	mux.HandleFunc("GET  /tracker/rewards", h.TrackerRewards)
	mux.HandleFunc("GET  /tracker/rewards/new", h.TrackerRewardsNew)
	mux.HandleFunc("POST /tracker/rewards/new", h.PostTrackerRewardsNew)
	mux.HandleFunc("GET /tracker/rewards/{id}", h.TrackerReward)
	mux.HandleFunc("PATCH /tracker/rewards/{id}", h.PostTrackerRewardEdit)
	mux.HandleFunc("GET /tracker/rewards/{id}/codes", h.TrackerRewardCodes)
	mux.HandleFunc("GET /tracker/rewards/{id}/edit", h.TrackerRewardEdit)
	mux.HandleFunc("POST /tracker/rewards/{id}/archive", h.TrackerRewardArchive)
	mux.HandleFunc("POST /tracker/rewards/{id}/unarchive", h.TrackerRewardUnarchive)
	mux.HandleFunc("DELETE /tracker/rewards/{id}", h.TrackerRewardDelete)
	mux.HandleFunc("GET /tracker/rewards/{id}/codes/{code_id}", h.TrackerRewardCode)
	mux.HandleFunc("DELETE /tracker/rewards/{id}/codes/{code_id}", h.TrackerRewardCodeDelete)
	mux.HandleFunc("POST /tracker/rewards/{id}/codes/{code_id}/next", h.TrackerRewardCodeNext)
	mux.HandleFunc("POST /tracker/rewards/{id}/codes/{code_id}/mark-used", h.TrackerRewardCodeMarkAsUsed)
	mux.HandleFunc("POST /tracker/rewards/{id}/codes/{code_id}/mark-unused", h.TrackerRewardCodeMarkAsUnused)
	mux.Handle("GET /tracker/rewards/{id}/codes/{code_id}/qr", middlewares.Cache(http.HandlerFunc(h.TrackerRewardCodeQR)))

	mux.HandleFunc("GET  /tracker/code/{code}", h.TrackerCode)
	mux.HandleFunc("POST /tracker/code/{code}", h.PostTrackerCode)

	mux.HandleFunc("GET /tracker/login", h.Login)
	mux.HandleFunc("GET /tracker/login/callback", h.LoginCallback)

	mux.HandleFunc("GET /tracker/clubs", h.TrackerClubs)
	mux.HandleFunc("GET /tracker/event-stats", h.TrackerEventStats)
	mux.HandleFunc("GET /tracker/members", h.TrackerMembers)
	mux.HandleFunc("GET /tracker/members/{member_id}", h.TrackerMember)

	mux.HandleFunc("GET  /tracker/club/import", h.TrackerClubImport)
	mux.HandleFunc("POST /tracker/club/import", h.TrackerClubDoImport)

	mux.HandleFunc("GET  /tracker/club/{club_id}", h.TrackerClub)
	mux.HandleFunc("GET  /tracker/club/{club_id}/refresh", h.TrackerClubRefresh)
	mux.HandleFunc("POST /tracker/club/{club_id}", h.TrackerClubUpdate)
	mux.HandleFunc("GET  /tracker/club/{club_id}/stats", h.TrackerClubStats)
	mux.HandleFunc("GET  /tracker/club/{club_id}/events", h.TrackerClubEvents)
	mux.HandleFunc("GET  /tracker/club/{club_id}/members", h.TrackerClubMembers)
	mux.HandleFunc("GET  /tracker/club/{club_id}/member/{member_id}", h.TrackerClubMember)

	mux.HandleFunc("GET /tracker/quarter-filters", h.GetQuarterFilters)

	mux.HandleFunc("GET  /tracker/club/{club_id}/export", h.TrackerClubExport)
	mux.HandleFunc("POST /tracker/club/{club_id}/export", h.DoExport)

	mux.HandleFunc("GET  /tracker/club/{club_id}/raffle", h.TrackerClubRaffle)
	mux.HandleFunc("POST /tracker/club/{club_id}/raffle", h.RunRaffle)

	mux.HandleFunc("GET  /tracker/club/{club_id}/checklist", h.TrackerClubChecklist)
	mux.HandleFunc("POST /tracker/club/{club_id}/checklist", h.CreateChecklist)

	mux.HandleFunc("GET  /tracker/wrapped", h.TrackerWrapped)
	mux.HandleFunc("GET  /tracker/club/{club_id}/wrapped", h.TrackerClubWrapped)
	mux.HandleFunc("GET  /tracker/club/{club_id}/wrapped/member/{member_id}", h.TrackerClubWrappedMember)
	mux.HandleFunc("GET  /tracker/club/{club_id}/wrapped/data", h.TrackerClubWrappedData)
	mux.HandleFunc("GET  /tracker/club/{club_id}/wrapped/poster", h.TrackerClubWrappedPoster)
	mux.HandleFunc("GET  /tracker/club/{club_id}/wrapped/saved", h.TrackerClubWrappedSaved)
	mux.HandleFunc("PUT  /tracker/club/{club_id}/wrapped/saved", h.TrackerClubWrappedSave)
	mux.HandleFunc("DELETE /tracker/club/{club_id}/wrapped/saved", h.TrackerClubWrappedDelete)
	mux.HandleFunc("GET  /tracker/wrapped/music/{name}", h.TrackerWrappedMusic)

	mux.HandleFunc("GET  /tracker/event/import", h.TrackerEventImport)
	mux.HandleFunc("POST /tracker/event/import", h.TrackerEventDoImport)

	mux.HandleFunc("GET /tracker/event/{event_id}", h.TrackerClubEvent)
	mux.HandleFunc("POST /tracker/event/{event_id}/category", h.TrackerClubEventCategory)
	mux.HandleFunc("POST /tracker/event/{event_id}/share-link", h.TrackerClubEventShareLink)
	mux.HandleFunc("GET /tracker/event/{event_id}/refresh", h.TrackerClubEventRefresh)

	mux.HandleFunc("GET  /api/docs", h.APIDocs)
	mux.HandleFunc("GET  /api/events", h.APIExportEvents)
	mux.HandleFunc("POST /api/events", h.APIImportEvents)
	mux.HandleFunc("GET  /api/clubs/{club_id}/events", h.APIClubEvents)
	mux.Handle("GET  /api/clubs/{club_id}/stats", middlewares.CacheWithMaxAge(86400)(http.HandlerFunc(h.APIClubStats)))

	mux.HandleFunc("GET /images/{image_id}", h.Image)
	mux.HandleFunc("GET /images/live/{name...}", h.LiveImage)

	mux.Handle("GET  /static/", fs)
	mux.Handle("HEAD /static/", fs)

	mux.Handle(server.ReloadRoute, srv.Reloader.Handler())

	mux.HandleFunc("/", h.NotFound)

	return middlewares.CORS(h.auth(h.apiAuth(mux)))
}

// staticFiles caches static files, except for the Wrapped scripts: they import each other without a version
// in the URL, so browsers have to check for updates or they would mix old and new scripts.
func staticFiles(files http.Handler, cache func(http.Handler) http.Handler) http.Handler {
	cached := cache(files)
	uncached := middlewares.NoCache(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/static/wrapped/") {
			uncached.ServeHTTP(w, r)
			return
		}
		cached.ServeHTTP(w, r)
	})
}

func (h *handler) NotFound(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	if err := h.Templates().ExecuteTemplate(w, "not_found.gohtml", nil); err != nil {
		slog.ErrorContext(ctx, "Failed to render not found template", slog.String("err", err.Error()))
		return
	}
}
