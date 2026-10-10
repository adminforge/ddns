package controller

import (
	"html/template"

	"github.com/adminforge/ddns/internal/config"
	"github.com/gin-gonic/gin"
)

// SetupFrontendRouter creates and configures the Gin router for the frontend / client API.
func SetupFrontendRouter(cfg *config.Config, ctrl *DDNSController, tmpl *template.Template) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	if cfg.Verbose {
		r.Use(gin.Logger())
	}

	if tmpl != nil {
		r.SetHTMLTemplate(tmpl)
	}

	r.Static("/static", "/app/static/")

	r.GET("/", ctrl.Index)
	r.GET("/available/:hostname", ctrl.Available)
	r.GET("/new/:hostname", ctrl.New)
	r.GET("/update/:hostname/:token", ctrl.Update)

	return r
}

// SetupBackendRouter creates and configures the Gin router for the PowerDNS Remote Backend HTTP API.
func SetupBackendRouter(cfg *config.Config, ctrl *PDNSController) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	if cfg.Verbose {
		r.Use(gin.Logger())
	}

	r.GET("/dnsapi/lookup/:qname/:qtype", ctrl.Lookup)
	r.GET("/dnsapi/getDomainMetadata/:name/:kind", ctrl.GetDomainMetadata)
	r.GET("/dnsapi/getAllDomainMetadata/:name", ctrl.GetAllDomainMetadata)
	r.GET("/dnsapi/getAllDomains", ctrl.GetAllDomains)
	r.GET("/dnsapi/getDomainInfo/:name", ctrl.GetDomainInfo)

	return r
}
