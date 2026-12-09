// Package api 는 API 서버의 라우팅과 핸들러이다.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/rcnd-labs/rcnd-common/clocks"
	"github.com/rcnd-labs/rcnd-common/ctxs"
	"github.com/rcnd-labs/rcnd-common/logs"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/server/httpx"
	"github.com/gtcheols/rcnd-zzul/internal/service/admin"
	"github.com/gtcheols/rcnd-zzul/internal/service/auth"
	"github.com/gtcheols/rcnd-zzul/internal/service/click"
	"github.com/gtcheols/rcnd-zzul/internal/service/link"
	"github.com/gtcheols/rcnd-zzul/internal/service/status"
)

const (
	maxBodyBytes      = 64 << 10
	maxBatchBodyBytes = 4 << 20 // 2,048자 URL 1,000건을 담는다
)

// Deps 는 API 서버의 핸들러가 쓰는 의존성이다.
type Deps struct {
	Clock    clocks.Clock
	Health   func(context.Context) error
	Links    *link.Service
	Admin    *admin.Service
	Keys     *auth.Keys
	Sessions *auth.Sessions
	Status   *status.Service
	Clicks   *click.Service
	Web      fs.FS // 빌드한 관리자 화면. 없으면 화면을 제공하지 않는다
}

// New 는 API 서버의 핸들러를 만든다.
func New(d Deps) http.Handler {
	e := httpx.New(d.Clock, d.Health)
	e.HTTPErrorHandler = handleError
	e.Use(measure(d))
	registerV1(e, d)
	registerAdmin(e, d)
	registerScreen(e, d.Web)
	return e
}

var statuses = map[model.ErrorCode]int{
	model.CodeBadRequest:       http.StatusBadRequest,
	model.CodeInvalidCode:      http.StatusBadRequest,
	model.CodeInvalidTargetURL: http.StatusBadRequest,
	model.CodeTTLOutOfRange:    http.StatusBadRequest,
	model.CodeAPIKeyInvalid:    http.StatusUnauthorized,
	model.CodeLoginRequired:    http.StatusUnauthorized,
	model.CodeLoginFailed:      http.StatusUnauthorized,
	model.CodePermissionDenied: http.StatusForbidden,
	model.CodeDomainNotAllowed: http.StatusForbidden,
	model.CodeLinkNotFound:     http.StatusNotFound,
	model.CodeNotFound:         http.StatusNotFound,
	model.CodeCodeAlreadyUsed:  http.StatusConflict,
	model.CodeAlreadyExists:    http.StatusConflict,
	model.CodeGroupDisabled:    http.StatusConflict,
	model.CodeTargetImmutable:  http.StatusConflict,
	model.CodeLinkPurged:       http.StatusConflict,
	model.CodeLinkExpired:      http.StatusGone,
	model.CodeLinkDisabled:     http.StatusGone,
	model.CodeRateLimited:      http.StatusTooManyRequests,
	model.CodeStoreUnavailable: http.StatusServiceUnavailable,
	model.CodeInternal:         http.StatusInternalServerError,
}

type errorBody struct {
	Code      model.ErrorCode `json:"code"`
	Message   string          `json:"message"`
	RequestID string          `json:"request_id"`
}

// writeError 는 오류 응답을 쓴다. 코드 없는 오류는 INTERNAL_ERROR 이며 원인은 로그에만 남긴다.
func writeError(c *echo.Context, err error) error {
	ctx := c.Request().Context()
	e, ok := errors.AsType[*model.Error](err)
	if !ok {
		e = model.NewError(model.CodeInternal, "internal error", err)
	}
	status, ok := statuses[e.Code]
	if !ok {
		status = http.StatusInternalServerError
	}
	if status >= http.StatusInternalServerError {
		logs.ErrorContext(ctx, "request failed", "error", e.Error())
	}
	return c.JSON(status, errorBody{Code: e.Code, Message: e.Message, RequestID: ctxs.RequestID(ctx)})
}

// handleError 는 핸들러에 닿지 못한 요청(없는 경로, 패닉 등)의 응답 형식을 맞춘다.
func handleError(c *echo.Context, err error) {
	if res, uerr := echo.UnwrapResponse(c.Response()); uerr == nil && res.Committed {
		return
	}
	_, status := echo.ResolveResponseStatus(c.Response(), err)
	code := model.CodeBadRequest
	switch {
	case status == http.StatusNotFound:
		code = model.CodeNotFound
	case status >= http.StatusInternalServerError:
		code = model.CodeInternal
	}
	_ = c.JSON(status, errorBody{Code: code, Message: http.StatusText(status),
		RequestID: ctxs.RequestID(c.Request().Context())})
}

// handle 은 핸들러의 오류를 응답으로 바꾼다. (접근 로그가 실제 상태를 남기게 함)
func handle(fn echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		if err := fn(c); err != nil {
			return writeError(c, err)
		}
		return nil
	}
}

// decode 는 JSON 본문 하나를 읽는다. 모르는 필드는 무시한다.
func decode(c *echo.Context, v any) error { return decodeLimit(c, v, maxBodyBytes) }

func decodeLimit(c *echo.Context, v any, limit int64) error {
	r := c.Request()
	dec := json.NewDecoder(http.MaxBytesReader(c.Response(), r.Body, limit))
	if err := dec.Decode(v); err != nil {
		return model.NewError(model.CodeBadRequest, "request body must be JSON", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return model.NewError(model.CodeBadRequest, "request body must be a single JSON value", nil)
	}
	return nil
}

func parseDuration(s *string, field string) (*time.Duration, error) {
	if s == nil {
		return nil, nil
	}
	d, err := time.ParseDuration(*s)
	if err != nil {
		return nil, model.NewError(model.CodeBadRequest, field+" must be a duration such as 30m or 72h", nil)
	}
	return &d, nil
}

// optionalTime 은 0 값을 JSON null 로 만든다.
func optionalTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}
