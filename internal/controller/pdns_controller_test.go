package controller

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/adminforge/ddns/internal/config"
	"github.com/adminforge/ddns/internal/host"
	"github.com/adminforge/ddns/internal/model"
	"github.com/adminforge/ddns/internal/service"
	"github.com/adminforge/ddns/internal/store/memory"
	"github.com/stretchr/testify/assert"
)

func setupTestBackend(t *testing.T) *http.Handler {
	cfg := &config.Config{
		Domain:    ".example.org",
		SOAFqdn:   "dns.example.org",
		RecordTTL: 300,
		Verbose:   true,
	}
	store := memory.NewWithHosts(map[string]*host.Host{
		"myhost": {
			Hostname: "myhost",
			Ip:       "10.0.0.1",
			Token:    "token123",
		},
	})
	lookupSvc := service.NewLookupService(cfg, store)
	ctrl := NewPDNSController(cfg, lookupSvc)

	router := SetupBackendRouter(cfg, ctrl)
	var handler http.Handler = router
	return &handler
}

func TestPDNSController_Lookup(t *testing.T) {
	handler := setupTestBackend(t)

	// Existing host lookup
	req, _ := http.NewRequest("GET", "/dnsapi/lookup/myhost.example.org./A", nil)
	w := httptest.NewRecorder()
	(*handler).ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	var res struct {
		Result []model.Response `json:"result"`
	}
	err := json.Unmarshal(w.Body.Bytes(), &res)
	assert.NoError(t, err)
	assert.Len(t, res.Result, 1)
	assert.Equal(t, "A", res.Result[0].QType)
	assert.Equal(t, "myhost.example.org", res.Result[0].QName)
	assert.Equal(t, "10.0.0.1", res.Result[0].Content)

	// Zone apex lookup fallback (SOA + NS)
	req, _ = http.NewRequest("GET", "/dnsapi/lookup/example.org./ANY", nil)
	w = httptest.NewRecorder()
	(*handler).ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	err = json.Unmarshal(w.Body.Bytes(), &res)
	assert.NoError(t, err)
	assert.Len(t, res.Result, 2)
	assert.Equal(t, "SOA", res.Result[0].QType)
	assert.Equal(t, "NS", res.Result[1].QType)

	// Not found lookup -> result: false
	req, _ = http.NewRequest("GET", "/dnsapi/lookup/unknown.example.org./A", nil)
	w = httptest.NewRecorder()
	(*handler).ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	var falseRes struct {
		Result bool `json:"result"`
	}
	err = json.Unmarshal(w.Body.Bytes(), &falseRes)
	assert.NoError(t, err)
	assert.False(t, falseRes.Result)
}

func TestPDNSController_Metadata(t *testing.T) {
	handler := setupTestBackend(t)

	// getDomainMetadata
	req, _ := http.NewRequest("GET", "/dnsapi/getDomainMetadata/example.org/SOMEKIND", nil)
	w := httptest.NewRecorder()
	(*handler).ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"result":["0"]}`, w.Body.String())

	// getAllDomainMetadata
	req, _ = http.NewRequest("GET", "/dnsapi/getAllDomainMetadata/example.org", nil)
	w = httptest.NewRecorder()
	(*handler).ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"result":{"PRESIGNED":["0"]}}`, w.Body.String())
}

func TestPDNSController_GetAllDomains_And_GetDomainInfo(t *testing.T) {
	handler := setupTestBackend(t)

	// getAllDomains
	req, _ := http.NewRequest("GET", "/dnsapi/getAllDomains", nil)
	w := httptest.NewRecorder()
	(*handler).ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"result":[{"id":"1","type":"NATIVE","zone":"example.org."}]}`, w.Body.String())

	// getDomainInfo matching zone
	req, _ = http.NewRequest("GET", "/dnsapi/getDomainInfo/example.org.", nil)
	w = httptest.NewRecorder()
	(*handler).ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"result":[{"id":"1","type":"NATIVE","zone":"example.org."}]}`, w.Body.String())

	// getDomainInfo non-matching zone -> false
	req, _ = http.NewRequest("GET", "/dnsapi/getDomainInfo/other.org.", nil)
	w = httptest.NewRecorder()
	(*handler).ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"result":false}`, w.Body.String())
}

func TestSetupBackendRouter_WithoutVerbose(t *testing.T) {
	cfg := &config.Config{
		Domain:  ".example.org",
		Verbose: false,
	}
	ctrl := NewPDNSController(cfg, nil)
	router := SetupBackendRouter(cfg, ctrl)
	assert.NotNil(t, router)
}
