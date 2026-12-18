package tracker

import (
	"net/http"
	"strings"
	"time"

	"golang.org/x/oauth2"

	"github.com/topi314/campfire-tools/server/auth"
)

// Login sends the visitor to Discord. The callback stays at /tracker/login/callback, which is registered with Discord.
func (h *handler) Login(w http.ResponseWriter, r *http.Request) {
	redirect := localRedirect(r.URL.Query().Get("rd"), "/")

	state := h.Auth.NewState(redirect)

	scopes := strings.Join(h.Auth.Config().Scopes, " ")
	opts := []oauth2.AuthCodeOption{oauth2.SetAuthURLParam("scope", scopes)}

	expiration := time.Now().Add(auth.MaxLoginFlowDuration)
	addOauthCookie(w, state, expiration)
	http.Redirect(w, r, h.Auth.Config().AuthCodeURL(state, opts...), http.StatusFound)
}
