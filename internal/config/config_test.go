package config

import (
	"flag"
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInitialize(t *testing.T) {
	for _, key := range []string{"DDNS_DOMAIN", "DDNS_SOA_DOMAIN", "DDNS_REDIS_HOST", "DDNS_EXPIRATION_DAYS", "DDNS_TTL"} {
		if _, ok := os.LookupEnv(key); ok {
			t.Fatalf("%s is set and would override the flags under test; unset it", key)
		}
	}

	// Save and restore os.Args and flag.CommandLine
	oldArgs := os.Args
	oldCommandLine := flag.CommandLine
	defer func() {
		os.Args = oldArgs
		flag.CommandLine = oldCommandLine
	}()

	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	os.Args = []string{
		"ddns",
		"--domain=cli.example.org",
		"--soa_fqdn=dns.cli.example.org",
		"--listen-backend=:9053",
		"--listen-frontend=:9080",
		"--redis=127.0.0.1:6380",
		"--expiration-days=45",
		"--dns-ttl=120",
		"--verbose=true",
	}

	cfg := &Config{}
	cfg.Initialize()

	assert.Equal(t, "cli.example.org", cfg.Domain)
	assert.Equal(t, "dns.cli.example.org", cfg.SOAFqdn)
	assert.Equal(t, ":9053", cfg.ListenBackend)
	assert.Equal(t, ":9080", cfg.ListenFrontend)
	assert.Equal(t, "127.0.0.1:6380", cfg.RedisHost)
	assert.Equal(t, 45, cfg.HostExpirationDays)
	assert.Equal(t, 120, cfg.RecordTTL)
	assert.True(t, cfg.Verbose)
}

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
	// Domain without leading dot
	cfg1 := &Config{
		Domain:  "example.org",
		SOAFqdn: "dns.example.org",
	}
	cfg1.Validate()
	assert.Equal(t, ".example.org", cfg1.Domain)

	// Domain already with leading dot
	cfg2 := &Config{
		Domain:  ".example.org",
		SOAFqdn: "dns.example.org",
	}
	cfg2.Validate()
	assert.Equal(t, ".example.org", cfg2.Domain)
}

func TestValidate_MissingDomain(t *testing.T) {
	if os.Getenv("TEST_FATAL_MISSING_DOMAIN") == "1" {
		cfg := &Config{
			Domain:  "",
			SOAFqdn: "dns.example.org",
		}
		cfg.Validate()
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=TestValidate_MissingDomain")
	cmd.Env = append(os.Environ(), "TEST_FATAL_MISSING_DOMAIN=1")
	err := cmd.Run()
	if e, ok := err.(*exec.ExitError); ok && !e.Success() {
		return
	}
	t.Fatalf("process ran with err %v, want exit status 1", err)
}

func TestValidate_MissingSOAFqdn(t *testing.T) {
	if os.Getenv("TEST_FATAL_MISSING_SOA") == "1" {
		cfg := &Config{
			Domain:  "example.org",
			SOAFqdn: "",
		}
		cfg.Validate()
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=TestValidate_MissingSOAFqdn")
	cmd.Env = append(os.Environ(), "TEST_FATAL_MISSING_SOA=1")
	err := cmd.Run()
	if e, ok := err.(*exec.ExitError); ok && !e.Success() {
		return
	}
	t.Fatalf("process ran with err %v, want exit status 1", err)
}
