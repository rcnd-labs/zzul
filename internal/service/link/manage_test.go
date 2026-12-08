package link

import (
	"testing"
	"time"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
)

func TestManage(t *testing.T) {
	s, clk, _ := setup(t)
	ctx := t.Context()
	alias := "guide"
	a, err := s.Create(ctx, who, CreateRequest{GroupID: "g", TargetURL: "https://example.com/old", Code: &alias})
	if err != nil {
		t.Fatal(err)
	}
	clk.Advance(time.Second)
	r, err := s.Create(ctx, who, CreateRequest{GroupID: "g", TargetURL: "https://example.com/random"})
	if err != nil {
		t.Fatal(err)
	}

	_, err = s.UpdateTarget(ctx, who, r.LinkID, "https://example.com/x")
	wantCode(t, err, model.CodeTargetImmutable)
	_, err = s.UpdateTarget(ctx, who, a.LinkID, "https://s.test/loop")
	wantCode(t, err, model.CodeInvalidTargetURL)

	for range 2 { // 같은 값의 변경은 이력을 남기지 않는다
		if _, err = s.UpdateTarget(ctx, who, a.LinkID, "https://example.com/new"); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := s.Resolve(ctx, key, a.ShortURL); err != nil || got.TargetURL != "https://example.com/new" {
		t.Fatal(got, err)
	}
	if _, err = s.SetStatus(ctx, who, a.LinkID, model.StatusDisabled); err != nil {
		t.Fatal(err)
	}
	_, err = s.Resolve(ctx, key, a.ShortURL)
	wantCode(t, err, model.CodeLinkDisabled)
	d, err := s.SetStatus(ctx, who, a.LinkID, model.StatusActive)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.History) != 3 || d.History[0].Action != model.ActionEnable ||
		d.History[2].OldValue != "https://example.com/old" || d.History[2].Actor != "key:k" {
		t.Fatalf("history: %+v", d.History)
	}

	// 범위 밖의 링크는 없는 것으로 응답한다.
	for _, other := range []Caller{{SiteID: "other"}, {SiteID: "s", GroupID: "other"}} {
		_, err = s.Get(ctx, other, a.LinkID)
		wantCode(t, err, model.CodeLinkNotFound)
		_, err = s.SetStatus(ctx, other, a.LinkID, model.StatusDisabled)
		wantCode(t, err, model.CodeLinkNotFound)
	}
	_, err = s.List(ctx, who, ListRequest{SiteID: "other"})
	wantCode(t, err, model.CodePermissionDenied)

	ids := func(req ListRequest) (out []string) {
		t.Helper()
		page, err := s.List(ctx, who, req)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range page.Links {
			out = append(out, l.Code)
		}
		return out
	}
	check := func(req ListRequest, want ...string) {
		t.Helper()
		got := ids(req)
		if len(got) != len(want) {
			t.Fatalf("%+v: %v, want %v", req, got, want)
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("%+v: %v, want %v", req, got, want)
			}
		}
	}
	check(ListRequest{}, r.Code, "guide")
	check(ListRequest{Query: "gui"}, "guide")
	check(ListRequest{Query: "/random"}, r.Code)
	check(ListRequest{Query: "uide"})
	page, err := s.List(ctx, who, ListRequest{Limit: 1})
	if err != nil || page.Next == "" {
		t.Fatal(page, err)
	}
	check(ListRequest{Limit: 1, Cursor: page.Next}, "guide")

	clk.Advance(2 * time.Hour) // 임의 코드(1h)만 만료
	check(ListRequest{Status: model.StatusExpired}, r.Code)
	check(ListRequest{Status: model.StatusActive}, "guide")
	check(ListRequest{Status: model.StatusDisabled})
}
