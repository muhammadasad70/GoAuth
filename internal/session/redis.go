package session

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrSessionNotFound = errors.New("session not found")

type RedisStore struct {
	client *redis.Client
}

func NewRedisStore(client *redis.Client) *RedisStore {
	return &RedisStore{
		client: client,
	}
}
func sessionKey(sessionID string) string {
	return "session:" + sessionID
}
func (s *RedisStore) CreateSession(ctx context.Context, userID int64, sessionID string, ttl time.Duration) error {
	if ttl <= 0 || sessionID == "" {
		return errors.New("invalid session ID or ttl")
	}
	err := s.client.Set(ctx, sessionKey(sessionID), userID, ttl).Err()
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	return nil

}

func (s *RedisStore) GetSession(ctx context.Context, sessionID string) (int64, error) {
	value, err := s.client.Get(ctx, sessionKey(sessionID)).Result()
	if errors.Is(err, redis.Nil) {
		return 0, ErrSessionNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("get session:%w", err)
	}
	userID, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid session user ID:%w", err)
	}
	return userID, nil
}

func (s *RedisStore) DeleteSession(ctx context.Context, sessionID string) error {
	err := s.client.Del(ctx, sessionKey(sessionID)).Err()
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}
