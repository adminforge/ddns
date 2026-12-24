// Package frontend serves the public site and the client API.
package frontend

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/adminforge/ddns/internal/config"
)

const staticDir = "/app/static"

// NewHandler serves the public site and the client API.
func NewHandler(cfg *config.Config, hosts hostStore) (http.Handler, error) {
	tmpl, err := buildTemplate()
	if err != nil {
		return nil, fmt.Errorf("parsing templates: %w", err)
	}
	return setupFrontendRouter(newDDNSController(cfg, newDDNSService(cfg, hosts), tmpl)), nil
}

// setupFrontendRouter routes the frontend / client API.
func setupFrontendRouter(ctrl *ddnsController) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.StripPrefix("/static", staticFiles(staticDir)))

	mux.HandleFunc("GET /{$}", ctrl.Index)
	mux.HandleFunc("GET /available/{hostname}", ctrl.Available)
	mux.HandleFunc("GET /new/{hostname}", strictGET(ctrl.New))
	mux.HandleFunc("GET /update/{hostname}/{token}", strictGET(ctrl.Update))
	// Deprecated: kept only for backwards compatibility.
	mux.HandleFunc("GET /update/{hostname}/{token}/{$}", strictGET(ctrl.Update))

	return mux
}

// strictGET rejects HEAD, which ServeMux also routes to GET patterns. Clients expect HEAD to be free of
// side effects, so it must not register or update a host.
func strictGET(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		next(w, r)
	}
}

// staticFiles serves the files below dir, without http.FileServer's directory listings.
func staticFiles(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		files.ServeHTTP(w, r)
	})
}
