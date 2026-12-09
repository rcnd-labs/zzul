package link

import (
	"testing"
	"time"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
)

func TestPurge(t *testing.T) {
	s, clk, _ := setup(t)
	ctx := t.Context()
	const retention = 48 * time.Hour
	create := func(code string) Created {
		t.Helper()
		req := CreateRequest{GroupID: "g", TargetURL: "https://example.com/" + code}
		if code != "" {
			req.Code = &code
		}
		c, err := s.Create(ctx, who, req)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	status := func(id string, st model.Status) {
		t.Helper()
		if _, err := s.SetStatus(ctx, who, id, st); err != nil {
			t.Fatal(err)
		}
	}
	purge := func(want int) {
		t.Helper()
		if n, err := s.Purge(ctx, retention); err != nil || n != want {
			t.Fatalf("purged %d %v, want %d", n, err, want)
		}
	}
	expired, off, back, live := create(""), create("off"), create("back"), create("live")
	if _, err := s.UpdateTarget(ctx, who, live.LinkID, "https://example.com/new"); err != nil {
		t.Fatal(err)
	}
	status(off.LinkID, model.StatusDisabled)
	status(back.LinkID, model.StatusDisabled)

	clk.Advance(retention - time.Hour)
	// 중지한 링크의 목적지를 바꿔도 중지한 시각은 그대로이다.
	if _, err := s.UpdateTarget(ctx, who, off.LinkID, "https://example.com/changed"); err != nil {
		t.Fatal(err)
	}
	status(back.LinkID, model.StatusActive)
	purge(0)
	clk.Advance(time.Hour)
	purge(1) // 중지한 링크
	clk.Advance(time.Hour)
	purge(1) // 1시간 뒤에 만료한 임의 코드
	purge(0)

	for _, c := range []Created{expired, off} {
		d, err := s.Get(ctx, who, c.LinkID)
		if err != nil || d.TargetURL != "" || len(d.History) != 0 || d.PurgedAt.IsZero() || d.Code != c.Code {
			t.Fatalf("%+v %v", d, err)
		}
	}
	_, err := s.Resolve(ctx, key, expired.ShortURL)
	wantCode(t, err, model.CodeLinkExpired)
	_, err = s.Resolve(ctx, key, off.ShortURL)
	wantCode(t, err, model.CodeLinkDisabled)
	_, err = s.SetStatus(ctx, who, off.LinkID, model.StatusActive)
	wantCode(t, err, model.CodeLinkPurged)
	_, err = s.UpdateTarget(ctx, who, off.LinkID, "https://example.com/x")
	wantCode(t, err, model.CodeLinkPurged)
	code := "off"
	_, err = s.Create(ctx, who, CreateRequest{GroupID: "g", TargetURL: "https://example.com/", Code: &code})
	wantCode(t, err, model.CodeCodeAlreadyUsed)
	if d, err := s.Get(ctx, who, live.LinkID); err != nil || len(d.History) != 1 || d.TargetURL == "" {
		t.Fatalf("live: %+v %v", d, err)
	}
}
