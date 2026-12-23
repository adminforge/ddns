// Command ddns serves the frontend and the PowerDNS remote backend on two listeners sharing the valkey store.
package main

import (
	"log"
	"net/http"

	"github.com/adminforge/ddns/internal/config"
	"github.com/adminforge/ddns/internal/dnsbackend"
	"github.com/adminforge/ddns/internal/frontend"
	"github.com/adminforge/ddns/internal/redis"
	"golang.org/x/sync/errgroup"
)

var serviceConfig = &config.Config{}

func main() {
	serviceConfig.Initialize()
	serviceConfig.Validate()

	redisStore := redis.New(serviceConfig)
	defer redisStore.Close()

	frontendHandler, err := frontend.NewHandler(serviceConfig, redisStore)
	if err != nil {
		log.Fatalf("Failed to set up the frontend: %v", err)
	}
	backendHandler := dnsbackend.NewHandler(serviceConfig, redisStore)

	var group errgroup.Group

	group.Go(func() error {
		return http.ListenAndServe(serviceConfig.ListenBackend, backendHandler)
	})

	group.Go(func() error {
		return http.ListenAndServe(serviceConfig.ListenFrontend, frontendHandler)
	})

	if err := group.Wait(); err != nil {
		log.Fatal(err)
	}
}
