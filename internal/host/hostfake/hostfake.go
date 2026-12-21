// Package hostfake provides an in-memory host.Store for tests.
package hostfake

import (
	"errors"
	"sync"

	"github.com/adminforge/ddns/internal/host"
)

type Store struct {
	SetErr error

	mu    sync.Mutex
	hosts map[string]*host.Host
}

func New(hosts map[string]*host.Host) *Store {
	copied := make(map[string]*host.Host, len(hosts))
	for k, v := range hosts {
		copied[k] = v
	}
	return &Store{hosts: copied}
}

func (s *Store) GetHost(hostname string) (*host.Host, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	h, ok := s.hosts[hostname]
	if !ok {
		return nil, errors.New("Host does not exist")
	}
	return h, nil
}

func (s *Store) SetHost(h *host.Host) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.SetErr != nil {
		return s.SetErr
	}
	s.hosts[h.Hostname] = h
	return nil
}
