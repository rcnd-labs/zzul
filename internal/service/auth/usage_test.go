package auth

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/rcnd-labs/rcnd-common/clocks"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/repository"
	"github.com/gtcheols/rcnd-zzul/internal/repository/replica/noop"
	"github.com/gtcheols/rcnd-zzul/internal/repository/store"
	"github.com/gtcheols/rcnd-zzul/internal/repository/store/sqlite"
)

func TestKeyUsage(t *testing.T) {
	ctx := t.Context()
	repo, err := repository.Open(ctx, filepath.Join(t.TempDir(), "z.db"), repository.Deps{
		OpenStore: func(ctx context.Context, p string) (store.Store, error) { return sqlite.Open(ctx, p) },
		Replica:   noop.Replicator{},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close(ctx)
	clk := clocks.NewFakeClock(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
	token, hash := NewKey()
	err = repo.Write(ctx, func(ctx context.Context, tx store.Tx) error {
		return tx.InsertKey(ctx, model.APIKey{KeyID: "k", Hash: hash, Name: "n", Permission: model.PermissionResolve, CreatedAt: clk.Now()})
	})
	if err != nil {
		t.Fatal(err)
	}
	keys := NewKeys(repo, clk)
	lastUsed := func() (at time.Time) {
		t.Helper()
		if err := repo.Read(ctx, func(ctx context.Context, r store.Reader) error {
			k, err := r.GetKey(ctx, "k")
			at = k.LastUsedAt
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return at
	}
	clk.Advance(time.Hour)
	if _, err := keys.Authenticate(ctx, token); err != nil {
		t.Fatal(err)
	}
	if !lastUsed().IsZero() {
		t.Fatal("반영 전에는 저장하지 않는다")
	}
	if err := keys.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	if !lastUsed().Equal(clk.Now()) {
		t.Fatal(lastUsed())
	}
}
