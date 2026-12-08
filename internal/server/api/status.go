package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/gtcheols/rcnd-zzul/internal/service/status"
)

// measure 는 외부 API(/v1)의 요청 수, 서버 오류, 복원 시간을 센다.
func measure(d Deps) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			r := c.Request()
			if d.Status == nil || !strings.HasPrefix(r.URL.Path, "/v1/") {
				return next(c)
			}
			start := d.Clock.Now()
			err := next(c)
			_, code := echo.ResolveResponseStatus(c.Response(), err)
			d.Status.Request(code >= http.StatusInternalServerError)
			// 인증에 실패한 요청이 지어낸 웹 서버 이름을 남기지 못하게 한다.
			if r.Method == http.MethodGet && r.URL.Path == "/v1/resolve" &&
				code != http.StatusUnauthorized && code < http.StatusInternalServerError {
				d.Status.Resolve(d.Clock.Now().Sub(start), r.Header.Get("X-Zzul-Web-Id"))
			}
			return err
		}
	}
}

type statusBody struct {
	Version      string       `json:"version"`
	StartedAt    time.Time    `json:"started_at"`
	Requests     int          `json:"requests_1h"`
	Errors       int          `json:"errors_1h"`
	ResolveP95Ms *float64     `json:"resolve_p95_ms"`
	DBSizeBytes  int64        `json:"db_size_bytes"`
	Replica      replicaBody  `json:"replica"`
	WebServers   []webSrvBody `json:"web_servers"`
}

type replicaBody struct {
	Enabled    bool       `json:"enabled"`
	LastSyncAt *time.Time `json:"last_sync_at"`
	Lagging    bool       `json:"lagging"`
}

type webSrvBody struct {
	ID       string    `json:"id"`
	LastAt   time.Time `json:"last_request_at"`
	Requests int       `json:"requests_1h"`
}

func toStatus(r status.Report) statusBody {
	out := statusBody{
		Version: r.Version, StartedAt: r.StartedAt, Requests: r.Requests, Errors: r.Errors,
		DBSizeBytes: r.Storage.DBSizeBytes,
		Replica: replicaBody{Enabled: r.Storage.Replica.Enabled, LastSyncAt: optionalTime(r.Storage.Replica.LastSyncAt),
			Lagging: r.Storage.Replica.Lagging},
		WebServers: list(r.WebServers, func(w status.WebServer) webSrvBody {
			return webSrvBody{ID: w.ID, LastAt: w.LastAt, Requests: w.Requests}
		}).Items,
	}
	if r.ResolveP95 != nil {
		ms := float64(r.ResolveP95.Microseconds()) / 1000
		out.ResolveP95Ms = &ms
	}
	return out
}
