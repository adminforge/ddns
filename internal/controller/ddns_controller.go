package controller

import (
	"errors"
	"fmt"
	"net"
	"net/http"

	"github.com/adminforge/ddns/internal/config"
	"github.com/adminforge/ddns/internal/service"
	"github.com/gin-gonic/gin"
)

type DDNSController struct {
	config  *config.Config
	service *service.DDNSService
}

func NewDDNSController(cfg *config.Config, svc *service.DDNSService) *DDNSController {
	return &DDNSController{
		config:  cfg,
		service: svc,
	}
}

func (ctrl *DDNSController) Index(c *gin.Context) {
	c.HTML(http.StatusOK, "index.tmpl", gin.H{
		"domain":     ctrl.config.Domain,
		"expiration": ctrl.config.HostExpirationDays,
	})
}

func (ctrl *DDNSController) Available(c *gin.Context) {
	hostname := c.Params.ByName("hostname")
	available, _, _ := ctrl.service.IsHostnameAvailable(hostname)

	c.JSON(http.StatusOK, gin.H{
		"available": available,
	})
}

func (ctrl *DDNSController) New(c *gin.Context) {
	hostname := c.Params.ByName("hostname")
	host, err := ctrl.service.RegisterHost(hostname)
	if err != nil {
		if errors.Is(err, service.ErrInvalidHostname) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, service.ErrHostAlreadyRegistered) || errors.Is(err, service.ErrHostnameNotAvailable) {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"hostname":    host.Hostname,
		"token":       host.Token,
		"update_link": fmt.Sprintf("/update/%s/%s", host.Hostname, host.Token),
	})
}

func (ctrl *DDNSController) Update(c *gin.Context) {
	hostname := c.Params.ByName("hostname")
	token := c.Params.ByName("token")

	ip, err := extractRemoteAddr(c.Request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Your sender IP address is not in the right format",
		})
		return
	}

	_, err = ctrl.service.UpdateHostIP(hostname, token, ip)
	if err != nil {
		if errors.Is(err, service.ErrInvalidHostname) || errors.Is(err, service.ErrHostNotFoundOrExpired) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, service.ErrInvalidToken) || errors.Is(err, service.ErrHostnameBlocked) {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"current_ip": ip,
		"status":     "Successfully updated",
	})
}

func extractRemoteAddr(req *http.Request) (string, error) {
	headerData, ok := req.Header["X-Forwarded-For"]
	if ok && len(headerData) > 0 && len(headerData[0]) > 0 {
		return headerData[0], nil
	}
	ip, _, err := net.SplitHostPort(req.RemoteAddr)
	return ip, err
}
