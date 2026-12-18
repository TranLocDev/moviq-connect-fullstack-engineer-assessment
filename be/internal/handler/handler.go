package handler

import (
	"context"
	"net/http"
	"time"

	"seats/internal/auth"
	"seats/internal/middleware"
	"seats/internal/service"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

type Deps struct {
	Service       *service.Service
	DB            Pinger
	Signer        *auth.Signer
	AdminPassword string
	CORSOrigins   []string
}

type Handler struct {
	Deps
}

func New(d Deps) http.Handler {
	h := &Handler{Deps: d}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("GET /events", h.listEvents)
	mux.HandleFunc("GET /events/{id}", h.getEvent)
	mux.HandleFunc("POST /events/{id}/registrations", h.register)
	mux.HandleFunc("POST /verify/{token}", h.verify)
	mux.HandleFunc("GET /registrations/{token}", h.getRegistration)
	mux.HandleFunc("POST /registrations/{token}/cancel", h.cancel)

	mux.HandleFunc("POST /admin/login", h.login)
	mux.Handle("POST /admin/events", h.requireAdmin(h.createEvent))
	mux.Handle("GET /admin/events/{id}", h.requireAdmin(h.getAdminEvent))
	mux.Handle("DELETE /admin/events/{id}", h.requireAdmin(h.deleteEvent))
	mux.Handle("POST /admin/registrations/{id}/cancel", h.requireAdmin(h.adminCancel))

	return middleware.Logger(middleware.Recover(middleware.CORS(d.CORSOrigins)(mux)))
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := h.DB.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
