package controller

import (
	"log"
	"net/http"
	"strings"

	"github.com/adminforge/ddns/internal/config"
	"github.com/adminforge/ddns/internal/model"
	"github.com/adminforge/ddns/internal/service"
	"github.com/gin-gonic/gin"
)

type PDNSController struct {
	config  *config.Config
	service *service.LookupService
}

func NewPDNSController(cfg *config.Config, svc *service.LookupService) *PDNSController {
	return &PDNSController{
		config:  cfg,
		service: svc,
	}
}

func (ctrl *PDNSController) Lookup(c *gin.Context) {
	host := strings.TrimPrefix(ctrl.config.Domain, ".")

	request := &model.Request{
		QName: strings.TrimRight(c.Param("qname"), "."),
		QType: c.Param("qtype"),
	}

	response, err := ctrl.service.Lookup(request)
	if err == nil {
		c.JSON(http.StatusOK, gin.H{
			"result": []*model.Response{response},
		})
	} else if request.QName == host {
		request.QType = "SOA"
		responseSOA, _ := ctrl.service.Lookup(request)
		request.QType = "NS"
		responseNS, _ := ctrl.service.Lookup(request)
		c.JSON(http.StatusOK, gin.H{
			"result": []*model.Response{responseSOA, responseNS},
		})
	} else {
		if ctrl.config.Verbose {
			log.Printf("Error during lookup: %v", err)
		}
		c.JSON(http.StatusOK, gin.H{
			"result": false,
		})
	}
}

func (ctrl *PDNSController) GetDomainMetadata(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"result": []string{"0"},
	})
}

func (ctrl *PDNSController) GetAllDomainMetadata(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"result": gin.H{"PRESIGNED": []string{"0"}},
	})
}

func (ctrl *PDNSController) GetAllDomains(c *gin.Context) {
	zone := ctrl.service.GetZoneDomain()
	c.JSON(http.StatusOK, gin.H{
		"result": []map[string]string{
			{"id": "1", "zone": zone, "type": "NATIVE"},
		},
	})
}

func (ctrl *PDNSController) GetDomainInfo(c *gin.Context) {
	zone := ctrl.service.GetZoneDomain()

	if c.Param("name") == zone {
		c.JSON(http.StatusOK, gin.H{
			"result": []map[string]string{
				{"id": "1", "zone": zone, "type": "NATIVE"},
			},
		})
	} else {
		c.JSON(http.StatusOK, gin.H{
			"result": false,
		})
	}
}
