package link

import (
	"net/url"
	"slices"
	"strings"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
)

// MaxTargetLength 는 목적지 URL 의 최대 길이이다.
const MaxTargetLength = 2048

// Host 는 URL 의 호스트를 비교할 수 있는 형태로 만든다. 소문자이며 끝의 점과 scheme 의 기본 포트를 뺀다.
func Host(u *url.URL) string {
	name := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if strings.Contains(name, ":") { // IPv6
		name = "[" + name + "]"
	}
	port := u.Port()
	if name == "" || port == "" || (u.Scheme == "http" && port == "80") || (u.Scheme == "https" && port == "443") {
		return name
	}
	return name + ":" + port
}

// ParseWebURL 은 http, https 의 절대 URL 을 해석한다. 사용자 정보(user:pass@)는 거부한다.
func ParseWebURL(s string) (*url.URL, bool) {
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || Host(u) == "" {
		return nil, false
	}
	return u, true
}

func parseTarget(s string) (*url.URL, error) {
	if len(s) <= MaxTargetLength {
		if u, ok := ParseWebURL(s); ok {
			return u, nil
		}
	}
	return nil, model.NewError(model.CodeInvalidTargetURL, "target_url must be an absolute http(s) URL without user info, up to 2048 characters", nil)
}

// domainAllowed 는 목적지의 호스트가 목록의 도메인이거나 그 하위 도메인인지 확인한다. 목록이 비면 모두 허용한다.
// 포트는 보지 않는다. domains 는 소문자이며 끝의 점이 없다.
func domainAllowed(domains []string, target *url.URL) bool {
	if len(domains) == 0 {
		return true
	}
	name := strings.TrimSuffix(strings.ToLower(target.Hostname()), ".")
	return slices.ContainsFunc(domains, func(d string) bool {
		return name == d || strings.HasSuffix(name, "."+d)
	})
}
