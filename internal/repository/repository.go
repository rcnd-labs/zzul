// Package repository 는 업무 로직이 데이터에 접근하는 유일한 입구이다.
// 복원, 쓰기 직렬화, 복제의 시작과 종료를 맡는다. SQL 과 업무 규칙은 담지 않는다.
package repository

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/rcnd-labs/rcnd-common/logs"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/repository/replica"
	"github.com/gtcheols/rcnd-zzul/internal/repository/store"
)

// Deps 는 runner 가 고른 구현이다.
type Deps struct {
	OpenStore func(ctx context.Context, path string) (store.Store, error)
	Replica   replica.Replicator
}

// Repository 는 로컬 DB 와 복제를 묶는다.
type Repository struct {
	dbPath string
	rep    replica.Replicator

	writeMu sync.Mutex
	mu      sync.RWMutex // 읽기·쓰기는 공유, 닫기는 독점
	st      store.Store  // 닫으면 nil
}

// Open 은 DB 파일이 없으면 복원하고, DB 를 연 뒤 복제를 시작한다.
// DB 파일이 있으면 그대로 쓴다. 복원에 실패하면 빈 DB 를 만들지 않고 오류를 돌려준다.
func Open(ctx context.Context, dbPath string, deps Deps) (*Repository, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o750); err != nil {
		return nil, fmt.Errorf("repository: create db dir: %w", err)
	}
	_, err := os.Stat(dbPath)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		restored, err := deps.Replica.Restore(ctx, dbPath, time.Time{})
		if err != nil {
			return nil, fmt.Errorf("repository: restore: %w", err)
		}
		logs.InfoContext(ctx, "database file not found", "restored", restored)
	case err != nil:
		return nil, fmt.Errorf("repository: stat db: %w", err)
	}

	st, err := deps.OpenStore(ctx, dbPath)
	if err != nil {
		return nil, fmt.Errorf("repository: open store: %w", err)
	}
	if err := deps.Replica.Start(ctx, dbPath); err != nil {
		_ = st.Close()
		return nil, fmt.Errorf("repository: start replica: %w", err)
	}
	return &Repository{dbPath: dbPath, rep: deps.Replica, st: st}, nil
}

var errClosed = model.NewError(model.CodeStoreUnavailable, "store unavailable", nil)

// RestoreAt 은 복제본의 at 시점(0 값이면 최신)을 dbPath 에 놓는다. 서버를 멈춘 상태에서 호출한다.
// 기존 DB 파일은 지우지 않고 이름 끝에 suffix 를 붙여 남긴다. 복원에 실패하면 아무것도 바꾸지 않는다.
func RestoreAt(ctx context.Context, dbPath string, rep replica.Replicator, at time.Time, suffix string) (kept string, err error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o750); err != nil {
		return "", fmt.Errorf("repository: create db dir: %w", err)
	}
	tmp := dbPath + ".restoring"
	if err := os.Remove(tmp); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("repository: %w", err)
	}
	restored, err := rep.Restore(ctx, tmp, at)
	if err != nil {
		return "", fmt.Errorf("repository: restore: %w", err)
	}
	if !restored {
		return "", errors.New("repository: the replica is empty")
	}
	if _, err := os.Stat(dbPath); err == nil {
		kept = dbPath + suffix
	}
	// WAL 은 DB 파일과 짝이므로 함께 옮긴다.
	for _, ext := range []string{"", "-wal", "-shm"} {
		err := os.Rename(dbPath+ext, dbPath+suffix+ext)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("repository: keep old database: %w", err)
		}
	}
	if err := rep.Discard(dbPath); err != nil {
		return "", fmt.Errorf("repository: %w", err)
	}
	if err := os.Rename(tmp, dbPath); err != nil {
		return "", fmt.Errorf("repository: %w", err)
	}
	return kept, nil
}

// Read 는 읽기 전용으로 접근한다.
func (r *Repository) Read(ctx context.Context, fn func(context.Context, store.Reader) error) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.st == nil {
		return errClosed
	}
	return storeError(fn(ctx, r.st.Reader()))
}

// Write 는 쓰기를 하나씩 실행한다. nil 을 돌려주면 로컬 디스크에 확정된 것이다.
func (r *Repository) Write(ctx context.Context, fn func(context.Context, store.Tx) error) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.st == nil {
		return errClosed
	}
	return storeError(r.st.RunTx(ctx, fn))
}

// storeError 는 코드가 없는 오류(DB 접근 실패)를 STORE_UNAVAILABLE 로 감싼다. 호출자는 다시 시도할 수 있다.
func storeError(err error) error {
	if _, coded := errors.AsType[*model.Error](err); err == nil || coded {
		return err
	}
	return model.NewError(model.CodeStoreUnavailable, "store unavailable", err)
}

// Ping 은 DB 에 접근할 수 있는지 확인한다.
func (r *Repository) Ping(ctx context.Context) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.st == nil {
		return errClosed
	}
	return r.st.Ping(ctx)
}

// Status 는 DB 크기(WAL 포함)와 복제 상태이다.
func (r *Repository) Status() model.RepositoryStatus {
	s := model.RepositoryStatus{Replica: r.rep.Status()}
	for _, suffix := range []string{"", "-wal"} {
		if fi, err := os.Stat(r.dbPath + suffix); err == nil {
			s.DBSizeBytes += fi.Size()
		}
	}
	return s
}

// Close 는 마지막 복제를 하고 DB 를 닫는다. 두 번 불러도 된다.
// 복제를 먼저 끝낸다. (복제가 읽는 WAL 이 DB 를 닫을 때 사라지지 않게 함)
func (r *Repository) Close(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.st == nil {
		return nil
	}
	err := errors.Join(r.rep.Close(ctx), r.st.Close())
	r.st = nil
	return err
}
