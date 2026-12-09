package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gtcheols/rcnd-common/dbs"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/repository/store"
)

var now = time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC)

func open(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func link(id, code string) model.Link {
	return model.Link{
		LinkID: id, SiteID: "s1", GroupID: "g1", Code: code, CodeType: model.CodeTypeAlias,
		TargetURL: "https://example.com/", Status: model.StatusActive, CreatedAt: now, CreatedBy: "test", UpdatedAt: now,
	}
}

func seed(t *testing.T, s *Store) {
	t.Helper()
	err := s.RunTx(t.Context(), func(ctx context.Context, tx store.Tx) error {
		if err := tx.InsertSite(ctx, model.Site{SiteID: "s1", Name: "n", BaseURL: "https://s.example.com",
			Host: "s.example.com", Status: model.StatusActive, CreatedAt: now}); err != nil {
			return err
		}
		return tx.InsertGroup(ctx, model.Group{SiteID: "s1", GroupID: "g1", Name: "n", LinkTTL: time.Hour,
			Status: model.StatusActive, CreatedAt: now})
	})
	if err != nil {
		t.Fatal(err)
	}
}

func insert(t *testing.T, s *Store, l model.Link) error {
	return s.RunTx(t.Context(), func(ctx context.Context, tx store.Tx) error { return tx.InsertLink(ctx, l) })
}

func TestLinkRoundTripAndUniqueness(t *testing.T) {
	path := filepath.Join(t.TempDir(), "z.db")
	s := open(t, path)
	seed(t, s)
	want := link("01", "Guide")
	want.ExpiresAt = now.Add(time.Hour)
	if err := insert(t, s, want); err != nil {
		t.Fatal(err)
	}
	if err := insert(t, s, link("02", "guide")); err != nil { // 대소문자를 구분한다
		t.Fatal(err)
	}
	if err := insert(t, s, link("03", "Guide")); !errors.Is(err, model.ErrCodeAlreadyUsed) {
		t.Fatalf("중복 코드: %v", err)
	}
	if err := insert(t, s, link("01", "other")); err == nil || errors.Is(err, model.ErrCodeAlreadyUsed) {
		t.Fatalf("중복 link_id 는 코드 중복이 아니다: %v", err)
	}

	// 다시 열어도 남아 있고 마이그레이션은 두 번 적용되지 않는다.
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s = open(t, path)
	got, err := s.Reader().GetLinkByCode(t.Context(), "s.example.com", "Guide")
	if err != nil || got != want {
		t.Fatalf("got %+v, err %v", got, err)
	}
	got, err = s.Reader().GetLinkByCode(t.Context(), "s.example.com", "guide")
	if err != nil || !got.ExpiresAt.IsZero() {
		t.Fatalf("만료 없음: %+v, %v", got, err)
	}
	if _, err := s.Reader().GetLinkByCode(t.Context(), "other.example.com", "Guide"); !errors.Is(err, model.ErrLinkNotFound) {
		t.Fatalf("다른 사이트: %v", err)
	}
}

func TestRunTxRollsBack(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "z.db"))
	seed(t, s)
	boom := errors.New("boom")
	err := s.RunTx(t.Context(), func(ctx context.Context, tx store.Tx) error {
		if err := tx.InsertLink(ctx, link("01", "ab")); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatal(err)
	}
	if _, err := s.Reader().GetLinkByCode(t.Context(), "s.example.com", "ab"); !errors.Is(err, model.ErrLinkNotFound) {
		t.Fatalf("반영되면 안 된다: %v", err)
	}
}

func TestRejectsNewerSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "z.db")
	s := open(t, path)
	if _, err := dbs.Exec(t.Context(), s.db, "PRAGMA user_version = 99", nil); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	if _, err := Open(t.Context(), path); err == nil {
		t.Fatal("새 스키마를 열면 안 된다")
	}
}

// 정리 대상을 찾는 조회는 전체를 훑지 않고 부분 인덱스를 쓴다. (100만 건에서 기준 VM 은 전체 훑기에 5초가 걸렸다)
func TestSelectPurgeableUsesIndexes(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "z.db"))
	seed(t, s)
	if _, err := s.Reader().SelectPurgeable(t.Context(), now, 10); err != nil {
		t.Fatal(err)
	}
	plan, err := dbs.Select[struct {
		ID      int    `db:"id"`
		Parent  int    `db:"parent"`
		NotUsed int    `db:"notused"`
		Detail  string `db:"detail"`
	}](t.Context(), s.db, `EXPLAIN QUERY PLAN
SELECT link_id FROM link WHERE purged_at IS NULL AND expires_at IS NOT NULL AND expires_at <= :cutoff
UNION
SELECT link_id FROM link WHERE purged_at IS NULL AND status_type = 'disabled' AND disabled_at IS NOT NULL AND disabled_at <= :cutoff
LIMIT :limit`, dbs.P{"cutoff": now.Unix(), "limit": 10})
	if err != nil {
		t.Fatal(err)
	}
	var all string
	for _, p := range plan {
		all += p.Detail + "\n"
	}
	for _, idx := range []string{"link_purge_expires_idx", "link_purge_disabled_idx"} {
		if !strings.Contains(all, idx) {
			t.Errorf("%s 를 쓰지 않는다:\n%s", idx, all)
		}
	}
}
