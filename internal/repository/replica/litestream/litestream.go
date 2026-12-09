// Package litestream 은 Litestream 라이브러리를 쓰는 replica.Replicator 이다.
package litestream

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	ls "github.com/benbjohnson/litestream"
	_ "github.com/benbjohnson/litestream/file" // 복제본 종류의 등록
	_ "github.com/benbjohnson/litestream/gs"
	_ "github.com/benbjohnson/litestream/s3"
	"github.com/rcnd-labs/rcnd-common/clocks"
	"github.com/rcnd-labs/rcnd-common/logs"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/repository/replica"
)

// 종료할 때 마지막 복제를 시도하는 시간.
const shutdownTimeout = 10 * time.Second

// Options 는 복제 설정이다.
type Options struct {
	SyncInterval time.Duration
	LagWarn      time.Duration
	Retention    time.Duration // 지정 시점 복구가 가능한 기간
	Clock        clocks.Clock
}

// Replicator 는 DB 하나를 복제본 주소 하나에 복제한다.
type Replicator struct {
	url string
	opt Options

	mu        sync.Mutex
	store     *ls.Store // 시작 전과 닫은 뒤에는 nil
	db        *ls.DB
	startedAt time.Time
}

var _ replica.Replicator = (*Replicator)(nil)

// New 는 url 의 복제본을 쓰는 Replicator 를 만든다.
func New(url string, opt Options) (*Replicator, error) {
	if _, err := ls.NewReplicaClientFromURL(url); err != nil {
		return nil, fmt.Errorf("litestream: replica url: %w", err)
	}
	return &Replicator{url: url, opt: opt}, nil
}

func (r *Replicator) client(ctx context.Context) (ls.ReplicaClient, error) {
	c, err := ls.NewReplicaClientFromURL(r.url)
	if err != nil {
		return nil, fmt.Errorf("litestream: replica url: %w", err)
	}
	c.SetLogger(logger())
	if err := c.Init(ctx); err != nil {
		return nil, fmt.Errorf("litestream: connect replica: %w", err)
	}
	return c, nil
}

// empty 는 복제본에 파일이 하나도 없는지 확인한다.
func empty(ctx context.Context, c ls.ReplicaClient) (bool, error) {
	for level := 0; level <= ls.SnapshotLevel; level++ {
		itr, err := c.LTXFiles(ctx, level, 0, false)
		if err != nil {
			return false, err
		}
		found := itr.Next()
		if err := errors.Join(itr.Err(), itr.Close()); err != nil {
			return false, err
		}
		if found {
			return false, nil
		}
	}
	return true, nil
}

// Restore 는 없는 파일 dbPath 로 복원한다.
func (r *Replicator) Restore(ctx context.Context, dbPath string, at time.Time) (bool, error) {
	if _, err := os.Stat(dbPath); !errors.Is(err, fs.ErrNotExist) {
		return false, fmt.Errorf("litestream: %s already exists", dbPath)
	}
	c, err := r.client(ctx)
	if err != nil {
		return false, err
	}
	isEmpty, err := empty(ctx, c)
	if err != nil {
		return false, fmt.Errorf("litestream: list replica: %w", err)
	}
	if isEmpty {
		return false, nil
	}
	// DB 파일 없이 남은 WAL 은 복원한 DB 에 섞이면 안 된다. 지우지 않고 이름을 바꿔 남긴다.
	for _, ext := range []string{"-wal", "-shm"} {
		if err := os.Rename(dbPath+ext, dbPath+ext+".orphan"); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return false, fmt.Errorf("litestream: %w", err)
		}
	}
	if err := r.Discard(dbPath); err != nil {
		return false, err
	}
	opt := ls.NewRestoreOptions()
	opt.OutputPath = dbPath
	opt.Timestamp = at
	opt.IntegrityCheck = ls.IntegrityCheckQuick
	if err := ls.NewReplicaWithClient(nil, c).Restore(ctx, opt); err != nil {
		_ = os.Remove(dbPath) // 확인에 실패한 파일을 DB 로 쓰지 않게 함
		return false, fmt.Errorf("litestream: restore: %w", err)
	}
	return true, nil
}

// Discard 는 DB 옆의 Litestream 상태 디렉토리를 지운다. 내용은 복제본에서 다시 만들 수 있다.
func (r *Replicator) Discard(dbPath string) error {
	if err := os.RemoveAll(ls.NewDB(dbPath).MetaPath()); err != nil {
		return fmt.Errorf("litestream: discard local state: %w", err)
	}
	return nil
}

// Start 는 백그라운드 복제, 압축, 스냅샷, 보관 정리를 시작한다.
func (r *Replicator) Start(ctx context.Context, dbPath string) error {
	abs, err := filepath.Abs(dbPath)
	if err != nil {
		return fmt.Errorf("litestream: %w", err)
	}
	c, err := ls.NewReplicaClientFromURL(r.url)
	if err != nil {
		return fmt.Errorf("litestream: replica url: %w", err)
	}
	db := ls.NewDB(abs)
	db.MonitorInterval = r.opt.SyncInterval
	rep := ls.NewReplicaWithClient(db, c)
	rep.SyncInterval = r.opt.SyncInterval
	db.Replica = rep

	st := ls.NewStore([]*ls.DB{db}, ls.DefaultCompactionLevels)
	st.SnapshotInterval = min(ls.DefaultSnapshotInterval, r.opt.Retention)
	st.SnapshotRetention = r.opt.Retention
	st.ShutdownSyncTimeout = shutdownTimeout
	db.ShutdownSyncTimeout = shutdownTimeout
	st.Logger = logger()
	db.SetLogger(st.Logger)
	if err := st.Open(ctx); err != nil {
		return fmt.Errorf("litestream: start: %w", err)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.store, r.db, r.startedAt = st, db, r.opt.Clock.Now()
	return nil
}

// Status 는 마지막 복제 시각과 지연 여부이다.
// 마지막 성공이 LagWarn 보다 오래되고 반영하지 못한 변경이 있으면 지연이다.
func (r *Replicator) Status() model.ReplicaStatus {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := model.ReplicaStatus{Enabled: true}
	if r.db == nil {
		return s
	}
	s.LastSyncAt = r.db.LastSuccessfulSyncAt()
	since := s.LastSyncAt
	if since.IsZero() {
		since = r.startedAt
	}
	local, err := r.db.Pos()
	pending := err != nil || local.TXID == 0 || local.TXID > r.db.Replica.Pos().TXID
	s.Lagging = pending && r.opt.Clock.Now().Sub(since) > r.opt.LagWarn
	return s
}

// Close 는 마지막 복제를 하고 끝낸다. 종료 신호로 ctx 가 취소되었어도 shutdownTimeout 까지 시도한다.
func (r *Replicator) Close(ctx context.Context) error {
	r.mu.Lock()
	st, db := r.store, r.db
	r.store, r.db = nil, nil
	r.mu.Unlock()
	if st == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout+5*time.Second)
	defer cancel()
	// Litestream 은 첫 동기화 때 DB 를 초기화하며, 그 전에 닫으면 마지막 복제를 건너뛴다. 먼저 직접 동기화한다.
	syncCtx, syncCancel := context.WithTimeout(ctx, shutdownTimeout)
	defer syncCancel()
	syncErr := db.SyncAndWait(syncCtx)
	if err := errors.Join(syncErr, st.Close(ctx)); err != nil {
		return fmt.Errorf("litestream: close: %w", err)
	}
	return nil
}

// logger 는 Litestream 의 경고와 오류를 rcnd-common 의 logs 로 보낸다.
func logger() *slog.Logger { return slog.New(forward{}) }

type forward struct{ attrs []slog.Attr }

func (forward) Enabled(_ context.Context, level slog.Level) bool { return level >= slog.LevelWarn }

func (f forward) Handle(ctx context.Context, rec slog.Record) error {
	var b strings.Builder
	add := func(a slog.Attr) bool {
		fmt.Fprintf(&b, " %s=%v", a.Key, a.Value)
		return true
	}
	for _, a := range f.attrs {
		add(a)
	}
	rec.Attrs(add)
	log := logs.WarnContext
	if rec.Level >= slog.LevelError {
		log = logs.ErrorContext
	}
	log(ctx, "litestream: "+rec.Message, "detail", strings.TrimSpace(b.String()))
	return nil
}

func (f forward) WithAttrs(attrs []slog.Attr) slog.Handler {
	return forward{attrs: append(append([]slog.Attr{}, f.attrs...), attrs...)}
}

func (f forward) WithGroup(string) slog.Handler { return f }
