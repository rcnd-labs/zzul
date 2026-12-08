// Package httpclient 는 zzulapi.Client 의 HTTP 구현이다.
package httpclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
)

const (
	maxResponse = 64 << 10
	idleConns   = 64 // 기본값(2)은 동시 접속에서 연결을 계속 새로 맺는다
)

// Client 는 API 서버를 HTTP 로 부른다.
type Client struct {
	base  string
	key   string
	webID string
	http  *http.Client
}

// New 는 Client 를 만든다. timeout 은 요청 하나의 상한이다.
func New(baseURL, apiKey, webID string, timeout time.Duration) *Client {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.MaxIdleConnsPerHost = idleConns
	return &Client{base: strings.TrimSuffix(baseURL, "/"), key: apiKey, webID: webID, http: &http.Client{
		Transport:     t,
		Timeout:       timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// Resolve 는 ResolveLink 를 부른다.
func (c *Client) Resolve(ctx context.Context, shortURL string) (model.Resolved, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		c.base+"/v1/resolve?"+url.Values{"short_url": {shortURL}}.Encode(), nil)
	if err != nil {
		return model.Resolved{}, errors.New("zzulapi: invalid api url")
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	req.Header.Set("X-Zzul-Web-Id", c.webID)
	res, err := c.http.Do(req)
	if err != nil {
		if ue, ok := errors.AsType[*url.Error](err); ok {
			err = ue.Err // 요청 주소는 로그에 남기지 않는다
		}
		return model.Resolved{}, fmt.Errorf("zzulapi: resolve: %w", err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, maxResponse)) // 연결 재사용
		_ = res.Body.Close()
	}()

	var body struct {
		TargetURL string          `json:"target_url"`
		ExpiresAt *time.Time      `json:"expires_at"`
		Code      model.ErrorCode `json:"code"`
	}
	decodeErr := json.NewDecoder(io.LimitReader(res.Body, maxResponse)).Decode(&body)
	if res.StatusCode == http.StatusOK {
		if decodeErr != nil || body.TargetURL == "" {
			return model.Resolved{}, errors.New("zzulapi: resolve: invalid response")
		}
		out := model.Resolved{TargetURL: body.TargetURL}
		if body.ExpiresAt != nil {
			out.ExpiresAt = *body.ExpiresAt
		}
		return out, nil
	}
	switch body.Code {
	case model.CodeLinkNotFound, model.CodeLinkDisabled, model.CodeLinkExpired, model.CodeAPIKeyInvalid, model.CodePermissionDenied:
		return model.Resolved{}, model.NewError(body.Code, "resolve rejected", nil)
	}
	// API 가 아닌 응답(잘못된 api.url 의 404 등)을 없는 링크로 보지 않는다.
	return model.Resolved{}, fmt.Errorf("zzulapi: resolve: status %d", res.StatusCode)
}
