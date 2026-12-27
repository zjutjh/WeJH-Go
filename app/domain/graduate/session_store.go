package graduate

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

const (
	// DefaultSessionTTL 比 Funnel 5 分钟会话有效期提前 30 秒过期，避免临界点失效。
	DefaultSessionTTL = 4*time.Minute + 30*time.Second
	// SessionKeyPrefix 为研究生 Funnel 会话缓存键前缀。
	SessionKeyPrefix = "grad:funnel_session:"
)

// FunnelSessionStore 抽象研究生 Funnel sessionId 的缓存读写。
type FunnelSessionStore interface {
	Get(ctx context.Context, userID int) (string, error)
	Set(ctx context.Context, userID int, sessionID string, ttl time.Duration) error
	Delete(ctx context.Context, userID int) error
}

// SessionKey 返回指定用户在缓存中的 Funnel 会话键名。
func SessionKey(userID int) string {
	return fmt.Sprintf("%s%d", SessionKeyPrefix, userID)
}

// RedisSessionStore 是基于 go-redis/v8 的 FunnelSessionStore 适配器。
type RedisSessionStore struct {
	client redis.Cmdable
}

// NewRedisSessionStore 创建 Redis 会话存储适配器。
func NewRedisSessionStore(client redis.Cmdable) *RedisSessionStore {
	return &RedisSessionStore{client: client}
}

func (s *RedisSessionStore) Get(ctx context.Context, userID int) (string, error) {
	if s == nil || s.client == nil {
		return "", nil
	}
	val, err := s.client.Get(ctx, SessionKey(userID)).Result()
	if errors.Is(err, redis.Nil) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return val, nil
}

func (s *RedisSessionStore) Set(ctx context.Context, userID int, sessionID string, ttl time.Duration) error {
	if s == nil || s.client == nil {
		return nil
	}
	if ttl <= 0 {
		ttl = DefaultSessionTTL
	}
	return s.client.Set(ctx, SessionKey(userID), sessionID, ttl).Err()
}

func (s *RedisSessionStore) Delete(ctx context.Context, userID int) error {
	if s == nil || s.client == nil {
		return nil
	}
	return s.client.Del(ctx, SessionKey(userID)).Err()
}
