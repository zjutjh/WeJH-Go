package graduate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// DefaultHTTPTimeout 为调用上游 Funnel 研究生接口的默认请求超时。
	DefaultHTTPTimeout = 15 * time.Second
	// MaxResponseBodyBytes 限制上游响应体大小（4 MiB），防止异常响应耗尽内存。
	MaxResponseBodyBytes int64 = 4 << 20

	pathGraduateLogin = "/student/graduate/login"
	pathGraduateTable = "/student/graduate/table"
	pathGraduateScore = "/student/graduate/score"
	pathGraduateExam  = "/student/graduate/exam"
)

// FunnelClient 抽象上游 Funnel 研究生模块 HTTP 接口。
type FunnelClient interface {
	Login(ctx context.Context, username, password string) (*FunnelLoginData, error)
	GetTable(ctx context.Context, sessionID, termID string) (*FunnelTableData, error)
	GetScore(ctx context.Context, sessionID, termIDs string) ([]FunnelScoreItem, error)
	GetExam(ctx context.Context, sessionID, termID string) ([]FunnelExamItem, error)
}

// FunnelGraduateClient 基于 Go 标准库 net/http 实现的 Funnel 研究生接口客户端。
type FunnelGraduateClient struct {
	baseURL    string
	httpClient *http.Client
}

// ResolveFunnelBaseURL 优先选用 funnel.graduateHost，缺省回退至 funnel.host，并去除末尾斜杠。
func ResolveFunnelBaseURL(graduateHost, defaultHost string) string {
	host := strings.TrimSpace(graduateHost)
	if host == "" {
		host = strings.TrimSpace(defaultHost)
	}
	return strings.TrimRight(host, "/")
}

// NewFunnelGraduateClient 创建复用连接池的 Funnel 研究生接口客户端。
func NewFunnelGraduateClient(baseURL string, httpClient *http.Client) *FunnelGraduateClient {
	if httpClient == nil {
		var transport http.RoundTripper
		if dt, ok := http.DefaultTransport.(*http.Transport); ok {
			transport = dt.Clone()
		}
		httpClient = &http.Client{
			Timeout:   DefaultHTTPTimeout,
			Transport: transport,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
	}
	return &FunnelGraduateClient{
		baseURL:    strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		httpClient: httpClient,
	}
}

type funnelEnvelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Msg     string          `json:"msg"`
	Data    json.RawMessage `json:"data"`
}

func mapFunnelCode(code int) error {
	switch code {
	case 200:
		return nil
	case 412:
		return ErrWrongPassword
	case 414:
		return ErrSessionExpired
	case 416:
		return ErrOAuthNotUpdate
	case 417:
		return ErrServiceUnavailable
	case 400, 422:
		return ErrInvalidParam
	default:
		return fmt.Errorf("%w: unexpected funnel code %d", ErrServiceUnavailable, code)
	}
}

func (c *FunnelGraduateClient) postForm(ctx context.Context, path string, form url.Values, out any) error {
	if c == nil || c.baseURL == "" {
		return fmt.Errorf("%w: funnel base url is empty", ErrServiceUnavailable)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("%w: build request failed", ErrServiceUnavailable)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return fmt.Errorf("%w: request %s failed: %w", ErrServiceUnavailable, path, ctxErr)
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return fmt.Errorf("%w: request %s timed out", ErrServiceUnavailable, path)
		}
		return fmt.Errorf("%w: request %s failed", ErrServiceUnavailable, path)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, MaxResponseBodyBytes+1))
	if err != nil {
		return fmt.Errorf("%w: read response %s failed", ErrServiceUnavailable, path)
	}
	if int64(len(body)) > MaxResponseBodyBytes {
		return fmt.Errorf("%w: response %s exceeds max size", ErrServiceUnavailable, path)
	}

	// HTTP 5xx 一律视为上游不可用，不被响应体中的 JSON 业务码覆盖（防止误判 412/416 误清密码）。
	if resp.StatusCode >= http.StatusInternalServerError {
		return fmt.Errorf("%w: upstream http %d on %s", ErrServiceUnavailable, resp.StatusCode, path)
	}

	var env funnelEnvelope
	unmarshalErr := json.Unmarshal(body, &env)

	if resp.StatusCode == http.StatusOK {
		if unmarshalErr != nil {
			return fmt.Errorf("%w: decode response %s failed", ErrServiceUnavailable, path)
		}
		if env.Code == 0 {
			return fmt.Errorf("%w: missing response code on %s", ErrServiceUnavailable, path)
		}
		if mapped := mapFunnelCode(env.Code); mapped != nil {
			return mapped
		}
	} else {
		effectiveCode := resp.StatusCode
		if unmarshalErr == nil && env.Code != 0 && env.Code != 200 {
			effectiveCode = env.Code
		}
		if mapped := mapFunnelCode(effectiveCode); mapped != nil {
			return mapped
		}
		return fmt.Errorf("%w: unexpected http %d on %s", ErrServiceUnavailable, resp.StatusCode, path)
	}

	if out == nil {
		return nil
	}
	trimmedData := bytes.TrimSpace(env.Data)
	if len(trimmedData) == 0 || bytes.Equal(trimmedData, []byte("null")) {
		return fmt.Errorf("%w: missing response data on %s", ErrServiceUnavailable, path)
	}
	if err := json.Unmarshal(trimmedData, out); err != nil {
		return fmt.Errorf("%w: decode response data %s failed", ErrServiceUnavailable, path)
	}
	return nil
}

// Login 调用 POST /student/graduate/login 获取临时 sessionId 及学生基本信息。
func (c *FunnelGraduateClient) Login(ctx context.Context, username, password string) (*FunnelLoginData, error) {
	if strings.TrimSpace(username) == "" || password == "" {
		return nil, ErrInvalidParam
	}
	form := url.Values{}
	form.Set("username", username)
	form.Set("password", password)

	var data FunnelLoginData
	if err := c.postForm(ctx, pathGraduateLogin, form, &data); err != nil {
		return nil, err
	}
	if strings.TrimSpace(data.SessionID) == "" {
		return nil, fmt.Errorf("%w: empty sessionId returned", ErrServiceUnavailable)
	}
	return &data, nil
}

// GetTable 调用 POST /student/graduate/table 查询指定学期课表。
func (c *FunnelGraduateClient) GetTable(ctx context.Context, sessionID, termID string) (*FunnelTableData, error) {
	if strings.TrimSpace(sessionID) == "" || strings.TrimSpace(termID) == "" {
		return nil, ErrInvalidParam
	}
	form := url.Values{}
	form.Set("sessionId", sessionID)
	form.Set("termId", termID)

	var data FunnelTableData
	if err := c.postForm(ctx, pathGraduateTable, form, &data); err != nil {
		return nil, err
	}
	return &data, nil
}

// GetScore 调用 POST /student/graduate/score 查询成绩（termIDs 为空时查全部学期）。
func (c *FunnelGraduateClient) GetScore(ctx context.Context, sessionID, termIDs string) ([]FunnelScoreItem, error) {
	if strings.TrimSpace(sessionID) == "" {
		return nil, ErrInvalidParam
	}
	form := url.Values{}
	form.Set("sessionId", sessionID)
	if trimmed := strings.TrimSpace(termIDs); trimmed != "" {
		form.Set("termIds", trimmed)
	}

	var data []FunnelScoreItem
	if err := c.postForm(ctx, pathGraduateScore, form, &data); err != nil {
		return nil, err
	}
	if data == nil {
		return []FunnelScoreItem{}, nil
	}
	return data, nil
}

// GetExam 调用 POST /student/graduate/exam 查询指定学期考试安排。
func (c *FunnelGraduateClient) GetExam(ctx context.Context, sessionID, termID string) ([]FunnelExamItem, error) {
	if strings.TrimSpace(sessionID) == "" || strings.TrimSpace(termID) == "" {
		return nil, ErrInvalidParam
	}
	form := url.Values{}
	form.Set("sessionId", sessionID)
	form.Set("termId", termID)

	var data []FunnelExamItem
	if err := c.postForm(ctx, pathGraduateExam, form, &data); err != nil {
		return nil, err
	}
	if data == nil {
		return []FunnelExamItem{}, nil
	}
	return data, nil
}
