// Package dnsbackend implements the PowerDNS Remote Backend HTTP API: the /dnsapi routes PowerDNS
// calls to resolve names under the configured domain.
package dnsbackend

import (
	"log"
	"net/http"
	"strings"

	"github.com/adminforge/ddns/internal/config"
	"github.com/adminforge/ddns/internal/host"
	"github.com/gin-gonic/gin"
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

	r := gin.New()
	r.Use(gin.Recovery())

	if cfg.Verbose {
		r.Use(gin.Logger())
	}

	r.GET("/dnsapi/lookup/:qname/:qtype", b.handleLookup)
	r.GET("/dnsapi/getDomainMetadata/:name/:kind", handleGetDomainMetadata)
	r.GET("/dnsapi/getAllDomainMetadata/:name", handleGetAllDomainMetadata)
	r.GET("/dnsapi/getAllDomains", b.handleGetAllDomains)
	r.GET("/dnsapi/getDomainInfo/:name", b.handleGetDomainInfo)

	return r
}

func (b *backend) handleLookup(c *gin.Context) {
	records, err := b.lookup(strings.TrimRight(c.Param("qname"), "."), c.Param("qtype"))
	if err != nil {
		if b.cfg.Verbose {
			log.Printf("Error during lookup: %v", err)
		}
		c.JSON(http.StatusOK, gin.H{"result": false})
		return
	}

	c.JSON(http.StatusOK, gin.H{"result": records})
}

func handleGetDomainMetadata(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"result": []string{"0"}})
}

func handleGetAllDomainMetadata(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"result": gin.H{"PRESIGNED": []string{"0"}}})
}

func (b *backend) handleGetAllDomains(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"result": b.domains()})
}

func (b *backend) handleGetDomainInfo(c *gin.Context) {
	if c.Param("name") != b.zone() {
		c.JSON(http.StatusOK, gin.H{"result": false})
		return
	}

	c.JSON(http.StatusOK, gin.H{"result": b.domains()})
}

func (b *backend) domains() []map[string]string {
	return []map[string]string{{"id": "1", "zone": b.zone(), "type": "NATIVE"}}
}
