package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"seats/internal/service"
)

const maxBodyBytes = 64 << 10

type apiError struct {
	Status  int
	Code    string
	Message string
}

func (e *apiError) Error() string { return e.Message }

var (
	errBadJSON      = &apiError{http.StatusBadRequest, "bad_request", "Invalid JSON body."}
	errUnauthorized = &apiError{http.StatusUnauthorized, "unauthorized", "Authentication required."}
	errBadPassword  = &apiError{http.StatusUnauthorized, "unauthorized", "Wrong password."}
)

func decode(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return errBadJSON
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, err error) {
	e := toAPIError(err)
	writeJSON(w, e.Status, map[string]any{
		"error": map[string]string{"code": e.Code, "message": e.Message},
	})
}

func toAPIError(err error) *apiError {
	var api *apiError
	var invalid *service.ValidationError
	switch {
	case errors.As(err, &api):
		return api
	case errors.As(err, &invalid):
		return &apiError{http.StatusBadRequest, "validation_error", invalid.Error()}
	case errors.Is(err, service.ErrNotFound):
		return &apiError{http.StatusNotFound, "not_found", "Not found."}
	case errors.Is(err, service.ErrEventStarted):
		return &apiError{http.StatusConflict, "event_started", "The event has already started."}
	case errors.Is(err, service.ErrTokenInvalid):
		return &apiError{http.StatusNotFound, "invalid_token", "This link is invalid or has already been used."}
	case errors.Is(err, service.ErrTokenExpired):
		return &apiError{http.StatusGone, "token_expired", "This link has expired. Please sign up again."}
	case errors.Is(err, service.ErrEmailMismatch):
		return &apiError{http.StatusForbidden, "email_mismatch", "The email does not match this registration."}
	default:
		log.Printf("internal error: %v", err)
		return &apiError{http.StatusInternalServerError, "internal", "Internal error."}
	}
}
