//go:build !dev

package webapi

import "net/http"

// devLoginRoutes adds nothing outside of -tags dev builds, see dev_login.go.
func (h *handler) devLoginRoutes(*http.ServeMux) {}
