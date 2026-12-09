// Package load 는 성능 측정 도구(zzul-load)의 명령을 조립한다. 배포판에는 넣지 않는다.
package load

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/rcnd-labs/rcnd-common/apps"

	"github.com/gtcheols/rcnd-zzul/internal/base/code"
	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/repository"
	"github.com/gtcheols/rcnd-zzul/internal/repository/replica/noop"
	"github.com/gtcheols/rcnd-zzul/internal/repository/store"
	"github.com/gtcheols/rcnd-zzul/internal/repository/store/sqlite"
	"github.com/gtcheols/rcnd-zzul/internal/runner/lock"
	"github.com/gtcheols/rcnd-zzul/internal/service/auth"
)

const (
	seedBatch   = 1000
	seedBaseURL = "https://load.test"
	groupID     = "load"
	sampleEvery = 100 // 만든 링크 중 몇 개마다 하나를 목록에 남길지
)

// Options 는 zzul-load 의 실행 옵션이다.
func Options() []apps.AppOption {
	flag := func(name, def, desc string) apps.CommandOption {
		return apps.WithCmdFlag(apps.FlagTypeString, name, def, desc, name)
	}
	return []apps.AppOption{
		apps.WithConfigRequired(false),
		apps.WithCommand("seed", "서버를 멈춘 상태에서 DB 에 링크를 채우고 시험용 키를 만든다", seed,
			flag("db", "./data/zzul.db", "DB 파일"), flag("count", "1000000", "링크 수"),
			flag("out", "load.txt", "키와 단축 URL 표본을 쓸 파일")),
		apps.WithCommand("run", "일정한 속도로 요청을 보내고 지연을 잰다", run,
			flag("url", "http://127.0.0.1:8080", "API 서버 주소"), flag("in", "load.txt", "seed 가 만든 파일"),
			flag("op", "resolve", "resolve 또는 create"), flag("rate", "300", "초당 요청 수"),
			flag("duration", "60s", "시간"), flag("concurrency", "64", "동시 요청 수")),
	}
}

func intFlag(name string) (int, error) {
	n, err := strconv.Atoi(apps.GetConfStr(name, ""))
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("--%s must be a positive number", name)
	}
	return n, nil
}

func newID() string { return ulid.Make().String() }

func seed(ctx context.Context) (err error) {
	count, err := intFlag("count")
	if err != nil {
		return err
	}
	path := apps.GetConfStr("db", "")
	unlock, err := lock.File(path + ".lock")
	if err != nil {
		return err
	}
	defer func() { _ = unlock() }()
	repo, err := repository.Open(ctx, path, repository.Deps{
		OpenStore: func(ctx context.Context, p string) (store.Store, error) { return sqlite.Open(ctx, p) },
		Replica:   noop.Replicator{},
	})
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, repo.Close(ctx)) }()

	out, err := os.OpenFile(apps.GetConfStr("out", ""), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600) // 키가 들어간다
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, out.Close()) }()

	now := time.Now().UTC().Truncate(time.Second)
	token, hash := auth.NewKey()
	site := model.Site{SiteID: newID(), Name: "load", BaseURL: seedBaseURL, Host: "load.test", Status: model.StatusActive, CreatedAt: now}
	if err := repo.Write(ctx, func(ctx context.Context, tx store.Tx) error {
		return errors.Join(
			tx.InsertSite(ctx, site),
			tx.InsertGroup(ctx, model.Group{SiteID: site.SiteID, GroupID: groupID, Name: "load", LinkTTL: 720 * time.Hour, Status: model.StatusActive, CreatedAt: now}),
			tx.InsertKey(ctx, model.APIKey{KeyID: newID(), Hash: hash, Name: "load", SiteID: site.SiteID, Permission: model.PermissionWrite, CreatedAt: now}),
		)
	}); err != nil {
		return fmt.Errorf("seed (use an empty database): %w", err)
	}
	fmt.Fprintln(out, token)

	for done := 0; done < count; {
		n := min(seedBatch, count-done)
		if err := repo.Write(ctx, func(ctx context.Context, tx store.Tx) error {
			for i := range n {
				c, err := insertRandom(ctx, tx, site.SiteID, now)
				if err != nil {
					return err
				}
				if (done+i)%sampleEvery == 0 {
					fmt.Fprintln(out, seedBaseURL+"/"+c)
				}
			}
			return nil
		}); err != nil {
			return err
		}
		done += n
		if done%100000 == 0 || done == count {
			fmt.Println("seeded", done)
		}
	}
	return nil
}

// insertRandom 은 임의 코드의 링크 하나를 넣는다. 많이 만들면 코드가 겹칠 수 있어 다시 만든다.
func insertRandom(ctx context.Context, tx store.Tx, siteID string, now time.Time) (string, error) {
	for {
		c := code.Random(code.DefaultRandomLength)
		err := tx.InsertLink(ctx, model.Link{
			LinkID: newID(), SiteID: siteID, GroupID: groupID, Code: c, CodeType: model.CodeTypeRandom,
			TargetURL: "https://example.com/events/1234?u=" + c, Status: model.StatusActive,
			ExpiresAt: now.Add(720 * time.Hour), CreatedAt: now, CreatedBy: "load", UpdatedAt: now,
		})
		if !errors.Is(err, model.ErrCodeAlreadyUsed) {
			return c, err
		}
	}
}

func readInput(path string) (key string, urls []string, err error) {
	f, err := os.Open(path)
	if err != nil {
		return "", nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	if sc.Scan() {
		key = sc.Text()
	}
	for sc.Scan() {
		urls = append(urls, sc.Text())
	}
	if key == "" || len(urls) == 0 {
		return "", nil, errors.New("input needs a key and short URLs (zzul-load seed)")
	}
	return key, urls, sc.Err()
}

type result struct {
	latency time.Duration
	status  int // 0 은 전송 실패
}

func run(ctx context.Context) error {
	rate, err := intFlag("rate")
	if err != nil {
		return err
	}
	workers, err := intFlag("concurrency")
	if err != nil {
		return err
	}
	duration, err := time.ParseDuration(apps.GetConfStr("duration", ""))
	if err != nil {
		return err
	}
	key, urls, err := readInput(apps.GetConfStr("in", ""))
	if err != nil {
		return err
	}
	base, op := apps.GetConfStr("url", ""), apps.GetConfStr("op", "")
	if op != "resolve" && op != "create" {
		return errors.New("--op must be resolve or create")
	}
	client := &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{MaxIdleConnsPerHost: workers}}
	send := func() result {
		var req *http.Request
		var err error
		want := http.StatusOK
		if op == "resolve" {
			req, err = http.NewRequestWithContext(ctx, http.MethodGet,
				base+"/v1/resolve?short_url="+url.QueryEscape(urls[rand.IntN(len(urls))]), nil)
		} else {
			want = http.StatusCreated
			body, _ := json.Marshal(map[string]string{"group_id": groupID, "target_url": "https://example.com/load"})
			req, err = http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/links", strings.NewReader(string(body)))
		}
		if err != nil {
			return result{}
		}
		req.Header.Set("Authorization", "Bearer "+key)
		start := time.Now()
		res, err := client.Do(req)
		if err != nil {
			return result{}
		}
		_, _ = io.Copy(io.Discard, res.Body)
		_ = res.Body.Close()
		status := res.StatusCode
		if status == want {
			status = http.StatusOK
		}
		return result{latency: time.Since(start), status: status}
	}

	total := int(duration.Seconds() * float64(rate))
	jobs := make(chan struct{}, total)
	var mu sync.Mutex
	var results []result
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for range jobs {
				r := send()
				mu.Lock()
				results = append(results, r)
				mu.Unlock()
			}
		})
	}
	// 응답이 늦어도 정한 속도로 요청을 쌓는다.
	start := time.Now()
	for i := 0; i < total && ctx.Err() == nil; i++ {
		time.Sleep(time.Until(start.Add(time.Duration(i) * time.Second / time.Duration(rate))))
		jobs <- struct{}{}
	}
	close(jobs)
	wg.Wait()
	report(results, time.Since(start))
	return nil
}

func report(results []result, elapsed time.Duration) {
	var ok []time.Duration
	failed := map[int]int{}
	for _, r := range results {
		if r.status == http.StatusOK {
			ok = append(ok, r.latency)
		} else {
			failed[r.status]++
		}
	}
	slices.Sort(ok)
	pct := func(p float64) time.Duration {
		if len(ok) == 0 {
			return 0
		}
		return ok[int(p*float64(len(ok)-1))].Round(10 * time.Microsecond)
	}
	fmt.Printf("requests=%d ok=%d failed=%v elapsed=%s tps=%.1f p50=%s p95=%s p99=%s max=%s\n",
		len(results), len(ok), failed, elapsed.Round(time.Millisecond), float64(len(ok))/elapsed.Seconds(),
		pct(0.50), pct(0.95), pct(0.99), pct(1))
}
