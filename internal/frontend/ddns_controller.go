package frontend

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"

	"github.com/adminforge/ddns/internal/config"
)

type ddnsController struct {
	config  *config.Config
	service *ddnsService
	tmpl    *template.Template
}

func newDDNSController(cfg *config.Config, svc *ddnsService, tmpl *template.Template) *ddnsController {
	return &ddnsController{
		config:  cfg,
		service: svc,
		tmpl:    tmpl,
	}
}

func (ctrl *ddnsController) Index(w http.ResponseWriter, _ *http.Request) {
	// Buffered, so that a failing template doesn't leave half a page behind a 200.
	var page bytes.Buffer
	err := ctrl.tmpl.ExecuteTemplate(&page, "index.tmpl", map[string]any{
		"domain":     ctrl.config.Domain,
		"expiration": ctrl.config.HostExpirationDays,
	})
	if err != nil {
		log.Printf("Error rendering the index page: %v", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := page.WriteTo(w); err != nil {
		log.Printf("Error writing response: %v", err)
	}
}

func (ctrl *ddnsController) Available(w http.ResponseWriter, r *http.Request) {
	hostname := r.PathValue("hostname")
	available := ctrl.service.IsHostnameAvailable(hostname)

	writeJSON(w, http.StatusOK, map[string]any{
		"available": available,
	})
}

func (ctrl *ddnsController) New(w http.ResponseWriter, r *http.Request) {
	hostname := r.PathValue("hostname")
	h, err := ctrl.service.RegisterHost(hostname)
	if err != nil {
		writeJSON(w, statusFor(err), map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"hostname":    h.Hostname,
		"token":       h.Token,
		"update_link": fmt.Sprintf("/update/%s/%s", h.Hostname, h.Token),
	})
}

func (ctrl *ddnsController) Update(w http.ResponseWriter, r *http.Request) {
	hostname := r.PathValue("hostname")
	token := r.PathValue("token")

	ip, err := extractRemoteAddr(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "Your sender IP address is not in the right format",
		})
		return
	}

	_, err = ctrl.service.UpdateHostIP(hostname, token, ip)
	if err != nil {
		writeJSON(w, statusFor(err), map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"current_ip": ip,
		"status":     "Successfully updated",
	})
}

func statusFor(err error) int {
	switch {
	case errors.Is(err, errInvalidHostname), errors.Is(err, errHostNotFoundOrExpired):
		return http.StatusNotFound
	case errors.Is(err, errHostAlreadyRegistered), errors.Is(err, errHostnameNotAvailable),
		errors.Is(err, errInvalidToken), errors.Is(err, errHostnameBlocked):
		return http.StatusForbidden
	default:
		return http.StatusBadRequest
	}
}

func extractRemoteAddr(req *http.Request) (string, error) {
	headerData, ok := req.Header["X-Forwarded-For"]
	if ok && len(headerData) > 0 && len(headerData[0]) > 0 {
		return headerData[0], nil
	}
	ip, _, err := net.SplitHostPort(req.RemoteAddr)
	return ip, err
}
