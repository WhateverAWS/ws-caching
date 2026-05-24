package redis

import (
	"time"
	"ws-caching/internal/infra/env"

	"github.com/gofiber/storage/redis"
)

type IRedis interface {
	Get(key string) ([]byte, error)
	Set(key string, val []byte, exp time.Duration) error
	Delete(key string) error
	Reset() error
	Close() error
}

type Redis struct {
	storage *redis.Storage
}

func New(env *env.Env) IRedis {
	return &Redis{
		storage: redis.New(redis.Config{
			Host:     env.CacheHost,
			Port:     env.CachePort,
			Password: env.CachePassword,
		}),
	}	
}

func (r *Redis) Get(key string) ([]byte, error) {
	val, err := r.storage.Get(key)
	if err != nil {
		return nil, err
	}

	return val, err
}

func (r *Redis) Set(key string, val []byte, exp time.Duration) error {
	return r.storage.Set(key, val, exp)
}

func (r *Redis) Delete(key string) error {
	return r.storage.Delete(key)
}

func (r *Redis) Reset() error {
	return r.storage.Reset()
}

func (r *Redis) Close() error {
	return r.storage.Close()
}