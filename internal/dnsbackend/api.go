// Package dnsbackend implements the PowerDNS Remote Backend HTTP API: the /dnsapi routes PowerDNS
// calls to resolve names under the configured domain.
package dnsbackend

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/adminforge/ddns/internal/config"
	"github.com/adminforge/ddns/internal/host"
)

type response struct {
	QType   string `json:"qtype"`
	QName   string `json:"qname"`
	Content string `json:"content"`
	TTL     int    `json:"ttl"`
}

type hostLookup interface {
	GetHost(hostname string) (*host.Host, error)
}

type backend struct {
	cfg   *config.Config
	hosts hostLookup
}

func NewHandler(cfg *config.Config, hosts hostLookup) http.Handler {
	b := &backend{cfg: cfg, hosts: hosts}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /dnsapi/lookup/{qname}/{qtype}", b.handleLookup)
	mux.HandleFunc("GET /dnsapi/getDomainMetadata/{name}/{kind}", handleGetDomainMetadata)
	mux.HandleFunc("GET /dnsapi/getAllDomainMetadata/{name}", handleGetAllDomainMetadata)
	mux.HandleFunc("GET /dnsapi/getAllDomains", b.handleGetAllDomains)
	mux.HandleFunc("GET /dnsapi/getDomainInfo/{name}", b.handleGetDomainInfo)

	return mux
}

// writeResult responds in the format PowerDNS expects: false means that there is no result.
func writeResult(w http.ResponseWriter, result any) {
	data, err := json.Marshal(map[string]any{"result": result})
	if err != nil {
		log.Printf("Error encoding result: %v", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if _, err := w.Write(data); err != nil {
		log.Printf("Error writing result: %v", err)
	}
}

func (b *backend) handleLookup(w http.ResponseWriter, r *http.Request) {
	records, err := b.lookup(strings.TrimRight(r.PathValue("qname"), "."), r.PathValue("qtype"))
	if err != nil {
		if b.cfg.Verbose {
			log.Printf("Error during lookup: %v", err)
		}
		writeResult(w, false)
		return
	}

	writeResult(w, records)
}

func handleGetDomainMetadata(w http.ResponseWriter, _ *http.Request) {
	writeResult(w, []string{"0"})
}

func handleGetAllDomainMetadata(w http.ResponseWriter, _ *http.Request) {
	writeResult(w, map[string][]string{"PRESIGNED": {"0"}})
}

func (b *backend) handleGetAllDomains(w http.ResponseWriter, _ *http.Request) {
	writeResult(w, b.domains())
}

func (b *backend) handleGetDomainInfo(w http.ResponseWriter, r *http.Request) {
	if r.PathValue("name") != b.zone() {
		writeResult(w, false)
		return
	}

	writeResult(w, b.domains())
}

func (b *backend) domains() []map[string]string {
	return []map[string]string{{"id": "1", "zone": b.zone(), "type": "NATIVE"}}
}
