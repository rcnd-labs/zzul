// Package web 은 웹 서버의 생명주기를 맡고 의존성을 조립한다.
package web

import (
	"context"
	"time"

	"github.com/rcnd-labs/rcnd-common/apps"
	"github.com/rcnd-labs/rcnd-common/clocks"
	"github.com/rcnd-labs/rcnd-common/logs"

	"github.com/gtcheols/rcnd-zzul/internal/base/config"
	"github.com/gtcheols/rcnd-zzul/internal/exts/zzulapi/httpclient"
	"github.com/gtcheols/rcnd-zzul/internal/server/httpx"
	serverweb "github.com/gtcheols/rcnd-zzul/internal/server/web"
	"github.com/gtcheols/rcnd-zzul/internal/service/forward"
)

// Runner 는 웹 서버의 자원을 갖는다.
type Runner struct {
	conf    *config.WebConfig
	srv     *httpx.Server
	forward *forward.Service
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
	fw := forward.New(httpclient.New(c.APIURL, c.APIKey, c.AppID, c.APITimeout), clk, forward.Options{
		CacheTTL: c.CacheTTL, NegativeTTL: c.CacheNegativeTTL, MaxEntries: c.CacheMaxEntries, MaxPending: c.MaxPending,
	})
	h := serverweb.New(serverweb.Deps{
		Clock:              clk,
		Forward:            fw,
		TrustForwardedHost: c.TrustForwardedHost,
		TrustedProxyHops:   c.TrustedProxyHops,
		NotFoundPerMinute:  c.NotFoundPerMinute,
	})
	srv, err := httpx.Start(ctx, c.Listen, h, func() { apps.Stop(apps.ExitCodeFail) })
	if err != nil {
		return err
	}
	r.srv, r.forward = srv, fw
	go report(ctx, clk, fw, c.ReportInterval)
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
	if r.forward != nil {
		flush(ctx, r.forward)
		r.forward = nil
	}
}

// report 는 모은 클릭을 주기마다 보낸다.
func report(ctx context.Context, clk clocks.Clock, fw *forward.Service, interval time.Duration) {
	if interval <= 0 {
		interval = config.DefaultReportInterval
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-clk.After(interval):
		}
		flush(context.WithoutCancel(ctx), fw) // 종료 신호가 보내는 중인 요청을 끊지 않게 한다
	}
}

func flush(ctx context.Context, fw *forward.Service) {
	dropped, err := fw.Flush(ctx)
	if err != nil {
		logs.ErrorContext(ctx, "click report failed", "error", err.Error())
	}
	if dropped > 0 {
		logs.WarnContext(ctx, "clicks dropped, too many pending", "clicks", dropped)
	}
}
