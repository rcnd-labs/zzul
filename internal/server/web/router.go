// Package web 은 웹 서버의 라우팅과 핸들러이다.
package web

import (
	"net/http"

	"github.com/gtcheols/rcnd-common/clocks"

	"github.com/gtcheols/rcnd-zzul/internal/server/httpx"
)

// New 는 웹 서버의 핸들러를 만든다.
func New(clk clocks.Clock) http.Handler { return httpx.New(clk, nil) }
