package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"seats/internal/auth"
)

var secret = []byte("test-secret-0123456789abcdef0123456789")

func newTestHandler() http.Handler {
	return New(Deps{Signer: auth.NewSigner(secret, time.Hour), AdminPassword: "pw"})
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode error body: %v", err)
	}
	return body.Error.Code
}

func TestAdminRoutesRejectMissingOrBadToken(t *testing.T) {
	h := newTestHandler()
	forged, _ := auth.NewSigner([]byte("another-secret-0123456789abcdef01234"), time.Hour).Issue()
	expired, _ := auth.NewSigner(secret, -time.Minute).Issue()

	auths := map[string]string{
		"missing":      "",
		"not bearer":   "Basic YWRtaW46cHc=",
		"garbage":      "Bearer garbage",
		"wrong secret": "Bearer " + forged,
		"expired":      "Bearer " + expired,
	}
	routes := []string{
		"POST /admin/events",
		"GET /admin/events/1",
		"DELETE /admin/events/1",
		"POST /admin/registrations/1/cancel",
	}

	for name, header := range auths {
		for _, route := range routes {
			method, path, _ := strings.Cut(route, " ")
			req := httptest.NewRequest(method, path, strings.NewReader(`{}`))
			if header != "" {
				req.Header.Set("Authorization", header)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized || errorCode(t, rec) != "unauthorized" {
				t.Errorf("%s %s: got %d, want 401", name, route, rec.Code)
			}
		}
	}
}

func TestRequireAdminAcceptsValidToken(t *testing.T) {
	signer := auth.NewSigner(secret, time.Hour)
	h := &Handler{Deps: Deps{Signer: signer}}
	protected := h.requireAdmin(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	token, _ := signer.Issue()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	protected.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("got %d, want 204", rec.Code)
	}
}

func TestLogin(t *testing.T) {
	h := newTestHandler()
	cases := []struct {
		body string
		want int
	}{
		{`{"password":"wrong"}`, http.StatusUnauthorized},
		{`{"password":"pw","extra":1}`, http.StatusBadRequest},
		{`{"password":"pw"}`, http.StatusOK},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/admin/login", strings.NewReader(c.body)))
		if rec.Code != c.want {
			t.Fatalf("%s: got %d, want %d", c.body, rec.Code, c.want)
		}
		if c.want != http.StatusOK {
			continue
		}
		var res struct {
			Token string `json:"token"`
		}
		_ = json.NewDecoder(rec.Body).Decode(&res)
		if err := auth.NewSigner(secret, time.Hour).Verify(res.Token); err != nil {
			t.Fatalf("issued token does not verify: %v", err)
		}
	}
}
