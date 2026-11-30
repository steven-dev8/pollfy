package handler

import (
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Forwarded addresses are accepted only from explicitly configured proxy networks.
func ParseTrustedProxies(value string) ([]netip.Prefix, error) {
	var result []netip.Prefix
	for _, part := range strings.Split(value, ",") {
		if strings.TrimSpace(part) == "" {
			continue
		}
		prefix, err := netip.ParsePrefix(strings.TrimSpace(part))
		if err != nil {
			return nil, err
		}
		result = append(result, prefix.Masked())
	}
	return result, nil
}
func clientIP(r *http.Request, proxies []netip.Prefix) string {
	peer, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return "unknown"
	}
	ip := peer.Addr().Unmap()
	trusted := func(a netip.Addr) bool {
		for _, p := range proxies {
			if p.Contains(a) {
				return true
			}
		}
		return false
	}
	if trusted(ip) {
		parts := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		if len(parts) <= 16 {
			chain := make([]netip.Addr, 0, len(parts))
			for _, part := range parts {
				a, e := netip.ParseAddr(strings.TrimSpace(part))
				if e != nil {
					chain = nil
					break
				}
				chain = append(chain, a.Unmap())
			}
			for i := len(chain) - 1; i >= 0 && trusted(ip); i-- {
				ip = chain[i]
			}
		}
	}
	// IPv6 privacy addresses in the same /64 share a budget.
	if ip.Is6() {
		return netip.PrefixFrom(ip, 64).Masked().String()
	}
	return ip.String()
}

type window struct {
	start time.Time
	count int
}
type visitor struct {
	all, writes, creates window
	seen                 time.Time
}
type ipLimiter struct {
	mu         sync.Mutex
	visitors   map[string]*visitor
	sweep      time.Time
	now        func() time.Time
	proxies    []netip.Prefix
	maxEntries int
}

func newIPLimiter(proxies []netip.Prefix) *ipLimiter {
	return &ipLimiter{visitors: make(map[string]*visitor), now: time.Now, proxies: proxies, maxEntries: 10000}
}
func take(w *window, now time.Time, duration time.Duration, limit int) int {
	if w.start.IsZero() || !now.Before(w.start.Add(duration)) {
		w.start = now
		w.count = 0
	}
	if w.count >= limit {
		return max(1, int(w.start.Add(duration).Sub(now).Seconds()+0.999))
	}
	w.count++
	return 0
}
func (l *ipLimiter) allow(ip string, write, create bool) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if !now.Before(l.sweep) {
		for key, v := range l.visitors {
			if now.Sub(v.seen) >= time.Hour {
				delete(l.visitors, key)
			}
		}
		l.sweep = now.Add(time.Minute)
	}
	v := l.visitors[ip]
	if v == nil {
		// Fail closed when full, instead of evicting active budgets or growing without bound.
		if len(l.visitors) >= l.maxEntries {
			return 60
		}
		v = &visitor{}
		l.visitors[ip] = v
	}
	v.seen = now
	if retry := take(&v.all, now, time.Minute, 120); retry > 0 {
		return retry
	}
	if write {
		if retry := take(&v.writes, now, time.Minute, 30); retry > 0 {
			return retry
		}
	}
	if create {
		return take(&v.creates, now, time.Hour, 10)
	}
	return 0
}
func (l *ipLimiter) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			retry := l.allow(clientIP(r, l.proxies), r.Method == http.MethodPost, r.Method == http.MethodPost && strings.TrimRight(r.URL.Path, "/") == "/api/polls")
			if retry > 0 {
				w.Header().Set("Retry-After", strconv.Itoa(retry))
				writeError(w, 429, "too_many_requests", "Muitas requisições. Aguarde antes de tentar novamente.")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
