package repository

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/repository/replica"
	"github.com/gtcheols/rcnd-zzul/internal/repository/store"
)

type fakeStore struct{ store.Store }

func (fakeStore) Close() error { return nil }

type fakeReplica struct {
	replica.Replicator
	restoreErr      error
	restores, stops int
}

func (f *fakeReplica) Restore(context.Context, string, time.Time) (bool, error) {
	f.restores++
	return false, f.restoreErr
}
func (f *fakeReplica) Start(context.Context, string) error { return nil }
func (f *fakeReplica) Close(context.Context) error         { f.stops++; return nil }

func TestOpenRestoresOnlyWhenDBIsMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "z.db")
	opened := 0
	deps := func(rep *fakeReplica) Deps {
		return Deps{Replica: rep, OpenStore: func(context.Context, string) (store.Store, error) {
			opened++
			return fakeStore{}, nil
		}}
	}

	failing := &fakeReplica{restoreErr: errors.New("broken replica")}
	if _, err := Open(t.Context(), path, deps(failing)); err == nil || opened != 0 {
		t.Fatalf("복원 실패면 DB 를 열지 않는다: err=%v opened=%d", err, opened)
	}

	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := Open(t.Context(), path, deps(failing))
	if err != nil || failing.restores != 1 {
		t.Fatalf("DB 가 있으면 복원하지 않는다: err=%v restores=%d", err, failing.restores)
	}
	if err := errors.Join(r.Close(t.Context()), r.Close(t.Context())); err != nil || failing.stops != 1 {
		t.Fatalf("Close 두 번: err=%v stops=%d", err, failing.stops)
	}
	err = r.Write(t.Context(), func(context.Context, store.Tx) error { return nil })
	if !errors.Is(err, model.NewError(model.CodeStoreUnavailable, "", nil)) {
		t.Fatalf("닫은 뒤 쓰기: %v", err)
	}
}
