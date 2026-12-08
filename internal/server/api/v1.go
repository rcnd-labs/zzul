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
	GroupID   string  `json:"group_id"`
	TargetURL string  `json:"target_url"`
	Code      *string `json:"code"`
	TTL       *string `json:"ttl"`
}

type linkResponse struct {
	LinkID    string         `json:"link_id"`
	Code      string         `json:"code"`
	ShortURL  string         `json:"short_url"`
	CodeType  model.CodeType `json:"code_type"`
	Status    model.Status   `json:"status"`
	TargetURL string         `json:"target_url"`
	CreatedAt time.Time      `json:"created_at"`
	ExpiresAt *time.Time     `json:"expires_at"`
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
		ttl, err := parseDuration(req.TTL, "ttl")
		if err != nil {
			return err
		}
		l, err := d.Links.Create(c.Request().Context(), key,
			link.CreateRequest{GroupID: req.GroupID, TargetURL: req.TargetURL, Code: req.Code, TTL: ttl})
		if err != nil {
			return err
		}
		return c.JSON(http.StatusCreated, linkResponse{
			LinkID: l.LinkID, Code: l.Code, ShortURL: l.ShortURL, CodeType: l.CodeType, Status: l.Status,
			TargetURL: l.TargetURL, CreatedAt: l.CreatedAt, ExpiresAt: optionalTime(l.ExpiresAt),
		})
	}))

	e.GET("/v1/resolve", withKey(func(c *echo.Context, key model.APIKey) error {
		r, err := d.Links.Resolve(c.Request().Context(), key, c.QueryParam("short_url"))
		if err != nil {
			return err
		}
		return c.JSON(http.StatusOK, resolveResponse{TargetURL: r.TargetURL, ExpiresAt: optionalTime(r.ExpiresAt)})
	}))
}
