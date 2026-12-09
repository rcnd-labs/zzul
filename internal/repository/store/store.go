// Package store 는 저장 인터페이스(DAO)를 정의한다. 업무 규칙은 담지 않는다.
package store

import (
	"context"
	"time"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
)

// Reader 는 쓰기 메서드가 없는 읽기 전용 접근이다.
// 없는 링크는 model.ErrLinkNotFound, 그 밖의 없는 대상은 model.ErrNotFound 이다.
type Reader interface {
	GetLinkByCode(ctx context.Context, host, code string) (model.Link, error)
	GetLink(ctx context.Context, linkID string) (model.SiteLink, error)
	// SelectLinks 는 최신 생성 순이다.
	SelectLinks(ctx context.Context, f model.LinkFilter) ([]model.SiteLink, error)
	SelectHistory(ctx context.Context, linkID string) ([]model.History, error)
	GetSite(ctx context.Context, siteID string) (model.Site, error)
	GetSiteByHost(ctx context.Context, host string) (model.Site, error)
	SelectSites(ctx context.Context) ([]model.Site, error)
	GetGroup(ctx context.Context, siteID, groupID string) (model.Group, error)
	SelectGroups(ctx context.Context, siteID string) ([]model.Group, error)
	GetKey(ctx context.Context, keyID string) (model.APIKey, error)
	GetKeyByHash(ctx context.Context, hash []byte) (model.APIKey, error)
	SelectKeys(ctx context.Context) ([]model.APIKey, error)
	// CountLinks 는 사이트의 업무 그룹별 링크 수이다. 링크가 없는 그룹은 없다.
	CountLinks(ctx context.Context, siteID string) (map[string]int, error)
	// SelectPurgeable 은 cutoff 이전에 만료했거나 중지했고 정리하지 않은 링크의 ID 이다. after 다음부터 ID 순이다.
	SelectPurgeable(ctx context.Context, cutoff time.Time, after string, limit int) ([]string, error)
}

// Tx 는 트랜잭션 안의 읽기와 쓰기이다.
type Tx interface {
	Reader
	// InsertSite, InsertGroup 은 중복이면 model.ErrAlreadyExists 를 돌려준다.
	InsertSite(ctx context.Context, s model.Site) error
	InsertGroup(ctx context.Context, g model.Group) error
	// UpdateSite 는 이름, 기준 주소, 상태를(호스트가 중복이면 model.ErrAlreadyExists), UpdateGroup 은 이름, 유효 기간, 상태를 바꾼다.
	UpdateSite(ctx context.Context, s model.Site) error
	UpdateGroup(ctx context.Context, g model.Group) error
	InsertKey(ctx context.Context, k model.APIKey) error
	// RevokeKey 는 이미 폐기한 키의 폐기 시각을 바꾸지 않는다.
	RevokeKey(ctx context.Context, keyID string, at time.Time) error
	// InsertLink 는 같은 사이트에 같은 코드가 있으면 model.ErrCodeAlreadyUsed 를 돌려준다.
	InsertLink(ctx context.Context, l model.Link) error
	// UpdateLink 는 목적지, 상태, 변경 시각을 바꾼다. 중지한 시각은 상태에 따라 함께 정한다.
	UpdateLink(ctx context.Context, l model.Link) error
	InsertHistory(ctx context.Context, h model.History) error
	// TouchKey 는 키의 마지막 사용 시각을 뒤로만 바꾼다.
	TouchKey(ctx context.Context, keyID string, at time.Time) error
	// AddClicks 는 클릭 합계를 더하고 마지막 접속 시각을 뒤로만 바꾼다.
	AddClicks(ctx context.Context, linkID string, clicks int64, last time.Time) error
	// PurgeLink 는 아직 정리 대상이면 목적지를 비우고 변경 이력을 지운다.
	PurgeLink(ctx context.Context, linkID string, cutoff, at time.Time) (bool, error)
}

// Store 는 repository 와 runner 만 다룬다.
type Store interface {
	Reader() Reader
	// RunTx 는 fn 을 트랜잭션으로 실행한다. fn 이 오류를 돌려주면 반영하지 않는다.
	RunTx(ctx context.Context, fn func(ctx context.Context, tx Tx) error) error
	Ping(ctx context.Context) error
	Close() error
}
