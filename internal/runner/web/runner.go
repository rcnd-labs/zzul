// Package web 은 웹 서버의 생명주기를 맡고 의존성을 조립한다.
package web

import (
	"context"

	"github.com/gtcheols/rcnd-common/apps"
	"github.com/gtcheols/rcnd-common/clocks"
	"github.com/gtcheols/rcnd-common/logs"

	"github.com/gtcheols/rcnd-zzul/internal/base/config"
	"github.com/gtcheols/rcnd-zzul/internal/exts/zzulapi/httpclient"
	"github.com/gtcheols/rcnd-zzul/internal/server/httpx"
	serverweb "github.com/gtcheols/rcnd-zzul/internal/server/web"
	"github.com/gtcheols/rcnd-zzul/internal/service/forward"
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
		apps.WithCustEnv(config.KeyAPIKey, config.EnvAPIKey, "API 서버의 resolve 키"),
	}
}

// Prepare 는 설정을 검증한다. API 서버에 연결하지 못해도 시작한다.
func (r *Runner) Prepare(_ context.Context, base *apps.BaseAppConf) error {
	conf, err := config.LoadWeb(base)
	r.Configure(conf)
	return err
}

// Configure 는 설정을 정한다. 통합 테스트가 설정 파일 없이 조립할 때도 쓴다.
func (r *Runner) Configure(conf *config.WebConfig) { r.conf = conf }

// Run 은 HTTP 서버를 시작한다.
func (r *Runner) Run(ctx context.Context) error {
	c := r.conf
	clk := clocks.SystemClock()
	h := serverweb.New(serverweb.Deps{
		Clock:              clk,
		Forward:            forward.New(httpclient.New(c.APIURL, c.APIKey, c.AppID, c.APITimeout)),
		TrustForwardedHost: c.TrustForwardedHost,
		TrustedProxyHops:   c.TrustedProxyHops,
		NotFoundPerMinute:  c.NotFoundPerMinute,
	})
	srv, err := httpx.Start(ctx, c.Listen, h, func() { apps.Stop(apps.ExitCodeFail) })
	if err != nil {
		return err
	}
	r.srv = srv
	return nil
}

// Addr 는 열린 주소이다. Run 이 성공한 뒤에 쓴다.
func (r *Runner) Addr() string { return r.srv.Addr() }

// Finalize 는 HTTP 서버를 닫는다.
func (r *Runner) Finalize(ctx context.Context) {
	if r.srv != nil {
		if err := r.srv.Shutdown(ctx); err != nil {
			logs.ErrorContext(ctx, "http server shutdown failed", "error", err.Error())
		}
	}
}
