package redis

import (
	"sync"
	"testing"
	"time"

	"github.com/adminforge/ddns/internal/config"
	"github.com/adminforge/ddns/internal/host"
	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestRedisStore_SetAndGetHost(t *testing.T) {
	s := miniredis.RunT(t)
	defer s.Close()

	cfg := &config.Config{
		RedisHost:          s.Addr(),
		HostExpirationDays: 10,
	}
	store := New(cfg)
	defer store.Close()

	host := &host.Host{
		Hostname: "testhost",
		Ip:       "192.168.1.100",
		Token:    "secret-token-123",
	}

	// SetHost
	err := store.SetHost(host)
	require.NoError(t, err)

	// Verify TTL set in Redis
	ttl := s.TTL("testhost")
	assert.Equal(t, 10*24*time.Hour, ttl)

	// GetHost existing
	retrieved, err := store.GetHost("testhost")
	require.NoError(t, err)
	assert.Equal(t, host.Hostname, retrieved.Hostname)
	assert.Equal(t, host.Ip, retrieved.Ip)
	assert.Equal(t, host.Token, retrieved.Token)
}

func TestRedisStore_GetHost_NotExist(t *testing.T) {
	s := miniredis.RunT(t)
	defer s.Close()

	cfg := &config.Config{
		RedisHost:          s.Addr(),
		HostExpirationDays: 1,
	}
	store := New(cfg)
	defer store.Close()

	retrieved, err := store.GetHost("nonexistent")
	assert.Error(t, err)
	assert.Equal(t, "Host does not exist", err.Error())
	assert.Nil(t, retrieved)
}

func TestRedisStore_ConnectionErrors(t *testing.T) {
	s := miniredis.RunT(t)

	cfg := &config.Config{
		RedisHost:          s.Addr(),
		HostExpirationDays: 1,
	}
	store := New(cfg)

	// Close miniredis immediately to force connection errors
	s.Close()

	host := &host.Host{
		Hostname: "failhost",
		Ip:       "1.1.1.1",
		Token:    "tok",
	}

	err := store.SetHost(host)
	assert.Error(t, err)

	_, err = store.GetHost("failhost")
	assert.Error(t, err)

	_ = store.Close()
}

func TestRedisStore_PoolTestOnBorrow(t *testing.T) {
	s := miniredis.RunT(t)
	defer s.Close()

	cfg := &config.Config{
		RedisHost:          s.Addr(),
		HostExpirationDays: 1,
	}
	store := New(cfg)
	defer store.Close()

	// Get a connection from pool to exercise Dial and TestOnBorrow
	conn := store.pool.Get()
	require.NoError(t, conn.Err())
	require.NoError(t, store.pool.TestOnBorrow(conn, time.Now()))
	_ = conn.Close()
}

func TestRedisStore_DialError(t *testing.T) {
	cfg := &config.Config{
		RedisHost:          "127.0.0.1:0", // Invalid/unbound port
		HostExpirationDays: 1,
	}
	store := New(cfg)
	defer store.Close()

	conn := store.pool.Get()
	defer conn.Close()

	_, err := conn.Do("PING")
	assert.Error(t, err)
}

func TestRedisStore_ConcurrentAccess(t *testing.T) {
	s := miniredis.RunT(t)
	defer s.Close()

	cfg := &config.Config{
		RedisHost:          s.Addr(),
		HostExpirationDays: 1,
	}
	store := New(cfg)
	defer store.Close()

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			h := &host.Host{
				Hostname: "concurrenthost",
				Ip:       "10.0.0.1",
				Token:    "token",
			}
			if !assert.NoError(t, store.SetHost(h)) {
				return
			}
			got, err := store.GetHost(h.Hostname)
			if assert.NoError(t, err) {
				assert.Equal(t, h, got)
			}
		}(i)
	}
	wg.Wait()
}
