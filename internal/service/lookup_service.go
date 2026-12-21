package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/adminforge/ddns/internal/config"
	"github.com/adminforge/ddns/internal/host"
	"github.com/adminforge/ddns/internal/model"
)

type LookupService struct {
	config *config.Config
	hosts  host.Store
}

func NewLookupService(config *config.Config, hosts host.Store) *LookupService {
	return &LookupService{
		config: config,
		hosts:  hosts,
	}
}

func (l *LookupService) Lookup(request *model.Request) (*model.Response, error) {
	responseRecord := request.QType
	responseContent := ""

	switch request.QType {
	case "SOA":
		responseContent = fmt.Sprintf("%s. hostmaster%s. %d 1800 3600 7200 5",
			l.config.SOAFqdn, l.config.Domain, l.currentSOASerial())

	case "NS":
		responseContent = l.config.SOAFqdn

	case "A", "AAAA", "ANY":
		hostname, err := l.ExtractHostname(request.QName)
		if err != nil {
			return nil, err
		}

		if l.config.IsHostnameBlocked(hostname) {
			return nil, errors.New("Hostname is blocked.")
		}

		var host *host.Host
		if host, err = l.hosts.GetHost(hostname); err != nil {
			return nil, err
		}

		responseContent = host.Ip

		responseRecord = "A"
		if !host.IsIPv4() {
			responseRecord = "AAAA"
		}

		if (request.QType == "A" || request.QType == "AAAA") && request.QType != responseRecord {
			return nil, errors.New("IP address is not valid for requested record")
		}

	default:
		return nil, errors.New("Invalid request.")
	}

	return &model.Response{
		QType:   responseRecord,
		QName:   request.QName,
		Content: responseContent,
		TTL:     l.config.RecordTTL,
	}, nil
}

// ExtractHostname extracts the host part of the fqdn: pi.d.example.org -> pi
func (l *LookupService) ExtractHostname(rawQueryName string) (string, error) {
	queryName := strings.ToLower(rawQueryName)

	hostname := ""
	if strings.HasSuffix(queryName, l.config.Domain) {
		hostname = queryName[:len(queryName)-len(l.config.Domain)]
	}

	if hostname == "" {
		return "", errors.New("Query name does not correspond to our domain.")
	}

	return hostname, nil
}

// currentSOASerial gets the current SOA serial by returning the current time in seconds
func (l *LookupService) currentSOASerial() int64 {
	return time.Now().Unix()
}

// GetZoneDomain returns the zone domain with trailing dot
func (l *LookupService) GetZoneDomain() string {
	host := strings.TrimPrefix(l.config.Domain, ".")
	if !strings.HasSuffix(host, ".") {
		host += "."
	}
	return host
}
