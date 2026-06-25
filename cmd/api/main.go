package main

import (
	"log"

	"wilayahid/internal/api"
	"wilayahid/internal/config"
)

func main() {
	cfg, err := config.Load("")
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	service, err := api.NewService(cfg)
	if err != nil {
		log.Fatalf("init service: %v", err)
	}

	app := api.NewRouter(cfg, service)
	addr := cfg.APIAddress()
	log.Printf("WilayahID API listening on %s (driver=%s, cache=%s)", addr, cfg.API.Driver, cfg.Cache.Type)
	log.Fatal(app.Listen(addr))
}
