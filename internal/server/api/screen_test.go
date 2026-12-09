package api

import (
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/rcnd-labs/rcnd-common/clocks"
)

func TestScreen(t *testing.T) {
	h := New(Deps{Clock: clocks.SystemClock(), Web: fstest.MapFS{
		"index.html":    {Data: []byte("<!doctype html>app")},
		"assets/a-1.js": {Data: []byte("js")},
	}})
	for path, want := range map[string]struct {
		status int
		body   string
	}{
		"/admin": {200, "app"}, "/admin/": {200, "app"}, "/admin/sites": {200, "app"},
		"/admin/assets/a-1.js": {200, "js"}, "/admin/assets/none.js": {404, "NOT_FOUND"},
		"/admin/assets/": {404, "NOT_FOUND"}, "/admin/api/none": {404, "NOT_FOUND"}, "/admin/api": {404, "NOT_FOUND"},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != want.status || !strings.Contains(w.Body.String(), want.body) {
			t.Errorf("%s: %d %s", path, w.Code, w.Body.String())
		}
	}
}
