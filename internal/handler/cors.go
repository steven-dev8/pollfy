package handler

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

func ParseOrigins(value string, secure bool) ([]string, error) {
	var origins []string
	for _, part := range strings.Split(value, ",") {
		origin := strings.TrimSpace(part)
		if origin == "" {
			continue
		}
		if !validOrigin(origin, secure) {
			return nil, fmt.Errorf("invalid CORS origin: %q", origin)
		}
		origins = append(origins, origin)
	}
	return origins, nil
}
func validOrigin(origin string, secure bool) bool {
	u, err := url.Parse(origin)
	return err == nil && u.Host != "" && !strings.Contains(u.Host, "*") && u.User == nil && u.Path == "" && u.RawQuery == "" && u.Fragment == "" && (u.Scheme == "https" || (!secure && u.Scheme == "http"))
}
func ParseCookieSameSite(value string, secure bool) (http.SameSite, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "lax":
		return http.SameSiteLaxMode, nil
	case "none":
		if secure {
			return http.SameSiteNoneMode, nil
		}
	}
	return 0, fmt.Errorf("COOKIE_SAME_SITE must be lax, or none with APP_ENV=production")
}
func cors(origins []string, secure bool) func(http.Handler) http.Handler {
	allowed := make(map[string]bool, len(origins))
	for _, o := range origins {
		allowed[o] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			w.Header().Add("Vary", "Origin")
			approved := origin != "" && allowed[origin]
			same := false
			if validOrigin(origin, secure) {
				u, _ := url.Parse(origin)
				same = strings.EqualFold(u.Host, r.Host)
			}
			if origin != "" && !approved && !same {
				writeError(w, 403, "cross_origin", "origem não permitida")
				return
			}
			if r.Method == http.MethodPost && r.Header.Get("Sec-Fetch-Site") == "cross-site" && !approved {
				writeError(w, 403, "cross_origin", "origem não permitida")
				return
			}
			if approved {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Expose-Headers", "Retry-After, Location")
			}
			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
				w.Header().Add("Vary", "Access-Control-Request-Method")
				w.Header().Add("Vary", "Access-Control-Request-Headers")
				method := r.Header.Get("Access-Control-Request-Method")
				if !approved || (method != "GET" && method != "POST") {
					writeError(w, 403, "cross_origin", "preflight não permitido")
					return
				}
				for _, h := range strings.Split(r.Header.Get("Access-Control-Request-Headers"), ",") {
					h = strings.ToLower(strings.TrimSpace(h))
					if h != "" && h != "authorization" && h != "content-type" {
						writeError(w, 403, "cross_origin", "cabeçalho não permitido")
						return
					}
				}
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST")
				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
				w.Header().Set("Access-Control-Max-Age", "600")
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
