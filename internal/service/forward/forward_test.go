package forward

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/rcnd-labs/rcnd-common/clocks"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
)

type fake struct {
	asked    int
	result   model.Resolved
	err      error
	reportOK bool
	reported []model.ClickCount
}

func (f *fake) Resolve(context.Context, string) (model.Resolved, error) {
	f.asked++
	return f.result, f.err
}

func (f *fake) ReportClicks(_ context.Context, items []model.ClickCount) error {
	if !f.reportOK {
		return errors.New("down")
	}
	f.reported = append(f.reported, items...)
	return nil
}

func TestCache(t *testing.T) {
	clk := clocks.NewFakeClock(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	api := &fake{}
	s := New(api, clk, Options{CacheTTL: 30 * time.Second, NegativeTTL: 10 * time.Second, MaxEntries: 10, MaxPending: 10})
	ask := func(path string, calls int) {
		t.Helper()
		_, _ = s.Target(t.Context(), "s.test", path)
		if api.asked != calls {
			t.Fatalf("%s: %d calls, want %d", path, api.asked, calls)
		}
	}
	api.result = model.Resolved{TargetURL: "https://example.com/"}
	ask("/ok", 1)
	ask("/ok", 1)
	clk.Advance(30 * time.Second)
	ask("/ok", 2)

	api.result.ExpiresAt = clk.Now().Add(5 * time.Second) // 만료가 TTL 보다 먼저이다
	ask("/soon", 3)
	clk.Advance(5 * time.Second)
	ask("/soon", 4)

	api.result, api.err = model.Resolved{}, model.ErrLinkNotFound
	ask("/none", 5)
	ask("/none", 5)
	clk.Advance(10 * time.Second)
	ask("/none", 6)

	api.err = errors.New("timeout")
	ask("/down", 7)
	ask("/down", 8)

	off := New(api, clk, Options{})
	_, _ = off.Target(t.Context(), "s.test", "/ok")
	_, _ = off.Target(t.Context(), "s.test", "/ok")
	if api.asked != 10 {
		t.Fatal("캐시를 끄면 매번 부른다", api.asked)
	}
}

func TestClicks(t *testing.T) {
	clk := clocks.NewFakeClock(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	api := &fake{}
	s := New(api, clk, Options{MaxPending: 2})
	s.Click("a")
	s.Click("a")
	s.Click("b")
	s.Click("c") // 상한을 넘는다
	if dropped, err := s.Flush(t.Context()); err == nil || dropped != 1 {
		t.Fatal(dropped, err)
	}
	clk.Advance(time.Second)
	s.Click("a")
	api.reportOK = true
	if _, err := s.Flush(t.Context()); err != nil {
		t.Fatal(err)
	}
	got := map[string]model.ClickCount{}
	for _, c := range api.reported {
		got[c.ShortURL] = c
	}
	if len(got) != 2 || got["a"].Clicks != 3 || got["b"].Clicks != 1 || !got["a"].LastClickedAt.Equal(clk.Now()) {
		t.Fatal(got)
	}
	if _, err := s.Flush(t.Context()); err != nil || len(api.reported) != 2 {
		t.Fatal("다시 보내지 않는다", err)
	}
}
