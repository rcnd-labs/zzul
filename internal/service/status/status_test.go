package status

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/rcnd-labs/rcnd-common/clocks"

	"github.com/gtcheols/rcnd-zzul/internal/repository"
	"github.com/gtcheols/rcnd-zzul/internal/repository/replica/noop"
	"github.com/gtcheols/rcnd-zzul/internal/repository/store"
	"github.com/gtcheols/rcnd-zzul/internal/repository/store/sqlite"
)

func TestReport(t *testing.T) {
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
	s := New(repo, clk, "v")

	if r := s.Report(); r.Requests != 0 || r.ResolveP95 != nil || r.Storage.DBSizeBytes == 0 {
		t.Fatalf("empty: %+v", r)
	}
	for i := range 100 {
		d := time.Millisecond
		if i >= 90 {
			d = 40 * time.Millisecond
		}
		s.Request(i == 0)
		s.Resolve(d, "web-01")
	}
	clk.Advance(30 * time.Minute)
	s.Request(false)
	s.Resolve(time.Hour, "web-02")
	r := s.Report()
	if r.Requests != 101 || r.Errors != 1 || len(r.WebServers) != 2 || r.WebServers[0].Requests != 100 {
		t.Fatalf("%+v", r)
	}
	if *r.ResolveP95 < 40*time.Millisecond || *r.ResolveP95 > 50*time.Millisecond {
		t.Fatal(*r.ResolveP95)
	}
	clk.Advance(40 * time.Minute) // 첫 요청들이 1시간을 지났다
	r = s.Report()
	if r.Requests != 1 || r.Errors != 0 || r.WebServers[0].Requests != 0 || r.WebServers[0].LastAt.IsZero() {
		t.Fatalf("%+v", r)
	}
}
