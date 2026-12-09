// Package httpx 는 두 서버가 함께 쓰는 HTTP 구성(미들웨어, 상태 확인, 서버 시작과 종료)이다.
package httpx

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/rcnd-labs/rcnd-common/clocks"
	"github.com/rcnd-labs/rcnd-common/ctxs"
	"github.com/rcnd-labs/rcnd-common/logs"
)

const readHeaderTimeout = 5 * time.Second

// New 는 공통 미들웨어와 /health/check 를 가진 Echo 를 만든다. health 가 nil 이면 항상 정상이다.
func New(clk clocks.Clock, health func(context.Context) error) *echo.Echo {
	e := echo.New()
	e.Logger = slog.New(slog.DiscardHandler) // 로그는 rcnd-common 의 logs 로 남긴다
	e.Pre(observe(clk))
	e.GET("/health/check", func(c *echo.Context) error {
		if health != nil {
			if err := health(c.Request().Context()); err != nil {
				logs.ErrorContext(c.Request().Context(), "health check failed", "error", err.Error())
				return c.JSON(http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
			}
		}
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})
	return e
}

// observe 는 요청 ID 를 붙이고, 패닉을 복구하고, 접근 로그를 남긴다. 접속 IP 와 query 는 남기지 않는다.
func observe(clk clocks.Clock) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) (err error) {
			r := c.Request()
			ctx := ctxs.WithRequestID(r.Context(), "") // 호출자가 보낸 값은 믿지 않는다
			c.SetRequest(r.WithContext(ctx))
			c.Response().Header().Set("X-Request-ID", ctxs.RequestID(ctx))

			start := clk.Now()
			defer func() {
				if rec := recover(); rec != nil {
					logs.ErrorContext(ctx, "panic in handler", "error", fmt.Sprint(rec))
					err = echo.ErrInternalServerError
				}
				_, status := echo.ResolveResponseStatus(c.Response(), err)
				logs.InfoContext(ctx, "access", "method", r.Method, "path", r.URL.Path,
					"status", status, "ms", float64(clk.Now().Sub(start).Microseconds())/1000)
			}()
			return next(c)
		}
	}
}

// Server 는 시작한 HTTP 서버이다.
type Server struct {
	srv  *http.Server
	addr net.Addr
}

// Start 는 포트를 열고 요청을 받기 시작한다. 서버가 비정상으로 끝나면 onFail 을 부른다.
// 요청의 컨텍스트는 ctx 의 값만 이어받는다. (종료 신호에서 진행 중인 요청이 끊기지 않게 함)
func Start(ctx context.Context, listen string, h http.Handler, onFail func()) (*Server, error) {
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", listen)
	if err != nil {
		return nil, fmt.Errorf("httpx: listen: %w", err)
	}
	base := context.WithoutCancel(ctx)
	s := &Server{addr: ln.Addr(), srv: &http.Server{
		Handler:           h,
		ReadHeaderTimeout: readHeaderTimeout,
		BaseContext:       func(net.Listener) context.Context { return base },
	}}
	go func() {
		if err := s.srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
			logs.ErrorContext(base, "http server failed", "error", err.Error())
			onFail()
		}
	}()
	logs.InfoContext(ctx, "http server started", "addr", s.addr.String())
	return s, nil
}

// Addr 는 열린 주소이다.
func (s *Server) Addr() string { return s.addr.String() }

// Shutdown 은 새 요청을 받지 않고 진행 중인 요청을 기다린다.
func (s *Server) Shutdown(ctx context.Context) error { return s.srv.Shutdown(ctx) }
