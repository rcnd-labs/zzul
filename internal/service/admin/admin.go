// Package admin 은 사이트, 업무 그룹, API 키의 관리를 맡는다.
package admin

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/oklog/ulid/v2"
	"github.com/rcnd-labs/rcnd-common/clocks"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/repository"
	"github.com/gtcheols/rcnd-zzul/internal/repository/store"
	"github.com/gtcheols/rcnd-zzul/internal/service/auth"
	"github.com/gtcheols/rcnd-zzul/internal/service/link"
)

const maxNameLength = 100

var groupIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// Service 는 관리 업무 로직이다.
type Service struct {
	repo   *repository.Repository
	clk    clocks.Clock
	minTTL time.Duration
}

// New 는 Service 를 만든다.
func New(repo *repository.Repository, clk clocks.Clock, minTTL time.Duration) *Service {
	return &Service{repo: repo, clk: clk, minTTL: minTTL}
}

func bad(message string) error { return model.NewError(model.CodeBadRequest, message, nil) }

func (s *Service) now() time.Time { return s.clk.Now().UTC().Truncate(time.Second) }

func (s *Service) newID() string {
	return ulid.MustNew(ulid.Timestamp(s.clk.Now()), ulid.DefaultEntropy()).String()
}

func checkName(field, name string) error {
	if strings.TrimSpace(name) == "" || utf8.RuneCountInString(name) > maxNameLength {
		return bad(field + " is required, up to 100 characters")
	}
	return nil
}

func checkStatus(st model.Status) error {
	if st != model.StatusActive && st != model.StatusDisabled {
		return bad("status_type must be active or disabled")
	}
	return nil
}

func (s *Service) checkTTL(ttl time.Duration) error {
	if ttl < s.minTTL || ttl > link.MaxTTL || ttl%time.Second != 0 {
		return model.NewError(model.CodeTTLOutOfRange, "link_ttl is out of range", nil)
	}
	return nil
}

// parseBaseURL 은 scheme 과 호스트만 가진 기준 주소를 해석한다.
func parseBaseURL(s string) (base, host string, err error) {
	u, ok := link.ParseWebURL(s)
	if !ok || strings.Trim(u.Path, "/") != "" || u.RawQuery != "" || u.Fragment != "" {
		return "", "", bad("base_url must be http(s)://host")
	}
	host = link.Host(u)
	return u.Scheme + "://" + host, host, nil
}

const maxDomains = 100

// 한글 도메인은 URL 에 쓰는 표기 그대로 비교하므로 문자 종류를 제한하지 않고, 도메인이 아닌 표기만 거른다.
var domainPattern = regexp.MustCompile(`^[^\s/\\:@?#*%.,;\[\]]+(\.[^\s/\\:@?#*%.,;\[\]]+)*$`)

// parseDomains 는 허용 목적지 도메인을 비교하는 형태(소문자, 끝의 점 없음)로 만들고 중복을 뺀다.
func parseDomains(in []string) ([]string, error) {
	out := []string{}
	for _, d := range in {
		d = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(d)), ".")
		if d == "" {
			continue
		}
		if len(d) > 253 || !domainPattern.MatchString(d) {
			return nil, bad("allowed_domains must be domain names such as example.com")
		}
		if !slices.Contains(out, d) {
			out = append(out, d)
		}
	}
	if len(out) > maxDomains {
		return nil, bad("allowed_domains can have up to 100 entries")
	}
	return out, nil
}

// CreateSite 는 사이트를 등록한다.
func (s *Service) CreateSite(ctx context.Context, name, baseURL string, allowedDomains []string) (model.Site, error) {
	if err := checkName("site_name", name); err != nil {
		return model.Site{}, err
	}
	base, host, err := parseBaseURL(baseURL)
	if err != nil {
		return model.Site{}, err
	}
	domains, err := parseDomains(allowedDomains)
	if err != nil {
		return model.Site{}, err
	}
	site := model.Site{SiteID: s.newID(), Name: name, BaseURL: base, Host: host, AllowedDomains: domains,
		Status: model.StatusActive, CreatedAt: s.now()}
	err = s.repo.Write(ctx, func(ctx context.Context, tx store.Tx) error { return tx.InsertSite(ctx, site) })
	return site, err
}

// ListSites 는 모든 사이트를 돌려준다.
func (s *Service) ListSites(ctx context.Context) (sites []model.Site, err error) {
	err = s.repo.Read(ctx, func(ctx context.Context, r store.Reader) (err error) {
		sites, err = r.SelectSites(ctx)
		return err
	})
	return sites, err
}

// UpdateSite 는 nil 이 아닌 항목을 바꾼다. 기준 주소의 호스트를 바꾸면 이미 배포한 단축 URL 은 열리지 않는다.
func (s *Service) UpdateSite(ctx context.Context, siteID string,
	name, baseURL *string, allowedDomains *[]string, status *model.Status) (site model.Site, err error) {
	err = s.repo.Write(ctx, func(ctx context.Context, tx store.Tx) error {
		site, err = tx.GetSite(ctx, siteID)
		if err != nil {
			return err
		}
		if name != nil {
			if err := checkName("site_name", *name); err != nil {
				return err
			}
			site.Name = *name
		}
		if status != nil {
			if err := checkStatus(*status); err != nil {
				return err
			}
			site.Status = *status
		}
		if allowedDomains != nil {
			if site.AllowedDomains, err = parseDomains(*allowedDomains); err != nil {
				return err
			}
		}
		if baseURL != nil {
			if site.BaseURL, site.Host, err = parseBaseURL(*baseURL); err != nil {
				return err
			}
		}
		return tx.UpdateSite(ctx, site)
	})
	return site, err
}

// CreateGroup 은 업무 그룹을 등록한다. groupID 는 바꿀 수 없다.
func (s *Service) CreateGroup(ctx context.Context, siteID, groupID, name string, ttl time.Duration) (model.Group, error) {
	if !groupIDPattern.MatchString(groupID) {
		return model.Group{}, bad("group_id must be 1 to 64 characters of A-Z a-z 0-9 - _")
	}
	if err := checkName("group_name", name); err != nil {
		return model.Group{}, err
	}
	if err := s.checkTTL(ttl); err != nil {
		return model.Group{}, err
	}
	g := model.Group{SiteID: siteID, GroupID: groupID, Name: name, LinkTTL: ttl,
		Status: model.StatusActive, CreatedAt: s.now()}
	err := s.repo.Write(ctx, func(ctx context.Context, tx store.Tx) error {
		if _, err := tx.GetSite(ctx, siteID); err != nil {
			return err
		}
		return tx.InsertGroup(ctx, g)
	})
	return g, err
}

// GroupSummary 는 업무 그룹과 그 링크 수이다.
type GroupSummary struct {
	model.Group
	Links int
}

// ListGroups 는 사이트의 업무 그룹을 돌려준다. withCounts 가 아니면 Links 는 0 이다.
func (s *Service) ListGroups(ctx context.Context, siteID string, withCounts bool) (out []GroupSummary, err error) {
	err = s.repo.Read(ctx, func(ctx context.Context, r store.Reader) error {
		if _, err := r.GetSite(ctx, siteID); err != nil {
			return err
		}
		groups, err := r.SelectGroups(ctx, siteID)
		if err != nil {
			return err
		}
		var counts map[string]int
		if withCounts {
			if counts, err = r.CountLinks(ctx, siteID); err != nil {
				return err
			}
		}
		for _, g := range groups {
			out = append(out, GroupSummary{Group: g, Links: counts[g.GroupID]})
		}
		return nil
	})
	return out, err
}

// UpdateGroup 은 nil 이 아닌 항목을 바꾼다. 유효 기간 변경은 이미 만든 링크에 적용하지 않는다.
func (s *Service) UpdateGroup(ctx context.Context, siteID, groupID string,
	name *string, ttl *time.Duration, status *model.Status) (g model.Group, err error) {
	err = s.repo.Write(ctx, func(ctx context.Context, tx store.Tx) error {
		g, err = tx.GetGroup(ctx, siteID, groupID)
		if err != nil {
			return err
		}
		if name != nil {
			if err := checkName("group_name", *name); err != nil {
				return err
			}
			g.Name = *name
		}
		if ttl != nil {
			if err := s.checkTTL(*ttl); err != nil {
				return err
			}
			g.LinkTTL = *ttl
		}
		if status != nil {
			if err := checkStatus(*status); err != nil {
				return err
			}
			g.Status = *status
		}
		return tx.UpdateGroup(ctx, g)
	})
	return g, err
}

// CreateKey 는 API 키를 발급한다. 원문(token)은 이때만 알 수 있다.
func (s *Service) CreateKey(ctx context.Context, name string, perm model.Permission, siteID, groupID string) (key model.APIKey, token string, err error) {
	if err := checkName("key_name", name); err != nil {
		return key, "", err
	}
	switch {
	case perm != model.PermissionWrite && perm != model.PermissionResolve:
		return key, "", bad("permission_type must be write or resolve")
	case perm == model.PermissionWrite && siteID == "":
		return key, "", bad("a write key needs site_id")
	case perm == model.PermissionResolve && groupID != "":
		return key, "", bad("a resolve key cannot be limited to a group")
	}
	token, hash := auth.NewKey()
	key = model.APIKey{KeyID: s.newID(), Hash: hash, Name: name, SiteID: siteID, GroupID: groupID,
		Permission: perm, CreatedAt: s.now()}
	err = s.repo.Write(ctx, func(ctx context.Context, tx store.Tx) error {
		if siteID != "" {
			if _, err := tx.GetSite(ctx, siteID); err != nil {
				return err
			}
		}
		if groupID != "" {
			if _, err := tx.GetGroup(ctx, siteID, groupID); err != nil {
				return err
			}
		}
		return tx.InsertKey(ctx, key)
	})
	if err != nil {
		return model.APIKey{}, "", err
	}
	return key, token, nil
}

// ListKeys 는 모든 키를 돌려준다. 폐기한 키도 포함한다.
func (s *Service) ListKeys(ctx context.Context) (keys []model.APIKey, err error) {
	err = s.repo.Read(ctx, func(ctx context.Context, r store.Reader) (err error) {
		keys, err = r.SelectKeys(ctx)
		return err
	})
	return keys, err
}

// RevokeKey 는 키를 폐기한다.
func (s *Service) RevokeKey(ctx context.Context, keyID string) error {
	return s.repo.Write(ctx, func(ctx context.Context, tx store.Tx) error {
		if _, err := tx.GetKey(ctx, keyID); err != nil {
			return err
		}
		return tx.RevokeKey(ctx, keyID, s.now())
	})
}
