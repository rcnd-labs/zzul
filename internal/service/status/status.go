// Package status 는 대시보드의 상태 지표를 맡는다. 요청 지표는 메모리에만 두며 서버를 시작한 뒤의 값이다.
package status

import (
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/rcnd-labs/rcnd-common/clocks"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/repository"
)

const (
	window = 60 // 1분 구간의 수 (1시간)

	// 지연은 0.1ms 부터 25% 씩 커지는 칸에 센다. 마지막 칸은 약 10초 이상이다.
	firstBound = 100 * time.Microsecond
	growth     = 1.25
	bins       = 53

	maxWebServers = 100
	maxWebID      = 100
)

type bucket struct {
	minute   int64
	requests int
	errors   int
	resolve  [bins]int
	web      map[string]int
}

// Service 는 요청 지표를 모은다.
type Service struct {
	repo    *repository.Repository
	clk     clocks.Clock
	version string
	started time.Time

	mu      sync.Mutex
	buckets [window]bucket
	lastWeb map[string]time.Time
}

// New 는 Service 를 만든다.
func New(repo *repository.Repository, clk clocks.Clock, version string) *Service {
	return &Service{repo: repo, clk: clk, version: version, started: clk.Now(), lastWeb: map[string]time.Time{}}
}

func (s *Service) current() *bucket {
	m := s.clk.Now().Unix() / 60
	b := &s.buckets[m%window]
	if b.minute != m {
		*b = bucket{minute: m}
	}
	return b
}

// Request 는 외부 API 요청 하나를 센다. failed 는 서버 쪽 실패(5xx)이다.
func (s *Service) Request(failed bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b := s.current()
	b.requests++
	if failed {
		b.errors++
	}
}

// Resolve 는 복원 한 번의 처리 시간을 센다. webID 는 웹 서버가 알린 이름이며 비어 있을 수 있다.
func (s *Service) Resolve(d time.Duration, webID string) {
	i := 0
	if d > firstBound {
		i = min(int(math.Ceil(math.Log(float64(d)/float64(firstBound))/math.Log(growth))), bins-1)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	b := s.current()
	b.resolve[i]++
	if webID == "" || len(webID) > maxWebID {
		return
	}
	if _, known := s.lastWeb[webID]; !known && len(s.lastWeb) >= maxWebServers {
		return
	}
	s.lastWeb[webID] = s.clk.Now()
	if b.web == nil {
		b.web = map[string]int{}
	}
	b.web[webID]++
}

// WebServer 는 복원을 요청한 웹 서버이다.
type WebServer struct {
	ID       string
	LastAt   time.Time
	Requests int // 최근 1시간
}

// Report 는 대시보드의 내용이다.
type Report struct {
	Version    string
	StartedAt  time.Time
	Requests   int            // 최근 1시간
	Errors     int            // 최근 1시간
	ResolveP95 *time.Duration // 복원이 없었으면 nil. 칸의 위 경계라 실제보다 최대 25% 크다
	Storage    model.RepositoryStatus
	WebServers []WebServer
}

// Report 는 지금의 상태를 돌려준다.
func (s *Service) Report() Report {
	out := Report{Version: s.version, StartedAt: s.started, Storage: s.repo.Status()}

	s.mu.Lock()
	defer s.mu.Unlock()
	oldest := s.clk.Now().Unix()/60 - window + 1
	var hist [bins]int
	total := 0
	web := map[string]int{}
	for i := range s.buckets {
		b := &s.buckets[i]
		if b.minute < oldest {
			continue
		}
		out.Requests += b.requests
		out.Errors += b.errors
		for j, n := range b.resolve {
			hist[j] += n
			total += n
		}
		for id, n := range b.web {
			web[id] += n
		}
	}
	if total > 0 {
		need, seen := (total*95+99)/100, 0
		for i, n := range hist {
			if seen += n; seen >= need {
				d := time.Duration(float64(firstBound) * math.Pow(growth, float64(i)))
				out.ResolveP95 = &d
				break
			}
		}
	}
	for id, at := range s.lastWeb {
		out.WebServers = append(out.WebServers, WebServer{ID: id, LastAt: at, Requests: web[id]})
	}
	slices.SortFunc(out.WebServers, func(a, b WebServer) int { return strings.Compare(a.ID, b.ID) })
	return out
}
