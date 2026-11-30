package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestConfiguredCORS(t *testing.T) {
	h := NewConfigured(nil, func(context.Context) error { return nil }, true, nil, []string{"https://frontend.test"}, http.SameSiteLaxMode)
	for _, tc := range []struct {
		origin, method, requested, headers string
		status                             int
	}{
		{"https://frontend.test", "OPTIONS", "POST", "authorization, content-type", 204},
		{"https://frontend.test", "GET", "", "", 404},
		{"https://attacker.test", "GET", "", "", 403},
		{"https://frontend.test.attacker.test", "POST", "", "", 403},
		{"null", "POST", "", "", 403},
		{"https://frontend.test", "OPTIONS", "DELETE", "", 403},
		{"https://frontend.test", "OPTIONS", "POST", "x-untrusted", 403},
		{"https://frontend.test", "POST", "", "", 415},
	} {
		r := httptest.NewRequest(tc.method, "https://api.test/api/unknown", nil)
		if tc.method == "POST" {
			r = httptest.NewRequest(tc.method, "https://api.test/api/polls", nil)
		}
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("Sec-Fetch-Site", "cross-site")
		r.Header.Set("Access-Control-Request-Method", tc.requested)
		r.Header.Set("Access-Control-Request-Headers", tc.headers)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Errorf("%+v: got %d", tc, w.Code)
		}
		if tc.status != 403 {
			if w.Header().Get("Access-Control-Allow-Origin") != tc.origin || w.Header().Get("Access-Control-Allow-Credentials") != "true" {
				t.Fatal("credentialed CORS missing")
			}
		} else if tc.origin != "https://frontend.test" && w.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Fatal("untrusted origin granted CORS")
		}
	}
}
func TestOriginAndCookieConfiguration(t *testing.T) {
	for _, origin := range []string{"*", "https://*.test", "http://frontend.test", "https://frontend.test/", "https://user@frontend.test", "https://frontend.test?x=1"} {
		if _, err := ParseOrigins(origin, true); err == nil {
			t.Errorf("accepted %q", origin)
		}
	}
	if origins, err := ParseOrigins("https://frontend.test, https://other.test", true); err != nil || len(origins) != 2 {
		t.Fatal("valid allowlist rejected")
	}
	if _, err := ParseOrigins("http://localhost:5173", false); err != nil {
		t.Fatal(err)
	}
	if mode, err := ParseCookieSameSite("", true); err != nil || mode != http.SameSiteLaxMode {
		t.Fatal("default changed")
	}
	if mode, err := ParseCookieSameSite("none", true); err != nil || mode != http.SameSiteNoneMode {
		t.Fatal("secure cross-site cookie rejected")
	}
	if _, err := ParseCookieSameSite("none", false); err == nil {
		t.Fatal("insecure SameSite=None accepted")
	}
	if _, err := ParseCookieSameSite("invalid", true); err == nil {
		t.Fatal("invalid mode accepted")
	}
}
