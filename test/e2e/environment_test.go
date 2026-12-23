package e2e

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"time"

	"github.com/miekg/dns"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/network"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	domain    = "d.example.net"
	soaDomain = "ddns.example.net"

	ddnsImage     = "ddns-e2e:latest"
	powerdnsImage = "ddns-e2e-powerdns:latest"
)

type environment struct {
	frontendURL string
	dnsAddr     string

	network    *testcontainers.DockerNetwork
	containers []testcontainers.Container
}

// newEnvironment starts valkey, ddns and PowerDNS on a network.
// Setup errors panic.
func newEnvironment() environment {
	ctx := context.TODO()

	// testcontainers with legacy builder fails due to optional COPY globs, using buildkit:
	mustBuild(ddnsImage, "../../docker/ddns/Dockerfile", "../..")
	mustBuild(powerdnsImage, "../../docker/powerdns/Dockerfile", "../../docker/powerdns")

	nw, err := network.New(ctx)
	if err != nil {
		panic(fmt.Errorf("creating network: %w", err))
	}

	valkey := mustRun(ctx, "valkey/valkey:7-alpine",
		network.WithNetwork([]string{"redis"}, nw),
		testcontainers.WithWaitStrategy(wait.ForLog("Ready to accept connections")),
	)

	ddns := mustRun(ctx, ddnsImage,
		testcontainers.WithEnv(map[string]string{
			"DDNS_DOMAIN":     domain,
			"DDNS_SOA_DOMAIN": soaDomain,
			"DDNS_REDIS_HOST": "redis:6379",
		}),
		testcontainers.WithExposedPorts("8080/tcp", "8053/tcp"),
		network.WithNetwork([]string{"ddns"}, nw),
		testcontainers.WithWaitStrategy(
			wait.ForHTTP("/").WithPort("8080/tcp"),
			wait.ForHTTP("/dnsapi/getAllDomains").WithPort("8053/tcp"),
		),
	)

	// PowerDNS loads its zone cache from ddns once at startup, so it must start after ddns is ready.
	powerdns := mustRun(ctx, powerdnsImage,
		testcontainers.WithEnv(map[string]string{"PDNS_REMOTE_HTTP_HOST": "ddns:8053"}),
		testcontainers.WithExposedPorts("53/udp"),
		network.WithNetwork([]string{"powerdns"}, nw),
		testcontainers.WithWaitStrategy(zoneAnswers{}),
	)

	return environment{
		frontendURL: mustEndpoint(ctx, ddns, "8080/tcp", "http"),
		dnsAddr:     mustEndpoint(ctx, powerdns, "53/udp", ""),
		network:     nw,
		containers:  []testcontainers.Container{powerdns, ddns, valkey},
	}
}

func (e environment) terminate(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	for _, c := range e.containers {
		if err := c.Terminate(ctx); err != nil {
			log.Printf("terminating container: %v", err)
		}
	}
	if err := e.network.Remove(ctx); err != nil {
		log.Printf("removing network: %v", err)
	}
}

// mustBuild uses the docker CLI and buildkit to produce the image or panic on error.
func mustBuild(tag, dockerfile, buildContext string) {
	log.Printf("building %s", tag)
	cmd := exec.Command("docker", "build", "--file", dockerfile, "--tag", tag, buildContext)
	cmd.Env = append(os.Environ(), "DOCKER_BUILDKIT=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		panic(fmt.Errorf("docker build %s: %w\n%s", tag, err, out))
	}
}

func mustRun(ctx context.Context, image string, opts ...testcontainers.ContainerCustomizer) *testcontainers.DockerContainer {
	c, err := testcontainers.Run(ctx, image, opts...)
	if err != nil {
		panic(err)
	}
	return c
}

func mustEndpoint(ctx context.Context, c *testcontainers.DockerContainer, port, proto string) string {
	endpoint, err := c.PortEndpoint(ctx, port, proto)
	if err != nil {
		panic(err)
	}
	return endpoint
}

// zoneAnswers waits until PowerDNS answers the apex SOA.
// Tests never query the apex so polling here can't affect them.
type zoneAnswers struct{}

func (zoneAnswers) WaitUntilReady(ctx context.Context, target wait.StrategyTarget) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()

	host, err := target.Host(ctx)
	if err != nil {
		return fmt.Errorf("dns host: %w", err)
	}
	port, err := target.MappedPort(ctx, "53/udp")
	if err != nil {
		return fmt.Errorf("dns port: %w", err)
	}
	addr := net.JoinHostPort(host, port.Port())

	m := new(dns.Msg)
	m.SetQuestion(dns.Fqdn(domain), dns.TypeSOA)
	for {
		resp, err := dns.ExchangeContext(ctx, m, addr)
		if err == nil && resp.Rcode == dns.RcodeSuccess {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("no SOA for %s from PowerDNS: last answer %v, error %v", domain, resp, err)
		case <-time.After(500 * time.Millisecond):
		}
	}
}
