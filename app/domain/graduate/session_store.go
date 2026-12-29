package graduate

import (
	"context"
	"fmt"
	"time"
	"wejh-go/app/utils/cache"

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

// RedisSessionStore 是基于通用 cache.StringStore 的 FunnelSessionStore 适配器。
type RedisSessionStore struct {
	store cache.StringStore
}

// NewRedisSessionStore 创建基于 Redis 的研究生会话缓存适配器。
func NewRedisSessionStore(client redis.Cmdable) *RedisSessionStore {
	return NewSessionStore(cache.NewRedisCache(client, DefaultSessionTTL))
}

// NewSessionStore 使用任意通用 cache.StringStore 创建研究生会话缓存适配器。
func NewSessionStore(store cache.StringStore) *RedisSessionStore {
	return &RedisSessionStore{store: store}
}

func (s *RedisSessionStore) Get(ctx context.Context, userID int) (string, error) {
	if s == nil || s.store == nil {
		return "", nil
	}
	return s.store.Get(ctx, SessionKey(userID))
}

func (s *RedisSessionStore) Set(ctx context.Context, userID int, sessionID string, ttl time.Duration) error {
	if s == nil || s.store == nil {
		return nil
	}
	if ttl <= 0 {
		ttl = DefaultSessionTTL
	}
	return s.store.Set(ctx, SessionKey(userID), sessionID, ttl)
}

func (s *RedisSessionStore) Delete(ctx context.Context, userID int) error {
	if s == nil || s.store == nil {
		return nil
	}
	return s.store.Delete(ctx, SessionKey(userID))
}
