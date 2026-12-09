// Package web 은 웹 서버의 라우팅과 핸들러이다.
package web

import (
	"errors"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/rcnd-labs/rcnd-common/clocks"
	"github.com/rcnd-labs/rcnd-common/logs"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/server/httpx"
	"github.com/gtcheols/rcnd-zzul/internal/service/forward"
)

// Deps 는 웹 서버의 핸들러가 쓰는 의존성과 설정이다.
type Deps struct {
	Clock              clocks.Clock
	Forward            *forward.Service
	TrustForwardedHost bool
	TrustedProxyHops   int
	NotFoundPerMinute  int
}

// New 는 웹 서버의 핸들러를 만든다.
func New(d Deps) http.Handler {
	e := httpx.New(d.Clock, nil)
	misses := httpx.NewLimiter(d.Clock, d.NotFoundPerMinute)
	h := func(c *echo.Context) error {
		r := c.Request()
		// 코드 형식이 아닌 경로(/, favicon.ico 등)는 코드 추측이 아니므로 세지 않는다.
		if !forward.Valid(r.URL.Path) {
			return show(c, http.StatusNotFound, notFound)
		}
		ip := httpx.ClientIP(r, d.TrustedProxyHops)
		if misses.Exceeded(ip) {
			return show(c, http.StatusTooManyRequests, unavailable)
		}
		found, err := d.Forward.Target(r.Context(), host(r, d.TrustForwardedHost), r.URL.Path)
		if err == nil {
			c.Response().Header().Set("Cache-Control", "no-store") // 중지·변경이 바로 반영되게 한다
			http.Redirect(c.Response(), r, found.Target, http.StatusFound)
			if r.Method == http.MethodGet {
				d.Forward.Click(found.ShortURL)
			}
			return nil
		}
		code := model.CodeInternal
		if e, ok := errors.AsType[*model.Error](err); ok {
			code = e.Code
		}
		switch code {
		case model.CodeLinkNotFound:
			misses.Add(ip)
			return show(c, http.StatusNotFound, notFound)
		case model.CodeLinkExpired:
			return show(c, http.StatusGone, expired)
		case model.CodeLinkDisabled:
			return show(c, http.StatusGone, disabled)
		case model.CodeAPIKeyInvalid, model.CodePermissionDenied:
			logs.ErrorContext(r.Context(), "api server rejected the key, check api.key", "error", err.Error())
		default:
			logs.ErrorContext(r.Context(), "resolve failed", "error", err.Error())
		}
		return show(c, http.StatusServiceUnavailable, unavailable)
	}
	for _, path := range []string{"/", "/*"} {
		e.GET(path, h)
		e.HEAD(path, h)
	}
	return e
}

// host 는 접속한 도메인이다. 프록시가 Host 를 바꾸는 구성에서만 X-Forwarded-Host 를 믿는다.
func host(r *http.Request, trustForwarded bool) string {
	if trustForwarded {
		if v := r.Header.Get("X-Forwarded-Host"); v != "" {
			list := strings.Split(v, ",") // 마지막 값이 가장 가까운 프록시의 것이다
			return strings.TrimSpace(list[len(list)-1])
		}
	}
	return r.Host
}

func show(c *echo.Context, status int, body []byte) error {
	h := c.Response().Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Robots-Tag", "noindex")
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	return c.HTMLBlob(status, body)
}
