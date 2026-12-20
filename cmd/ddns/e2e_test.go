package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/adminforge/ddns/internal/config"
	"github.com/adminforge/ddns/internal/controller"
	"github.com/adminforge/ddns/internal/model"
	"github.com/adminforge/ddns/internal/service"
	"github.com/adminforge/ddns/internal/store/redis"
	"github.com/adminforge/ddns/internal/view"
	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEndToEnd_DynamicDNS_Workflow(t *testing.T) {
	mr := miniredis.RunT(t)
	defer mr.Close()

	cfg := &config.Config{
		Domain:             ".example.org",
		SOAFqdn:            "dns.example.org",
		RedisHost:          mr.Addr(),
		HostExpirationDays: 30,
		RecordTTL:          300,
		Verbose:            true,
	}

	redisStore := redis.New(cfg)
	defer redisStore.Close()

	tmpl, err := view.BuildTemplate()
	require.NoError(t, err)

	ddnsSvc := service.NewDDNSService(cfg, redisStore)
	lookupSvc := service.NewLookupService(cfg, redisStore)

	ddnsCtrl := controller.NewDDNSController(cfg, ddnsSvc)
	pdnsCtrl := controller.NewPDNSController(cfg, lookupSvc)

	frontendRouter := controller.SetupFrontendRouter(cfg, ddnsCtrl, tmpl)
	backendRouter := controller.SetupBackendRouter(cfg, pdnsCtrl)

	// 1. Initial homepage check
	reqIndex, _ := http.NewRequest("GET", "/", nil)
	wIndex := httptest.NewRecorder()
	frontendRouter.ServeHTTP(wIndex, reqIndex)
	assert.Equal(t, http.StatusOK, wIndex.Code)
	assert.Contains(t, wIndex.Body.String(), "Dynamic DNS Service")

	// 2. Check availability of a new hostname
	reqAvail, _ := http.NewRequest("GET", "/available/mybox", nil)
	wAvail := httptest.NewRecorder()
	frontendRouter.ServeHTTP(wAvail, reqAvail)
	assert.Equal(t, http.StatusOK, wAvail.Code)
	var availRes map[string]bool
	err = json.Unmarshal(wAvail.Body.Bytes(), &availRes)
	require.NoError(t, err)
	assert.True(t, availRes["available"])

	// 3. Register the new hostname
	reqReg, _ := http.NewRequest("GET", "/new/mybox", nil)
	wReg := httptest.NewRecorder()
	frontendRouter.ServeHTTP(wReg, reqReg)
	assert.Equal(t, http.StatusOK, wReg.Code)

	var regRes map[string]string
	err = json.Unmarshal(wReg.Body.Bytes(), &regRes)
	require.NoError(t, err)
	assert.Equal(t, "mybox", regRes["hostname"])
	token := regRes["token"]
	assert.NotEmpty(t, token)

	// 4. Check availability is now false
	reqAvail2, _ := http.NewRequest("GET", "/available/mybox", nil)
	wAvail2 := httptest.NewRecorder()
	frontendRouter.ServeHTTP(wAvail2, reqAvail2)
	assert.Equal(t, http.StatusOK, wAvail2.Code)
	err = json.Unmarshal(wAvail2.Body.Bytes(), &availRes)
	require.NoError(t, err)
	assert.False(t, availRes["available"])

	// 5. Backend lookup before IP update (default 127.0.0.1)
	reqLookup1, _ := http.NewRequest("GET", "/dnsapi/lookup/mybox.example.org./A", nil)
	wLookup1 := httptest.NewRecorder()
	backendRouter.ServeHTTP(wLookup1, reqLookup1)
	assert.Equal(t, http.StatusOK, wLookup1.Code)

	var lookupRes struct {
		Result []model.Response `json:"result"`
	}
	err = json.Unmarshal(wLookup1.Body.Bytes(), &lookupRes)
	require.NoError(t, err)
	require.Len(t, lookupRes.Result, 1)
	assert.Equal(t, "127.0.0.1", lookupRes.Result[0].Content)
	assert.Equal(t, "A", lookupRes.Result[0].QType)

	// 6. Update IPv4 address
	reqUpdate, _ := http.NewRequest("GET", "/update/mybox/"+token, nil)
	reqUpdate.Header.Set("X-Forwarded-For", "198.51.100.42")
	wUpdate := httptest.NewRecorder()
	frontendRouter.ServeHTTP(wUpdate, reqUpdate)
	assert.Equal(t, http.StatusOK, wUpdate.Code)

	var updateRes map[string]string
	err = json.Unmarshal(wUpdate.Body.Bytes(), &updateRes)
	require.NoError(t, err)
	assert.Equal(t, "198.51.100.42", updateRes["current_ip"])

	// 7. Backend lookup after IPv4 update
	reqLookup2, _ := http.NewRequest("GET", "/dnsapi/lookup/mybox.example.org./A", nil)
	wLookup2 := httptest.NewRecorder()
	backendRouter.ServeHTTP(wLookup2, reqLookup2)
	assert.Equal(t, http.StatusOK, wLookup2.Code)

	err = json.Unmarshal(wLookup2.Body.Bytes(), &lookupRes)
	require.NoError(t, err)
	require.Len(t, lookupRes.Result, 1)
	assert.Equal(t, "198.51.100.42", lookupRes.Result[0].Content)

	// 8. Update IPv6 address
	reqUpdate6, _ := http.NewRequest("GET", "/update/mybox/"+token, nil)
	reqUpdate6.Header.Set("X-Forwarded-For", "2001:db8::8a2e")
	wUpdate6 := httptest.NewRecorder()
	frontendRouter.ServeHTTP(wUpdate6, reqUpdate6)
	assert.Equal(t, http.StatusOK, wUpdate6.Code)

	// 9. Backend lookup for IPv6
	reqLookup3, _ := http.NewRequest("GET", "/dnsapi/lookup/mybox.example.org./AAAA", nil)
	wLookup3 := httptest.NewRecorder()
	backendRouter.ServeHTTP(wLookup3, reqLookup3)
	assert.Equal(t, http.StatusOK, wLookup3.Code)

	err = json.Unmarshal(wLookup3.Body.Bytes(), &lookupRes)
	require.NoError(t, err)
	require.Len(t, lookupRes.Result, 1)
	assert.Equal(t, "2001:db8::8a2e", lookupRes.Result[0].Content)
	assert.Equal(t, "AAAA", lookupRes.Result[0].QType)

	// 10. Apex zone lookup (SOA + NS)
	reqApex, _ := http.NewRequest("GET", "/dnsapi/lookup/example.org./ANY", nil)
	wApex := httptest.NewRecorder()
	backendRouter.ServeHTTP(wApex, reqApex)
	assert.Equal(t, http.StatusOK, wApex.Code)

	err = json.Unmarshal(wApex.Body.Bytes(), &lookupRes)
	require.NoError(t, err)
	require.Len(t, lookupRes.Result, 2)
	assert.Equal(t, "SOA", lookupRes.Result[0].QType)
	assert.Equal(t, "NS", lookupRes.Result[1].QType)
}
