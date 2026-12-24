package e2e

import (
	"encoding/json"
	"maps"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/miekg/dns"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdate_HostResolvesToItsAddress(t *testing.T) {
	testCases := []struct {
		name     string
		hostname string
		ip       string
		qtype    uint16
	}{
		{name: "IPv4 as A", hostname: "homelab", ip: "198.51.100.9", qtype: dns.TypeA},
		{name: "IPv6 as AAAA", hostname: "nas", ip: "2001:db8::1", qtype: dns.TypeAAAA},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			token := register(t, tc.hostname)
			update(t, tc.hostname, token, tc.ip)

			resp := query(t, dns.Fqdn(tc.hostname+"."+domain), tc.qtype)

			require.Equal(t, dns.RcodeSuccess, resp.Rcode)
			require.Len(t, resp.Answer, 1)

			answer := resp.Answer[0]
			assert.Equal(t, tc.qtype, answer.Header().Rrtype)
			assert.Equal(t, tc.ip, dns.Field(answer, 1))
			assert.Equal(t, uint32(300), answer.Header().Ttl)
		})
	}
}

func TestQuery_NameIsCaseInsensitive(t *testing.T) {
	token := register(t, "home")
	update(t, "home", token, "198.51.100.10")

	resp := query(t, dns.Fqdn(strings.ToUpper("home."+domain)), dns.TypeA)

	require.Equal(t, dns.RcodeSuccess, resp.Rcode)
	require.Len(t, resp.Answer, 1)
	assert.Equal(t, "198.51.100.10", dns.Field(resp.Answer[0], 1))
}

func TestQuery_ApexIsCaseInsensitive(t *testing.T) {
	// Uppercase first: PowerDNS caches responses.
	upper := query(t, dns.Fqdn(strings.ToUpper(domain)), dns.TypeA)
	lower := query(t, dns.Fqdn(domain), dns.TypeA)

	assert.Equal(t, lower.Rcode, upper.Rcode)
	assert.Equal(t, recordTypes(lower.Ns), recordTypes(upper.Ns))
}

func TestQuery_UnregisteredHostIsNXDOMAIN(t *testing.T) {
	resp := query(t, dns.Fqdn("unregistered."+domain), dns.TypeA)

	assert.Equal(t, dns.RcodeNameError, resp.Rcode)
}

func TestQuery_HostWithoutRequestedTypeIsNODATA(t *testing.T) {
	token := register(t, "ipv4only")
	update(t, "ipv4only", token, "198.51.100.11")

	resp := query(t, dns.Fqdn("ipv4only."+domain), dns.TypeAAAA)

	assert.Equal(t, dns.RcodeSuccess, resp.Rcode)
	assert.Empty(t, resp.Answer,
		"nxdomain on AAAA causes resolvers to drop the A record")
	assert.Equal(t, []uint16{dns.TypeSOA}, recordTypes(resp.Ns))
}

func TestQuery_OtherZonesREFUSED(t *testing.T) {
	for _, name := range []string{"example.net", "example.org"} {
		t.Run(name, func(t *testing.T) {
			resp := query(t, dns.Fqdn(name), dns.TypeA)

			assert.Equal(t, dns.RcodeRefused, resp.Rcode)
			assert.Empty(t, resp.Answer)
		})
	}
}

func TestUpdate_NewAddressReplacesTheOldOne(t *testing.T) {
	// slow test due to caching
	const oldIP, newIP = "198.51.100.12", "198.51.100.13"
	token := register(t, "roaming")
	update(t, "roaming", token, oldIP)
	require.Equal(t, oldIP, resolveA(t, "roaming"))

	update(t, "roaming", token, newIP)

	deadline := time.Now().Add(40 * time.Second)
	for resolveA(t, "roaming") != newIP {
		require.True(t, time.Now().Before(deadline), "still resolves to the old address")
		time.Sleep(time.Second)
	}
}

func TestUpdate_WrongToken(t *testing.T) {
	const ip, otherIP = "198.51.100.14", "198.51.100.15"
	token := register(t, "webcam")
	update(t, "webcam", token, ip)

	resp := get(t, "/update/webcam/wrongtoken", http.Header{"X-Forwarded-For": {otherIP}})
	defer func() {
		_ = resp.Body.Close()
	}()

	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	assert.Equal(t, ip, resolveA(t, "webcam"), "rejected update must not change the address")
}

func resolveA(t *testing.T, hostname string) string {
	t.Helper()
	resp := query(t, dns.Fqdn(hostname+"."+domain), dns.TypeA)
	require.Equal(t, dns.RcodeSuccess, resp.Rcode)
	require.Len(t, resp.Answer, 1)
	return dns.Field(resp.Answer[0], 1)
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

// recordTypes leaves out the record content, because the SOA serial is the current Unix time.
func recordTypes(rrs []dns.RR) []uint16 {
	types := make([]uint16, 0, len(rrs))
	for _, rr := range rrs {
		types = append(types, rr.Header().Rrtype)
	}
	return types
}
