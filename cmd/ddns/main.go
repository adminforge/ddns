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

	tmpl, err := frontend.BuildTemplate()
	if err != nil {
		log.Fatalf("Failed to parse templates: %v", err)
	}

	ddnsService := frontend.NewDDNSService(serviceConfig, redisStore)

	ddnsCtrl := frontend.NewDDNSController(serviceConfig, ddnsService)

	frontendRouter := frontend.SetupFrontendRouter(serviceConfig, ddnsCtrl, tmpl)
	backendHandler := dnsbackend.NewHandler(serviceConfig, redisStore)

	var group errgroup.Group

	group.Go(func() error {
		return http.ListenAndServe(serviceConfig.ListenBackend, backendHandler)
	})

	group.Go(func() error {
		return frontendRouter.Run(serviceConfig.ListenFrontend)
	})

	if err := group.Wait(); err != nil {
		log.Fatal(err)
	}
}
