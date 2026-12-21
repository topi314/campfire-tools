package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

var ErrSessionExpired = errors.New("session expired")

// SessionWithUser is a session with its Discord user, what the auth middleware puts into the request context. Its
// Admin is set again from the config on every request.
type SessionWithUser = dbsqlc.GetSessionWithUserRow

// GetSession returns the session with its Discord user, or ErrSessionExpired when it is expired.
func (d *Database) GetSession(ctx context.Context, sessionID string) (*SessionWithUser, error) {
	session, err := d.Queries.GetSessionWithUser(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	if session.ExpiresAt.Before(time.Now()) {
		return nil, ErrSessionExpired
	}

	return &session, nil
}
