package api

import (
	"fmt"
	"strings"

	"wilayahid/internal/cache"
	"wilayahid/internal/config"
	"wilayahid/internal/drivers"
	databasedriver "wilayahid/internal/drivers/database"
	jsondriver "wilayahid/internal/drivers/json"
	"wilayahid/internal/services"
)

func NewService(cfg *config.Config) (*services.Service, error) {
	driver, err := newDriver(cfg)
	if err != nil {
		return nil, err
	}

	cacheInstance, err := cache.NewFromConfig(cfg)
	if err != nil {
		return nil, err
	}

	cached := cache.WrapDriver(driver, cacheInstance, cache.DefaultTTL(cfg))
	return services.New(cached), nil
}

func newDriver(cfg *config.Config) (drivers.Driver, error) {
	switch strings.ToLower(cfg.API.Driver) {
	case "postgres", "postgresql":
		return databasedriver.Open(cfg.Database.DSN)
	case "json", "":
		return jsondriver.New(cfg.DatasetPath())
	default:
		return nil, fmt.Errorf("unsupported api driver: %s", cfg.API.Driver)
	}
}
