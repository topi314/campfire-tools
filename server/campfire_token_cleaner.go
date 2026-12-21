package server

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/disgoorg/disgo/discord"

	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

// tokenWarnings are the times before a Campfire token expires at which the webhook warns about it. Without a valid
// token nothing can be fetched from Campfire, so the last one comes shortly before.
var tokenWarnings = []time.Duration{24 * time.Hour, time.Hour}

func (s *Server) cleanup() {
	for {
		s.doNotifyExpiringCampfireTokens()
		s.doCleanupCampfireTokens()
		time.Sleep(5 * time.Minute)
	}
}

func (s *Server) doCleanupCampfireTokens() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	removed, err := s.DB.DeleteExpiredCampfireTokens(ctx)
	if err != nil {
		slog.Error("failed to cleanup expired campfire tokens", slog.Any("err", err))
		return
	}
	if len(removed) == 0 {
		return
	}

	remaining, err := s.DB.GetCampfireTokens(ctx)
	if err != nil {
		slog.Error("failed to fetch remaining campfire tokens", slog.Any("err", err))
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Removed `%d` expired Campfire token%s:\n", len(removed), plural(len(removed)))
	for _, token := range removed {
		fmt.Fprintf(&b, "- `%s`, expired %s\n", token.Email, discordTime(token.ExpiresAt, discord.TimestampStyleRelative))
	}
	b.WriteString("\n")
	b.WriteString(remainingTokens(remaining, time.Now()))
	s.SendNotification(ctx, b.String())
}

func (s *Server) doNotifyExpiringCampfireTokens() {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
	defer cancel()

	tokens, err := s.DB.GetCampfireTokens(ctx)
	if err != nil {
		slog.Error("failed to fetch campfire tokens", slog.Any("err", err))
		return
	}

	if s.sentTokenWarnings == nil {
		s.sentTokenWarnings = make(map[int]time.Duration)
	}

	now := time.Now()
	for _, token := range tokens {
		left := token.ExpiresAt.Sub(now)
		if left <= 0 {
			continue
		}

		// The closest warning that is due and wasn't sent yet. A token added an hour before it expires only gets the
		// last warning, not both at once.
		var due time.Duration
		for _, warning := range tokenWarnings {
			if left <= warning {
				due = warning
			}
		}
		if due == 0 {
			continue
		}
		if sent, ok := s.sentTokenWarnings[token.ID]; ok && sent <= due {
			continue
		}
		s.sentTokenWarnings[token.ID] = due

		var b strings.Builder
		if due == tokenWarnings[len(tokenWarnings)-1] {
			fmt.Fprintf(&b, "**The Campfire token for `%s` expires %s!**\n\n", token.Email, discordTime(token.ExpiresAt, discord.TimestampStyleRelative))
		} else {
			fmt.Fprintf(&b, "The Campfire token for `%s` expires %s (%s).\n\n", token.Email, discordTime(token.ExpiresAt, discord.TimestampStyleRelative), discordTime(token.ExpiresAt, discord.TimestampStyleShortDateTime))
		}
		b.WriteString(remainingTokens(tokens, token.ExpiresAt))
		s.SendNotification(ctx, b.String())
	}

	// Forget the tokens that are gone, so the list doesn't grow forever.
	for id := range s.sentTokenWarnings {
		if !containsToken(tokens, id) {
			delete(s.sentTokenWarnings, id)
		}
	}
}

// remainingTokens lists the tokens that are still valid after a point in time, or warns loudly when there are none.
func remainingTokens(tokens []dbsqlc.CampfireToken, after time.Time) string {
	var valid []dbsqlc.CampfireToken
	for _, token := range tokens {
		if token.ExpiresAt.After(after) {
			valid = append(valid, token)
		}
	}
	if len(valid) == 0 {
		return "**No other Campfire token is valid after that.** Importing clubs and events stops until a new one is added on the admin page."
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Still valid after that (`%d`):\n", len(valid))
	for _, token := range valid {
		fmt.Fprintf(&b, "- `%s` until %s\n", token.Email, discordTime(token.ExpiresAt, discord.TimestampStyleShortDateTime))
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func containsToken(tokens []dbsqlc.CampfireToken, id int) bool {
	for _, token := range tokens {
		if token.ID == id {
			return true
		}
	}
	return false
}

func discordTime(t time.Time, style discord.TimestampStyle) string {
	return discord.NewTimestamp(style, t).String()
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
