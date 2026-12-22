package frontend

import (
	"fmt"
	"html/template"
	"net/http"

	"github.com/adminforge/ddns/internal/config"
	"github.com/adminforge/ddns/internal/host"
	"github.com/gin-gonic/gin"
)

// NewHandler serves the public site and the client API.
func NewHandler(cfg *config.Config, hosts host.Store) (http.Handler, error) {
	tmpl, err := BuildTemplate()
	if err != nil {
		return nil, fmt.Errorf("parsing templates: %w", err)
	}
	return SetupFrontendRouter(cfg, NewDDNSController(cfg, NewDDNSService(cfg, hosts)), tmpl), nil
}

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
