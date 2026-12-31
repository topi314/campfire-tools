package webapi

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

func testHandoutSession(static bool) dbsqlc.HandoutSession {
	return dbsqlc.HandoutSession{
		Token:      "abcdefghijklmnop",
		Secret:     "secret",
		StaticQR:   static,
		QRInterval: 10,
		QRValid:    120,
	}
}

func TestHandoutSessionLinkValid(t *testing.T) {
	g := testHandoutSession(false)
	shown := time.Unix(1_000_000, 0)
	code := handoutSessionCode(g, handoutSessionWindow(g, shown))
	token, signature := splitHandoutSessionCode(code)
	if token != g.Token || len(signature) != handoutSessionSignatureLength {
		t.Fatalf("code %q splits into %q and %q", code, token, signature)
	}

	tests := []struct {
		name      string
		signature string
		at        time.Time
		want      bool
	}{
		{"while shown", signature, shown.Add(5 * time.Second), true},
		{"after it changed", signature, shown.Add(60 * time.Second), true},
		{"just before it expires", signature, shown.Add(119 * time.Second), true},
		{"expired", signature, shown.Add(121 * time.Second), false},
		{"clock a bit behind", signature, shown.Add(-3 * time.Second), true},
		{"from the future", signature, shown.Add(-time.Minute), false},
		{"no signature on a changing QR code", "", shown, false},
		{"bad signature", "AAAAAAAA", shown, false},
		{"wrong length", "nope", shown, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := handoutSessionLinkValid(g, tt.signature, tt.at); got != tt.want {
				t.Errorf("handoutSessionLinkValid() = %v, want %v", got, tt.want)
			}
		})
	}

	other := g
	other.Secret = "other"
	if handoutSessionLinkValid(other, signature, shown) {
		t.Error("a link signed by another session is valid")
	}
}

func TestHandoutSessionStaticLink(t *testing.T) {
	g := testHandoutSession(true)
	code := handoutSessionCode(g, 123)
	if code != g.Token {
		t.Errorf("static code = %q, want the token", code)
	}
	if _, signature := splitHandoutSessionCode(code); !handoutSessionLinkValid(g, signature, time.Now()) {
		t.Error("the static link is not valid")
	}
}

func TestDeviceTags(t *testing.T) {
	const tag = "abcdefghijklmnopqrstuvwx"
	const other = "0123456789abcdefghijklmn"

	r := httptest.NewRequest("POST", "/", nil)
	if tags := deviceTags(r, "short"); len(tags) != 0 {
		t.Errorf("invalid tag accepted: %v", tags)
	}

	r.Header.Set("Cookie", deviceTagCookie+"="+tag)
	if tags := deviceTags(r, tag); len(tags) != 1 || tags[0] != tag {
		t.Errorf("same tag twice: %v", tags)
	}
	if tags := deviceTags(r, other); len(tags) != 2 || tags[0] != tag || tags[1] != other {
		t.Errorf("cookie must come first: %v", tags)
	}
}

func TestClientIP(t *testing.T) {
	r := httptest.NewRequest("POST", "/", nil)
	r.RemoteAddr = "[2001:db8:1:2:3:4:5:6]:1234"
	if got := clientIP(r, 0); got != "2001:db8:1:2::/64" {
		t.Errorf("clientIP() = %q", got)
	}

	// The visitor made up the first entry; the proxy in front added the second.
	r.RemoteAddr = "10.0.0.1:443"
	r.Header.Set("X-Forwarded-For", "6.6.6.6, 203.0.113.7")
	for proxies, want := range map[int]string{0: "10.0.0.1", 1: "203.0.113.7", 2: "6.6.6.6", 3: "10.0.0.1"} {
		if got := clientIP(r, proxies); got != want {
			t.Errorf("clientIP(%d proxies) = %q, want %q", proxies, got, want)
		}
	}
}

func TestClaimLimiter(t *testing.T) {
	l := newClaimLimiter()
	now := time.Unix(1_000_000, 0)
	for i := range claimBurst {
		if !l.allow(1, "203.0.113.7", now) {
			t.Fatalf("claim %d of a burst was limited", i+1)
		}
	}
	if l.allow(1, "203.0.113.7", now) {
		t.Error("a claim over the burst was allowed")
	}
	if !l.allow(2, "203.0.113.7", now) || !l.allow(1, "203.0.113.8", now) {
		t.Error("another session or address was limited too")
	}
	if !l.allow(1, "203.0.113.7", now.Add(claimEvery)) {
		t.Error("no claim allowed again after waiting")
	}
}

func TestAnswerTag(t *testing.T) {
	claim := &dbsqlc.HandoutClaim{}
	if got := answerTag([]string{"tag"}, claim); got != "tag" {
		t.Errorf("a device keeps its tag, got %q", got)
	}
	if got := answerTag(nil, claim); got != "" {
		t.Errorf("a device found by its fingerprint gets no tag, got %q", got)
	}
	if got := answerTag(nil, nil); len(got) != deviceTagLength {
		t.Errorf("a new device gets a new tag, got %q", got)
	}
}

func TestHandoutSessionStatus(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	tests := []struct {
		name       string
		start, end time.Time
		paused     bool
		want       handoutSessionStatus
	}{
		{"upcoming", now.Add(time.Hour), now.Add(2 * time.Hour), false, handoutSessionUpcoming},
		{"active", now.Add(-time.Hour), now.Add(time.Hour), false, handoutSessionActive},
		{"ended", now.Add(-2 * time.Hour), now.Add(-time.Hour), false, handoutSessionEnded},
		{"ends now", now.Add(-time.Hour), now, false, handoutSessionEnded},
		// A session stopped before it started ends before its start.
		{"stopped before it started", now.Add(time.Hour), now.Add(-time.Minute), false, handoutSessionEnded},
		{"paused", now.Add(-time.Hour), now.Add(time.Hour), true, handoutSessionPaused},
		{"paused and ended", now.Add(-2 * time.Hour), now.Add(-time.Hour), true, handoutSessionEnded},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := dbsqlc.HandoutSession{StartsAt: tt.start, EndsAt: tt.end}
			if tt.paused {
				g.PausedAt = &now
			}
			if got := handoutSessionStatusAt(g, now); got != tt.want {
				t.Errorf("handoutSessionStatusAt() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHandoutSessionVisit(t *testing.T) {
	g := testHandoutSession(true)
	now := time.Unix(1_000_000, 0)
	visit := handoutSessionVisit(g, "code", "fp", now)

	tests := []struct {
		name     string
		code, fp string
		visit    string
		at       time.Time
		want     bool
	}{
		{"right away", "code", "fp", visit, now, true},
		{"after 9 minutes", "code", "fp", visit, now.Add(9 * time.Minute), true},
		{"after 11 minutes", "code", "fp", visit, now.Add(11 * time.Minute), false},
		{"from the future", "code", "fp", handoutSessionVisit(g, "code", "fp", now.Add(5*time.Minute)), now, false},
		{"other link", "other", "fp", visit, now, false},
		{"other device", "code", "other", visit, now, false},
		{"none", "code", "fp", "", now, false},
		{"made up", "code", "fp", "1000000.AAAAAAAAAAAAAAAA", now, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validHandoutSessionVisit(g, tt.code, tt.fp, tt.visit, tt.at); got != tt.want {
				t.Errorf("validHandoutSessionVisit() = %v, want %v", got, tt.want)
			}
		})
	}

	other := g
	other.Secret = "other"
	if validHandoutSessionVisit(other, "code", "fp", visit, now) {
		t.Error("a stamp of another session is valid")
	}
}

func TestClaimAddress(t *testing.T) {
	g := testHandoutSession(true)
	a, b := claimAddress(g, "203.0.113.7"), claimAddress(g, "203.0.113.8")
	if a == b || a != claimAddress(g, "203.0.113.7") || strings.Contains(a, "203") {
		t.Errorf("addresses %q and %q: want the same hash for the same address, another for another, no plain address", a, b)
	}
	other := g
	other.Secret = "other"
	if claimAddress(other, "203.0.113.7") == a {
		t.Error("the same address hashes the same in another session")
	}
}
