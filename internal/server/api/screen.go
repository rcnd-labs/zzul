package api

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
)

// 화면은 같은 출처의 자원만 쓴다. Vuetify 가 테마를 style 요소로 넣으므로 style 만 inline 을 허용한다.
const screenPolicy = "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'"

// registerScreen 은 /admin 아래에 화면을 제공한다. 파일이 아닌 경로는 index.html 이다. (화면의 라우터가 처리)
func registerScreen(e *echo.Echo, web fs.FS) {
	if web == nil {
		return
	}
	index, err := fs.ReadFile(web, "index.html")
	if err != nil {
		return // 화면을 빌드하지 않았다
	}
	files := http.StripPrefix("/admin/", http.FileServerFS(web))
	h := func(c *echo.Context) error {
		r := c.Request()
		name := strings.TrimPrefix(r.URL.Path, "/admin/")
		if name == "api" || strings.HasPrefix(name, "api/") {
			return echo.ErrNotFound
		}
		head := c.Response().Header()
		head.Set("X-Content-Type-Options", "nosniff")
		if strings.HasPrefix(name, "assets/") {
			if f, err := fs.Stat(web, name); err != nil || f.IsDir() {
				return echo.ErrNotFound
			}
			head.Set("Cache-Control", "public, max-age=31536000, immutable") // 파일 이름에 내용의 해시가 있다
			files.ServeHTTP(c.Response(), r)
			return nil
		}
		head.Set("Cache-Control", "no-cache")
		head.Set("Content-Security-Policy", screenPolicy)
		return c.HTMLBlob(http.StatusOK, index)
	}
	e.GET("/admin", h)
	e.GET("/admin/*", h)
}
