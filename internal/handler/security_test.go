package handler

import (
	"context"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestClientIPTrustBoundary(t *testing.T) {
	proxies, err := ParseTrustedProxies("10.0.0.10/32,2001:db8:ffff::/64")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct{ peer, forwarded, want string }{
		{"192.0.2.1:45", "203.0.113.2", "192.0.2.1"},
		{"10.0.0.10:45", "203.0.113.2", "203.0.113.2"},
		{"10.0.0.10:45", "198.51.100.99, 203.0.113.2", "203.0.113.2"},
		{"10.0.0.10:45", "invalid, 203.0.113.2", "10.0.0.10"},
		{"[::ffff:192.0.2.1]:45", "", "192.0.2.1"},
		{"[2001:db8:1:2::123]:45", "", "2001:db8:1:2::/64"},
	}
	for _, tt := range tests {
		r := httptest.NewRequest("GET", "/api/polls/x", nil)
		r.RemoteAddr = tt.peer
		r.Header.Set("X-Forwarded-For", tt.forwarded)
		if got := clientIP(r, proxies); got != tt.want {
			t.Errorf("%+v got %s", tt, got)
		}
	}
	if _, err := ParseTrustedProxies("not-a-network"); err == nil {
		t.Fatal("invalid config accepted")
	}
}
func TestRateLimitsConcurrentAndExpiry(t *testing.T) {
	l := newIPLimiter(nil)
	now := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	l.now = func() time.Time { return now }
	var accepted atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if l.allow("ip", false, false) == 0 {
				accepted.Add(1)
			}
		}()
	}
	wg.Wait()
	if accepted.Load() != 120 {
		t.Fatalf("allowed %d", accepted.Load())
	}
	if l.allow("other", false, false) != 0 {
		t.Fatal("independent IP blocked")
	}
	now = now.Add(time.Minute)
	if l.allow("ip", false, false) != 0 {
		t.Fatal("window did not reset")
	}
	for i := 0; i < 10; i++ {
		if l.allow("create", true, true) != 0 {
			t.Fatal("creation blocked early")
		}
	}
	if l.allow("create", true, true) != 3600 {
		t.Fatal("creation limit missing")
	}
	now = now.Add(time.Minute)
	if l.allow("create", true, true) == 0 {
		t.Fatal("minute reset bypasses hourly limit")
	}
	for i := 0; i < 30; i++ {
		if l.allow("write", true, false) != 0 {
			t.Fatal("write blocked early")
		}
	}
	if l.allow("write", true, false) == 0 {
		t.Fatal("write limit missing")
	}
	now = now.Add(time.Hour)
	if l.allow("create", true, true) != 0 {
		t.Fatal("hourly window did not reset")
	}
	if len(l.visitors) != 1 {
		t.Fatal("idle entries not removed")
	}
}
func TestRateLimitCapacityAndResponse(t *testing.T) {
	l := newIPLimiter(nil)
	l.maxEntries = 1
	if l.allow("one", false, false) != 0 || l.allow("two", false, false) == 0 {
		t.Fatal("capacity not enforced")
	}
	h := New(nil, func(context.Context) error { return nil }, false)
	for i := 0; i < 121; i++ {
		r := httptest.NewRequest("GET", "/api/unknown", nil)
		r.Header.Set("X-Forwarded-For", string(rune(i)))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if i == 120 && (w.Code != 429 || w.Header().Get("Retry-After") == "" || !strings.Contains(w.Body.String(), "too_many_requests")) {
			t.Fatalf("unexpected: %d %s", w.Code, w.Body.String())
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/healthz", nil))
	if w.Code != 200 {
		t.Fatal("health throttled")
	}
}
func TestOriginAndBodyGuards(t *testing.T) {
	h := New(nil, func(context.Context) error { return nil }, true)
	for _, origin := range []string{"http://example.com", "https://evil.example", "null", "https://example.com/path", "https://u@example.com"} {
		r := httptest.NewRequest("POST", "https://example.com/api/polls", nil)
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatalf("origin %s accepted: %d", origin, w.Code)
		}
	}
	for _, tc := range []struct {
		body, ct string
		status   int
	}{
		{`{"unknown":true}`, "application/json", 400},
		{`{} {}`, "application/json", 400},
		{`{"question":"` + strings.Repeat("x", 65536) + `"}`, "application/json", 413},
		{`{}`, "text/plain", 415},
	} {
		r := httptest.NewRequest("POST", "/", strings.NewReader(tc.body))
		r.Header.Set("Content-Type", tc.ct)
		w := httptest.NewRecorder()
		var in createRequest
		if decode(w, r, &in) || w.Code != tc.status {
			t.Fatalf("guard failed: %d want %d", w.Code, tc.status)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/healthz", nil))
	for _, name := range []string{"Cache-Control", "X-Content-Type-Options", "Referrer-Policy", "X-Frame-Options", "Content-Security-Policy"} {
		if w.Header().Get(name) == "" {
			t.Errorf("missing %s", name)
		}
	}
}
