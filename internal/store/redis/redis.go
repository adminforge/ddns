package redis

import (
	"errors"
	"time"

	"github.com/adminforge/ddns/internal/config"
	"github.com/adminforge/ddns/internal/model"
	redigo "github.com/gomodule/redigo/redis"
)

type RedisStore struct {
	expirationSeconds int
	pool              *redigo.Pool
}

func New(cfg *config.Config) *RedisStore {
	return &RedisStore{
		expirationSeconds: cfg.HostExpirationDays * 24 * 60 * 60,
		pool: &redigo.Pool{
			MaxIdle:     3,
			IdleTimeout: 240 * time.Second,

			Dial: func() (redigo.Conn, error) {
				c, err := redigo.Dial("tcp", cfg.RedisHost)
				if err != nil {
					return nil, err
				}
				return c, err
			},

			TestOnBorrow: func(c redigo.Conn, t time.Time) error {
				_, err := c.Do("PING")
				return err
			},
		},
	}
}

func (r *RedisStore) Close() error {
	return r.pool.Close()
}

func (r *RedisStore) GetHost(name string) (*model.Host, error) {
	conn := r.pool.Get()
	defer conn.Close()

	host := model.Host{Hostname: name}

	var err error
	var data []interface{}

	if data, err = redigo.Values(conn.Do("HGETALL", host.Hostname)); err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return nil, errors.New("Host does not exist")
	}

	if err = redigo.ScanStruct(data, &host); err != nil {
		return nil, err
	}

	return &host, nil
}

func (r *RedisStore) SetHost(host *model.Host) error {
	conn := r.pool.Get()
	defer conn.Close()

	var err error

	if _, err = conn.Do("HMSET", redigo.Args{}.Add(host.Hostname).AddFlat(host)...); err != nil {
		return err
	}

	if _, err = conn.Do("EXPIRE", host.Hostname, r.expirationSeconds); err != nil {
		return err
	}

	return nil
}
