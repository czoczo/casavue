package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The dashboard names and links to the internal services it watches. A response which can
// be framed, sniffed or reached by foreign scripts hands that list over to whoever frames
// the page.
func TestEveryResponseCarriesSecurityHeaders(t *testing.T) {
	recorder := httptest.NewRecorder()
	securityHeaders(http.NotFoundHandler()).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

	for _, header := range []string{"Content-Security-Policy", "X-Content-Type-Options", "X-Frame-Options", "Referrer-Policy"} {
		if recorder.Header().Get(header) == "" {
			t.Errorf("%s is not set", header)
		}
	}

	csp := recorder.Header().Get("Content-Security-Policy")
	for _, directive := range []string{"frame-ancestors 'none'", "default-src 'self'", "script-src 'self'"} {
		if !strings.Contains(csp, directive) {
			t.Errorf("CSP lacks %s: %s", directive, csp)
		}
	}
}
