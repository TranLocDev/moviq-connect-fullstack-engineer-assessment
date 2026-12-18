package handler

import (
	"net/http"

	"seats/internal/service"
)

func (h *Handler) listEvents(w http.ResponseWriter, r *http.Request) {
	events, err := h.Service.ListEvents(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]eventResponse, 0, len(events))
	for _, e := range events {
		out = append(out, toEvent(e))
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) getEvent(w http.ResponseWriter, r *http.Request) {
	event, err := h.Service.GetEvent(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toEvent(event))
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := decode(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	in := service.RegisterInput{Name: req.Name, Email: req.Email}
	if err := h.Service.Register(r.Context(), r.PathValue("id"), in); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{
		"message": "Check your email to confirm your registration.",
	})
}

func (h *Handler) verify(w http.ResponseWriter, r *http.Request) {
	res, err := h.Service.Verify(r.Context(), r.PathValue("token"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, verifyResponse{
		Status:     res.Registration.Status,
		Position:   res.Position,
		TrackToken: res.TrackToken,
		Event:      toEventSummary(res.Event),
	})
}

func (h *Handler) getRegistration(w http.ResponseWriter, r *http.Request) {
	view, err := h.Service.GetRegistration(r.Context(), r.PathValue("token"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, registrationResponse{
		Name:     view.Registration.Name,
		Status:   view.Registration.Status,
		Position: view.Position,
		Event:    toEventSummary(view.Event),
	})
}

func (h *Handler) cancel(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := decode(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	if _, err := h.Service.Cancel(r.Context(), r.PathValue("token"), req.Email); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
