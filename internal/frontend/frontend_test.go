package frontend_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/adminforge/ddns/internal/config"
	"github.com/adminforge/ddns/internal/frontend"
	"github.com/adminforge/ddns/internal/host"
	"github.com/adminforge/ddns/internal/host/hostfake"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newHandler(t *testing.T, hosts *hostfake.Store) http.Handler {
	t.Helper()
	cfg := &config.Config{
		Domain:             ".example.org",
		HostExpirationDays: 90,
		// The owner of "abused" holds a valid token, must be refused.
		// "phishing" was never registered, unavailable due to the blocklist.
		BlockedHostnames: map[string]bool{"abused": true, "phishing": true},
	}
	handler, err := frontend.NewHandler(cfg, hosts)
	require.NoError(t, err)
	return handler
}

func newStore() *hostfake.Store {
	return hostfake.New(map[string]*host.Host{
		"existing": {Hostname: "existing", Ip: "127.0.0.1", Token: "secrettoken"},
		"abused":   {Hostname: "abused", Ip: "10.0.0.9", Token: "abusedtoken"},
	})
}

func serve(h http.Handler, r *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// httptest requests come from 192.0.2.1.
func get(path string) *http.Request {
	return httptest.NewRequest(http.MethodGet, path, nil)
}

func TestIndex(t *testing.T) {
	w := serve(newHandler(t, newStore()), get("/"))

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "text/html; charset=utf-8", w.Header().Get("Content-Type"))
	assert.Contains(t, w.Body.String(), "Dynamic DNS Service")
	assert.Contains(t, w.Body.String(), ".example.org")
	assert.Contains(t, w.Body.String(), "after 90 days")
}

func TestHandler(t *testing.T) {
	tests := []struct {
		name           string
		path           string
		expectedStatus int
	}{
		{"available", "/available/free", http.StatusOK},

		{"new", "/new/newhost", http.StatusOK},
		{"new, invalid", "/new/in_valid", http.StatusNotFound},
		{"new, taken", "/new/existing", http.StatusForbidden},
		{"new, blocked", "/new/phishing", http.StatusForbidden},

		{"update", "/update/existing/secrettoken", http.StatusOK},
		{"update, trailing slash", "/update/existing/secrettoken/", http.StatusOK},
		{"update, invalid", "/update/in_valid/secrettoken", http.StatusNotFound},
		{"update, unknown", "/update/unknown/secrettoken", http.StatusNotFound},
		{"update, wrong token", "/update/existing/wrongtoken", http.StatusForbidden},
		{"update, blocked", "/update/abused/abusedtoken", http.StatusForbidden},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := serve(newHandler(t, newStore()), get(tc.path))

			assert.Equal(t, tc.expectedStatus, w.Code)
		})
	}
}

func TestHEAD_DoesNotRegisterOrUpdate(t *testing.T) {
	hosts := newStore()
	handler := newHandler(t, hosts)

	for _, path := range []string{
		"/new/newhost",
		"/update/existing/secrettoken",
		"/update/existing/secrettoken/",
	} {
		w := serve(handler, httptest.NewRequest(http.MethodHead, path, nil))
		assert.Equal(t, http.StatusMethodNotAllowed, w.Code, path)
	}

	_, err := hosts.GetHost("newhost")
	assert.Error(t, err, "must not be registered")
	existing, err := hosts.GetHost("existing")
	require.NoError(t, err)
	assert.Equal(t, "127.0.0.1", existing.Ip)
}

func TestStoreWriteFails(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		wantBody string
	}{
		{"new", "/new/newhost", `{"error":"Could not register host."}`},
		{"update", "/update/existing/secrettoken", `{"error":"Could not update registered IP address"}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			hosts := newStore()
			hosts.SetErr = errors.New("write failed")
			w := serve(newHandler(t, hosts), get(tc.path))

			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.JSONEq(t, tc.wantBody, w.Body.String())
		})
	}
}

func TestUpdateClientAddress(t *testing.T) {
	tests := []struct {
		name           string
		prepare        func(*http.Request)
		expectedStatus int
		expectedIP     string
	}{
		{"connection address", func(*http.Request) {}, http.StatusOK, "192.0.2.1"},
		{"X-Forwarded-For wins", func(r *http.Request) { r.Header.Set("X-Forwarded-For", "2001:db8::1") },
			http.StatusOK, "2001:db8::1"},
		{"empty X-Forwarded-For falls back to the connection", func(r *http.Request) { r.Header.Set("X-Forwarded-For", "") },
			http.StatusOK, "192.0.2.1"},
		{"unparsable connection address keeps the old IP", func(r *http.Request) { r.RemoteAddr = "not-an-address" },
			http.StatusBadRequest, "127.0.0.1"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			hosts := newStore()
			r := get("/update/existing/secrettoken")
			tc.prepare(r)
			w := serve(newHandler(t, hosts), r)

			assert.Equal(t, tc.expectedStatus, w.Code)
			stored, err := hosts.GetHost("existing")
			require.NoError(t, err)
			assert.Equal(t, tc.expectedIP, stored.Ip)
		})
	}
}

func TestRegistrationReturnsAWorkingUpdateLink(t *testing.T) {
	hosts := newStore()
	handler := newHandler(t, hosts)

	w := serve(handler, get("/new/newhost"))
	require.Equal(t, http.StatusOK, w.Code)
	var registered struct {
		UpdateLink string `json:"update_link"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &registered))

	w = serve(handler, get(registered.UpdateLink))
	require.Equal(t, http.StatusOK, w.Code)

	stored, err := hosts.GetHost("newhost")
	require.NoError(t, err)
	assert.Equal(t, "192.0.2.1", stored.Ip)
}
