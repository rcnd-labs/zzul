// Package forward 는 웹 서버가 접속한 주소를 목적지로 바꾸고 클릭을 모아 보내는 일을 맡는다.
package forward

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/rcnd-labs/rcnd-common/clocks"
	"github.com/rcnd-labs/rcnd-common/dss"

	"github.com/gtcheols/rcnd-zzul/internal/base/code"
	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/exts/zzulapi"
)

const reportBatch = 1000 // ReportClicks 한 번의 건수

// Options 는 캐시와 클릭 모음의 설정이다.
type Options struct {
	CacheTTL    time.Duration // 0 이면 캐시하지 않는다
	NegativeTTL time.Duration // 없음·중지·만료의 보관 시간
	MaxEntries  int
	MaxPending  int // 보내지 못한 단축 URL 의 상한. 넘으면 버린다
}

type entry struct {
	target string
	err    error
	until  time.Time
}

// Service 는 전달 판정이다.
type Service struct {
	api   zzulapi.Client
	clk   clocks.Clock
	opts  Options
	cache *dss.LRUCacheStore[entry] // 캐시를 끄면 nil

	mu      sync.Mutex
	pending map[string]model.ClickCount // 단축 URL → 보내지 않은 클릭
	dropped int64
	flush   sync.Mutex // 마지막 보고가 진행 중인 보고를 기다리게 한다
}

// New 는 Service 를 만든다.
func New(api zzulapi.Client, clk clocks.Clock, opts Options) *Service {
	s := &Service{api: api, clk: clk, opts: opts, pending: map[string]model.ClickCount{}}
	if opts.CacheTTL > 0 && opts.MaxEntries > 0 {
		s.cache = dss.NewLRUCacheStore[entry](opts.MaxEntries)
	}
	return s
}

// Valid 는 경로가 코드 형식인지 본다. 아니면 API 를 부를 것이 없다.
func Valid(path string) bool {
	c, ok := strings.CutPrefix(path, "/")
	return ok && code.Valid(c)
}

// Found 는 전달할 링크이다.
type Found struct {
	ShortURL string // Click 에 넘긴다
	Target   string
}

// Target 은 접속한 host 와 경로의 목적지를 돌려준다.
func (s *Service) Target(ctx context.Context, host, path string) (Found, error) {
	if host == "" || !Valid(path) {
		return Found{}, model.ErrLinkNotFound
	}
	// API 는 scheme 의 기본 포트만 떼므로, 80 을 붙여 온 접속은 http 로 보낸다.
	scheme := "https://"
	if strings.HasSuffix(host, ":80") {
		scheme = "http://"
	}
	out := Found{ShortURL: scheme + host + path}
	now := s.clk.Now()
	if s.cache != nil {
		if e, ok := s.cache.Get(out.ShortURL); ok && now.Before(e.until) {
			out.Target = e.target
			return out, e.err
		}
	}
	r, err := s.api.Resolve(ctx, out.ShortURL)
	s.remember(out.ShortURL, r, err, now)
	out.Target = r.TargetURL
	return out, err
}

// remember 는 판정을 보관한다. 시각은 호출 전의 now 부터 센다. (반영 지연이 TTL 을 넘지 않게 함)
func (s *Service) remember(shortURL string, r model.Resolved, err error, now time.Time) {
	if s.cache == nil {
		return
	}
	e := entry{target: r.TargetURL, err: err, until: now.Add(s.opts.CacheTTL)}
	if err != nil {
		// 일시 오류와 키 오류는 보관하지 않는다.
		me, ok := errors.AsType[*model.Error](err)
		if !ok || (me.Code != model.CodeLinkNotFound && me.Code != model.CodeLinkDisabled && me.Code != model.CodeLinkExpired) {
			return
		}
		e.until = now.Add(s.opts.NegativeTTL)
	} else if !r.ExpiresAt.IsZero() && r.ExpiresAt.Before(e.until) {
		e.until = r.ExpiresAt
	}
	if now.Before(e.until) {
		s.cache.Put(shortURL, e)
	}
}

// Click 은 전달 한 번을 모은다.
func (s *Service) Click(shortURL string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.addLocked(model.ClickCount{ShortURL: shortURL, Clicks: 1, LastClickedAt: s.clk.Now().UTC().Truncate(time.Second)})
}

func (s *Service) addLocked(c model.ClickCount) {
	sum, ok := s.pending[c.ShortURL]
	if !ok {
		if len(s.pending) >= s.opts.MaxPending {
			s.dropped += c.Clicks
			return
		}
		sum.ShortURL = c.ShortURL
	}
	sum.Clicks += c.Clicks
	if sum.LastClickedAt.Before(c.LastClickedAt) {
		sum.LastClickedAt = c.LastClickedAt
	}
	s.pending[c.ShortURL] = sum
}

// Flush 는 모은 클릭을 보내고, 그동안 상한을 넘어 버린 수를 돌려준다. 보내지 못한 것은 다음에 다시 보낸다.
func (s *Service) Flush(ctx context.Context) (dropped int64, err error) {
	s.flush.Lock()
	defer s.flush.Unlock()
	s.mu.Lock()
	items := make([]model.ClickCount, 0, len(s.pending))
	for _, c := range s.pending {
		items = append(items, c)
	}
	s.pending = map[string]model.ClickCount{}
	dropped, s.dropped = s.dropped, 0
	s.mu.Unlock()

	for len(items) > 0 {
		n := min(len(items), reportBatch)
		if err = s.api.ReportClicks(ctx, items[:n]); err != nil {
			s.mu.Lock()
			defer s.mu.Unlock()
			for _, c := range items {
				s.addLocked(c)
			}
			return dropped, err
		}
		items = items[n:]
	}
	return dropped, nil
}
