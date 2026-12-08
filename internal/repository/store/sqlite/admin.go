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
)

// duplicated 는 유일 제약(기본 키 포함) 위반인지 알려 준다.
func duplicated(err error) bool {
	se, ok := errors.AsType[*msqlite.Error](err)
	return ok && (se.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE || se.Code() == sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY)
}

type siteRow struct {
	SiteID         string `db:"site_id"`
	Name           string `db:"name"`
	BaseURL        string `db:"base_url"`
	Host           string `db:"host"`
	AllowedDomains string `db:"allowed_domains"`
	Status         string `db:"status"`
	CreatedAt      int64  `db:"created_at"`
}

func (r siteRow) model() (model.Site, error) {
	s := model.Site{SiteID: r.SiteID, Name: r.Name, BaseURL: r.BaseURL, Host: r.Host,
		Status: model.Status(r.Status), CreatedAt: fromUnix(r.CreatedAt)}
	if err := json.Unmarshal([]byte(r.AllowedDomains), &s.AllowedDomains); err != nil {
		return model.Site{}, fmt.Errorf("sqlite: allowed_domains: %w", err)
	}
	return s, nil
}

type groupRow struct {
	SiteID    string `db:"site_id"`
	GroupID   string `db:"group_id"`
	Name      string `db:"name"`
	TTLSec    int64  `db:"link_ttl_sec"`
	Status    string `db:"status"`
	CreatedAt int64  `db:"created_at"`
}

func (r groupRow) model() model.Group {
	return model.Group{SiteID: r.SiteID, GroupID: r.GroupID, Name: r.Name,
		LinkTTL: time.Duration(r.TTLSec) * time.Second, Status: model.Status(r.Status), CreatedAt: fromUnix(r.CreatedAt)}
}

type keyRow struct {
	KeyID      string `db:"key_id"`
	Hash       []byte `db:"key_hash"`
	Name       string `db:"name"`
	SiteID     string `db:"site_id"`
	GroupID    string `db:"group_id"`
	Permission string `db:"permission"`
	CreatedAt  int64  `db:"created_at"`
	RevokedAt  int64  `db:"revoked_at"`
	LastUsedAt int64  `db:"last_used_at"`
}

func (r keyRow) model() model.APIKey {
	return model.APIKey{KeyID: r.KeyID, Hash: r.Hash, Name: r.Name, SiteID: r.SiteID, GroupID: r.GroupID,
		Permission: model.Permission(r.Permission), CreatedAt: fromUnix(r.CreatedAt),
		RevokedAt: fromUnix(r.RevokedAt), LastUsedAt: fromUnix(r.LastUsedAt)}
}

const (
	selectSite  = `SELECT site_id, name, base_url, host, allowed_domains, status, created_at FROM site`
	selectGroup = `SELECT site_id, group_id, name, link_ttl_sec, status, created_at FROM site_group`
	selectKey   = `SELECT key_id, key_hash, name, COALESCE(site_id, '') AS site_id, COALESCE(group_id, '') AS group_id,
       permission, created_at, COALESCE(revoked_at, 0) AS revoked_at, COALESCE(last_used_at, 0) AS last_used_at FROM api_key`
)

// getOne 은 한 행을 읽는다. 없으면 model.ErrNotFound 이다.
func getOne[T any](ctx context.Context, q *queries, query string, p dbs.P) (T, error) {
	r, err := dbs.SelectOne[T](ctx, q.db, query, p)
	if errors.Is(err, dbs.ErrNotFound) {
		return r, model.ErrNotFound
	}
	if err != nil {
		return r, fmt.Errorf("sqlite: select: %w", err)
	}
	return r, nil
}

func (q *queries) getSite(ctx context.Context, where string, p dbs.P) (model.Site, error) {
	r, err := getOne[siteRow](ctx, q, selectSite+where, p)
	if err != nil {
		return model.Site{}, err
	}
	return r.model()
}

func (q *queries) GetSite(ctx context.Context, siteID string) (model.Site, error) {
	return q.getSite(ctx, ` WHERE site_id = :id`, dbs.P{"id": siteID})
}

func (q *queries) GetSiteByHost(ctx context.Context, host string) (model.Site, error) {
	return q.getSite(ctx, ` WHERE host = :host`, dbs.P{"host": host})
}

func (q *queries) SelectSites(ctx context.Context) ([]model.Site, error) {
	rows, err := dbs.Select[siteRow](ctx, q.db, selectSite+` ORDER BY site_id`, dbs.P{})
	if err != nil {
		return nil, fmt.Errorf("sqlite: select sites: %w", err)
	}
	out := make([]model.Site, 0, len(rows))
	for _, r := range rows {
		s, err := r.model()
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

func (q *queries) GetGroup(ctx context.Context, siteID, groupID string) (model.Group, error) {
	r, err := getOne[groupRow](ctx, q, selectGroup+` WHERE site_id = :site AND group_id = :grp`,
		dbs.P{"site": siteID, "grp": groupID})
	if err != nil {
		return model.Group{}, err
	}
	return r.model(), nil
}

func (q *queries) SelectGroups(ctx context.Context, siteID string) ([]model.Group, error) {
	rows, err := dbs.Select[groupRow](ctx, q.db, selectGroup+` WHERE site_id = :site ORDER BY group_id`,
		dbs.P{"site": siteID})
	if err != nil {
		return nil, fmt.Errorf("sqlite: select groups: %w", err)
	}
	out := make([]model.Group, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.model())
	}
	return out, nil
}

func (q *queries) getKey(ctx context.Context, where string, p dbs.P) (model.APIKey, error) {
	r, err := getOne[keyRow](ctx, q, selectKey+where, p)
	if err != nil {
		return model.APIKey{}, err
	}
	return r.model(), nil
}

func (q *queries) GetKey(ctx context.Context, keyID string) (model.APIKey, error) {
	return q.getKey(ctx, ` WHERE key_id = :id`, dbs.P{"id": keyID})
}

func (q *queries) GetKeyByHash(ctx context.Context, hash []byte) (model.APIKey, error) {
	return q.getKey(ctx, ` WHERE key_hash = :hash`, dbs.P{"hash": hash})
}

func (q *queries) SelectKeys(ctx context.Context) ([]model.APIKey, error) {
	rows, err := dbs.Select[keyRow](ctx, q.db, selectKey+` ORDER BY key_id`, dbs.P{})
	if err != nil {
		return nil, fmt.Errorf("sqlite: select keys: %w", err)
	}
	out := make([]model.APIKey, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.model())
	}
	return out, nil
}

func (q *queries) exec(ctx context.Context, what, query string, p dbs.P) error {
	if _, err := dbs.Exec(ctx, q.db, query, p); err != nil {
		return fmt.Errorf("sqlite: %s: %w", what, err)
	}
	return nil
}

func (q *queries) UpdateSite(ctx context.Context, s model.Site) error {
	err := q.exec(ctx, "update site",
		`UPDATE site SET name = :name, base_url = :base_url, host = :host, status = :status WHERE site_id = :id`,
		dbs.P{"id": s.SiteID, "name": s.Name, "base_url": s.BaseURL, "host": s.Host, "status": string(s.Status)})
	if duplicated(err) {
		return model.ErrAlreadyExists
	}
	return err
}

func (q *queries) GetFormerHostOwner(ctx context.Context, host string) (string, error) {
	r, err := getOne[struct {
		SiteID string `db:"site_id"`
	}](ctx, q, `SELECT site_id FROM site_former_host WHERE host = :host`, dbs.P{"host": host})
	return r.SiteID, err
}

func (q *queries) SetFormerHost(ctx context.Context, host, siteID string) error {
	return q.exec(ctx, "set former host", `INSERT OR REPLACE INTO site_former_host (host, site_id) VALUES (:host, :id)`,
		dbs.P{"host": host, "id": siteID})
}

func (q *queries) DeleteFormerHost(ctx context.Context, host string) error {
	return q.exec(ctx, "delete former host", `DELETE FROM site_former_host WHERE host = :host`, dbs.P{"host": host})
}

func (q *queries) UpdateGroup(ctx context.Context, g model.Group) error {
	return q.exec(ctx, "update group", `UPDATE site_group SET name = :name, link_ttl_sec = :ttl, status = :status
 WHERE site_id = :site AND group_id = :grp`, dbs.P{"site": g.SiteID, "grp": g.GroupID, "name": g.Name,
		"ttl": int64(g.LinkTTL / time.Second), "status": string(g.Status)})
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func (q *queries) InsertKey(ctx context.Context, k model.APIKey) error {
	return q.exec(ctx, "insert key", `
INSERT INTO api_key (key_id, key_hash, name, site_id, group_id, permission, created_at)
VALUES (:id, :hash, :name, :site, :grp, :permission, :created_at)`, dbs.P{"id": k.KeyID, "hash": k.Hash,
		"name": k.Name, "site": nullable(k.SiteID), "grp": nullable(k.GroupID),
		"permission": string(k.Permission), "created_at": unix(k.CreatedAt)})
}

func (q *queries) RevokeKey(ctx context.Context, keyID string, at time.Time) error {
	return q.exec(ctx, "revoke key", `UPDATE api_key SET revoked_at = :at WHERE key_id = :id AND revoked_at IS NULL`,
		dbs.P{"id": keyID, "at": unix(at)})
}
