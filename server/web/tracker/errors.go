package tracker

import (
	"errors"
	"log/slog"
	"syscall"

	"github.com/topi314/campfire-tools/server/campfire"
)

// clientGone reports whether a response write failed because the client closed the connection.
func clientGone(err error) bool {
	return errors.Is(err, syscall.EPIPE) || errors.Is(err, syscall.ECONNRESET)
}

// logLevelFor logs errors caused by user input (a pasted link that isn't an event) as warnings:
// the user already sees the message, and there is nothing to fix on our side.
func logLevelFor(err error) slog.Level {
	if errors.Is(err, campfire.ErrInvalidEventURL) || errors.Is(err, campfire.ErrUnsupportedMeetup) {
		return slog.LevelWarn
	}
	return slog.LevelError
}
