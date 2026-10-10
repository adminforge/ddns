package redis

import (
	"testing"

	"github.com/adminforge/ddns/internal/config"
	"github.com/stretchr/testify/assert"
)

func TestNewRedisStore(t *testing.T) {
	cfg := &config.Config{
		RedisHost:          ":6379",
		HostExpirationDays: 30,
	}
	store := New(cfg)
	assert.NotNil(t, store)
	assert.Equal(t, 30*24*60*60, store.expirationSeconds)
	assert.NoError(t, store.Close())
}
