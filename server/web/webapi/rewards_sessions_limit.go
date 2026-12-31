package webapi

import (
	"strconv"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const (
	// claimBurst is how many people behind one address can claim codes of a session at once, like a group on the
	// venue's Wi-Fi.
	claimBurst = 20
	// claimEvery is how often another one can after that. A script draining the codes gets about 20 a minute.
	claimEvery = 3 * time.Second
	// claimLimitIdle is how long the limit of an address is kept after its last claim.
	claimLimitIdle = 10 * time.Minute
)

type claimLimit struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// claimLimiter limits the new claims of a hand-out session per address of the visitors. Coming back for codes one got
// already isn't limited.
type claimLimiter struct {
	mu        sync.Mutex
	limits    map[string]*claimLimit
	lastSweep time.Time
}

func newClaimLimiter() *claimLimiter {
	return &claimLimiter{limits: map[string]*claimLimit{}}
}

// allow tells whether a visitor from ip can claim codes of the session now, and counts it.
func (l *claimLimiter) allow(sessionID int, ip string, now time.Time) bool {
	if l == nil {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	// Limits of addresses that stopped claiming go, so the map doesn't grow forever.
	if now.Sub(l.lastSweep) > claimLimitIdle {
		for key, limit := range l.limits {
			if now.Sub(limit.lastSeen) > claimLimitIdle {
				delete(l.limits, key)
			}
		}
		l.lastSweep = now
	}

	key := ip + "|" + strconv.Itoa(sessionID)
	limit, ok := l.limits[key]
	if !ok {
		limit = &claimLimit{limiter: rate.NewLimiter(rate.Every(claimEvery), claimBurst)}
		l.limits[key] = limit
	}
	limit.lastSeen = now
	return limit.limiter.AllowN(now, 1)
}
