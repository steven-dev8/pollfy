package handler

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"pollfy/internal/domain"
	"pollfy/internal/service"
)

type Handler struct {
	service    *service.Service
	ping       func(context.Context) error
	secure     bool
	cookieName string
}

func New(s *service.Service, ping func(context.Context) error, secure bool) http.Handler {
	return NewWithProxies(s, ping, secure, nil)
}

func NewWithProxies(s *service.Service, ping func(context.Context) error, secure bool, proxies []netip.Prefix) http.Handler {
	h := &Handler{service: s, ping: ping, secure: secure, cookieName: "pollfy_browser"}
	if secure {
		h.cookieName = "__Host-pollfy_browser"
	}
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Recoverer)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Referrer-Policy", "no-referrer")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
			ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
			defer cancel()
			// Cookies identify voters: reject browser requests from other origins.
			if r.Method == http.MethodPost {
				origin := r.Header.Get("Origin")
				if origin != "" {
					u, err := url.Parse(origin)
					if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || (secure && u.Scheme != "https") || !strings.EqualFold(u.Host, r.Host) {
						writeError(w, http.StatusForbidden, "cross_origin", "origem não permitida")
						return
					}
				}
				if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
					writeError(w, 403, "cross_origin", "origem não permitida")
					return
				}
			}
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	r.Use(newIPLimiter(proxies).middleware)
	r.Get("/healthz", h.health)
	r.Post("/api/polls", h.create)
	r.Get("/api/polls/{id}", h.get)
	r.Post("/api/polls/{id}/votes", h.vote)
	r.Get("/api/polls/{id}/results", h.results)
	r.Post("/api/polls/{id}/close", h.close)
	r.NotFound(func(w http.ResponseWriter, r *http.Request) { writeError(w, 404, "not_found", "rota não encontrada") })
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, 405, "method_not_allowed", "método não permitido")
	})
	return r
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalid):
		writeError(w, 400, "invalid_request", err.Error())
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, 404, "not_found", err.Error())
	case errors.Is(err, domain.ErrClosed):
		writeError(w, 409, "poll_closed", err.Error())
	case errors.Is(err, domain.ErrForbidden):
		writeError(w, 403, "results_hidden", err.Error())
	case errors.Is(err, domain.ErrUnauthorized):
		w.Header().Set("WWW-Authenticate", "Bearer")
		writeError(w, 401, "unauthorized", err.Error())
	case errors.Is(err, context.DeadlineExceeded):
		writeError(w, 503, "timeout", "tempo limite excedido")
	default:
		slog.Error("request failed", "request_id", middleware.GetReqID(r.Context()), "error", err)
		writeError(w, 500, "internal_error", "erro interno")
	}
}

func decode(w http.ResponseWriter, r *http.Request, out any) bool {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		writeError(w, 415, "unsupported_media_type", "use Content-Type: application/json")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	err = d.Decode(out)
	if err == nil {
		var extra any
		if next := d.Decode(&extra); next != io.EOF {
			if next != nil {
				err = next
			} else {
				err = errors.New("envie um único objeto JSON")
			}
		}
	}
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, 413, "body_too_large", "limite de 64 KiB")
			return false
		}
		writeError(w, 400, "invalid_json", "JSON inválido, campo desconhecido ou data fora do RFC 3339")
		return false
	}
	return true
}

func (h *Handler) browser(r *http.Request) string {
	c, err := r.Cookie(h.cookieName)
	if err != nil || len(c.Value) != 43 {
		return ""
	}
	value, err := base64.RawURLEncoding.DecodeString(c.Value)
	if err != nil || len(value) != 32 || base64.RawURLEncoding.EncodeToString(value) != c.Value {
		return ""
	}
	return c.Value
}

func bearer(r *http.Request) string {
	parts := strings.Fields(r.Header.Get("Authorization"))
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return parts[1]
	}
	return ""
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in createRequest
	if !decode(w, r, &in) {
		return
	}
	out, err := h.service.Create(r.Context(), in.input())
	if err != nil {
		fail(w, r, err)
		return
	}
	w.Header().Set("Location", "/api/polls/"+out.ID)
	writeJSON(w, http.StatusCreated, out)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	browser := h.browser(r)
	fresh := browser == ""
	if fresh {
		browser = service.RandomID(32)
	}
	out, err := h.service.Get(r.Context(), chi.URLParam(r, "id"), browser)
	if err != nil {
		fail(w, r, err)
		return
	}
	if fresh {
		http.SetCookie(w, &http.Cookie{Name: h.cookieName, Value: browser, Path: "/", HttpOnly: true, Secure: h.secure,
			SameSite: http.SameSiteLaxMode, MaxAge: 365 * 24 * 60 * 60, Expires: time.Now().Add(365 * 24 * time.Hour)})
	}
	writeJSON(w, 200, out)
}

func (h *Handler) vote(w http.ResponseWriter, r *http.Request) {
	var in service.VoteInput
	if !decode(w, r, &in) {
		return
	}
	out, err := h.service.Vote(r.Context(), chi.URLParam(r, "id"), h.browser(r), in)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, 200, out)
}

func (h *Handler) results(w http.ResponseWriter, r *http.Request) {
	out, err := h.service.Results(r.Context(), chi.URLParam(r, "id"), h.browser(r), bearer(r))
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, 200, out)
}

func (h *Handler) close(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Close(r.Context(), chi.URLParam(r, "id"), bearer(r)); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := h.ping(ctx); err != nil {
		writeError(w, 503, "not_ready", "banco indisponível")
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}
