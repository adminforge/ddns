package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// getFreePort asks the kernel for a free open port
func getFreePort(t *testing.T) string {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer l.Close()
	return l.Addr().String()
}

func TestMain_StartupAndLifecycle(t *testing.T) {
	if os.Getenv("BE_DDNS_SERVER") == "1" {
		os.Args = []string{
			"ddns",
			"--listen-frontend=" + os.Getenv("TEST_FRONTEND_ADDR"),
			"--listen-backend=" + os.Getenv("TEST_BACKEND_ADDR"),
		}
		main()
		return
	}

	mr := miniredis.RunT(t)
	defer mr.Close()

	frontendAddr := getFreePort(t)
	backendAddr := getFreePort(t)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=TestMain_StartupAndLifecycle")
	cmd.Env = append(os.Environ(),
		"BE_DDNS_SERVER=1",
		"DDNS_DOMAIN=example.org",
		"DDNS_SOA_DOMAIN=dns.example.org",
		"DDNS_REDIS_HOST="+mr.Addr(),
		"DDNS_EXPIRATION_DAYS=30",
		"DDNS_TTL=300",
		"TEST_FRONTEND_ADDR="+frontendAddr,
		"TEST_BACKEND_ADDR="+backendAddr,
	)

	err := cmd.Start()
	require.NoError(t, err)

	defer func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
	}()

	// Wait for servers to become healthy and accept connections
	frontendURL := "http://" + frontendAddr + "/"
	backendURL := "http://" + backendAddr + "/dnsapi/getAllDomains"

	client := &http.Client{Timeout: 500 * time.Millisecond}

	var frontendOK, backendOK bool
	for i := 0; i < 50; i++ {
		time.Sleep(100 * time.Millisecond)

		if !frontendOK {
			resp, err := client.Get(frontendURL)
			if err == nil {
				resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					frontendOK = true
				}
			}
		}

		if !backendOK {
			resp, err := client.Get(backendURL)
			if err == nil {
				resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					backendOK = true
				}
			}
		}

		if frontendOK && backendOK {
			break
		}
	}

	assert.True(t, frontendOK, "frontend HTTP server should be responsive")
	assert.True(t, backendOK, "backend HTTP server should be responsive")
}

func TestMain_InvalidBindAddress(t *testing.T) {
	if os.Getenv("BE_DDNS_FAIL_SERVER") == "1" {
		os.Args = []string{
			"ddns",
			"--listen-frontend=999.999.999.999:9999",
			"--listen-backend=999.999.999.999:9998",
		}
		main()
		return
	}

	mr := miniredis.RunT(t)
	defer mr.Close()

	cmd := exec.Command(os.Args[0], "-test.run=TestMain_InvalidBindAddress")
	cmd.Env = append(os.Environ(),
		"BE_DDNS_FAIL_SERVER=1",
		"DDNS_DOMAIN=example.org",
		"DDNS_SOA_DOMAIN=dns.example.org",
		"DDNS_REDIS_HOST="+mr.Addr(),
	)

	err := cmd.Run()
	// Should fail and exit non-zero
	if e, ok := err.(*exec.ExitError); ok && !e.Success() {
		return
	}
	t.Fatalf("expected command to fail with bind error, but got err: %v", err)
}
