package frontend

import (
	"errors"

	"github.com/adminforge/ddns/internal/config"
	"github.com/adminforge/ddns/internal/host"
)

var (
	errInvalidHostname       = errors.New("This hostname is not valid")
	errHostAlreadyRegistered = errors.New("This hostname has already been registered.")
	errCouldNotRegisterHost  = errors.New("Could not register host.")
	errHostNotFoundOrExpired = errors.New("This hostname has not been registered or is expired.")
	errInvalidToken          = errors.New("You have supplied the wrong token to manipulate this host")
	errCouldNotUpdateHost    = errors.New("Could not update registered IP address")
	errHostnameNotAvailable  = errors.New("This hostname is not available for registration.")
	errHostnameBlocked       = errors.New("This hostname has been blocked.")
)

type hostStore interface {
	GetHost(hostname string) (*host.Host, error)
	SetHost(h *host.Host) error
}

type ddnsService struct {
	config *config.Config
	hosts  hostStore
}

func newDDNSService(config *config.Config, hosts hostStore) *ddnsService {
	return &ddnsService{
		config: config,
		hosts:  hosts,
	}
}

func (s *ddnsService) IsHostnameAvailable(rawHostname string) bool {
	hostname, valid := host.IsValidHostname(rawHostname)
	if !valid {
		return false
	}

	if s.config.IsHostnameBlocked(hostname) {
		return false
	}

	_, err := s.hosts.GetHost(hostname)
	return err != nil
}

func (s *ddnsService) RegisterHost(rawHostname string) (*host.Host, error) {
	hostname, valid := host.IsValidHostname(rawHostname)
	if !valid {
		return nil, errInvalidHostname
	}

	if s.config.IsHostnameBlocked(hostname) {
		return nil, errHostnameNotAvailable
	}

	if _, err := s.hosts.GetHost(hostname); err == nil {
		return nil, errHostAlreadyRegistered
	}

	h := &host.Host{
		Hostname: hostname,
		Ip:       "127.0.0.1",
	}
	h.GenerateAndSetToken()

	if err := s.hosts.SetHost(h); err != nil {
		return nil, errCouldNotRegisterHost
	}

	return h, nil
}

func (s *ddnsService) UpdateHostIP(rawHostname, token, ip string) (*host.Host, error) {
	hostname, valid := host.IsValidHostname(rawHostname)
	if !valid {
		return nil, errInvalidHostname
	}

	if s.config.IsHostnameBlocked(hostname) {
		return nil, errHostnameBlocked
	}

	h, err := s.hosts.GetHost(hostname)
	if err != nil {
		return nil, errHostNotFoundOrExpired
	}

	if h.Token != token {
		return nil, errInvalidToken
	}

	h.Ip = ip
	if err := s.hosts.SetHost(h); err != nil {
		return nil, errCouldNotUpdateHost
	}

	return h, nil
}
