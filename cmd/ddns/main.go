package main

import (
	"log"
	"net/http"

	"github.com/adminforge/ddns/internal/config"
	"github.com/adminforge/ddns/internal/controller"
	"github.com/adminforge/ddns/internal/dnsbackend"
	"github.com/adminforge/ddns/internal/redis"
	"github.com/adminforge/ddns/internal/service"
	"github.com/adminforge/ddns/internal/view"
	"golang.org/x/sync/errgroup"
)

var serviceConfig = &config.Config{}

func main() {
	serviceConfig.Initialize()
	serviceConfig.Validate()

	redisStore := redis.New(serviceConfig)
	defer redisStore.Close()

	tmpl, err := view.BuildTemplate()
	if err != nil {
		log.Fatalf("Failed to parse templates: %v", err)
	}

	ddnsService := service.NewDDNSService(serviceConfig, redisStore)

	ddnsCtrl := controller.NewDDNSController(serviceConfig, ddnsService)

	frontendRouter := controller.SetupFrontendRouter(serviceConfig, ddnsCtrl, tmpl)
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
