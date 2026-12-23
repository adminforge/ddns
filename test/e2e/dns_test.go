package e2e

import (
	"encoding/json"
	"maps"
	"net/http"
	"testing"

	"github.com/miekg/dns"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdate_HostResolvesToItsAddress(t *testing.T) {
	token := register(t, "router")
	update(t, "router", token, "198.51.100.9")

	resp := query(t, dns.Fqdn("router."+domain), dns.TypeA)

	require.Equal(t, dns.RcodeSuccess, resp.Rcode)
	require.Len(t, resp.Answer, 1)

	a, ok := resp.Answer[0].(*dns.A)
	require.True(t, ok)
	assert.Equal(t, "198.51.100.9", a.A.String())
	assert.Equal(t, uint32(300), a.Hdr.Ttl)
}

func register(t *testing.T, hostname string) string {
	t.Helper()
	resp := get(t, "/new/"+hostname, nil)
	defer func() {
		_ = resp.Body.Close()
	}()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var body struct {
		Token string `json:"token"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	return body.Token
}

// update calls the API and updates the IP for a given hostname.
func update(t *testing.T, hostname, token, ip string) {
	t.Helper()
	resp := get(t, "/update/"+hostname+"/"+token, http.Header{"X-Forwarded-For": {ip}})
	defer func() {
		_ = resp.Body.Close()
	}()
	require.Equal(t, http.StatusOK, resp.StatusCode)
}

func get(t *testing.T, path string, header http.Header) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, env.frontendURL+path, nil)
	require.NoError(t, err)
	maps.Copy(req.Header, header)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

// query PowerDNS for a given name.
//
// Answers and misses are cached for 20/60s. Use only after the final update.
func query(t *testing.T, name string, qtype uint16) *dns.Msg {
	t.Helper()
	m := new(dns.Msg)
	m.SetQuestion(name, qtype)
	resp, err := dns.ExchangeContext(t.Context(), m, env.dnsAddr)
	require.NoError(t, err)
	return resp
}
