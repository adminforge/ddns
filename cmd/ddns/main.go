package main

import (
	"log"

	"github.com/adminforge/ddns/internal/config"
	"github.com/adminforge/ddns/internal/controller"
	"github.com/adminforge/ddns/internal/service"
	"github.com/adminforge/ddns/internal/store/redis"
	"github.com/adminforge/ddns/internal/view"
	"golang.org/x/sync/errgroup"
)

var serviceConfig = &config.Config{}

func init() {
	serviceConfig.Initialize()
}

func main() {
	serviceConfig.Validate()

	redisStore := redis.New(serviceConfig)
	defer redisStore.Close()

	tmpl, err := view.BuildTemplate()
	if err != nil {
		log.Fatalf("Failed to parse templates: %v", err)
	}

	ddnsService := service.NewDDNSService(redisStore)
	lookupService := service.NewLookupService(serviceConfig, redisStore)

	ddnsCtrl := controller.NewDDNSController(serviceConfig, ddnsService)
	pdnsCtrl := controller.NewPDNSController(serviceConfig, lookupService)

	frontendRouter := controller.SetupFrontendRouter(serviceConfig, ddnsCtrl, tmpl)
	backendRouter := controller.SetupBackendRouter(serviceConfig, pdnsCtrl)

	var group errgroup.Group

	group.Go(func() error {
		return backendRouter.Run(serviceConfig.ListenBackend)
	})

	group.Go(func() error {
		return frontendRouter.Run(serviceConfig.ListenFrontend)
	})

	if err := group.Wait(); err != nil {
		log.Fatal(err)
	}
}
