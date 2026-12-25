
package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func (s *Storage) SaveAccessTokenBlackList(ctx context.Context, token string, expTime time.Duration) error {
	const op = "redis.token_blacklist.SaveAccessTokenBlackList"

	ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()

	tokenKey := "accessToken:" + token

	err := s.client.Set(ctx, tokenKey, true, expTime*time.Second).Err()
	if err != nil {
		return fmt.Errorf("%s, %w", op, err)
	}

	return nil
}

func (s *Storage) IsAccessTokenBlackListed(ctx context.Context, token string) (bool, error) {
	const op = "redis.token_blacklist.IsAccessTokenBlackListed"

	ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()

	tokenKey := "accessToken:" + token

	_, err := s.client.Get(ctx, tokenKey).Result()
	if err == redis.Nil {
		return false, nil
	} else if err != nil {
		return false, fmt.Errorf("%s, %w", op, err)
	}

	return true, nil
}
