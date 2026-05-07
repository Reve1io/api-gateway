package cache

import (
	"api-gateway/internal/config"
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *redis.Client
}

func NewRedisCache(cfg config.Config) *RedisCache {
	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.RedisServer,
	})

	return &RedisCache{client: rdb}
}

func (r *RedisCache) Get(key string, dest interface{}) (bool, error) {
	ctx := context.Background()

	val, err := r.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	err = json.Unmarshal([]byte(val), dest)
	return err == nil, err
}

func (r *RedisCache) Set(key string, value interface{}, ttl time.Duration) error {
	ctx := context.Background()

	b, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return r.client.Set(ctx, key, b, ttl).Err()
}
