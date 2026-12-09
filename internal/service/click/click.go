// Package click 은 API 서버가 보고받은 클릭을 모아 저장한다.
package click

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/rcnd-labs/rcnd-common/clocks"

	"github.com/gtcheols/rcnd-zzul/internal/base/code"
	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/repository"
	"github.com/gtcheols/rcnd-zzul/internal/repository/store"
)

// MaxItems 는 한 번에 보고할 수 있는 단축 URL 수이다.
const MaxItems = 1000

// Report 는 보고받은 단축 URL 하나의 클릭이다. Host, Code 는 단축 URL 을 나눈 값이다.
type Report struct {
	Host   string
	Code   string
	Clicks int64
	Last   time.Time
}

type total struct {
	clicks int64
	last   time.Time
}

// Service 는 클릭을 메모리에 모은다. 비정상 종료하면 저장하지 않은 값은 사라진다.
type Service struct {
	repo *repository.Repository
	clk  clocks.Clock

	mu      sync.Mutex
	pending map[string]total // link_id → 저장하지 않은 클릭
	flush   sync.Mutex       // 마지막 저장이 진행 중인 저장을 기다리게 한다
}

// New 는 Service 를 만든다.
func New(repo *repository.Repository, clk clocks.Clock) *Service {
	return &Service{repo: repo, clk: clk, pending: map[string]total{}}
}

// Add 는 보고를 모은다. 없는 링크, 키의 범위 밖의 링크, 값이 잘못된 항목은 버린다.
func (s *Service) Add(ctx context.Context, key model.APIKey, reports []Report) error {
	now := s.clk.Now().UTC().Truncate(time.Second)
	found := map[string]total{}
	err := s.repo.Read(ctx, func(ctx context.Context, r store.Reader) error {
		for _, p := range reports {
			c, ok := strings.CutPrefix(p.Code, "/")
			if !ok || !code.Valid(c) || p.Clicks <= 0 {
				continue
			}
			l, err := r.GetLinkByCode(ctx, p.Host, c)
			if errors.Is(err, model.ErrLinkNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			if (key.SiteID != "" && key.SiteID != l.SiteID) || (key.GroupID != "" && key.GroupID != l.GroupID) {
				continue
			}
			last := p.Last.UTC().Truncate(time.Second)
			if p.Last.IsZero() || last.After(now) {
				last = now
			}
			add(found, l.LinkID, total{p.Clicks, last})
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, t := range found {
		add(s.pending, id, t)
	}
	return nil
}

func add(m map[string]total, id string, t total) {
	sum := m[id]
	sum.clicks += t.clicks
	if sum.last.Before(t.last) {
		sum.last = t.last
	}
	m[id] = sum
}

// Flush 는 모은 클릭을 저장한다. 실패하면 다음에 다시 시도한다.
func (s *Service) Flush(ctx context.Context) error {
	s.flush.Lock()
	defer s.flush.Unlock()
	s.mu.Lock()
	pending := s.pending
	s.pending = map[string]total{}
	s.mu.Unlock()
	if len(pending) == 0 {
		return nil
	}
	err := s.repo.Write(ctx, func(ctx context.Context, tx store.Tx) error {
		for id, t := range pending {
			if err := tx.AddClicks(ctx, id, t.clicks, t.last); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		for id, t := range pending {
			add(s.pending, id, t)
		}
	}
	return err
}
