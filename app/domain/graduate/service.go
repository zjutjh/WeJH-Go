package graduate

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/sync/singleflight"
)

// GraduateService 编排研究生两步会话流程（缓存查询、singleflight 重登去重、414 自动重试 1 次）。
type GraduateService struct {
	client     FunnelClient
	store      FunnelSessionStore
	sessionTTL time.Duration
	sfGroup    singleflight.Group
}

// NewGraduateService 创建研究生领域服务。
func NewGraduateService(client FunnelClient, store FunnelSessionStore) *GraduateService {
	return &GraduateService{
		client:     client,
		store:      store,
		sessionTTL: DefaultSessionTTL,
	}
}

// Login 直接调用上游研究生登录接口，用于注册与换绑验密。
func (s *GraduateService) Login(ctx context.Context, username, password string) (*FunnelLoginData, error) {
	if s == nil || s.client == nil {
		return nil, ErrServiceUnavailable
	}
	return s.client.Login(ctx, username, password)
}

// CacheSession 将已获取的 Funnel sessionId 写入缓存（如注册或换绑后预热）。
func (s *GraduateService) CacheSession(ctx context.Context, userID int, sessionID string) error {
	if s == nil || s.store == nil || userID <= 0 || strings.TrimSpace(sessionID) == "" {
		return nil
	}
	return s.store.Set(ctx, userID, sessionID, s.sessionTTL)
}

// InvalidateSession 主动清除指定用户的缓存会话。
func (s *GraduateService) InvalidateSession(ctx context.Context, userID int) error {
	if s == nil || s.store == nil || userID <= 0 {
		return nil
	}
	return s.store.Delete(ctx, userID)
}

// GetTable 查询研究生课表并返回标准化 DTO。
func (s *GraduateService) GetTable(ctx context.Context, userID int, username, password, termID string) (*TableDTO, error) {
	resolvedTermID, err := ResolveTermID(termID, "", "")
	if err != nil {
		return nil, err
	}
	raw, err := executeWithSession(ctx, s, userID, username, password, func(sessionID string) (*FunnelTableData, error) {
		return s.client.GetTable(ctx, sessionID, resolvedTermID)
	})
	if err != nil {
		return nil, err
	}
	return ConvertTableDTO(raw), nil
}

// GetScore 查询研究生成绩并返回标准化 DTO（termIDs 为空串时查全部学期）。
func (s *GraduateService) GetScore(ctx context.Context, userID int, username, password, termIDs string) (*ScoreListDTO, error) {
	normalizedTermIDs, err := ValidateTermIDs(termIDs)
	if err != nil {
		return nil, err
	}
	raw, err := executeWithSession(ctx, s, userID, username, password, func(sessionID string) ([]FunnelScoreItem, error) {
		return s.client.GetScore(ctx, sessionID, normalizedTermIDs)
	})
	if err != nil {
		return nil, err
	}
	return ConvertScoreListDTO(raw), nil
}

// GetExam 查询研究生考试安排并返回标准化 DTO。
func (s *GraduateService) GetExam(ctx context.Context, userID int, username, password, termID string) (*ExamListDTO, error) {
	resolvedTermID, err := ResolveTermID(termID, "", "")
	if err != nil {
		return nil, err
	}
	raw, err := executeWithSession(ctx, s, userID, username, password, func(sessionID string) ([]FunnelExamItem, error) {
		return s.client.GetExam(ctx, sessionID, resolvedTermID)
	})
	if err != nil {
		return nil, err
	}
	return ConvertExamListDTO(resolvedTermID, raw), nil
}

func (s *GraduateService) getCachedSession(ctx context.Context, userID int) string {
	if s.store == nil || userID <= 0 {
		return ""
	}
	sid, err := s.store.Get(ctx, userID)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(sid)
}

func (s *GraduateService) deleteCachedSession(ctx context.Context, userID int) {
	if s.store == nil || userID <= 0 {
		return
	}
	_ = s.store.Delete(ctx, userID)
}

func (s *GraduateService) deleteCachedSessionIfMatch(ctx context.Context, userID int, expectedSID string) {
	if s.store == nil || userID <= 0 || expectedSID == "" {
		return
	}
	if current := s.getCachedSession(ctx, userID); current == expectedSID {
		_ = s.store.Delete(ctx, userID)
	}
}

func (s *GraduateService) loginAndCache(ctx context.Context, userID int, username, password, failedSessionID string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("%w: %w", ErrServiceUnavailable, err)
	}

	key := fmt.Sprintf("login:%d", userID)
	ch := s.sfGroup.DoChan(key, func() (any, error) {
		// 使用独立超时的上下文，避免单个调用方取消导致同用户并发合并的登录一并中断。
		loginCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), DefaultHTTPTimeout)
		defer cancel()

		// 重读一次缓存：若同用户并发请求已刷新出不同于 failedSessionID 的新会话，直接复用，避免重复登录或误删新会话。
		if cached := s.getCachedSession(loginCtx, userID); cached != "" && cached != failedSessionID {
			return cached, nil
		}

		data, err := s.client.Login(loginCtx, username, password)
		if err != nil {
			if errors.Is(err, ErrWrongPassword) || errors.Is(err, ErrOAuthNotUpdate) {
				s.deleteCachedSession(loginCtx, userID)
			}
			return "", err
		}
		if s.store != nil && userID > 0 {
			_ = s.store.Set(loginCtx, userID, data.SessionID, s.sessionTTL)
		}
		return data.SessionID, nil
	})

	select {
	case <-ctx.Done():
		return "", fmt.Errorf("%w: %w", ErrServiceUnavailable, ctx.Err())
	case res := <-ch:
		if res.Err != nil {
			return "", res.Err
		}
		sid, _ := res.Val.(string)
		return sid, nil
	}
}

func executeWithSession[T any](
	ctx context.Context,
	s *GraduateService,
	userID int,
	username, password string,
	fn func(sessionID string) (T, error),
) (T, error) {
	var zero T
	if s == nil || s.client == nil {
		return zero, ErrServiceUnavailable
	}
	if userID <= 0 || strings.TrimSpace(username) == "" || password == "" {
		return zero, ErrInvalidParam
	}

	sessionID := s.getCachedSession(ctx, userID)
	if sessionID == "" {
		var err error
		sessionID, err = s.loginAndCache(ctx, userID, username, password, "")
		if err != nil {
			return zero, err
		}
	}

	res, err := fn(sessionID)
	if err == nil {
		return res, nil
	}

	if errors.Is(err, ErrWrongPassword) || errors.Is(err, ErrOAuthNotUpdate) {
		s.deleteCachedSession(ctx, userID)
		return zero, err
	}

	if errors.Is(err, ErrSessionExpired) {
		// 不直接盲删缓存，将失效的 sessionID 交给 loginAndCache：
		// 若已有并发请求刷新出新会话则直接复用，否则重登并覆盖写入新会话。
		newSessionID, loginErr := s.loginAndCache(ctx, userID, username, password, sessionID)
		if loginErr != nil {
			if !errors.Is(loginErr, ErrWrongPassword) && !errors.Is(loginErr, ErrOAuthNotUpdate) {
				s.deleteCachedSessionIfMatch(ctx, userID, sessionID)
			}
			return zero, loginErr
		}
		res, err = fn(newSessionID)
		if err != nil {
			if errors.Is(err, ErrWrongPassword) || errors.Is(err, ErrOAuthNotUpdate) {
				s.deleteCachedSession(ctx, userID)
			} else if errors.Is(err, ErrSessionExpired) {
				s.deleteCachedSessionIfMatch(ctx, userID, newSessionID)
			}
			return zero, err
		}
		return res, nil
	}

	return zero, err
}
