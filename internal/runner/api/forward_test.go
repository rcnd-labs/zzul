package api

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gtcheols/rcnd-zzul/internal/base/config"
	"github.com/gtcheols/rcnd-zzul/internal/runner/web"
	"github.com/gtcheols/rcnd-zzul/internal/service/auth"
)

// API 서버와 웹 서버를 함께 띄워 생성 → 전달 → 중지 → API 중단을 확인한다.
func TestForwardThroughWeb(t *testing.T) {
	hash, err := auth.HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	r := New()
	err = r.open(t.Context(), &config.APIConfig{
		AppID: "t", Listen: "127.0.0.1:0", StorePath: filepath.Join(t.TempDir(), "z.db"),
		RandomLength: 7, Reserved: config.DefaultReserved(), MinTTL: 5 * time.Minute, FlushInterval: time.Minute,
		SessionTTL: time.Hour, SessionKey: strings.Repeat("k", 32), Accounts: map[string]string{"admin": hash},
	})
	if err != nil {
		t.Fatal(err)
	}
	stopped := false
	defer func() {
		if !stopped {
			r.Finalize(t.Context())
		}
	}()
	if err := r.Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	c := client{t: t, base: "https://" + r.srv.Addr(), http: &http.Client{Jar: jar, Transport: plain{}}}
	c.call("POST", "/admin/api/login", `{"id":"admin","password":"correct horse"}`, "", "", 204)
	siteID := c.call("POST", "/admin/api/sites", `{"site_name":"s","base_url":"https://s.example.com"}`, "", "", 201)["site_id"].(string)
	c.call("POST", "/admin/api/sites/"+siteID+"/groups", `{"group_id":"g","group_name":"g","link_ttl":"1h"}`, "", "", 201)
	resolveKey := c.call("POST", "/admin/api/keys", `{"key_name":"r","permission_type":"resolve"}`, "", "", 201)["api_key"].(string)
	linkID := c.call("POST", "/admin/api/links",
		`{"site_id":"`+siteID+`","group_id":"g","code":"guide","target_url":"https://example.com/g?a=1"}`, "", "", 201)["link_id"].(string)

	w := web.New()
	w.Configure(&config.WebConfig{
		AppID: "w", Listen: "127.0.0.1:0", APIURL: "http://" + r.srv.Addr(), APIKey: resolveKey,
		APITimeout: 2 * time.Second, TrustedProxyHops: 1, NotFoundPerMinute: 30, MaxPending: 10,
	})
	if err := w.Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	defer func() { w.Finalize(t.Context()) }()

	noFollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	open := func(path string, want int) string {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), "GET", "http://"+w.Addr()+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Host = "S.example.com"
		res, err := noFollow.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != want {
			t.Fatalf("%s: %d, want %d (%v) %s", path, res.StatusCode, want, err, b)
		}
		return res.Header.Get("Location")
	}
	if got := open("/guide", 302); got != "https://example.com/g?a=1" {
		t.Fatal(got)
	}
	open("/none", 404)
	st := c.call("GET", "/admin/api/status", "", "", "", 200)
	webs := st["web_servers"].([]any)
	if st["requests_1h"].(float64) != 2 || st["errors_1h"].(float64) != 0 || st["resolve_p95_ms"] == nil ||
		len(webs) != 1 || webs[0].(map[string]any)["id"] != "w" {
		t.Fatalf("status: %v", st)
	}
	if st["replica"].(map[string]any)["enabled"] != false {
		t.Fatalf("replica: %v", st)
	}
	c.call("POST", "/admin/api/links/"+linkID+"/disable", "", "", "", 200)
	open("/guide", 410)

	// 웹 서버가 종료하며 보낸 클릭이 링크에 반영된다. 열리지 않은 접속은 세지 않는다.
	w.Finalize(t.Context())
	if err := r.clicks.Flush(t.Context()); err != nil {
		t.Fatal(err)
	}
	got := c.call("GET", "/admin/api/links/"+linkID, "", "", "", 200)
	if got["clicks"].(float64) != 1 || got["last_clicked_at"] == nil || got["purged_at"] != nil {
		t.Fatalf("clicks: %v", got)
	}
	w = web.New()
	w.Configure(&config.WebConfig{AppID: "w", Listen: "127.0.0.1:0", APIURL: "http://" + r.srv.Addr(), APIKey: resolveKey,
		APITimeout: 2 * time.Second})
	if err := w.Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	r.Finalize(t.Context())
	stopped = true
	open("/guide", 503)
}
