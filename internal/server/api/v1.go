package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/service/link"
)

type createLinkRequest struct {
	SiteID    string  `json:"site_id"` // 관리 API 에서만 쓴다
	GroupID   string  `json:"group_id"`
	TargetURL string  `json:"target_url"`
	Code      *string `json:"code"`
	TTL       *string `json:"ttl"`
}

type linkResponse struct {
	LinkID    string         `json:"link_id"`
	SiteID    string         `json:"site_id"`
	GroupID   string         `json:"group_id"`
	Code      string         `json:"code"`
	ShortURL  string         `json:"short_url"`
	CodeType  model.CodeType `json:"code_type"`
	Status    model.Status   `json:"status_type"`
	TargetURL string         `json:"target_url"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	ExpiresAt *time.Time     `json:"expires_at"`

	Clicks        int64      `json:"clicks"`
	LastClickedAt *time.Time `json:"last_clicked_at"`
	PurgedAt      *time.Time `json:"purged_at"` // 목적지와 이력을 지운 시각
}

type resolveResponse struct {
	TargetURL string     `json:"target_url"`
	ExpiresAt *time.Time `json:"expires_at"`
}

func registerV1(e *echo.Echo, d Deps) {
	// withKey 는 Bearer 키를 확인해 핸들러에 넘긴다.
	withKey := func(fn func(*echo.Context, model.APIKey) error) echo.HandlerFunc {
		return handle(func(c *echo.Context) error {
			scheme, token, _ := strings.Cut(c.Request().Header.Get("Authorization"), " ")
			if !strings.EqualFold(scheme, "Bearer") {
				token = ""
			}
			key, err := d.Keys.Authenticate(c.Request().Context(), token)
			if err != nil {
				return err
			}
			return fn(c, key)
		})
	}

	e.POST("/v1/links", withKey(func(c *echo.Context, key model.APIKey) error {
		var req createLinkRequest
		if err := decode(c, &req); err != nil {
			return err
		}
		who, err := link.KeyCaller(key)
		if err != nil {
			return err
		}
		return createLink(c, d, who, req)
	}))

	e.POST("/v1/links/batch", withKey(func(c *echo.Context, key model.APIKey) error {
		who, err := link.KeyCaller(key)
		if err != nil {
			return err
		}
		return createLinks(c, d, who)
	}))

	// withCaller 는 write 권한의 키를 Caller 로 바꿔 넘긴다.
	registerLinks(e.GET, e.POST, e.PUT, "/v1/links", d, func(fn func(*echo.Context, link.Caller) error) echo.HandlerFunc {
		return withKey(func(c *echo.Context, key model.APIKey) error {
			who, err := link.KeyCaller(key)
			if err != nil {
				return err
			}
			return fn(c, who)
		})
	})

	e.POST("/v1/clicks", withKey(func(c *echo.Context, key model.APIKey) error {
		return reportClicks(c, d, key)
	}))

	e.GET("/v1/resolve", withKey(func(c *echo.Context, key model.APIKey) error {
		r, err := d.Links.Resolve(c.Request().Context(), key, c.QueryParam("short_url"))
		if err != nil {
			return err
		}
		return c.JSON(http.StatusOK, resolveResponse{TargetURL: r.TargetURL, ExpiresAt: optionalTime(r.ExpiresAt)})
	}))
}
