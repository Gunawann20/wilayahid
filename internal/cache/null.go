package cache

import (
	"context"
	"time"

	"wilayahid/internal/config"
)

type NullCache struct{}

func NewNull() *NullCache {
	return &NullCache{}
}

func (c *NullCache) Get(ctx context.Context, key string, dest any) (bool, error) {
	return false, nil
}

func (c *NullCache) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	return nil
}

func (c *NullCache) Delete(ctx context.Context, key string) error {
	return nil
}

func NewFromConfig(cfg *config.Config) (Cache, error) {
	switch cfg.Cache.Type {
	case "", "null":
		return NewNull(), nil
	case "file":
		return NewFile(cfg.Cache.File.Path)
	case "redis":
		return NewRedis(cfg.Cache.Redis.Addr)
	default:
		return NewNull(), nil
	}
}

func DefaultTTL(cfg *config.Config) time.Duration {
	if cfg.Cache.TTLSeconds > 0 {
		return time.Duration(cfg.Cache.TTLSeconds) * time.Second
	}
	return 5 * time.Minute
}
