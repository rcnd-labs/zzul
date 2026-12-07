// Package api 는 API 서버의 라우팅과 핸들러이다.
package api

import (
	"context"
	"net/http"

	"github.com/gtcheols/rcnd-common/clocks"

	"github.com/gtcheols/rcnd-zzul/internal/server/httpx"
)

// Deps 는 API 서버의 핸들러가 쓰는 의존성이다.
type Deps struct {
	Clock  clocks.Clock
	Health func(context.Context) error
}

// New 는 API 서버의 핸들러를 만든다.
func New(d Deps) http.Handler { return httpx.New(d.Clock, d.Health) }
