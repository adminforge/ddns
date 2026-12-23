// Package e2e runs the tests against the built images and infra (ddns, PowerDNS, valkey).
package e2e

import (
	"context"
	"fmt"
	"os"
	"testing"
)

var env environment

func TestMain(m *testing.M) {
	if os.Getenv("DDNS_E2E") == "" {
		fmt.Println("skipping e2e tests: set DDNS_E2E=1 (needs Docker)")
		os.Exit(0)
	}

	env = newEnvironment()
	defer env.terminate(context.Background())

	m.Run()
}
