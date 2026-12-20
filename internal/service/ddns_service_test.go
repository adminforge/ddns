package service

import (
	"errors"
	"testing"

	"github.com/adminforge/ddns/internal/config"
	"github.com/adminforge/ddns/internal/model"
	"github.com/adminforge/ddns/internal/store/memory"
	"github.com/stretchr/testify/assert"
)

type mockFailingStore struct {
	failGet bool
	failSet bool
	hosts   map[string]*model.Host
}

func (m *mockFailingStore) GetHost(name string) (*model.Host, error) {
	if m.failGet {
		return nil, errors.New("database connection failure")
	}
	if host, ok := m.hosts[name]; ok {
		return host, nil
	}
	return nil, errors.New("Host does not exist")
}

func (m *mockFailingStore) SetHost(host *model.Host) error {
	if m.failSet {
		return errors.New("database write failure")
	}
	if m.hosts == nil {
		m.hosts = make(map[string]*model.Host)
	}
	m.hosts[host.Hostname] = host
	return nil
}

func TestDDNSService_IsHostnameAvailable(t *testing.T) {
	store := memory.NewWithHosts(map[string]*model.Host{
		"taken": {Hostname: "taken", Ip: "1.1.1.1", Token: "tok"},
	})
	svc := NewDDNSService(&config.Config{}, store)

	// Invalid hostname
	avail, _, err := svc.IsHostnameAvailable("-invalid")
	assert.NoError(t, err)
	assert.False(t, avail)

	// Taken hostname
	avail, name, err := svc.IsHostnameAvailable("taken")
	assert.NoError(t, err)
	assert.False(t, avail)
	assert.Equal(t, "taken", name)

	// Available hostname
	avail, name, err = svc.IsHostnameAvailable("free-host")
	assert.NoError(t, err)
	assert.True(t, avail)
	assert.Equal(t, "free-host", name)
}

func TestDDNSService_RegisterHost(t *testing.T) {
	store := memory.NewWithHosts(map[string]*model.Host{
		"taken": {Hostname: "taken", Ip: "1.1.1.1", Token: "tok"},
	})
	svc := NewDDNSService(&config.Config{}, store)

	// Invalid hostname
	_, err := svc.RegisterHost("invalid.domain")
	assert.Equal(t, ErrInvalidHostname, err)

	// Already registered
	_, err = svc.RegisterHost("taken")
	assert.Equal(t, ErrHostAlreadyRegistered, err)

	// Successful registration
	host, err := svc.RegisterHost("newhost")
	assert.NoError(t, err)
	assert.Equal(t, "newhost", host.Hostname)
	assert.Equal(t, "127.0.0.1", host.Ip)
	assert.NotEmpty(t, host.Token)

	// Check it was saved
	saved, err := store.GetHost("newhost")
	assert.NoError(t, err)
	assert.Equal(t, host.Token, saved.Token)
}

func TestDDNSService_RegisterHost_SetHostError(t *testing.T) {
	mockStore := &mockFailingStore{
		failSet: true,
		hosts:   make(map[string]*model.Host),
	}
	svc := NewDDNSService(&config.Config{}, mockStore)

	host, err := svc.RegisterHost("newhost")
	assert.Error(t, err)
	assert.Equal(t, ErrCouldNotRegisterHost, err)
	assert.Nil(t, host)
}

func TestDDNSService_UpdateHostIP(t *testing.T) {
	store := memory.NewWithHosts(map[string]*model.Host{
		"myhost": {Hostname: "myhost", Ip: "127.0.0.1", Token: "correcttoken"},
	})
	svc := NewDDNSService(&config.Config{}, store)

	// Invalid hostname
	_, err := svc.UpdateHostIP("my..host", "correcttoken", "1.2.3.4")
	assert.Equal(t, ErrInvalidHostname, err)

	// Host not found
	_, err = svc.UpdateHostIP("unknown", "correcttoken", "1.2.3.4")
	assert.Equal(t, ErrHostNotFoundOrExpired, err)

	// Wrong token
	_, err = svc.UpdateHostIP("myhost", "wrongtoken", "1.2.3.4")
	assert.Equal(t, ErrInvalidToken, err)

	// Successful update
	host, err := svc.UpdateHostIP("myhost", "correcttoken", "1.2.3.4")
	assert.NoError(t, err)
	assert.Equal(t, "1.2.3.4", host.Ip)

	// Check it was updated in store
	saved, err := store.GetHost("myhost")
	assert.NoError(t, err)
	assert.Equal(t, "1.2.3.4", saved.Ip)
}

func TestDDNSService_UpdateHostIP_SetHostError(t *testing.T) {
	mockStore := &mockFailingStore{
		failSet: true,
		hosts: map[string]*model.Host{
			"myhost": {Hostname: "myhost", Ip: "127.0.0.1", Token: "correcttoken"},
		},
	}
	svc := NewDDNSService(&config.Config{}, mockStore)

	host, err := svc.UpdateHostIP("myhost", "correcttoken", "1.2.3.4")
	assert.Error(t, err)
	assert.Equal(t, ErrCouldNotUpdateHost, err)
	assert.Nil(t, host)
}
