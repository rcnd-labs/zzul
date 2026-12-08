// Package api 는 API 서버의 생명주기를 맡고 의존성을 조립한다.
package api

import (
	"context"
	"fmt"

	"github.com/gtcheols/rcnd-common/apps"
	"github.com/gtcheols/rcnd-common/clocks"
	"github.com/gtcheols/rcnd-common/logs"

	"github.com/gtcheols/rcnd-zzul/internal/base/config"
	"github.com/gtcheols/rcnd-zzul/internal/repository"
	"github.com/gtcheols/rcnd-zzul/internal/repository/replica/noop"
	"github.com/gtcheols/rcnd-zzul/internal/repository/store"
	"github.com/gtcheols/rcnd-zzul/internal/repository/store/sqlite"
	serverapi "github.com/gtcheols/rcnd-zzul/internal/server/api"
	"github.com/gtcheols/rcnd-zzul/internal/server/httpx"
	"github.com/gtcheols/rcnd-zzul/internal/service/admin"
	"github.com/gtcheols/rcnd-zzul/internal/service/auth"
	"github.com/gtcheols/rcnd-zzul/internal/service/link"
)

// Runner 는 API 서버의 자원을 갖는다.
type Runner struct {
	conf   *config.APIConfig
	unlock func() error
	repo   *repository.Repository
	srv    *httpx.Server
}

// New 는 비어 있는 Runner 를 만든다.
func New() *Runner { return &Runner{} }

// Options 는 API 서버의 실행 옵션이다.
func Options() []apps.AppOption {
	return []apps.AppOption{
		apps.WithRunAs(apps.RunAsServer),
		apps.WithConfigRequired(true),
		apps.WithLoggerInitializer(apps.DefaultLoggerInitializer()),
		apps.WithCustFlag(apps.FlagTypeString, "configName", "api", "config file name", "config_name"),
		apps.WithCustEnv(config.KeySessionKey, config.EnvAdminSessionKey, "관리자 세션 서명 키"),
	}
}

// Prepare 는 설정을 검증하고 잠금을 얻은 뒤 저장소를 연다.
func (r *Runner) Prepare(ctx context.Context, base *apps.BaseAppConf) error {
	conf, err := config.LoadAPI(base)
	if err != nil {
		return err
	}
	return r.open(ctx, conf)
}

func (r *Runner) open(ctx context.Context, conf *config.APIConfig) error {
	r.conf = conf
	unlock, err := lockFile(conf.StorePath + ".lock")
	if err != nil {
		return err
	}
	r.unlock = unlock

	logs.WarnContext(ctx, "replica is not configured, data is not backed up")
	r.repo, err = repository.Open(ctx, conf.StorePath, repository.Deps{
		OpenStore: func(ctx context.Context, path string) (store.Store, error) { return sqlite.Open(ctx, path) },
		Replica:   noop.Replicator{},
	})
	if err != nil {
		return fmt.Errorf("runner: open repository: %w", err)
	}
	return nil
}

// Run 은 HTTP 서버를 시작한다.
func (r *Runner) Run(ctx context.Context) error {
	if len(r.conf.Accounts) == 0 {
		logs.WarnContext(ctx, "no admin account is configured, admin API cannot be used")
	}
	clk := clocks.SystemClock()
	h := serverapi.New(serverapi.Deps{
		Clock:  clk,
		Health: r.repo.Ping,
		Links: link.New(r.repo, clk, link.Options{
			RandomLength: r.conf.RandomLength, Reserved: r.conf.Reserved, MinTTL: r.conf.MinTTL,
		}),
		Admin:    admin.New(r.repo, clk, r.conf.MinTTL),
		Keys:     auth.NewKeys(r.repo),
		Sessions: auth.NewSessions(clk, r.conf.Accounts, []byte(r.conf.SessionKey), r.conf.SessionTTL),
	})
	srv, err := httpx.Start(ctx, r.conf.Listen, h, func() { apps.Stop(apps.ExitCodeFail) })
	if err != nil {
		return err
	}
	r.srv = srv
	return nil
}

// Finalize 는 HTTP 서버 → 저장소 → 잠금의 순서로 정리한다. 앞 단계가 실패해도 다음 단계를 실행한다.
func (r *Runner) Finalize(ctx context.Context) {
	if r.srv != nil {
		if err := r.srv.Shutdown(ctx); err != nil {
			logs.ErrorContext(ctx, "http server shutdown failed", "error", err.Error())
		}
	}
	if r.repo != nil {
		if err := r.repo.Close(ctx); err != nil {
			logs.ErrorContext(ctx, "repository close failed", "error", err.Error())
		}
	}
	if r.unlock != nil {
		if err := r.unlock(); err != nil {
			logs.ErrorContext(ctx, "unlock failed", "error", err.Error())
		}
		r.unlock = nil
	}
}
