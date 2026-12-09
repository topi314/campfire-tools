package tracker

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"syscall"
	"testing"

	"github.com/topi314/campfire-tools/server/campfire"
)

func TestLogLevelFor(t *testing.T) {
	userErr := fmt.Errorf("failed to fetch events: %w", fmt.Errorf("resolve: %w", campfire.ErrInvalidEventURL))
	if got := logLevelFor(userErr); got != slog.LevelWarn {
		t.Errorf("invalid URL: got %v, want WARN", got)
	}
	if got := logLevelFor(errors.New("campfire down")); got != slog.LevelError {
		t.Errorf("other error: got %v, want ERROR", got)
	}
}

func TestClientGone(t *testing.T) {
	pipe := &net.OpError{Op: "write", Err: os.NewSyscallError("write", syscall.EPIPE)}
	if !clientGone(fmt.Errorf("readfrom: %w", pipe)) {
		t.Error("broken pipe should count as client gone")
	}
	if clientGone(errors.New("disk full")) {
		t.Error("unrelated error should not count as client gone")
	}
}
