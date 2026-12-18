package server

import (
	"bytes"
	"html/template"
	"strings"
	"testing"
	"time"

	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/web/models"
)

func TestAdminTemplateShowsAPITokens(t *testing.T) {
	root := template.New("templates").Funcs(templateFuncs).Option("missingkey=error")
	template.Must(root.New("live_reload_script").Parse(""))
	tpl := template.Must(root.ParseFS(
		templates,
		"web/templates/*.gohtml",
		"web/tracker/templates/*.gohtml",
		"web/rewards/templates/*.gohtml",
	))

	now := time.Now()
	// Mirrors tracker.AdminVars, which can't be imported here.
	vars := struct {
		APITokens          []database.APITokenWithUsage
		NewAPIToken        string
		APITokenError      string
		APIRequireToken    bool
		Tokens             []models.Token
		WhitelistedUsers   []database.WhitelistedUserWithDiscordUser
		OutdatedCategories int
		Resync             EventResyncStatus
		Success            string
		Errors             []string
	}{
		APITokens: []database.APITokenWithUsage{
			{
				APIToken:   database.APIToken{ID: 1, Prefix: "cft_ABCD", Comment: "Club bot", CreatedAt: now},
				Requests:   3,
				LastUsedAt: &now,
				Usage: []database.APITokenUsage{
					{TokenID: 1, Path: "GET /api/clubs/{club_id}/stats", Count: 3, LastUsedAt: now},
				},
			},
			{
				APIToken: database.APIToken{ID: 2, Prefix: "cft_EFGH", Comment: "Old script", CreatedAt: now, RevokedAt: &now},
			},
		},
		NewAPIToken:   "cft_NEWTOKEN",
		APITokenError: "A comment is required",
	}

	var buf bytes.Buffer
	if err := tpl.ExecuteTemplate(&buf, "admin.gohtml", vars); err != nil {
		t.Fatal(err)
	}
	html := buf.String()
	for _, want := range []string{"Club bot", "cft_ABCD", "GET /api/clubs/{club_id}/stats", "Revoked", `data-copy="cft_NEWTOKEN"`, "A comment is required", "Campfire Tokens"} {
		if !strings.Contains(html, want) {
			t.Errorf("admin page misses %q", want)
		}
	}
}
