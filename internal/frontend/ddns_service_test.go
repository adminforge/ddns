package frontend

import (
	"errors"
	"testing"

	"github.com/adminforge/ddns/internal/config"
	"github.com/adminforge/ddns/internal/host"
	"github.com/adminforge/ddns/internal/host/hostfake"
	"github.com/stretchr/testify/assert"
)

func TestDDNSService_IsHostnameAvailable(t *testing.T) {
	store := hostfake.New(map[string]*host.Host{
		"taken": {Hostname: "taken", Ip: "1.1.1.1", Token: "tok"},
	})
	svc := newDDNSService(&config.Config{}, store)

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
	store := hostfake.New(map[string]*host.Host{
		"taken": {Hostname: "taken", Ip: "1.1.1.1", Token: "tok"},
	})
	svc := newDDNSService(&config.Config{}, store)

	// Invalid hostname
	_, err := svc.RegisterHost("invalid.domain")
	assert.Equal(t, errInvalidHostname, err)

	// Already registered
	_, err = svc.RegisterHost("taken")
	assert.Equal(t, errHostAlreadyRegistered, err)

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
	mockStore := hostfake.New(nil)
	mockStore.SetErr = errors.New("database write failure")
	svc := newDDNSService(&config.Config{}, mockStore)

	host, err := svc.RegisterHost("newhost")
	assert.Error(t, err)
	assert.Equal(t, errCouldNotRegisterHost, err)
	assert.Nil(t, host)
}

func TestDDNSService_UpdateHostIP(t *testing.T) {
	store := hostfake.New(map[string]*host.Host{
		"myhost": {Hostname: "myhost", Ip: "127.0.0.1", Token: "correcttoken"},
	})
	svc := newDDNSService(&config.Config{}, store)

	// Invalid hostname
	_, err := svc.UpdateHostIP("my..host", "correcttoken", "1.2.3.4")
	assert.Equal(t, errInvalidHostname, err)

	// Host not found
	_, err = svc.UpdateHostIP("unknown", "correcttoken", "1.2.3.4")
	assert.Equal(t, errHostNotFoundOrExpired, err)

	// Wrong token
	_, err = svc.UpdateHostIP("myhost", "wrongtoken", "1.2.3.4")
	assert.Equal(t, errInvalidToken, err)

	// Successful update
	host, err := svc.UpdateHostIP("myhost", "correcttoken", "1.2.3.4")
	assert.NoError(t, err)
	assert.Equal(t, "1.2.3.4", host.Ip)

	// Check it was updated in store
	saved, err := store.GetHost("myhost")
	assert.NoError(t, err)
	assert.Equal(t, "1.2.3.4", saved.Ip)
}

func TestDDNSService_BlockedHostnames(t *testing.T) {
	store := hostfake.New(map[string]*host.Host{
		"abused": {Hostname: "abused", Ip: "127.0.0.1", Token: "abusedtoken"},
	})
	svc := newDDNSService(&config.Config{BlockedHostnames: map[string]bool{"abused": true, "phishing": true}}, store)

	avail, _, err := svc.IsHostnameAvailable("phishing")
	assert.NoError(t, err)
	assert.False(t, avail)

	_, err = svc.RegisterHost("phishing")
	assert.Equal(t, errHostnameNotAvailable, err)

	_, err = svc.UpdateHostIP("abused", "abusedtoken", "1.2.3.4")
	assert.Equal(t, errHostnameBlocked, err)
}

func TestDDNSService_HostnamesIgnoreCase(t *testing.T) {
	store := hostfake.New(map[string]*host.Host{
		"taken": {Hostname: "taken", Ip: "1.1.1.1", Token: "tok"},
	})
	svc := newDDNSService(&config.Config{}, store)

	avail, _, err := svc.IsHostnameAvailable("TAKEN")
	assert.NoError(t, err)
	assert.False(t, avail)

	registered, err := svc.RegisterHost("NewHost")
	assert.NoError(t, err)
	assert.Equal(t, "newhost", registered.Hostname)

	_, err = svc.UpdateHostIP("TAKEN", "tok", "1.2.3.4")
	assert.NoError(t, err)
}

func TestDDNSService_UpdateHostIP_SetHostError(t *testing.T) {
	mockStore := hostfake.New(map[string]*host.Host{
		"myhost": {Hostname: "myhost", Ip: "127.0.0.1", Token: "correcttoken"},
	})
	mockStore.SetErr = errors.New("database write failure")
	svc := newDDNSService(&config.Config{}, mockStore)

	host, err := svc.UpdateHostIP("myhost", "correcttoken", "1.2.3.4")
	assert.Error(t, err)
	assert.Equal(t, errCouldNotUpdateHost, err)
	assert.Nil(t, host)
}
