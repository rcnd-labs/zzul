package api

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/service/link"
)

type historyBody struct {
	Action    model.Action `json:"action_type"`
	OldValue  string       `json:"old_value"`
	NewValue  string       `json:"new_value"`
	Actor     string       `json:"actor"`
	ChangedAt time.Time    `json:"changed_at"`
}

type linkDetail struct {
	linkResponse
	History []historyBody `json:"history"`
}

type linkList struct {
	Items      []linkResponse `json:"items"`
	NextCursor *string        `json:"next_cursor"`
}

func toLink(l model.SiteLink, now time.Time) linkResponse {
	return linkResponse{
		LinkID: l.LinkID, SiteID: l.SiteID, GroupID: l.GroupID, Code: l.Code, ShortURL: l.ShortURL(),
		CodeType: l.CodeType, Status: l.StatusAt(now), TargetURL: l.TargetURL,
		CreatedAt: l.CreatedAt, UpdatedAt: l.UpdatedAt, ExpiresAt: optionalTime(l.ExpiresAt),
		Clicks: l.Clicks, LastClickedAt: optionalTime(l.LastClickedAt), PurgedAt: optionalTime(l.PurgedAt),
	}
}

func toDetail(d link.Detail, now time.Time) linkDetail {
	return linkDetail{linkResponse: toLink(d.SiteLink, now), History: list(d.History, func(h model.History) historyBody {
		return historyBody{Action: h.Action, OldValue: h.OldValue, NewValue: h.NewValue, Actor: h.Actor, ChangedAt: h.ChangedAt}
	}).Items}
}

func createLink(c *echo.Context, d Deps, who link.Caller, req createLinkRequest) error {
	ttl, err := parseDuration(req.TTL, "ttl")
	if err != nil {
		return err
	}
	l, err := d.Links.Create(c.Request().Context(), who,
		link.CreateRequest{GroupID: req.GroupID, TargetURL: req.TargetURL, Code: req.Code, TTL: ttl})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, toLink(model.SiteLink{Link: l.Link, BaseURL: l.BaseURL}, d.Clock.Now()))
}

type batchRequest struct {
	GroupID string `json:"group_id"`
	Items   []struct {
		TargetURL string  `json:"target_url"`
		Code      *string `json:"code"`
		TTL       *string `json:"ttl"`
	} `json:"items"`
}

type itemError struct {
	Code    model.ErrorCode `json:"code"`
	Message string          `json:"message"`
}

// batchResult 는 link, error 중 하나만 가진다.
type batchResult struct {
	Link  *linkResponse `json:"link,omitempty"`
	Error *itemError    `json:"error,omitempty"`
}

func createLinks(c *echo.Context, d Deps, who link.Caller) error {
	var req batchRequest
	if err := decodeLimit(c, &req, maxBatchBodyBytes); err != nil {
		return err
	}
	if len(req.Items) == 0 || len(req.Items) > link.MaxBatch {
		return model.NewError(model.CodeBadRequest, "items must have 1 to 1000 entries", nil)
	}
	reqs := make([]link.CreateRequest, len(req.Items))
	for i, item := range req.Items {
		reqs[i] = link.CreateRequest{TargetURL: item.TargetURL, Code: item.Code}
		// 형식이 틀린 ttl 은 범위를 벗어난 값으로 바꾸지 않고 그 항목의 오류로 알린다.
		ttl, err := parseDuration(item.TTL, "ttl")
		if e, ok := errors.AsType[*model.Error](err); ok {
			reqs[i].Invalid = e
		}
		reqs[i].TTL = ttl
	}
	created, err := d.Links.CreateBatch(c.Request().Context(), who, req.GroupID, reqs)
	if err != nil {
		return err
	}
	now := d.Clock.Now()
	results := make([]batchResult, len(created))
	for i, r := range created {
		if r.Err != nil {
			results[i].Error = &itemError{Code: r.Err.Code, Message: r.Err.Message}
			continue
		}
		l := toLink(model.SiteLink{Link: r.Created.Link, BaseURL: r.Created.BaseURL}, now)
		results[i].Link = &l
	}
	return c.JSON(http.StatusOK, map[string]any{"results": results})
}

type route = func(path string, h echo.HandlerFunc, m ...echo.MiddlewareFunc) echo.RouteInfo

// registerLinks 는 링크의 조회와 변경 경로를 등록한다. 외부 API 와 관리 API 는 인증(auth)만 다르다.
func registerLinks(get, post, put route, base string, d Deps, auth func(func(*echo.Context, link.Caller) error) echo.HandlerFunc) {
	one := func(fn func(*echo.Context, link.Caller) (link.Detail, error)) echo.HandlerFunc {
		return auth(func(c *echo.Context, who link.Caller) error {
			out, err := fn(c, who)
			if err != nil {
				return err
			}
			return c.JSON(http.StatusOK, toDetail(out, d.Clock.Now()))
		})
	}

	get(base, auth(func(c *echo.Context, who link.Caller) error {
		req := link.ListRequest{
			SiteID: c.QueryParam("site_id"), GroupID: c.QueryParam("group_id"),
			Status: model.Status(c.QueryParam("status_type")), Query: c.QueryParam("q"), Cursor: c.QueryParam("cursor"),
		}
		if s := c.QueryParam("limit"); s != "" {
			n, err := strconv.Atoi(s)
			if err != nil || n < 1 {
				return model.NewError(model.CodeBadRequest, "limit must be a positive number", nil)
			}
			req.Limit = n
		}
		page, err := d.Links.List(c.Request().Context(), who, req)
		if err != nil {
			return err
		}
		now := d.Clock.Now()
		out := linkList{Items: list(page.Links, func(l model.SiteLink) linkResponse { return toLink(l, now) }).Items}
		if page.Next != "" {
			out.NextCursor = &page.Next
		}
		return c.JSON(http.StatusOK, out)
	}))

	get(base+"/:linkId", one(func(c *echo.Context, who link.Caller) (link.Detail, error) {
		return d.Links.Get(c.Request().Context(), who, c.Param("linkId"))
	}))
	put(base+"/:linkId/target", one(func(c *echo.Context, who link.Caller) (link.Detail, error) {
		var req struct {
			TargetURL string `json:"target_url"`
		}
		if err := decode(c, &req); err != nil {
			return link.Detail{}, err
		}
		return d.Links.UpdateTarget(c.Request().Context(), who, c.Param("linkId"), req.TargetURL)
	}))
	post(base+"/:linkId/disable", one(func(c *echo.Context, who link.Caller) (link.Detail, error) {
		return d.Links.SetStatus(c.Request().Context(), who, c.Param("linkId"), model.StatusDisabled)
	}))
	post(base+"/:linkId/enable", one(func(c *echo.Context, who link.Caller) (link.Detail, error) {
		return d.Links.SetStatus(c.Request().Context(), who, c.Param("linkId"), model.StatusActive)
	}))
}
