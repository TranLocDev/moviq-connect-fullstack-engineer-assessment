package handler

import (
	"crypto/subtle"
	"net/http"
	"strings"
	"time"

	"seats/internal/service"
)

func (h *Handler) requireAdmin(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || h.Signer.Verify(token) != nil {
			writeError(w, errUnauthorized)
			return
		}
		next(w, r)
	})
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Password string `json:"password"`
	}
	if err := decode(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	if subtle.ConstantTimeCompare([]byte(req.Password), []byte(h.AdminPassword)) != 1 {
		writeError(w, errBadPassword)
		return
	}
	token, expiresAt := h.Signer.Issue()
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "expires_at": expiresAt})
}

func (h *Handler) createEvent(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title    string    `json:"title"`
		StartsAt time.Time `json:"starts_at"`
		Capacity int       `json:"capacity"`
	}
	if err := decode(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	event, err := h.Service.CreateEvent(r.Context(), service.CreateEventInput{
		Title: req.Title, StartsAt: req.StartsAt, Capacity: req.Capacity,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toEventSummary(event))
}

func (h *Handler) getAdminEvent(w http.ResponseWriter, r *http.Request) {
	view, err := h.Service.GetEventAdmin(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toAdminEvent(view.Stats, view.Registrations))
}

func (h *Handler) deleteEvent(w http.ResponseWriter, r *http.Request) {
	if err := h.Service.DeleteEvent(r.Context(), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) adminCancel(w http.ResponseWriter, r *http.Request) {
	if _, err := h.Service.AdminCancel(r.Context(), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
