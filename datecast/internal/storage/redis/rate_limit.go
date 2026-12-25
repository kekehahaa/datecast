
package redis

import (
	"context"
	"fmt"
	"kekehaha/urlshortener/internal/lib/errrors"
	"time"

	"github.com/redis/go-redis/v9"
)

const app_quota = 10

var rateLimitScript = redis.NewScript(`
	local key = KEYS[1]
    local limit = tonumber(ARGV[1])
    local expire = tonumber(ARGV[2])
    
    local count = redis.call('INCR', key)
    if count == 1 then
        redis.call('EXPIRE', key, expire)
    end
    
    if count > limit then
        return 0
    end
    return 1
`)

func (s *Storage) SaveNewXRateRemaining(ctx context.Context, alias, ipAddress string, limit int, expire time.Duration) error {
	const op = "redis.rate_limit.SaveNewXRateRemaining"

	ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()

	new_limit := app_quota

	ip_id := "rate_limit:" + ipAddress

	err := s.client.Get(ctx, ip_id).Err()
	if err != redis.Nil {
		new_limit = limit
	}

	err = s.client.Set(ctx, ip_id, new_limit, expire).Err()
	if err != nil {
		return fmt.Errorf("%s, %w", op, err)
	}

	return nil
}

func (s *Storage) GetXRateRemaining(ctx context.Context, ipAddress string) (int, error) {
	const op = "redis.rate_limit.GetXRateRemaining"

	ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()

	ip_id := "rate_limit:" + ipAddress

	xRateRemaining, err := s.client.Get(ctx, ip_id).Int()
	if err == redis.Nil {
		return 0, fmt.Errorf("%s, %w", op, errrors.ErrIPNotFound)
	} else if err != nil {
		return 0, fmt.Errorf("%s, %w", op, err)
	}

	return xRateRemaining, nil
}

func (s *Storage) CheckRateLimit(ctx context.Context, ipAddress string, limit int, expire time.Duration) (bool, error) {
	const op = "redis.rate_limit.CheckRateLimit"

	ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()

	ipID := "rate_limit:" + ipAddress

	result, err := rateLimitScript.Run(ctx, s.client, []string{ipID}, limit, int(expire.Seconds())).Int()
	if err != nil {
		return false, fmt.Errorf("%s, %w", op, err)
	}

	return result == 1, nil
}
