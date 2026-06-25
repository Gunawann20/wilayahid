package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Dataset  DatasetConfig  `mapstructure:"dataset"`
	Database DatabaseConfig `mapstructure:"database"`
	Log      LogConfig      `mapstructure:"log"`
	API      APIConfig      `mapstructure:"api"`
	Cache    CacheConfig    `mapstructure:"cache"`
}

type DatasetConfig struct {
	Path string `mapstructure:"path"`
}

type DatabaseConfig struct {
	DSN string `mapstructure:"dsn"`
}

type LogConfig struct {
	Level string `mapstructure:"level"`
}

type APIConfig struct {
	Host      string `mapstructure:"host"`
	Port      int    `mapstructure:"port"`
	Driver    string `mapstructure:"driver"`
	RateLimit int    `mapstructure:"rate_limit"`
}

type CacheConfig struct {
	Type       string           `mapstructure:"type"`
	TTLSeconds int              `mapstructure:"ttl_seconds"`
	Redis      CacheRedisConfig `mapstructure:"redis"`
	File       CacheFileConfig  `mapstructure:"file"`
}

type CacheRedisConfig struct {
	Addr string `mapstructure:"addr"`
}

type CacheFileConfig struct {
	Path string `mapstructure:"path"`
}

func Load(configPath string) (*Config, error) {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath("configs")
	v.AddConfigPath(".")

	v.SetDefault("dataset.path", "data/datasets")
	v.SetDefault("database.dsn", "postgres://wilayahid:wilayahid@localhost:5432/wilayahid?sslmode=disable")
	v.SetDefault("log.level", "info")
	v.SetDefault("api.host", "0.0.0.0")
	v.SetDefault("api.port", 3000)
	v.SetDefault("api.driver", "json")
	v.SetDefault("api.rate_limit", 100)
	v.SetDefault("cache.type", "null")
	v.SetDefault("cache.ttl_seconds", 300)
	v.SetDefault("cache.redis.addr", "localhost:6379")
	v.SetDefault("cache.file.path", ".cache/wilayah")

	v.SetEnvPrefix("WILAYAHID")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if configPath != "" {
		v.SetConfigFile(configPath)
	}

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok && configPath != "" {
			return nil, fmt.Errorf("read config: %w", err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	return &cfg, nil
}

func (c *Config) DatasetPath() string {
	if c.Dataset.Path == "" {
		return "data/datasets"
	}
	return c.Dataset.Path
}

func (c *Config) APIAddress() string {
	host := c.API.Host
	if host == "" {
		host = "0.0.0.0"
	}
	port := c.API.Port
	if port == 0 {
		port = 3000
	}
	return fmt.Sprintf("%s:%d", host, port)
}
