package memory

import (
	"testing"

	"github.com/adminforge/ddns/internal/model"
	"github.com/stretchr/testify/assert"
)

func TestMemoryStore(t *testing.T) {
	store := New()

	_, err := store.GetHost("nonexistent")
	assert.Error(t, err)

	host := &model.Host{
		Hostname: "test",
		Ip:       "1.2.3.4",
		Token:    "mytoken",
	}

	err = store.SetHost(host)
	assert.NoError(t, err)

	fetched, err := store.GetHost("test")
	assert.NoError(t, err)
	assert.Equal(t, host, fetched)
}

func TestNewWithHosts(t *testing.T) {
	initial := map[string]*model.Host{
		"h1": {Hostname: "h1", Ip: "1.1.1.1", Token: "t1"},
	}
	store := NewWithHosts(initial)

	fetched, err := store.GetHost("h1")
	assert.NoError(t, err)
	assert.Equal(t, "1.1.1.1", fetched.Ip)
}
