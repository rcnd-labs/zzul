package link

import (
	"context"
	"errors"
	"time"
	"unicode/utf8"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/repository/store"
)

// 목록 한 번의 건수와 검색어 길이.
const (
	DefaultLimit = 50
	MaxLimit     = 200
	maxQuery     = 200
)

// ListRequest 는 목록 요청이다. 빈 값은 조건이 없다. Limit 0 은 DefaultLimit 이다.
type ListRequest struct {
	SiteID  string
	GroupID string
	Status  model.Status
	Query   string
	Cursor  string
	Limit   int
}

// Page 는 목록의 한 쪽이다. Next 가 비어 있으면 더 없다.
type Page struct {
	Links []model.SiteLink
	Next  string
}

// Detail 은 링크와 변경 이력(최신 순)이다.
type Detail struct {
	model.SiteLink
	History []model.History
}

// scope 는 요청한 범위를 who 의 범위 안으로 좁힌다.
func scope(own, requested string) (string, error) {
	if own == "" {
		return requested, nil
	}
	if requested != "" && requested != own {
		return "", denied()
	}
	return own, nil
}

// List 는 who 의 범위에 있는 링크를 최신 생성 순으로 돌려준다.
func (s *Service) List(ctx context.Context, who Caller, req ListRequest) (Page, error) {
	site, err := scope(who.SiteID, req.SiteID)
	if err != nil {
		return Page{}, err
	}
	group, err := scope(who.GroupID, req.GroupID)
	if err != nil {
		return Page{}, err
	}
	switch req.Status {
	case "", model.StatusActive, model.StatusDisabled, model.StatusExpired:
	default:
		return Page{}, model.NewError(model.CodeBadRequest, "status_type must be active, disabled or expired", nil)
	}
	if utf8.RuneCountInString(req.Query) > maxQuery {
		return Page{}, model.NewError(model.CodeBadRequest, "q is too long", nil)
	}
	limit := req.Limit
	if limit == 0 {
		limit = DefaultLimit
	}
	limit = min(limit, MaxLimit)

	var links []model.SiteLink
	err = s.repo.Read(ctx, func(ctx context.Context, r store.Reader) (err error) {
		links, err = r.SelectLinks(ctx, model.LinkFilter{SiteID: site, GroupID: group, Status: req.Status,
			Query: req.Query, Before: req.Cursor, Now: s.clk.Now(), Limit: limit + 1})
		return err
	})
	if err != nil {
		return Page{}, err
	}
	if len(links) > limit {
		return Page{Links: links[:limit], Next: links[limit-1].LinkID}, nil
	}
	return Page{Links: links}, nil
}

// find 는 who 의 범위에 있는 링크를 읽는다. 범위 밖은 없는 것으로 응답한다.
func find(ctx context.Context, r store.Reader, who Caller, linkID string) (model.SiteLink, error) {
	l, err := r.GetLink(ctx, linkID)
	if errors.Is(err, model.ErrNotFound) {
		return l, model.ErrLinkNotFound
	}
	if err != nil {
		return l, err
	}
	if (who.SiteID != "" && who.SiteID != l.SiteID) || (who.GroupID != "" && who.GroupID != l.GroupID) {
		return model.SiteLink{}, model.ErrLinkNotFound
	}
	return l, nil
}

// Get 은 링크의 상세를 돌려준다.
func (s *Service) Get(ctx context.Context, who Caller, linkID string) (out Detail, err error) {
	err = s.repo.Read(ctx, func(ctx context.Context, r store.Reader) error {
		if out.SiteLink, err = find(ctx, r, who, linkID); err != nil {
			return err
		}
		out.History, err = r.SelectHistory(ctx, linkID)
		return err
	})
	return out, err
}

// change 는 링크 하나를 바꾸고 이력을 남긴다. fn 이 nil 이력을 돌려주면 바꾸지 않는다.
func (s *Service) change(ctx context.Context, who Caller, linkID string,
	fn func(ctx context.Context, tx store.Tx, l *model.Link) (*model.History, error)) (out Detail, err error) {
	err = s.repo.Write(ctx, func(ctx context.Context, tx store.Tx) error {
		if out.SiteLink, err = find(ctx, tx, who, linkID); err != nil {
			return err
		}
		if !out.PurgedAt.IsZero() {
			return model.NewError(model.CodeLinkPurged, "link data was deleted after the retention period", nil)
		}
		h, err := fn(ctx, tx, &out.Link)
		if err != nil {
			return err
		}
		if h != nil {
			now := s.clk.Now().UTC().Truncate(time.Second)
			out.UpdatedAt = now
			h.LinkID, h.Actor, h.ChangedAt = linkID, who.Actor, now
			if err := tx.UpdateLink(ctx, out.Link); err != nil {
				return err
			}
			if err := tx.InsertHistory(ctx, *h); err != nil {
				return err
			}
		}
		out.History, err = tx.SelectHistory(ctx, linkID)
		return err
	})
	if err != nil {
		return Detail{}, err
	}
	return out, nil
}

// UpdateTarget 은 지정 코드의 목적지를 바꾼다. 같은 값이면 아무것도 하지 않는다.
func (s *Service) UpdateTarget(ctx context.Context, who Caller, linkID, targetURL string) (Detail, error) {
	target, err := parseTarget(targetURL)
	if err != nil {
		return Detail{}, err
	}
	return s.change(ctx, who, linkID, func(ctx context.Context, tx store.Tx, l *model.Link) (*model.History, error) {
		if l.CodeType != model.CodeTypeAlias {
			return nil, model.NewError(model.CodeTargetImmutable, "target of a random code cannot be changed", nil)
		}
		if l.TargetURL == targetURL {
			return nil, nil
		}
		site, err := tx.GetSite(ctx, l.SiteID)
		if err != nil {
			return nil, err
		}
		if err := checkTarget(ctx, tx, site, target); err != nil {
			return nil, err
		}
		h := &model.History{Action: model.ActionTarget, OldValue: l.TargetURL, NewValue: targetURL}
		l.TargetURL = targetURL
		return h, nil
	})
}

// SetStatus 는 전달을 중지(disabled)하거나 재개(active)한다. 이미 그 상태면 아무것도 하지 않는다.
func (s *Service) SetStatus(ctx context.Context, who Caller, linkID string, status model.Status) (Detail, error) {
	action := model.ActionDisable
	if status == model.StatusActive {
		action = model.ActionEnable
	}
	return s.change(ctx, who, linkID, func(_ context.Context, _ store.Tx, l *model.Link) (*model.History, error) {
		if l.Status == status {
			return nil, nil
		}
		h := &model.History{Action: action, OldValue: string(l.Status), NewValue: string(status)}
		l.Status = status
		return h, nil
	})
}
