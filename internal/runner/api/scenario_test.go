package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gtcheols/rcnd-zzul/internal/base/config"
	"github.com/gtcheols/rcnd-zzul/internal/service/auth"
)

type client struct {
	t    *testing.T
	http *http.Client
	base string
}

// call 은 요청을 보내고 상태를 확인한 뒤 JSON 본문을 돌려준다.
func (c client) call(method, path, body, apiKey, origin string, want int) map[string]any {
	c.t.Helper()
	req, err := http.NewRequestWithContext(c.t.Context(), method, c.base+path, strings.NewReader(body))
	if err != nil {
		c.t.Fatal(err)
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	if res.StatusCode != want {
		c.t.Fatalf("%s %s: status %d, want %d: %s", method, path, res.StatusCode, want, b)
	}
	out := map[string]any{}
	if len(b) > 0 {
		if err := json.Unmarshal(b, &out); err != nil {
			c.t.Fatalf("%s %s: %v: %s", method, path, err, b)
		}
	}
	return out
}

func TestRegisterCreateResolve(t *testing.T) {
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
	defer r.Finalize(t.Context())
	if err := r.Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	// Secure 쿠키를 평문 시험 서버에도 보내도록 저장과 전송에는 https 주소를 쓰는 transport 를 끼운다.
	c := client{t: t, base: "https://" + r.srv.Addr(), http: &http.Client{Jar: jar, Transport: plain{}}}

	c.call("GET", "/admin/api/sites", "", "", "", 401)
	c.call("POST", "/admin/api/login", `{"id":"admin","password":"nope"}`, "", "", 401)
	c.call("POST", "/admin/api/login", `{"id":"admin","password":"correct horse"}`, "", "", 204)

	siteBody := `{"site_name":"main","base_url":"https://S.example.com/"}`
	c.call("POST", "/admin/api/sites", siteBody, "", "https://evil.test", 403)
	site := c.call("POST", "/admin/api/sites", siteBody, "", "", 201)
	c.call("POST", "/admin/api/sites", siteBody, "", "", 409)
	siteID := site["site_id"].(string)
	groups := "/admin/api/sites/" + siteID + "/groups"
	c.call("POST", groups, `{"group_id":"notice","group_name":"n","link_ttl":"72h"}`, "", "", 201)
	c.call("POST", groups, `{"group_id":"notice","group_name":"n","link_ttl":"72h"}`, "", "", 409)
	c.call("POST", groups, `{"group_id":"short","group_name":"n","link_ttl":"1m"}`, "", "", 400)

	newKey := func(body string) (string, string) {
		k := c.call("POST", "/admin/api/keys", body, "", "", 201)
		return k["api_key"].(string), k["key_id"].(string)
	}
	write, writeID := newKey(`{"key_name":"w","permission_type":"write","site_id":"` + siteID + `"}`)
	resolve, _ := newKey(`{"key_name":"r","permission_type":"resolve"}`)

	create := `{"group_id":"notice","target_url":"https://example.com/e?u=abc"}`
	c.call("POST", "/v1/links", create, "", "", 401)
	c.call("POST", "/v1/links", create, resolve, "", 403)
	c.call("POST", "/v1/links", `{"group_id":"none","target_url":"https://example.com"}`, write, "", 403)
	c.call("POST", "/v1/links", `{`, write, "", 400)
	made := c.call("POST", "/v1/links", create, write, "", 201)
	if made["code_type"] != "random" || len(made["code"].(string)) != 7 || made["expires_at"] == nil {
		t.Fatalf("random link: %v", made)
	}
	aliasBody := `{"group_id":"notice","target_url":"https://example.com/p","code":"summer-sale"}`
	alias := c.call("POST", "/v1/links", aliasBody, write, "", 201)
	if alias["short_url"] != "https://s.example.com/summer-sale" || alias["expires_at"] != nil {
		t.Fatalf("alias link: %v", alias)
	}
	if got := c.call("POST", "/v1/links", aliasBody, write, "", 409); got["code"] != "CODE_ALREADY_USED" || got["request_id"] == "" {
		t.Fatalf("duplicate: %v", got)
	}
	c.call("POST", "/v1/links", `{"group_id":"notice","target_url":"https://example.com","code":"Admin"}`, write, "", 400)

	batch := c.call("POST", "/v1/links/batch", `{"group_id":"notice","items":[{"target_url":"https://example.com/b1"},`+
		`{"target_url":"https://example.com/b2","ttl":"soon"},{"target_url":"https://example.com/b3","code":"summer-sale"}]}`, write, "", 200)
	results := batch["results"].([]any)
	codeOf := func(i int) any { return results[i].(map[string]any)["error"].(map[string]any)["code"] }
	if len(results) != 3 || results[0].(map[string]any)["link"] == nil || codeOf(1) != "BAD_REQUEST" || codeOf(2) != "CODE_ALREADY_USED" {
		t.Fatalf("batch: %v", batch)
	}
	c.call("POST", "/v1/links/batch", `{"group_id":"notice","items":[]}`, write, "", 400)
	c.call("POST", "/v1/links/batch", `{"group_id":"notice","items":[{"target_url":"https://example.com"}]}`, resolve, "", 403)
	// 일괄 생성은 64KB 를 넘는 본문을 받는다.
	long := `{"target_url":"https://example.com/` + strings.Repeat("a", 2000) + `"}`
	c.call("POST", "/v1/links/batch", `{"group_id":"notice","items":[`+strings.Repeat(long+",", 99)+long+`]}`, write, "", 200)

	patched := c.call("PATCH", "/admin/api/sites/"+siteID, `{"allowed_domains":["Example.com"]}`, "", "", 200)
	if d := patched["allowed_domains"].([]any); len(d) != 1 || d[0] != "example.com" {
		t.Fatalf("domains: %v", patched)
	}
	if got := c.call("POST", "/v1/links", `{"group_id":"notice","target_url":"https://evil.test"}`, write, "", 403); got["code"] != "TARGET_DOMAIN_NOT_ALLOWED" {
		t.Fatalf("domain: %v", got)
	}
	c.call("PATCH", "/admin/api/sites/"+siteID, `{"allowed_domains":[]}`, "", "", 200)

	resolveURL := func(short string) string { return "/v1/resolve?short_url=" + url.QueryEscape(short) }
	for _, k := range []string{resolve, write} {
		got := c.call("GET", resolveURL(made["short_url"].(string)), "", k, "", 200)
		if got["target_url"] != "https://example.com/e?u=abc" {
			t.Fatalf("resolve: %v", got)
		}
	}
	c.call("GET", resolveURL("https://s.example.com/SUMMER-SALE"), "", resolve, "", 404)
	c.call("GET", resolveURL("https://other.example.com/summer-sale"), "", resolve, "", 404)
	c.call("GET", "/v1/nothing", "", resolve, "", 404)

	// 링크 관리 : 외부 API 와 관리 API
	one := "/v1/links/" + alias["link_id"].(string)
	c.call("GET", one, "", resolve, "", 403)
	c.call("PUT", one+"/target", `{"target_url":"https://example.com/p2"}`, write, "", 200)
	c.call("PUT", "/v1/links/"+made["link_id"].(string)+"/target", `{"target_url":"https://example.com"}`, write, "", 409)
	if got := c.call("POST", one+"/disable", "", write, "", 200); got["status_type"] != "disabled" || len(got["history"].([]any)) != 2 {
		t.Fatalf("disable: %v", got)
	}
	c.call("GET", resolveURL("https://s.example.com/summer-sale"), "", resolve, "", 410)
	c.call("POST", one+"/enable", "", write, "", 200)
	if got := c.call("GET", "/v1/links?limit=1", "", write, "", 200); len(got["items"].([]any)) != 1 || got["next_cursor"] == nil {
		t.Fatalf("list: %v", got)
	}
	c.call("GET", "/v1/links?limit=0", "", write, "", 400)
	c.call("GET", "/v1/links/none", "", write, "", 404)

	adminOne := "/admin/api/links/" + alias["link_id"].(string)
	c.call("POST", adminOne+"/disable", "", "", "https://evil.test", 403)
	got := c.call("POST", adminOne+"/disable", "", "", "", 200)
	if actor := got["history"].([]any)[0].(map[string]any)["actor"]; actor != "admin:admin" {
		t.Fatalf("actor: %v", actor)
	}
	c.call("PUT", adminOne+"/target", `{"target_url":"https://example.com/p3"}`, "", "", 200)
	c.call("POST", adminOne+"/enable", "", "", "", 200)
	c.call("GET", "/admin/api/links?q=summer&site_id="+siteID, "", "", "", 200)
	c.call("POST", "/admin/api/links", `{"site_id":"`+siteID+`","group_id":"notice","target_url":"https://example.com/by-admin"}`, "", "", 201)
	c.call("POST", "/admin/api/links", `{"group_id":"notice","target_url":"https://example.com"}`, "", "", 400)

	// 기준 주소 변경 : 새 주소로 열린다. 다른 사이트가 지금 쓰는 주소로는 바꿀 수 없다.
	sitePath := "/admin/api/sites/" + siteID
	c.call("PATCH", sitePath, `{"base_url":"https://go.example.com"}`, "", "", 200)
	c.call("GET", resolveURL("https://go.example.com/summer-sale"), "", resolve, "", 200)
	c.call("GET", resolveURL("https://s.example.com/summer-sale"), "", resolve, "", 404)
	c.call("POST", "/admin/api/sites", `{"site_name":"o","base_url":"https://go.example.com"}`, "", "", 409)
	other := c.call("POST", "/admin/api/sites", `{"site_name":"o","base_url":"https://other.example.com"}`, "", "", 201)
	c.call("PATCH", "/admin/api/sites/"+other["site_id"].(string), `{"base_url":"https://go.example.com"}`, "", "", 409)
	c.call("PATCH", sitePath, `{"base_url":"https://s.example.com/path"}`, "", "", 400)
	c.call("PATCH", sitePath, `{"base_url":"https://s.example.com"}`, "", "", 200)
	c.call("GET", resolveURL("https://s.example.com/summer-sale"), "", resolve, "", 200)

	c.call("PATCH", groups+"/notice", `{"status_type":"disabled"}`, "", "", 200)
	c.call("GET", resolveURL("https://s.example.com/summer-sale"), "", resolve, "", 410)
	c.call("POST", "/v1/links", create, write, "", 409)

	c.call("DELETE", "/admin/api/keys/"+writeID, "", "", "", 204)
	c.call("POST", "/v1/links", create, write, "", 401)
	c.call("POST", "/admin/api/logout", "", "", "", 204)
	c.call("GET", "/admin/api/keys", "", "", "", 401)
	c.call("GET", "/admin/api/links", "", "", "", 401)
}

type plain struct{}

func (plain) RoundTrip(req *http.Request) (*http.Response, error) {
	r := req.Clone(req.Context())
	r.URL.Scheme = "http"
	res, err := http.DefaultTransport.RoundTrip(r)
	if res != nil {
		res.Request = req
	}
	return res, err
}
