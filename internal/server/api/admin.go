package api

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/rcnd-labs/rcnd-common/logs"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/service/admin"
	"github.com/gtcheols/rcnd-zzul/internal/service/link"
)

const (
	sessionCookie = "zzul_session"
	accountKey    = "account" // 요청 컨텍스트의 관리자 계정
)

type siteBody struct {
	SiteID    string       `json:"site_id"`
	Name      string       `json:"site_name"`
	BaseURL   string       `json:"base_url"`
	Domains   []string     `json:"allowed_domains"`
	Status    model.Status `json:"status_type"`
	CreatedAt time.Time    `json:"created_at"`
}

func toSite(s model.Site) siteBody {
	return siteBody{SiteID: s.SiteID, Name: s.Name, BaseURL: s.BaseURL, Domains: append([]string{}, s.AllowedDomains...),
		Status: s.Status, CreatedAt: s.CreatedAt}
}

type groupBody struct {
	SiteID    string       `json:"site_id"`
	GroupID   string       `json:"group_id"`
	Name      string       `json:"group_name"`
	LinkTTL   string       `json:"link_ttl"`
	Status    model.Status `json:"status_type"`
	CreatedAt time.Time    `json:"created_at"`
	LinkCount *int         `json:"link_count,omitempty"` // 목록에 counts=true 일 때만 담는다
}

func toGroup(g model.Group) groupBody {
	return groupBody{SiteID: g.SiteID, GroupID: g.GroupID, Name: g.Name, LinkTTL: g.LinkTTL.String(),
		Status: g.Status, CreatedAt: g.CreatedAt}
}

type keyBody struct {
	KeyID      string           `json:"key_id"`
	Name       string           `json:"key_name"`
	Permission model.Permission `json:"permission_type"`
	SiteID     string           `json:"site_id"`
	GroupID    string           `json:"group_id"`
	CreatedAt  time.Time        `json:"created_at"`
	RevokedAt  *time.Time       `json:"revoked_at"`
	LastUsedAt *time.Time       `json:"last_used_at"`
	APIKey     string           `json:"api_key,omitempty"` // 발급 응답에만 담는다
}

func toKey(k model.APIKey) keyBody {
	return keyBody{KeyID: k.KeyID, Name: k.Name, Permission: k.Permission, SiteID: k.SiteID, GroupID: k.GroupID,
		CreatedAt: k.CreatedAt, RevokedAt: optionalTime(k.RevokedAt), LastUsedAt: optionalTime(k.LastUsedAt)}
}

type items[T any] struct {
	Items []T `json:"items"`
}

func list[S, T any](src []S, conv func(S) T) items[T] {
	out := make([]T, 0, len(src))
	for _, v := range src {
		out = append(out, conv(v))
	}
	return items[T]{Items: out}
}

// sameOrigin 은 변경 요청의 Origin 이 이 서버인지 확인한다. Origin 이 없는 요청(브라우저 밖)은 받는다.
func sameOrigin(r *http.Request) error {
	origin := r.Header.Get("Origin")
	if origin == "" || r.Method == http.MethodGet || r.Method == http.MethodHead {
		return nil
	}
	u, err := url.Parse(origin)
	if err != nil || !strings.EqualFold(u.Host, r.Host) {
		return model.NewError(model.CodePermissionDenied, "origin is not allowed", nil)
	}
	return nil
}

func cookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{Name: sessionCookie, Value: value, Path: "/admin", MaxAge: maxAge,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode}
}

func registerAdmin(e *echo.Echo, d Deps) {
	g := e.Group("/admin/api")

	// public 은 출처만, private 는 세션까지 확인한다.
	public := func(fn echo.HandlerFunc) echo.HandlerFunc {
		return handle(func(c *echo.Context) error {
			if err := sameOrigin(c.Request()); err != nil {
				return err
			}
			return fn(c)
		})
	}
	private := func(fn echo.HandlerFunc) echo.HandlerFunc {
		return public(func(c *echo.Context) error {
			ck, err := c.Cookie(sessionCookie)
			if err != nil {
				ck = &http.Cookie{}
			}
			id, err := d.Sessions.Verify(ck.Value)
			if err != nil {
				return err
			}
			if r := c.Request(); r.Method != http.MethodGet {
				logs.InfoContext(r.Context(), "admin change", "account", id, "method", r.Method, "path", r.URL.Path)
			}
			c.Set(accountKey, id)
			return fn(c)
		})
	}

	// admin 은 로그인한 관리자를 Caller 로 넘긴다. 관리자는 모든 사이트를 본다.
	registerLinks(g.GET, g.POST, g.PUT, "/links", d, func(fn func(*echo.Context, link.Caller) error) echo.HandlerFunc {
		return private(func(c *echo.Context) error {
			account, _ := c.Get(accountKey).(string)
			return fn(c, link.AdminCaller(account, ""))
		})
	})
	g.POST("/links", private(func(c *echo.Context) error {
		var req createLinkRequest
		if err := decode(c, &req); err != nil {
			return err
		}
		account, _ := c.Get(accountKey).(string)
		return createLink(c, d, link.AdminCaller(account, req.SiteID), req)
	}))

	g.POST("/login", public(func(c *echo.Context) error {
		var req struct {
			ID       string `json:"id"`
			Password string `json:"password"`
		}
		if err := decode(c, &req); err != nil {
			return err
		}
		token, err := d.Sessions.Login(req.ID, req.Password)
		if err != nil {
			logs.WarnContext(c.Request().Context(), "admin login failed")
			return err
		}
		c.SetCookie(cookie(token, int(d.Sessions.TTL().Seconds())))
		return c.NoContent(http.StatusNoContent)
	}))
	g.POST("/logout", public(func(c *echo.Context) error {
		c.SetCookie(cookie("", -1))
		return c.NoContent(http.StatusNoContent)
	}))

	g.GET("/status", private(func(c *echo.Context) error {
		return c.JSON(http.StatusOK, toStatus(d.Status.Report()))
	}))

	g.GET("/sites", private(func(c *echo.Context) error {
		sites, err := d.Admin.ListSites(c.Request().Context())
		if err != nil {
			return err
		}
		return c.JSON(http.StatusOK, list(sites, toSite))
	}))
	g.POST("/sites", private(func(c *echo.Context) error {
		var req struct {
			Name    string   `json:"site_name"`
			BaseURL string   `json:"base_url"`
			Domains []string `json:"allowed_domains"`
		}
		if err := decode(c, &req); err != nil {
			return err
		}
		s, err := d.Admin.CreateSite(c.Request().Context(), req.Name, req.BaseURL, req.Domains)
		if err != nil {
			return err
		}
		return c.JSON(http.StatusCreated, toSite(s))
	}))
	g.PATCH("/sites/:siteId", private(func(c *echo.Context) error {
		var req struct {
			Name    *string       `json:"site_name"`
			BaseURL *string       `json:"base_url"`
			Domains *[]string     `json:"allowed_domains"`
			Status  *model.Status `json:"status_type"`
		}
		if err := decode(c, &req); err != nil {
			return err
		}
		s, err := d.Admin.UpdateSite(c.Request().Context(), c.Param("siteId"), req.Name, req.BaseURL, req.Domains, req.Status)
		if err != nil {
			return err
		}
		return c.JSON(http.StatusOK, toSite(s))
	}))

	g.GET("/sites/:siteId/groups", private(func(c *echo.Context) error {
		// 링크 수는 모든 링크를 훑으므로 요청할 때만 센다.
		counts := c.QueryParam("counts") == "true"
		groups, err := d.Admin.ListGroups(c.Request().Context(), c.Param("siteId"), counts)
		if err != nil {
			return err
		}
		return c.JSON(http.StatusOK, list(groups, func(g admin.GroupSummary) groupBody {
			body := toGroup(g.Group)
			if counts {
				body.LinkCount = &g.Links
			}
			return body
		}))
	}))
	g.POST("/sites/:siteId/groups", private(func(c *echo.Context) error {
		var req struct {
			GroupID string `json:"group_id"`
			Name    string `json:"group_name"`
			LinkTTL string `json:"link_ttl"`
		}
		if err := decode(c, &req); err != nil {
			return err
		}
		ttl, err := parseDuration(&req.LinkTTL, "link_ttl")
		if err != nil {
			return err
		}
		gr, err := d.Admin.CreateGroup(c.Request().Context(), c.Param("siteId"), req.GroupID, req.Name, *ttl)
		if err != nil {
			return err
		}
		return c.JSON(http.StatusCreated, toGroup(gr))
	}))
	g.PATCH("/sites/:siteId/groups/:groupId", private(func(c *echo.Context) error {
		var req struct {
			Name    *string       `json:"group_name"`
			LinkTTL *string       `json:"link_ttl"`
			Status  *model.Status `json:"status_type"`
		}
		if err := decode(c, &req); err != nil {
			return err
		}
		ttl, err := parseDuration(req.LinkTTL, "link_ttl")
		if err != nil {
			return err
		}
		gr, err := d.Admin.UpdateGroup(c.Request().Context(), c.Param("siteId"), c.Param("groupId"), req.Name, ttl, req.Status)
		if err != nil {
			return err
		}
		return c.JSON(http.StatusOK, toGroup(gr))
	}))

	g.GET("/keys", private(func(c *echo.Context) error {
		keys, err := d.Admin.ListKeys(c.Request().Context())
		if err != nil {
			return err
		}
		return c.JSON(http.StatusOK, list(keys, toKey))
	}))
	g.POST("/keys", private(func(c *echo.Context) error {
		var req struct {
			Name       string           `json:"key_name"`
			Permission model.Permission `json:"permission_type"`
			SiteID     string           `json:"site_id"`
			GroupID    string           `json:"group_id"`
		}
		if err := decode(c, &req); err != nil {
			return err
		}
		k, token, err := d.Admin.CreateKey(c.Request().Context(), req.Name, req.Permission, req.SiteID, req.GroupID)
		if err != nil {
			return err
		}
		body := toKey(k)
		body.APIKey = token
		c.Response().Header().Set("Cache-Control", "no-store")
		return c.JSON(http.StatusCreated, body)
	}))
	g.DELETE("/keys/:keyId", private(func(c *echo.Context) error {
		if err := d.Admin.RevokeKey(c.Request().Context(), c.Param("keyId")); err != nil {
			return err
		}
		return c.NoContent(http.StatusNoContent)
	}))
}
