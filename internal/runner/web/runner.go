// Package web 은 웹 서버의 생명주기를 맡고 의존성을 조립한다.
package web

import (
	"context"

	"github.com/gtcheols/rcnd-common/apps"
	"github.com/gtcheols/rcnd-common/clocks"
	"github.com/gtcheols/rcnd-common/logs"

	"github.com/gtcheols/rcnd-zzul/internal/base/config"
	"github.com/gtcheols/rcnd-zzul/internal/server/httpx"
	serverweb "github.com/gtcheols/rcnd-zzul/internal/server/web"
)

// Runner 는 웹 서버의 자원을 갖는다.
type Runner struct {
	conf *config.WebConfig
	srv  *httpx.Server
}

// New 는 비어 있는 Runner 를 만든다.
func New() *Runner { return &Runner{} }

// Options 는 웹 서버의 실행 옵션이다.
func Options() []apps.AppOption {
	return []apps.AppOption{
		apps.WithRunAs(apps.RunAsServer),
		apps.WithConfigRequired(true),
		apps.WithLoggerInitializer(apps.DefaultLoggerInitializer()),
		apps.WithCustFlag(apps.FlagTypeString, "configName", "web", "config file name", "config_name"),
	}
}

// Prepare 는 설정을 검증한다.
func (r *Runner) Prepare(_ context.Context, base *apps.BaseAppConf) error {
	conf, err := config.LoadWeb(base)
	r.conf = conf
	return err
}

// Run 은 HTTP 서버를 시작한다.
func (r *Runner) Run(ctx context.Context) error {
	srv, err := httpx.Start(ctx, r.conf.Listen, serverweb.New(clocks.SystemClock()), func() { apps.Stop(apps.ExitCodeFail) })
	if err != nil {
		return err
	}
	r.srv = srv
	return nil
}

// Finalize 는 HTTP 서버를 닫는다.
func (r *Runner) Finalize(ctx context.Context) {
	if r.srv != nil {
		if err := r.srv.Shutdown(ctx); err != nil {
			logs.ErrorContext(ctx, "http server shutdown failed", "error", err.Error())
		}
	}
}
