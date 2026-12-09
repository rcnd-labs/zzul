package link

import (
	"context"
	"errors"
	"net/url"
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

var key = model.APIKey{KeyID: "k", SiteID: "s", Permission: model.PermissionWrite}

var who = Caller{SiteID: "s", Actor: "key:k"}

func setup(t *testing.T) (*Service, *clocks.FakeClock, *repository.Repository) {
	t.Helper()
	repo, err := repository.Open(t.Context(), filepath.Join(t.TempDir(), "z.db"), repository.Deps{
		OpenStore: func(ctx context.Context, p string) (store.Store, error) { return sqlite.Open(ctx, p) },
		Replica:   noop.Replicator{},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close(context.Background()) })
	err = repo.Write(t.Context(), func(ctx context.Context, tx store.Tx) error {
		return errors.Join(
			tx.InsertSite(ctx, model.Site{SiteID: "s", Name: "s", BaseURL: "https://s.test", Host: "s.test", Status: model.StatusActive}),
			tx.InsertGroup(ctx, model.Group{SiteID: "s", GroupID: "g", Name: "g", LinkTTL: time.Hour, Status: model.StatusActive}),
		)
	})
	if err != nil {
		t.Fatal(err)
	}
	clk := clocks.NewFakeClock(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	return New(repo, clk, Options{RandomLength: 7, Reserved: []string{"admin"}, MinTTL: 5 * time.Minute}), clk, repo
}

func wantCode(t *testing.T, err error, want model.ErrorCode) {
	t.Helper()
	if e, ok := errors.AsType[*model.Error](err); !ok || e.Code != want {
		t.Fatalf("error = %v, want %s", err, want)
	}
}

func TestTTLAndExpiry(t *testing.T) {
	s, clk, repo := setup(t)
	ctx := t.Context()
	req := CreateRequest{GroupID: "g", TargetURL: "https://example.com/a"}
	random, err := s.Create(ctx, who, req)
	if err != nil || !random.ExpiresAt.Equal(clk.Now().Add(time.Hour)) {
		t.Fatalf("random: %v %v", random.ExpiresAt, err)
	}
	alias := "Promo"
	req.Code = &alias
	forever, err := s.Create(ctx, who, req)
	if err != nil || !forever.ExpiresAt.IsZero() {
		t.Fatalf("alias: %v %v", forever.ExpiresAt, err)
	}
	for _, ttl := range []time.Duration{time.Minute, 2 * time.Hour} {
		_, err := s.Create(ctx, who, CreateRequest{GroupID: "g", TargetURL: "https://example.com", TTL: &ttl})
		wantCode(t, err, model.CodeTTLOutOfRange)
	}

	clk.Advance(time.Hour - time.Second)
	if _, err := s.Resolve(ctx, key, random.ShortURL); err != nil {
		t.Fatal(err)
	}
	clk.Advance(time.Second)
	_, err = s.Resolve(ctx, key, random.ShortURL)
	wantCode(t, err, model.CodeLinkExpired)

	// 중지는 만료보다 먼저 판정한다.
	if err := repo.Write(ctx, func(ctx context.Context, tx store.Tx) error {
		return tx.UpdateSite(ctx, model.Site{SiteID: "s", Name: "s", BaseURL: "https://s.test", Host: "s.test", Status: model.StatusDisabled})
	}); err != nil {
		t.Fatal(err)
	}
	_, err = s.Resolve(ctx, key, random.ShortURL)
	wantCode(t, err, model.CodeLinkDisabled)
	_, err = s.Create(ctx, who, CreateRequest{GroupID: "g", TargetURL: "https://example.com"})
	wantCode(t, err, model.CodeGroupDisabled)
}

func TestRandomCodeCollision(t *testing.T) {
	s, _, _ := setup(t)
	s.random = func(int) string { return "same123" }
	req := CreateRequest{GroupID: "g", TargetURL: "https://example.com"}
	if _, err := s.Create(t.Context(), who, req); err != nil {
		t.Fatal(err)
	}
	_, err := s.Create(t.Context(), who, req)
	wantCode(t, err, model.CodeInternal)
}

func TestTargetValidation(t *testing.T) {
	s, _, _ := setup(t)
	for _, target := range []string{"", "/a", "ftp://x.test", "https://u:p@x.test", "javascript:alert(1)",
		"https://S.test:443/abc", "http://s.test./abc"} {
		_, err := s.Create(t.Context(), who, CreateRequest{GroupID: "g", TargetURL: target})
		wantCode(t, err, model.CodeInvalidTargetURL)
	}
}

func TestHost(t *testing.T) {
	for in, want := range map[string]string{
		"https://A.Test:443": "a.test", "http://a.test:80/x": "a.test", "http://a.test:443": "a.test:443",
		"http://[::1]:8090": "[::1]:8090",
	} {
		u, err := url.Parse(in)
		if err != nil {
			t.Fatal(err)
		}
		if got := Host(u); got != want {
			t.Errorf("Host(%s) = %s, want %s", in, got, want)
		}
	}
}
