package dnsbackend_test

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/adminforge/ddns/internal/config"
	"github.com/adminforge/ddns/internal/dnsbackend"
	"github.com/adminforge/ddns/internal/host"
	"github.com/adminforge/ddns/internal/host/hostfake"
	"github.com/stretchr/testify/assert"
)

// The SOA serial is the current Unix time.
var soaSerial = regexp.MustCompile(`(hostmaster\.example\.org\. )\d+`)

const noResult = `{"result":false}`

func TestHandler(t *testing.T) {
	cfg := &config.Config{
		Domain:           ".example.org",
		SOAFqdn:          "dns.example.org",
		RecordTTL:        300,
		BlockedHostnames: map[string]bool{"blocked": true},
	}
	store := hostfake.New(map[string]*host.Host{
		"www":     {Hostname: "www", Ip: "10.11.12.13"},
		"v4":      {Hostname: "v4", Ip: "10.10.10.10"},
		"v6":      {Hostname: "v6", Ip: "2001:db8:85a3::8a2e:370:7334"},
		"blocked": {Hostname: "blocked", Ip: "10.0.0.9"},
	})
	handler := dnsbackend.NewHandler(cfg, store)

	tests := []struct {
		name string
		path string
		want string
	}{
		{"A", "/dnsapi/lookup/www.example.org./A",
			`{"result":[{"qtype":"A","qname":"www.example.org","content":"10.11.12.13","ttl":300}]}`},
		{"ANY for an IPv4 host", "/dnsapi/lookup/www.example.org./ANY",
			`{"result":[{"qtype":"A","qname":"www.example.org","content":"10.11.12.13","ttl":300}]}`},
		{"mixed case keeps the query name", "/dnsapi/lookup/wWW.eXaMPlE.oRg./A",
			`{"result":[{"qtype":"A","qname":"wWW.eXaMPlE.oRg","content":"10.11.12.13","ttl":300}]}`},
		{"AAAA", "/dnsapi/lookup/v6.example.org./AAAA",
			`{"result":[{"qtype":"AAAA","qname":"v6.example.org","content":"2001:db8:85a3::8a2e:370:7334","ttl":300}]}`},
		{"ANY for an IPv6 host", "/dnsapi/lookup/v6.example.org./ANY",
			`{"result":[{"qtype":"AAAA","qname":"v6.example.org","content":"2001:db8:85a3::8a2e:370:7334","ttl":300}]}`},
		{"A, encoded by PowerDNS", "/dnsapi/lookup/www%2eexample%2eorg%2e/A",
			`{"result":[{"qtype":"A","qname":"www.example.org","content":"10.11.12.13","ttl":300}]}`},
		{"root ANY", "/dnsapi/lookup/%2e/ANY", noResult},
		{"name with a slash", "/dnsapi/lookup/a%2fb%2eexample%2eorg%2e/A", noResult},
		{"AAAA for an IPv4 host", "/dnsapi/lookup/v4.example.org./AAAA", noResult},
		{"A for an IPv6 host", "/dnsapi/lookup/v6.example.org./A", noResult},
		{"unknown host", "/dnsapi/lookup/notexisting.example.org./A", noResult},
		{"other domain", "/dnsapi/lookup/www.otherdomain.com./A", noResult},
		{"unsupported type", "/dnsapi/lookup/v6.example.org./TXT", noResult},
		{"blocked A", "/dnsapi/lookup/blocked.example.org./A", noResult},
		{"blocked ANY", "/dnsapi/lookup/blocked.example.org./ANY", noResult},
		{"blocked mixed case", "/dnsapi/lookup/BlOcKeD.example.org./A", noResult},
		{"SOA", "/dnsapi/lookup/example.org./SOA",
			`{"result":[{"qtype":"SOA","qname":"example.org","content":"dns.example.org. hostmaster.example.org. SERIAL 1800 3600 7200 5","ttl":300}]}`},
		{"NS", "/dnsapi/lookup/example.org./NS",
			`{"result":[{"qtype":"NS","qname":"example.org","content":"dns.example.org","ttl":300}]}`},
		{"SOA for a host name", "/dnsapi/lookup/www.example.org./SOA",
			`{"result":[{"qtype":"SOA","qname":"www.example.org","content":"dns.example.org. hostmaster.example.org. SERIAL 1800 3600 7200 5","ttl":300}]}`},
		{"apex ANY", "/dnsapi/lookup/example.org./ANY",
			`{"result":[{"qtype":"SOA","qname":"example.org","content":"dns.example.org. hostmaster.example.org. SERIAL 1800 3600 7200 5","ttl":300},{"qtype":"NS","qname":"example.org","content":"dns.example.org","ttl":300}]}`},
		{"apex A", "/dnsapi/lookup/example.org./A",
			`{"result":[{"qtype":"SOA","qname":"example.org","content":"dns.example.org. hostmaster.example.org. SERIAL 1800 3600 7200 5","ttl":300},{"qtype":"NS","qname":"example.org","content":"dns.example.org","ttl":300}]}`},
		{"apex upper case", "/dnsapi/lookup/EXAMPLE.ORG./ANY", noResult},
		{"getDomainMetadata", "/dnsapi/getDomainMetadata/example.org/SOMEKIND", `{"result":["0"]}`},
		{"getAllDomainMetadata", "/dnsapi/getAllDomainMetadata/example.org", `{"result":{"PRESIGNED":["0"]}}`},
		{"getAllDomains", "/dnsapi/getAllDomains", `{"result":[{"id":"1","type":"NATIVE","zone":"example.org."}]}`},
		{"getDomainInfo", "/dnsapi/getDomainInfo/example.org.", `{"result":[{"id":"1","type":"NATIVE","zone":"example.org."}]}`},
		{"getDomainInfo other zone", "/dnsapi/getDomainInfo/other.org.", noResult},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))

			assert.Equal(t, http.StatusOK, w.Code)
			assert.JSONEq(t, tc.want, soaSerial.ReplaceAllString(w.Body.String(), "${1}SERIAL"))
		})
	}
}
