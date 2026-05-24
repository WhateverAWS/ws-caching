package env

import (
	"os"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Env struct {
	AppEnv  string `env:"APP_ENV"`
	AppHost string `env:"APP_HOST"`
	AppPort int    `env:"APP_PORT"`

	DBHost     string `env:"DB_HOST"`
	DBPort     int    `env:"DB_PORT"`
	DBUsername string `env:"DB_USER"`
	DBPassword string `env:"DB_PASSWORD"`
	DBName     string `env:"DB_NAME"`

	CacheHost     string        `env:"CACHE_HOST"`
	CachePort     int           `env:"CACHE_PORT"`
	CachePassword string        `env:"CACHE_PASSWORD"`
	CacheTTL      time.Duration `env:"CACHE_TTL"`
}

func Load() (*Env, error) {
	status, exists := os.LookupEnv("APP_ENV")
	if !exists || status == "development" {
		if err := godotenv.Load(); err != nil {
			return nil, err
		}
	}

	config := &Env{}
	if err := env.Parse(config); err != nil {
		return nil, err
	}

	return config, nil
}
