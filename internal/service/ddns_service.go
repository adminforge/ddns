package service

import (
	"errors"

	"github.com/adminforge/ddns/internal/config"
	"github.com/adminforge/ddns/internal/model"
)

var (
	ErrInvalidHostname       = errors.New("This hostname is not valid")
	ErrHostAlreadyRegistered = errors.New("This hostname has already been registered.")
	ErrCouldNotRegisterHost  = errors.New("Could not register host.")
	ErrHostNotFoundOrExpired = errors.New("This hostname has not been registered or is expired.")
	ErrInvalidToken          = errors.New("You have supplied the wrong token to manipulate this host")
	ErrCouldNotUpdateHost    = errors.New("Could not update registered IP address")
	ErrHostnameNotAvailable  = errors.New("This hostname is not available for registration.")
	ErrHostnameBlocked       = errors.New("This hostname has been blocked.")
)

type DDNSService struct {
	config *config.Config
	hosts  model.HostRepository
}

func NewDDNSService(config *config.Config, hosts model.HostRepository) *DDNSService {
	return &DDNSService{
		config: config,
		hosts:  hosts,
	}
}

func (s *DDNSService) IsHostnameAvailable(rawHostname string) (bool, string, error) {
	hostname, valid := model.IsValidHostname(rawHostname)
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

func (s *DDNSService) RegisterHost(rawHostname string) (*model.Host, error) {
	hostname, valid := model.IsValidHostname(rawHostname)
	if !valid {
		return nil, ErrInvalidHostname
	}

	if s.config.IsHostnameBlocked(hostname) {
		return nil, ErrHostnameNotAvailable
	}

	if _, err := s.hosts.GetHost(hostname); err == nil {
		return nil, ErrHostAlreadyRegistered
	}

	host := &model.Host{
		Hostname: hostname,
		Ip:       "127.0.0.1",
	}
	host.GenerateAndSetToken()

	if err := s.hosts.SetHost(host); err != nil {
		return nil, ErrCouldNotRegisterHost
	}

	return host, nil
}

func (s *DDNSService) UpdateHostIP(rawHostname, token, ip string) (*model.Host, error) {
	hostname, valid := model.IsValidHostname(rawHostname)
	if !valid {
		return nil, ErrInvalidHostname
	}

	if s.config.IsHostnameBlocked(hostname) {
		return nil, ErrHostnameBlocked
	}

	host, err := s.hosts.GetHost(hostname)
	if err != nil {
		return nil, ErrHostNotFoundOrExpired
	}

	if host.Token != token {
		return nil, ErrInvalidToken
	}

	host.Ip = ip
	if err := s.hosts.SetHost(host); err != nil {
		return nil, ErrCouldNotUpdateHost
	}

	return host, nil
}
