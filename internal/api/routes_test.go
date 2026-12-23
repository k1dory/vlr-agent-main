package api

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/k1dory/vlr-main-agent/internal/config"
)

// /v1/* is published without forward-auth, so the identity header must not open
// the portal on any path under it.
func TestV1NeverServesPortal(t *testing.T) {
	s := &Server{
		cfg: config.Config{
			APIToken: "admin", PortalHeader: "X-Authentik-Email",
			SubBaseURL:  "https://link.example",
			PortalNodes: []config.PortalNode{{ID: "n1"}},
		},
		log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	h := s.Handler()
	// POST: the portal answers it with 405 before touching the store, so a route
	// that falls through to the portal is visible without a database.
	post := func(path string) int {
		r := httptest.NewRequest(http.MethodPost, path, nil)
		r.Header.Set("X-Authentik-Email", "someone@example.com")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	for path, want := range map[string]int{
		"/v1/":        http.StatusNotFound,
		"/v1/probe":   http.StatusNotFound,
		"/v1/me":      http.StatusNotFound,
		"/v1/links/x": http.StatusNotFound,
		"/v1/links":   http.StatusUnauthorized,
		"/v1/users":   http.StatusUnauthorized,
		"/me":         http.StatusMethodNotAllowed, // the portal itself stays mounted
	} {
		if got := post(path); got != want {
			t.Errorf("POST %s = %d, want %d", path, got, want)
		}
	}
}
