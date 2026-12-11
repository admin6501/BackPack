package webui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/backpack/backpack/internal/control"
)

func TestACrossSiteWriteIsRefused(t *testing.T) {
	reached := false
	h := withPanelSecurity(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		reached = true
	}))

	for _, method := range []string{"POST", "PUT", "DELETE", "PATCH"} {
		reached = false
		r := httptest.NewRequest(method, "/api/tunnel/create", strings.NewReader("{}"))
		r.Header.Set("Sec-Fetch-Site", "cross-site")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if reached {
			t.Errorf("a cross-site %s reached the handler", method)
		}
		if w.Code != http.StatusForbidden {
			t.Errorf("a cross-site %s answered %d, want 403", method, w.Code)
		}
	}
}

// The panel's own requests are unaffected, and so is anything that is not a
// browser — a script, a peer panel holding the remote access token, curl.
func TestThePanelsOwnWritesAndNonBrowserCallersGetThrough(t *testing.T) {
	for _, site := range []string{"same-origin", "none", ""} {
		reached := false
		h := withPanelSecurity(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			reached = true
		}))
		r := httptest.NewRequest("POST", "/api/tunnel/create", strings.NewReader("{}"))
		if site != "" {
			r.Header.Set("Sec-Fetch-Site", site)
		}
		h.ServeHTTP(httptest.NewRecorder(), r)
		if !reached {
			t.Errorf("a POST with Sec-Fetch-Site %q was refused", site)
		}
	}
}

func TestPanelWriteRequiresTheSameOrigin(t *testing.T) {
	h := withPanelSecurity(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, tc := range []struct {
		name   string
		site   string
		origin string
		want   int
	}{
		{"same-site browser", "same-site", "https://other.example.test", http.StatusForbidden},
		{"older browser with a different origin", "", "https://other.example.test", http.StatusForbidden},
		{"older browser with the panel origin", "", "https://panel.example.test", http.StatusNoContent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "https://panel.example.test/api/tunnel/create", nil)
			r.Header.Set("Sec-Fetch-Site", tc.site)
			r.Header.Set("Origin", tc.origin)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Errorf("status = %d, want %d", w.Code, tc.want)
			}
		})
	}
}

// Reading is not refused whoever asks: the read-only endpoints are meant to be
// reachable by a scraper, and a cross-site GET cannot change anything.
func TestACrossSiteReadIsStillAnswered(t *testing.T) {
	reached := false
	h := withPanelSecurity(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		reached = true
	}))
	r := httptest.NewRequest("GET", "/api/stats", nil)
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	h.ServeHTTP(httptest.NewRecorder(), r)
	if !reached {
		t.Error("a cross-site GET was refused")
	}
}

// Signing out is a GET, and the one that has to stay a link — so it is checked
// where it is handled rather than by the method rule above.
func TestACrossSiteLogoutDoesNotSignTheOperatorOut(t *testing.T) {
	srv := &server{sessions: newSessionStore(), nodes: &control.Fleet{}}
	r := httptest.NewRequest("GET", "/logout", nil)
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	w := httptest.NewRecorder()
	srv.handleLogout(w, r)

	if loc := w.Header().Get("Location"); strings.Contains(loc, "/login") {
		t.Error("a page on another site signed the operator out by navigating to /logout")
	}
}
