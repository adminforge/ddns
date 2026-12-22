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

type ddnsService struct {
	config *config.Config
	hosts  host.Store
}

func newDDNSService(config *config.Config, hosts host.Store) *ddnsService {
	return &ddnsService{
		config: config,
		hosts:  hosts,
	}
}

func (s *ddnsService) IsHostnameAvailable(rawHostname string) (bool, string, error) {
	hostname, valid := host.IsValidHostname(rawHostname)
	if !valid {
		return false, hostname, nil
	}

	if s.config.IsHostnameBlocked(hostname) {
		return false, hostname, nil
	}

	_, err := s.hosts.GetHost(hostname)
	available := (err != nil)
	return available, hostname, nil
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

	host := &host.Host{
		Hostname: hostname,
		Ip:       "127.0.0.1",
	}
	host.GenerateAndSetToken()

	if err := s.hosts.SetHost(host); err != nil {
		return nil, errCouldNotRegisterHost
	}

	return host, nil
}

func (s *ddnsService) UpdateHostIP(rawHostname, token, ip string) (*host.Host, error) {
	hostname, valid := host.IsValidHostname(rawHostname)
	if !valid {
		return nil, errInvalidHostname
	}

	if s.config.IsHostnameBlocked(hostname) {
		return nil, errHostnameBlocked
	}

	host, err := s.hosts.GetHost(hostname)
	if err != nil {
		return nil, errHostNotFoundOrExpired
	}

	if host.Token != token {
		return nil, errInvalidToken
	}

	host.Ip = ip
	if err := s.hosts.SetHost(host); err != nil {
		return nil, errCouldNotUpdateHost
	}

	return host, nil
}
