
package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Storage struct {
	client *redis.Client
}

func New(dbAddr, dbPassword, dbUser string, dbName, dbMaxRetries, dbDialTimeout, dbTimeout, dbProtocol int) (*Storage, error) {
	const op = "redis.storage.New"

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	client := redis.NewClient(&redis.Options{
		ContextTimeoutEnabled: true,
		Addr:                  dbAddr,
		Password:              dbPassword,
		Username:              dbUser,
		DB:                    dbName,
		MaxRetries:            dbMaxRetries,
		DialTimeout:           time.Duration(dbDialTimeout) * time.Second,
		ReadTimeout:           time.Duration(dbTimeout) * time.Second,
		WriteTimeout:          time.Duration(dbTimeout) * time.Second,
		Protocol:              dbProtocol,
	})

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("%s, %w", op, err)
	}

	return &Storage{client: client}, nil
}

func (s *Storage) GetClient() *redis.Client {
	return s.client
}

func (s *Storage) Close() error {
	const op = "redis.storage.Close"

	if s.client == nil {
		return nil
	}

	if err := s.client.Close(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Storage) Ping(ctx context.Context) error {
	return s.client.Ping(ctx).Err()
}
