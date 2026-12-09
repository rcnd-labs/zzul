package web

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/rcnd-labs/rcnd-common/clocks"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/service/forward"
)

type fake struct{ asked []string }

func (f *fake) ReportClicks(context.Context, []model.ClickCount) error { return nil }

func (f *fake) Resolve(_ context.Context, shortURL string) (model.Resolved, error) {
	f.asked = append(f.asked, shortURL)
	switch shortURL[strings.LastIndex(shortURL, "/")+1:] {
	case "ok":
		return model.Resolved{TargetURL: "https://example.com/안내?u=1"}, nil
	case "old":
		return model.Resolved{}, model.NewError(model.CodeLinkExpired, "", nil)
	case "off":
		return model.Resolved{}, model.NewError(model.CodeLinkDisabled, "", nil)
	case "down":
		return model.Resolved{}, errors.New("timeout")
	case "key":
		return model.Resolved{}, model.NewError(model.CodeAPIKeyInvalid, "", nil)
	}
	return model.Resolved{}, model.ErrLinkNotFound
}

func TestForward(t *testing.T) {
	clk := clocks.NewFakeClock(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
	api := &fake{}
	h := New(Deps{Clock: clk, Forward: forward.New(api, clk, forward.Options{MaxPending: 10}), TrustedProxyHops: 1, NotFoundPerMinute: 2})
	do := func(method, path, ip string, want int, text string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, "http://s.test"+path, nil)
		r.Header.Set("X-Forwarded-For", "198.51.100.99, "+ip) // 왼쪽 값은 접속자가 지어낸 것
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want || !strings.Contains(w.Body.String(), text) {
			t.Fatalf("%s %s: %d %q, want %d %q", method, path, w.Code, w.Body.String(), want, text)
		}
		return w
	}
	const ip = "203.0.113.1"
	w := do("GET", "/ok?x=1", ip, 302, "")
	if got := w.Header().Get("Location"); got != "https://example.com/%ec%95%88%eb%82%b4?u=1" {
		t.Fatalf("location %q", got)
	}
	if api.asked[0] != "https://s.test/ok" {
		t.Fatalf("short url %q", api.asked[0])
	}
	do("HEAD", "/ok", ip, 302, "")
	do("GET", "/old", ip, 410, "사용 기간이 끝난")
	do("GET", "/off", ip, 410, "사용이 중지된")
	do("GET", "/down", ip, 503, `<a href="">다시 시도</a>`)
	do("GET", "/key", ip, 503, "지금은 연결할 수 없습니다")
	do("POST", "/ok", ip, 405, "")
	do("GET", "/health/check", ip, 200, "ok")

	calls := len(api.asked)
	for _, path := range []string{"/", "/favicon.ico", "/a/b", "/ok/"} {
		for range 3 {
			do("GET", path, ip, 404, "주소를 찾을 수 없습니다")
		}
	}
	if len(api.asked) != calls {
		t.Fatal("코드 형식이 아닌 경로는 API 를 부르지 않는다")
	}

	do("GET", "/none", ip, 404, "noindex")
	do("GET", "/none", ip, 404, "")
	do("GET", "/ok", ip, 429, "")
	do("GET", "/ok", "203.0.113.2", 302, "")
	clk.Advance(time.Minute)
	do("GET", "/ok", ip, 302, "")
}

func TestHost(t *testing.T) {
	r := httptest.NewRequest("GET", "http://inner:8090/a", nil)
	r.Header.Set("X-Forwarded-Host", "bad.test, s.test")
	if got := host(r, false); got != "inner:8090" {
		t.Fatal(got)
	}
	if got := host(r, true); got != "s.test" {
		t.Fatal(got)
	}
	r.Header.Del("X-Forwarded-Host")
	if got := host(r, true); got != "inner:8090" {
		t.Fatal(got)
	}
}
