// Package api 는 API 서버의 생명주기를 맡고 의존성을 조립한다.
package api

import (
	"context"
	"fmt"
	"time"

	"github.com/rcnd-labs/rcnd-common/apps"
	"github.com/rcnd-labs/rcnd-common/clocks"
	"github.com/rcnd-labs/rcnd-common/logs"

	"github.com/gtcheols/rcnd-zzul/frontend"
	"github.com/gtcheols/rcnd-zzul/internal/base/config"
	"github.com/gtcheols/rcnd-zzul/internal/repository"
	"github.com/gtcheols/rcnd-zzul/internal/repository/replica"
	"github.com/gtcheols/rcnd-zzul/internal/repository/replica/litestream"
	"github.com/gtcheols/rcnd-zzul/internal/repository/replica/noop"
	"github.com/gtcheols/rcnd-zzul/internal/repository/store"
	"github.com/gtcheols/rcnd-zzul/internal/repository/store/sqlite"
	"github.com/gtcheols/rcnd-zzul/internal/runner/lock"
	serverapi "github.com/gtcheols/rcnd-zzul/internal/server/api"
	"github.com/gtcheols/rcnd-zzul/internal/server/httpx"
	"github.com/gtcheols/rcnd-zzul/internal/service/admin"
	"github.com/gtcheols/rcnd-zzul/internal/service/auth"
	"github.com/gtcheols/rcnd-zzul/internal/service/click"
	"github.com/gtcheols/rcnd-zzul/internal/service/link"
	"github.com/gtcheols/rcnd-zzul/internal/service/status"
)

const (
	statusInterval = time.Minute
	purgeInterval  = 24 * time.Hour
)

// Runner 는 API 서버의 자원을 갖는다.
type Runner struct {
	Version string // 대시보드에 보이는 버전. cmd 가 정한다

	conf   *config.APIConfig
	unlock func() error
	repo   *repository.Repository
	srv    *httpx.Server
	keys   *auth.Keys
	clicks *click.Service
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
	unlock, err := lock.File(conf.StorePath + ".lock")
	if err != nil {
		return err
	}
	r.unlock = unlock

	var rep replica.Replicator = noop.Replicator{}
	var opts []sqlite.Option
	if conf.ReplicaURL == "" {
		logs.WarnContext(ctx, "replica is not configured, data is not backed up")
	} else {
		rep, err = Replicator(conf)
		if err != nil {
			return err
		}
		opts = append(opts, sqlite.ExternalCheckpoint())
	}
	r.repo, err = repository.Open(ctx, conf.StorePath, repository.Deps{
		OpenStore: func(ctx context.Context, path string) (store.Store, error) { return sqlite.Open(ctx, path, opts...) },
		Replica:   rep,
	})
	if err != nil {
		return fmt.Errorf("runner: open repository: %w", err)
	}
	return nil
}

// Replicator 는 설정한 복제본의 구현을 만든다. 운영 도구도 같은 설정으로 쓴다.
func Replicator(conf *config.APIConfig) (replica.Replicator, error) {
	return litestream.New(conf.ReplicaURL, litestream.Options{
		SyncInterval: conf.SyncInterval, LagWarn: conf.LagWarn, Retention: conf.Retention,
		Clock: clocks.SystemClock(),
	})
}

// reportStatus 는 DB 크기와 복제 상태를 주기마다 로그에 남긴다. 지연이면 오류 로그이다.
func (r *Runner) reportStatus(ctx context.Context, clk clocks.Clock) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-clk.After(statusInterval):
		}
		s := r.repo.Status()
		log := logs.InfoContext
		if s.Replica.Lagging {
			log = logs.ErrorContext
		}
		log(ctx, "storage status", "db_bytes", s.DBSizeBytes, "replica", s.Replica.Enabled,
			"lagging", s.Replica.Lagging, "last_sync_at", s.Replica.LastSyncAt.UTC().Format(time.RFC3339))
	}
}

// flushPending 은 모은 클릭과 키 사용 시각을 주기마다 저장한다.
func (r *Runner) flushPending(ctx context.Context, clk clocks.Clock) {
	keys, clicks := r.keys, r.clicks
	for {
		select {
		case <-ctx.Done():
			return
		case <-clk.After(r.conf.FlushInterval):
		}
		flush(ctx, keys, clicks)
	}
}

func flush(ctx context.Context, keys *auth.Keys, clicks *click.Service) {
	if err := clicks.Flush(ctx); err != nil {
		logs.ErrorContext(ctx, "click flush failed", "error", err.Error())
	}
	if err := keys.Flush(ctx); err != nil {
		logs.ErrorContext(ctx, "key usage flush failed", "error", err.Error())
	}
}

// purge 는 시작할 때와 하루에 한 번 보관 기간이 지난 링크를 정리한다.
func (r *Runner) purge(ctx context.Context, clk clocks.Clock, links *link.Service) {
	for {
		n, err := links.Purge(ctx, r.conf.LinkRetention)
		if err != nil && ctx.Err() == nil {
			logs.ErrorContext(ctx, "link purge failed", "error", err.Error())
		}
		if n > 0 {
			logs.InfoContext(ctx, "old links purged", "count", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-clk.After(purgeInterval):
		}
	}
}

// Run 은 HTTP 서버를 시작한다.
func (r *Runner) Run(ctx context.Context) error {
	if len(r.conf.Accounts) == 0 {
		logs.WarnContext(ctx, "no admin account is configured, admin API cannot be used")
	}
	clk := clocks.SystemClock()
	r.keys = auth.NewKeys(r.repo, clk)
	r.clicks = click.New(r.repo, clk)
	links := link.New(r.repo, clk, link.Options{
		RandomLength: r.conf.RandomLength, Reserved: r.conf.Reserved, MinTTL: r.conf.MinTTL,
	})
	h := serverapi.New(serverapi.Deps{
		Clock:    clk,
		Health:   r.repo.Ping,
		Links:    links,
		Clicks:   r.clicks,
		Admin:    admin.New(r.repo, clk, r.conf.MinTTL),
		Keys:     r.keys,
		Status:   status.New(r.repo, clk, r.Version),
		Web:      frontend.Web(),
		Sessions: auth.NewSessions(clk, r.conf.Accounts, []byte(r.conf.SessionKey), r.conf.SessionTTL),
	})
	srv, err := httpx.Start(ctx, r.conf.Listen, h, func() { apps.Stop(apps.ExitCodeFail) })
	if err != nil {
		return err
	}
	r.srv = srv
	go r.reportStatus(ctx, clk)
	go r.flushPending(ctx, clk)
	go r.purge(ctx, clk, links)
	return nil
}

// Finalize 는 HTTP 서버 → 저장소 → 잠금의 순서로 정리한다. 앞 단계가 실패해도 다음 단계를 실행한다.
func (r *Runner) Finalize(ctx context.Context) {
	if r.srv != nil {
		if err := r.srv.Shutdown(ctx); err != nil {
			logs.ErrorContext(ctx, "http server shutdown failed", "error", err.Error())
		}
	}
	if r.keys != nil {
		flush(ctx, r.keys, r.clicks)
		r.keys = nil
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
