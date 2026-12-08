package api

import (
	"bufio"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/gtcheols/rcnd-zzul/internal/base/config"
	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/repository"
	"github.com/gtcheols/rcnd-zzul/internal/repository/store"
)

const childEnv = "ZZUL_TEST_CRASH_DIR"

func replicaConf(dir string) *config.APIConfig {
	return &config.APIConfig{
		AppID: "t", Listen: "127.0.0.1:0", StorePath: filepath.Join(dir, "data", "z.db"),
		ReplicaURL:   "file://" + filepath.Join(dir, "replica"),
		SyncInterval: 100 * time.Millisecond, LagWarn: time.Second, Retention: time.Hour,
		RandomLength: 7, MinTTL: time.Minute,
	}
}

func open(t *testing.T, conf *config.APIConfig) *Runner {
	t.Helper()
	r := New()
	if err := r.open(t.Context(), conf); err != nil {
		t.Fatal(err)
	}
	return r
}

func addSite(ctx context.Context, r *Runner, host string) error {
	return r.repo.Write(ctx, func(ctx context.Context, tx store.Tx) error {
		return tx.InsertSite(ctx, model.Site{SiteID: host, Name: host, BaseURL: "https://" + host, Host: host, Status: model.StatusActive})
	})
}

func hosts(t *testing.T, r *Runner) (out []string) {
	t.Helper()
	err := r.repo.Read(t.Context(), func(ctx context.Context, rd store.Reader) error {
		sites, err := rd.SelectSites(ctx)
		for _, s := range sites {
			out = append(out, s.Host)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func want(t *testing.T, r *Runner, expected ...string) {
	t.Helper()
	if got := hosts(t, r); !equal(got, expected) {
		t.Fatalf("sites = %v, want %v", got, expected)
	}
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func removeData(t *testing.T, conf *config.APIConfig) {
	t.Helper()
	if err := os.RemoveAll(filepath.Dir(conf.StorePath)); err != nil {
		t.Fatal(err)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// DB 를 지워도 복원되고, 복원한 뒤의 변경도 다시 복제된다. 지정 시점으로 되돌릴 수 있다.
func TestRestoreAndContinue(t *testing.T) {
	conf := replicaConf(t.TempDir())
	r := open(t, conf)
	must(t, addSite(t.Context(), r, "a"))
	r.Finalize(t.Context())

	removeData(t, conf)
	r = open(t, conf)
	want(t, r, "a")
	must(t, addSite(t.Context(), r, "b"))
	time.Sleep(1500 * time.Millisecond)
	between := time.Now()
	time.Sleep(1500 * time.Millisecond)
	must(t, addSite(t.Context(), r, "c"))
	r.Finalize(t.Context())

	removeData(t, conf)
	r = open(t, conf)
	want(t, r, "a", "b", "c")
	r.Finalize(t.Context())

	// 지정 시점 복구 : c 이전으로 되돌리고, 기존 파일은 남긴다.
	rep, err := Replicator(conf)
	must(t, err)
	kept, err := repository.RestoreAt(t.Context(), conf.StorePath, rep, between, ".old")
	must(t, err)
	if _, err := os.Stat(kept); err != nil {
		t.Fatal("기존 DB 가 남아 있어야 한다:", err)
	}
	r = open(t, conf)
	want(t, r, "a", "b")
	must(t, addSite(t.Context(), r, "d"))
	r.Finalize(t.Context())

	// 되돌린 뒤의 이력이 최신 상태가 된다.
	removeData(t, conf)
	r = open(t, conf)
	want(t, r, "a", "b", "d")
	r.Finalize(t.Context())
}

// 복제본에 파일이 있는데 복원할 수 없으면 빈 DB 로 시작하지 않는다.
func TestBrokenReplicaStopsStartup(t *testing.T) {
	dir := t.TempDir()
	conf := replicaConf(dir)
	r := open(t, conf)
	must(t, addSite(t.Context(), r, "a"))
	r.Finalize(t.Context())
	removeData(t, conf)
	must(t, filepath.WalkDir(filepath.Join(dir, "replica"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		return os.WriteFile(p, []byte("broken"), 0o600)
	}))

	broken := New()
	defer broken.Finalize(t.Context())
	if err := broken.open(t.Context(), conf); err == nil {
		t.Fatal("복원에 실패하면 기동하지 않아야 한다")
	}
	if _, err := os.Stat(conf.StorePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("DB 파일을 만들면 안 된다:", err)
	}
}

// 복제에 실패해도 쓰기는 성공하고 지연으로 표시한다.
func TestServesWhileReplicationFails(t *testing.T) {
	dir := t.TempDir()
	conf := replicaConf(dir)
	// 복제본 경로 자리에 파일을 두면 쓸 수 없다. DB 가 이미 있어야 복원을 시도하지 않는다.
	local := *conf
	local.ReplicaURL = ""
	open(t, &local).Finalize(t.Context())
	must(t, os.WriteFile(filepath.Join(dir, "replica"), nil, 0o600))

	r := open(t, conf)
	defer r.Finalize(t.Context())
	must(t, addSite(t.Context(), r, "a"))
	deadline := time.Now().Add(10 * time.Second)
	for !r.repo.Status().Replica.Lagging {
		if time.Now().After(deadline) {
			t.Fatalf("지연으로 표시되어야 한다: %+v", r.repo.Status())
		}
		time.Sleep(100 * time.Millisecond)
	}
	must(t, addSite(t.Context(), r, "b"))
	want(t, r, "a", "b")
}

// 성공을 확인한 변경은 프로세스를 강제 종료해도 남고, 복제본에도 반영되어 있다. (NFR-R1, NFR-R5)
func TestSurvivesKill(t *testing.T) {
	if dir := os.Getenv(childEnv); dir != "" {
		r := open(t, replicaConf(dir))
		must(t, addSite(t.Context(), r, "a"))
		time.Sleep(2 * time.Second)
		must(t, addSite(t.Context(), r, "b"))
		os.Stdout.WriteString("written\n")
		time.Sleep(time.Minute)
		return
	}
	dir := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^TestSurvivesKill$")
	cmd.Env = append(os.Environ(), childEnv+"="+dir)
	out, err := cmd.StdoutPipe()
	must(t, err)
	must(t, cmd.Start())
	sc := bufio.NewScanner(out)
	for sc.Scan() && sc.Text() != "written" {
	}
	if sc.Text() != "written" {
		t.Fatal("자식 프로세스가 쓰기를 마치지 못했다")
	}
	must(t, cmd.Process.Kill())
	_ = cmd.Wait()

	conf := replicaConf(dir)
	r := open(t, conf)
	want(t, r, "a", "b")
	r.Finalize(t.Context())

	removeData(t, conf)
	r = open(t, conf)
	defer r.Finalize(t.Context())
	if got := hosts(t, r); len(got) == 0 || got[0] != "a" {
		t.Fatalf("주기가 지난 변경은 복제본에 있어야 한다: %v", got)
	}
}
