//go:build dev

package frontend

import (
	"cmp"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"strings"
)

// Dist is unavailable in -tags dev builds (use the Nuxt dev server instead).
func Dist() (fs.FS, error) {
	return nil, errors.New("frontend not embedded in dev builds")
}

// Index is unavailable in -tags dev builds too.
func Index() []byte {
	return nil
}

// Handler sends page requests to the Nuxt dev server in -tags dev builds, which have no website built in. Without it,
// the end of the Discord login, which comes back to the backend, would show nothing. The dev server is at
// CAMPFIRE_TOOLS_WEBSITE_URL, http://localhost:3000 by default.
func Handler() (http.Handler, error) {
	website := strings.TrimSuffix(cmp.Or(os.Getenv("CAMPFIRE_TOOLS_WEBSITE_URL"), "http://localhost:3000"), "/")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		http.Redirect(w, r, website+r.URL.RequestURI(), http.StatusFound)
	}), nil
}
