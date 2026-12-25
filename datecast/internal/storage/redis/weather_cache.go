
package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

func (s *Storage) GetWeather(ctx context.Context, key string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()

	data, err := s.client.Get(ctx, "weather:v1:"+key).Bytes()
	if err == redis.Nil {
		return nil, nil
	}

	return data, err
}

func (s *Storage) SetWeather(ctx context.Context, key string, data []byte, ttl time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()

	return s.client.Set(ctx, "weather:v1:"+key, data, ttl).Err()
}
