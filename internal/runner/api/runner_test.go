package api

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/gtcheols/rcnd-common/apps"

	"github.com/gtcheols/rcnd-zzul/internal/base/config"
)

func TestLifecycleAndSingleProcess(t *testing.T) {
	conf := &config.APIConfig{
		BaseAppConf: apps.BaseAppConf{AppID: "t"},
		Listen:      "127.0.0.1:0",
		StorePath:   filepath.Join(t.TempDir(), "data", "z.db"),
	}
	r := New()
	if err := r.open(t.Context(), conf); err != nil {
		t.Fatal(err)
	}
	if err := r.Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	res, err := http.Get("http://" + r.srv.Addr() + "/health/check")
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK || res.Header.Get("X-Request-ID") == "" {
		t.Fatalf("health: %d %v", res.StatusCode, res.Header)
	}

	second := New()
	if err := second.open(t.Context(), conf); err == nil {
		t.Fatal("같은 DB 를 두 번 열면 안 된다")
	}
	second.Finalize(t.Context())

	r.Finalize(t.Context())
	third := New()
	if err := third.open(t.Context(), conf); err != nil {
		t.Fatalf("종료한 뒤에는 열 수 있어야 한다: %v", err)
	}
	third.Finalize(t.Context())
}
