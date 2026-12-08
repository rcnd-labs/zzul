package sqlite

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/gtcheols/rcnd-common/dbs"
	msqlite "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/repository/store"
)

// queries 는 SQL 을 실행한다. 트랜잭션은 ctx 로 이어진다.
type queries struct{ db *dbs.DB }

var _ store.Tx = (*queries)(nil)

type linkRow struct {
	LinkID    string `db:"link_id"`
	SiteID    string `db:"site_id"`
	GroupID   string `db:"group_id"`
	Code      string `db:"code"`
	CodeType  string `db:"code_type"`
	TargetURL string `db:"target_url"`
	Status    string `db:"status"`
	ExpiresAt int64  `db:"expires_at"` // 0 은 만료 없음
	CreatedAt int64  `db:"created_at"`
	CreatedBy string `db:"created_by"`
	UpdatedAt int64  `db:"updated_at"`
}

func (r linkRow) model() model.Link {
	return model.Link{
		LinkID: r.LinkID, SiteID: r.SiteID, GroupID: r.GroupID, Code: r.Code,
		CodeType: model.CodeType(r.CodeType), TargetURL: r.TargetURL, Status: model.Status(r.Status),
		ExpiresAt: fromUnix(r.ExpiresAt), CreatedAt: fromUnix(r.CreatedAt), CreatedBy: r.CreatedBy,
		UpdatedAt: fromUnix(r.UpdatedAt),
	}
}

func unix(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.Unix()
}

func fromUnix(v int64) time.Time {
	if v == 0 {
		return time.Time{}
	}
	return time.Unix(v, 0).UTC()
}

func (q *queries) GetLinkByCode(ctx context.Context, host, code string) (model.Link, error) {
	r, err := dbs.SelectOne[linkRow](ctx, q.db, `
SELECT l.link_id, l.site_id, l.group_id, l.code, l.code_type, l.target_url, l.status,
       COALESCE(l.expires_at, 0) AS expires_at, l.created_at, l.created_by, l.updated_at
  FROM link l JOIN site s ON s.site_id = l.site_id
 WHERE s.host = :host AND l.code = :code`, dbs.P{"host": host, "code": code})
	if errors.Is(err, dbs.ErrNotFound) {
		return model.Link{}, model.ErrLinkNotFound
	}
	if err != nil {
		return model.Link{}, fmt.Errorf("sqlite: get link: %w", err)
	}
	return r.model(), nil
}

func (q *queries) InsertSite(ctx context.Context, s model.Site) error {
	domains, err := domainsJSON(s.AllowedDomains)
	if err != nil {
		return err
	}
	_, err = dbs.Exec(ctx, q.db, `
INSERT INTO site (site_id, name, base_url, host, allowed_domains, status, created_at)
VALUES (:site_id, :name, :base_url, :host, :domains, :status, :created_at)`, dbs.P{
		"site_id": s.SiteID, "name": s.Name, "base_url": s.BaseURL, "host": s.Host,
		"domains": domains, "status": string(s.Status), "created_at": unix(s.CreatedAt),
	})
	if duplicated(err) {
		return model.ErrAlreadyExists
	}
	if err != nil {
		return fmt.Errorf("sqlite: insert site: %w", err)
	}
	return nil
}

func (q *queries) InsertGroup(ctx context.Context, g model.Group) error {
	_, err := dbs.Exec(ctx, q.db, `
INSERT INTO site_group (site_id, group_id, name, link_ttl_sec, status, created_at)
VALUES (:site_id, :group_id, :name, :ttl, :status, :created_at)`, dbs.P{
		"site_id": g.SiteID, "group_id": g.GroupID, "name": g.Name, "ttl": int64(g.LinkTTL / time.Second),
		"status": string(g.Status), "created_at": unix(g.CreatedAt),
	})
	if duplicated(err) {
		return model.ErrAlreadyExists
	}
	if err != nil {
		return fmt.Errorf("sqlite: insert group: %w", err)
	}
	return nil
}

func (q *queries) InsertLink(ctx context.Context, l model.Link) error {
	var expires any // NULL 은 만료 없음
	if !l.ExpiresAt.IsZero() {
		expires = l.ExpiresAt.Unix()
	}
	_, err := dbs.Exec(ctx, q.db, `
INSERT INTO link (link_id, site_id, group_id, code, code_type, target_url, status, expires_at, created_at, created_by, updated_at)
VALUES (:link_id, :site_id, :group_id, :code, :code_type, :target_url, :status, :expires_at, :created_at, :created_by, :updated_at)`, dbs.P{
		"link_id": l.LinkID, "site_id": l.SiteID, "group_id": l.GroupID, "code": l.Code,
		"code_type": string(l.CodeType), "target_url": l.TargetURL, "status": string(l.Status),
		"expires_at": expires, "created_at": unix(l.CreatedAt), "created_by": l.CreatedBy,
		"updated_at": unix(l.UpdatedAt),
	})
	// link_id(기본 키)의 중복은 별도 코드(PRIMARYKEY)이므로 UNIQUE 위반은 (site_id, code) 뿐이다.
	if se, ok := errors.AsType[*msqlite.Error](err); ok && se.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
		return model.ErrCodeAlreadyUsed
	}
	if err != nil {
		return fmt.Errorf("sqlite: insert link: %w", err)
	}
	return nil
}

func domainsJSON(domains []string) (string, error) {
	if domains == nil {
		domains = []string{}
	}
	b, err := json.Marshal(domains)
	return string(b), err
}
