package controller

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/adminforge/ddns/internal/config"
	"github.com/adminforge/ddns/internal/model"
	"github.com/adminforge/ddns/internal/service"
	"github.com/adminforge/ddns/internal/store/memory"
	"github.com/adminforge/ddns/internal/view"
	"github.com/stretchr/testify/assert"
)

type failingStore struct {
	failSet bool
	hosts   map[string]*model.Host
}

func (f *failingStore) GetHost(name string) (*model.Host, error) {
	if host, ok := f.hosts[name]; ok {
		return host, nil
	}
	return nil, errors.New("Host does not exist")
}

func (f *failingStore) SetHost(host *model.Host) error {
	if f.failSet {
		return errors.New("storage error")
	}
	if f.hosts == nil {
		f.hosts = make(map[string]*model.Host)
	}
	f.hosts[host.Hostname] = host
	return nil
}

func setupTestFrontend(t *testing.T) (*memory.MemoryStore, *http.Handler) {
	cfg := &config.Config{
		Domain:             ".example.org",
		HostExpirationDays: 90,
		Verbose:            true,
	}
	store := memory.NewWithHosts(map[string]*model.Host{
		"existing": {
			Hostname: "existing",
			Ip:       "127.0.0.1",
			Token:    "secrettoken",
		},
	})
	svc := service.NewDDNSService(cfg, store)
	ctrl := NewDDNSController(cfg, svc)

	tmpl, err := view.BuildTemplate()
	assert.NoError(t, err)

	router := SetupFrontendRouter(cfg, ctrl, tmpl)
	var handler http.Handler = router
	return store, &handler
}

func TestDDNSController_Index(t *testing.T) {
	_, handler := setupTestFrontend(t)

	req, _ := http.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	(*handler).ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), ".example.org")
	assert.Contains(t, w.Body.String(), "Dynamic DNS Service")
}

func TestDDNSController_Available(t *testing.T) {
	_, handler := setupTestFrontend(t)

	// Existing host -> not available
	req, _ := http.NewRequest("GET", "/available/existing", nil)
	w := httptest.NewRecorder()
	(*handler).ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var res map[string]bool
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	assert.False(t, res["available"])

	// Free host -> available
	req, _ = http.NewRequest("GET", "/available/freehost", nil)
	w = httptest.NewRecorder()
	(*handler).ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	assert.True(t, res["available"])
}

func TestDDNSController_New(t *testing.T) {
	_, handler := setupTestFrontend(t)

	// Invalid hostname -> 404
	req, _ := http.NewRequest("GET", "/new/invalid..host", nil)
	w := httptest.NewRecorder()
	(*handler).ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)

	// Existing hostname -> 403
	req, _ = http.NewRequest("GET", "/new/existing", nil)
	w = httptest.NewRecorder()
	(*handler).ServeHTTP(w, req)
	assert.Equal(t, http.StatusForbidden, w.Code)

	// Valid new hostname -> 200
	req, _ = http.NewRequest("GET", "/new/brandnew", nil)
	w = httptest.NewRecorder()
	(*handler).ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	var res map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	assert.Equal(t, "brandnew", res["hostname"])
	assert.NotEmpty(t, res["token"])
	assert.Equal(t, "/update/brandnew/"+res["token"], res["update_link"])
}

func TestDDNSController_New_InternalError(t *testing.T) {
	cfg := &config.Config{Domain: ".example.org"}
	store := &failingStore{failSet: true}
	svc := service.NewDDNSService(cfg, store)
	ctrl := NewDDNSController(cfg, svc)
	router := SetupFrontendRouter(cfg, ctrl, nil)

	req, _ := http.NewRequest("GET", "/new/brandnew", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Could not register host.")
}

func TestDDNSController_Update(t *testing.T) {
	store, handler := setupTestFrontend(t)

	// Invalid hostname -> 404
	req, _ := http.NewRequest("GET", "/update/invalid..host/secrettoken", nil)
	req.RemoteAddr = "1.2.3.4:1234"
	w := httptest.NewRecorder()
	(*handler).ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)

	// Unknown host -> 404
	req, _ = http.NewRequest("GET", "/update/unknown/secrettoken", nil)
	req.RemoteAddr = "1.2.3.4:1234"
	w = httptest.NewRecorder()
	(*handler).ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)

	// Wrong token -> 403
	req, _ = http.NewRequest("GET", "/update/existing/wrongtoken", nil)
	req.RemoteAddr = "1.2.3.4:1234"
	w = httptest.NewRecorder()
	(*handler).ServeHTTP(w, req)
	assert.Equal(t, http.StatusForbidden, w.Code)

	// Valid update with RemoteAddr -> 200
	req, _ = http.NewRequest("GET", "/update/existing/secrettoken", nil)
	req.RemoteAddr = "1.2.3.4:1234"
	w = httptest.NewRecorder()
	(*handler).ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	var res map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	assert.Equal(t, "1.2.3.4", res["current_ip"])
	assert.Equal(t, "Successfully updated", res["status"])

	saved, _ := store.GetHost("existing")
	assert.Equal(t, "1.2.3.4", saved.Ip)

	// Valid update with X-Forwarded-For -> 200
	req, _ = http.NewRequest("GET", "/update/existing/secrettoken", nil)
	req.Header.Set("X-Forwarded-For", "5.6.7.8")
	w = httptest.NewRecorder()
	(*handler).ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	_ = json.Unmarshal(w.Body.Bytes(), &res)
	assert.Equal(t, "5.6.7.8", res["current_ip"])
}

func TestDDNSController_Update_InvalidRemoteAddr(t *testing.T) {
	_, handler := setupTestFrontend(t)

	req, _ := http.NewRequest("GET", "/update/existing/secrettoken", nil)
	req.RemoteAddr = "invalid_remote_addr"
	w := httptest.NewRecorder()
	(*handler).ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Your sender IP address is not in the right format")
}

func TestDDNSController_Update_InternalError(t *testing.T) {
	cfg := &config.Config{Domain: ".example.org"}
	store := &failingStore{
		failSet: true,
		hosts: map[string]*model.Host{
			"existing": {Hostname: "existing", Ip: "127.0.0.1", Token: "secrettoken"},
		},
	}
	svc := service.NewDDNSService(cfg, store)
	ctrl := NewDDNSController(cfg, svc)
	router := SetupFrontendRouter(cfg, ctrl, nil)

	req, _ := http.NewRequest("GET", "/update/existing/secrettoken", nil)
	req.RemoteAddr = "1.2.3.4:1234"
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Could not update registered IP address")
}

func TestSetupFrontendRouter_WithoutVerbose(t *testing.T) {
	cfg := &config.Config{
		Domain:  ".example.org",
		Verbose: false,
	}
	ctrl := NewDDNSController(cfg, nil)
	router := SetupFrontendRouter(cfg, ctrl, nil)
	assert.NotNil(t, router)
}

func TestDDNSController_BlockedHostnames(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantBody   string
	}{
		{"available", "/available/phishing", http.StatusOK, `{"available":false}`},
		{"new", "/new/phishing", http.StatusForbidden, `{"error":"This hostname is not available for registration."}`},
		{"update", "/update/abused/abusedtoken", http.StatusForbidden, `{"error":"This hostname has been blocked."}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config.Config{
				Domain:           ".example.org",
				BlockedHostnames: map[string]bool{"abused": true, "phishing": true},
			}
			store := memory.NewWithHosts(map[string]*model.Host{
				"abused": {Hostname: "abused", Ip: "127.0.0.1", Token: "abusedtoken"},
			})
			router := SetupFrontendRouter(cfg, NewDDNSController(cfg, service.NewDDNSService(cfg, store)), nil)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))

			assert.Equal(t, tc.wantStatus, w.Code)
			assert.JSONEq(t, tc.wantBody, w.Body.String())
		})
	}
}
