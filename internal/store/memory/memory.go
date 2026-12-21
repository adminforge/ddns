package memory

import (
	"errors"
	"sync"

	"github.com/adminforge/ddns/internal/host"
)

type MemoryStore struct {
	mu    sync.RWMutex
	hosts map[string]*host.Host
}

func New() *MemoryStore {
	return &MemoryStore{
		hosts: make(map[string]*host.Host),
	}
}

func NewWithHosts(hosts map[string]*host.Host) *MemoryStore {
	copied := make(map[string]*host.Host, len(hosts))
	for k, v := range hosts {
		copied[k] = v
	}
	return &MemoryStore{
		hosts: copied,
	}
}

func (m *MemoryStore) GetHost(hostname string) (*host.Host, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	host, ok := m.hosts[hostname]
	if !ok {
		return nil, errors.New("Host does not exist")
	}
	return host, nil
}

func (m *MemoryStore) SetHost(host *host.Host) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.hosts[host.Hostname] = host
	return nil
}
