// Package link 는 링크의 생성과 복원 판정을 맡는다.
package link

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/gtcheols/rcnd-common/clocks"
	"github.com/oklog/ulid/v2"

	"github.com/gtcheols/rcnd-zzul/internal/base/code"
	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/repository"
	"github.com/gtcheols/rcnd-zzul/internal/repository/store"
)

// MaxTTL 은 업무 그룹 유효 기간의 상한이다.
const MaxTTL = 8760 * time.Hour

const randomAttempts = 5

// Options 는 링크 규칙의 설정값이다.
type Options struct {
	RandomLength int
	Reserved     []string
	MinTTL       time.Duration
}

// Service 는 링크 업무 로직이다.
type Service struct {
	repo   *repository.Repository
	clk    clocks.Clock
	opt    Options
	random func(int) string
}

// New 는 Service 를 만든다.
func New(repo *repository.Repository, clk clocks.Clock, opt Options) *Service {
	return &Service{repo: repo, clk: clk, opt: opt, random: code.Random}
}

// CreateRequest 는 생성 요청이다. Code 가 nil 이면 임의 코드, TTL 이 nil 이면 기본 유효 기간이다.
type CreateRequest struct {
	GroupID   string
	TargetURL string
	Code      *string
	TTL       *time.Duration
}

// Created 는 생성한 링크와 그 단축 URL 이다.
type Created struct {
	model.Link
	BaseURL  string
	ShortURL string
}

func denied() error {
	return model.NewError(model.CodePermissionDenied, "permission denied", nil)
}

// Caller 는 링크를 만들고 관리하는 주체와 그 범위이다. 빈 SiteID, GroupID 는 제한이 없다.
type Caller struct {
	SiteID  string
	GroupID string
	Actor   string // 이력에 남기는 이름
}

// KeyCaller 는 API 키의 Caller 이다. write 권한이 필요하다.
func KeyCaller(key model.APIKey) (Caller, error) {
	if key.Permission != model.PermissionWrite || key.SiteID == "" {
		return Caller{}, denied()
	}
	return Caller{SiteID: key.SiteID, GroupID: key.GroupID, Actor: "key:" + key.KeyID}, nil
}

// AdminCaller 는 관리자 계정의 Caller 이다. 관리자는 사이트를 골라 만든다.
func AdminCaller(account, siteID string) Caller {
	return Caller{SiteID: siteID, Actor: "admin:" + account}
}

// Create 는 who 의 사이트에 링크를 만든다.
func (s *Service) Create(ctx context.Context, who Caller, req CreateRequest) (Created, error) {
	if who.SiteID == "" {
		return Created{}, model.NewError(model.CodeBadRequest, "site_id is required", nil)
	}
	if req.GroupID == "" {
		return Created{}, model.NewError(model.CodeBadRequest, "group_id is required", nil)
	}
	if who.GroupID != "" && who.GroupID != req.GroupID {
		return Created{}, denied()
	}
	target, err := parseTarget(req.TargetURL)
	if err != nil {
		return Created{}, err
	}
	if req.Code != nil {
		if err := code.ValidateAlias(*req.Code, s.opt.Reserved); err != nil {
			return Created{}, err
		}
		return s.insert(ctx, who, req, Host(target), model.CodeTypeAlias, *req.Code)
	}
	for range randomAttempts {
		out, err := s.insert(ctx, who, req, Host(target), model.CodeTypeRandom, s.random(s.opt.RandomLength))
		if !errors.Is(err, model.ErrCodeAlreadyUsed) {
			return out, err
		}
	}
	return Created{}, model.NewError(model.CodeInternal, "could not allocate a code", nil)
}

func (s *Service) insert(ctx context.Context, who Caller, req CreateRequest, targetHost string,
	typ model.CodeType, c string) (Created, error) {
	var out Created
	err := s.repo.Write(ctx, func(ctx context.Context, tx store.Tx) error {
		site, err := tx.GetSite(ctx, who.SiteID)
		if err != nil {
			return err
		}
		group, err := tx.GetGroup(ctx, who.SiteID, req.GroupID)
		if errors.Is(err, model.ErrNotFound) {
			return denied()
		}
		if err != nil {
			return err
		}
		if site.Status != model.StatusActive || group.Status != model.StatusActive {
			return model.NewError(model.CodeGroupDisabled, "site or group is disabled", nil)
		}
		if err := checkNotOwnSite(ctx, tx, targetHost); err != nil {
			return err
		}

		now := s.clk.Now().UTC().Truncate(time.Second) // 저장 단위(초)와 응답을 맞춘다
		expires, err := s.expiry(now, typ, group.LinkTTL, req.TTL)
		if err != nil {
			return err
		}
		l := model.Link{
			LinkID: ulid.MustNew(ulid.Timestamp(now), ulid.DefaultEntropy()).String(),
			SiteID: site.SiteID, GroupID: group.GroupID, Code: c, CodeType: typ,
			TargetURL: req.TargetURL, Status: model.StatusActive, ExpiresAt: expires,
			CreatedAt: now, CreatedBy: who.Actor, UpdatedAt: now,
		}
		if err := tx.InsertLink(ctx, l); err != nil {
			return err
		}
		out = Created{Link: l, BaseURL: site.BaseURL, ShortURL: site.BaseURL + "/" + c}
		return nil
	})
	if err != nil {
		return Created{}, err
	}
	return out, nil
}

// checkNotOwnSite 는 자기 사이트의 단축 URL 을 목적지로 삼지 못하게 한다. (전달이 순환할 수 있음)
func checkNotOwnSite(ctx context.Context, r store.Reader, targetHost string) error {
	_, err := r.GetSiteByHost(ctx, targetHost)
	if err == nil {
		return model.NewError(model.CodeInvalidTargetURL, "target_url must not point to a short URL site", nil)
	}
	if errors.Is(err, model.ErrNotFound) {
		return nil
	}
	return err
}

// expiry 는 만료 시각을 정한다. 0 값은 만료 없음이다.
func (s *Service) expiry(now time.Time, typ model.CodeType, groupTTL time.Duration, req *time.Duration) (time.Time, error) {
	outOfRange := model.NewError(model.CodeTTLOutOfRange, "ttl is out of range", nil)
	switch {
	case req == nil && typ == model.CodeTypeAlias:
		return time.Time{}, nil
	case req == nil:
		return now.Add(groupTTL), nil
	case *req < s.opt.MinTTL, typ == model.CodeTypeRandom && *req > groupTTL:
		return time.Time{}, outOfRange
	}
	return now.Add(*req), nil
}

// Resolved 는 복원 결과이다. ExpiresAt 이 0 값이면 만료 없음이다.
type Resolved struct {
	TargetURL string
	ExpiresAt time.Time
}

// Resolve 는 단축 URL 의 목적지를 돌려준다. DB 를 쓰지 않는다.
// 키의 범위 밖에 있는 링크는 없는 것으로 응답한다.
func (s *Service) Resolve(ctx context.Context, key model.APIKey, shortURL string) (Resolved, error) {
	u, ok := ParseWebURL(shortURL)
	if !ok {
		return Resolved{}, model.NewError(model.CodeBadRequest, "short_url must be an absolute http(s) URL", nil)
	}
	c, ok := strings.CutPrefix(u.Path, "/")
	if !ok || !code.Valid(c) {
		return Resolved{}, model.ErrLinkNotFound
	}
	var out Resolved
	err := s.repo.Read(ctx, func(ctx context.Context, r store.Reader) error {
		l, err := r.GetLinkByCode(ctx, Host(u), c)
		if err != nil {
			return err
		}
		if (key.SiteID != "" && key.SiteID != l.SiteID) || (key.GroupID != "" && key.GroupID != l.GroupID) {
			return model.ErrLinkNotFound
		}
		site, err := r.GetSite(ctx, l.SiteID)
		if err != nil {
			return err
		}
		group, err := r.GetGroup(ctx, l.SiteID, l.GroupID)
		if err != nil {
			return err
		}
		if l.Status != model.StatusActive || site.Status != model.StatusActive || group.Status != model.StatusActive {
			return model.NewError(model.CodeLinkDisabled, "link is disabled", nil)
		}
		if !l.ExpiresAt.IsZero() && !s.clk.Now().Before(l.ExpiresAt) {
			return model.NewError(model.CodeLinkExpired, "link is expired", nil)
		}
		out = Resolved{TargetURL: l.TargetURL, ExpiresAt: l.ExpiresAt}
		return nil
	})
	return out, err
}
