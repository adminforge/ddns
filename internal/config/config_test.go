package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseEnvConfig(t *testing.T) {
	os.Setenv("DDNS_DOMAIN", "example.com")
	os.Setenv("DDNS_SOA_DOMAIN", "ns.example.com")
	os.Setenv("DDNS_REDIS_HOST", "localhost:6379")
	os.Setenv("DDNS_EXPIRATION_DAYS", "60")
	os.Setenv("DDNS_TTL", "600")
	defer func() {
		os.Unsetenv("DDNS_DOMAIN")
		os.Unsetenv("DDNS_SOA_DOMAIN")
		os.Unsetenv("DDNS_REDIS_HOST")
		os.Unsetenv("DDNS_EXPIRATION_DAYS")
		os.Unsetenv("DDNS_TTL")
	}()

	cfg := &Config{}
	parseEnvConfig(cfg)

	assert.Equal(t, "example.com", cfg.Domain)
	assert.Equal(t, "ns.example.com", cfg.SOAFqdn)
	assert.Equal(t, "localhost:6379", cfg.RedisHost)
	assert.Equal(t, 60, cfg.HostExpirationDays)
	assert.Equal(t, 600, cfg.RecordTTL)
}

func TestParseEnvConfig_InvalidExpiration(t *testing.T) {
	os.Setenv("DDNS_EXPIRATION_DAYS", "invalid")
	defer os.Unsetenv("DDNS_EXPIRATION_DAYS")

	cfg := &Config{}
	assert.Panics(t, func() {
		parseEnvConfig(cfg)
	})
}

func TestParseEnvConfig_InvalidTTL(t *testing.T) {
	os.Setenv("DDNS_TTL", "invalid")
	defer os.Unsetenv("DDNS_TTL")

	cfg := &Config{}
	assert.Panics(t, func() {
		parseEnvConfig(cfg)
	})
}

func TestValidate_FormatDomain(t *testing.T) {
	cfg := &Config{
		Domain:  "example.org",
		SOAFqdn: "dns.example.org",
	}
	cfg.Validate()
	assert.Equal(t, ".example.org", cfg.Domain)
}
