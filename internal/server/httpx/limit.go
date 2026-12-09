package httpx

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/rcnd-labs/rcnd-common/clocks"
)

// ClientIP 는 접속 IP 이다. hops 는 앞에 있는 신뢰하는 프록시의 수이며,
// X-Forwarded-For 의 오른쪽에서 hops 번째 값을 쓴다. 그 왼쪽은 접속자가 지어낼 수 있다.
func ClientIP(r *http.Request, hops int) string {
	if hops > 0 {
		var list []string
		for _, v := range r.Header.Values("X-Forwarded-For") {
			list = append(list, strings.Split(v, ",")...)
		}
		if len(list) >= hops {
			if ip, err := netip.ParseAddr(strings.TrimSpace(list[len(list)-hops])); err == nil {
				return ip.String()
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// Limiter 는 IP 별 횟수를 1분 구간으로 센다. 구간이 바뀌면 모두 버리며 어디에도 저장하지 않는다.
type Limiter struct {
	clk   clocks.Clock
	limit int // 0 이면 제한하지 않는다

	mu     sync.Mutex
	window time.Time
	counts map[string]int
}

// NewLimiter 는 1분에 limit 번까지 허용하는 Limiter 를 만든다.
func NewLimiter(clk clocks.Clock, limit int) *Limiter { return &Limiter{clk: clk, limit: limit} }

// subscriber 는 IPv6 를 /64 로 묶는다. (한 접속자가 주소를 바꿔 가며 시도할 수 있음)
func subscriber(ip string) string {
	if a, err := netip.ParseAddr(ip); err == nil && a.Is6() && !a.Is4In6() {
		if p, err := a.Prefix(64); err == nil {
			return p.String()
		}
	}
	return ip
}

func (l *Limiter) roll() {
	if w := l.clk.Now().Truncate(time.Minute); !w.Equal(l.window) {
		l.window, l.counts = w, map[string]int{}
	}
}

// Exceeded 는 이번 구간에 한도를 다 썼는지 본다.
func (l *Limiter) Exceeded(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.roll()
	return l.limit > 0 && l.counts[subscriber(ip)] >= l.limit
}

// Add 는 한 번을 센다.
func (l *Limiter) Add(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.roll()
	l.counts[subscriber(ip)]++
}
