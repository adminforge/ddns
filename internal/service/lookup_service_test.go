package service

import (
	"testing"

	"github.com/adminforge/ddns/internal/config"
	"github.com/adminforge/ddns/internal/host"
	"github.com/adminforge/ddns/internal/model"
	"github.com/adminforge/ddns/internal/store/memory"
	"github.com/stretchr/testify/assert"
)

func buildLookup(domain string) (*config.Config, *memory.MemoryStore, *LookupService) {
	cfg := &config.Config{
		Verbose:   false,
		Domain:    domain,
		SOAFqdn:   "dns" + domain,
		RecordTTL: 300,
	}

	hosts := memory.NewWithHosts(map[string]*host.Host{
		"www": {
			Hostname: "www",
			Ip:       "10.11.12.13",
			Token:    "abcdef",
		},
		"v4": {
			Hostname: "v4",
			Ip:       "10.10.10.10",
			Token:    "ghijkl",
		},
		"v6": {
			Hostname: "v6",
			Ip:       "2001:db8:85a3::8a2e:370:7334",
			Token:    "ghijkl",
		},
	})

	return cfg, hosts, NewLookupService(cfg, hosts)
}

func buildRequest(queryName, queryType string) *model.Request {
	return &model.Request{
		QType: queryType,
		QName: queryName,
	}
}

func TestRequestHandling(t *testing.T) {
	c, _, lookup := buildLookup(".example.org")

	response, err := lookup.Lookup(buildRequest("example.org", "SOA"))
	assert.Nil(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, "SOA", response.QType)
	assert.Equal(t, "example.org", response.QName)
	assert.Regexp(t, "dns\\.example\\.org\\. hostmaster\\.example.org\\. \\d+ 1800 3600 7200 5", response.Content)
	assert.Equal(t, c.RecordTTL, response.TTL)

	response, err = lookup.Lookup(buildRequest("example.org", "NS"))
	assert.Nil(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, "NS", response.QType)
	assert.Equal(t, "example.org", response.QName)
	assert.Equal(t, "dns.example.org", response.Content)
	assert.Equal(t, c.RecordTTL, response.TTL)

	response, err = lookup.Lookup(buildRequest("www.example.org", "ANY"))
	assert.Nil(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, "A", response.QType)
	assert.Equal(t, "www.example.org", response.QName)
	assert.Equal(t, "10.11.12.13", response.Content)
	assert.Equal(t, c.RecordTTL, response.TTL)

	response, err = lookup.Lookup(buildRequest("www.example.org", "A"))
	assert.Nil(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, "A", response.QType)
	assert.Equal(t, "www.example.org", response.QName)
	assert.Equal(t, "10.11.12.13", response.Content)
	assert.Equal(t, c.RecordTTL, response.TTL)

	// Allow hostname to be mixed case which is used by Let's Encrypt for a little bit more security
	response, err = lookup.Lookup(buildRequest("wWW.eXaMPlE.oRg", "A"))
	assert.Nil(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, "A", response.QType)
	assert.Equal(t, "wWW.eXaMPlE.oRg", response.QName)
	assert.Equal(t, "10.11.12.13", response.Content)
	assert.Equal(t, c.RecordTTL, response.TTL)

	response, err = lookup.Lookup(buildRequest("notexisting.example.org", "A"))
	assert.NotNil(t, err)
	assert.Nil(t, response)

	// Correct Handling of IPv4/IPv6 and ANY/A/AAAA
	response, err = lookup.Lookup(buildRequest("v4.example.org", "ANY"))
	assert.Nil(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, "A", response.QType)
	assert.Equal(t, "v4.example.org", response.QName)
	assert.Equal(t, "10.10.10.10", response.Content)
	assert.Equal(t, c.RecordTTL, response.TTL)

	response, err = lookup.Lookup(buildRequest("v4.example.org", "A"))
	assert.Nil(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, "A", response.QType)
	assert.Equal(t, "v4.example.org", response.QName)
	assert.Equal(t, "10.10.10.10", response.Content)
	assert.Equal(t, c.RecordTTL, response.TTL)

	response, err = lookup.Lookup(buildRequest("v4.example.org", "AAAA"))
	assert.NotNil(t, err)
	assert.Nil(t, response)

	response, err = lookup.Lookup(buildRequest("v6.example.org", "ANY"))
	assert.Nil(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, "AAAA", response.QType)
	assert.Equal(t, "v6.example.org", response.QName)
	assert.Equal(t, "2001:db8:85a3::8a2e:370:7334", response.Content)
	assert.Equal(t, c.RecordTTL, response.TTL)

	response, err = lookup.Lookup(buildRequest("v6.example.org", "AAAA"))
	assert.Nil(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, "AAAA", response.QType)
	assert.Equal(t, "v6.example.org", response.QName)
	assert.Equal(t, "2001:db8:85a3::8a2e:370:7334", response.Content)
	assert.Equal(t, c.RecordTTL, response.TTL)

	response, err = lookup.Lookup(buildRequest("v6.example.org", "A"))
	assert.NotNil(t, err)
	assert.Nil(t, response)

	// Invalid query type
	response, err = lookup.Lookup(buildRequest("v6.example.org", "TXT"))
	assert.Error(t, err)
	assert.Nil(t, response)

	// Non-matching domain suffix
	response, err = lookup.Lookup(buildRequest("www.otherdomain.com", "A"))
	assert.Error(t, err)
	assert.Nil(t, response)
}

func TestExtractHostname(t *testing.T) {
	_, _, lookup := buildLookup(".example.org")

	// Valid subdomains
	host, err := lookup.ExtractHostname("sub.example.org")
	assert.NoError(t, err)
	assert.Equal(t, "sub", host)

	host, err = lookup.ExtractHostname("nested.sub.example.org")
	assert.NoError(t, err)
	assert.Equal(t, "nested.sub", host)

	// Case insensitivity
	host, err = lookup.ExtractHostname("SUB.EXAMPLE.ORG")
	assert.NoError(t, err)
	assert.Equal(t, "sub", host)

	// Non-matching suffix
	_, err = lookup.ExtractHostname("sub.different.com")
	assert.Error(t, err)

	// Suffix only (empty host part)
	_, err = lookup.ExtractHostname("example.org")
	assert.Error(t, err)
}

func TestGetZoneDomain(t *testing.T) {
	lookup1 := NewLookupService(&config.Config{Domain: "example.org"}, nil)
	assert.Equal(t, "example.org.", lookup1.GetZoneDomain())

	lookup2 := NewLookupService(&config.Config{Domain: ".example.org."}, nil)
	assert.Equal(t, "example.org.", lookup2.GetZoneDomain())
}

func TestBlockedHostnames(t *testing.T) {
	c, _, lookup := buildLookup(".example.org")
	c.BlockedHostnames = map[string]bool{"www": true}

	for _, qtype := range []string{"A", "AAAA", "ANY"} {
		response, err := lookup.Lookup(buildRequest("www.example.org", qtype))
		assert.NotNil(t, err)
		assert.Nil(t, response)
	}

	response, err := lookup.Lookup(buildRequest("WwW.eXaMPlE.oRg", "A"))
	assert.NotNil(t, err)
	assert.Nil(t, response)

	response, err = lookup.Lookup(buildRequest("v4.example.org", "A"))
	assert.Nil(t, err)
	assert.Equal(t, "10.10.10.10", response.Content)

	response, err = lookup.Lookup(buildRequest("example.org", "SOA"))
	assert.Nil(t, err)
	assert.NotNil(t, response)
}
