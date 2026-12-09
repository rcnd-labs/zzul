package sqlite

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/rcnd-labs/rcnd-common/dbs"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
)

type siteLinkRow struct {
	LinkID    string `db:"link_id"`
	SiteID    string `db:"site_id"`
	GroupID   string `db:"group_id"`
	Code      string `db:"code"`
	CodeType  string `db:"code_type"`
	TargetURL string `db:"target_url"`
	Status    string `db:"status_type"`
	ExpiresAt int64  `db:"expires_at"`
	CreatedAt int64  `db:"created_at"`
	CreatedBy string `db:"created_by"`
	UpdatedAt int64  `db:"updated_at"`
	BaseURL   string `db:"base_url"`

	PurgedAt      int64 `db:"purged_at"`
	Clicks        int64 `db:"clicks"`
	LastClickedAt int64 `db:"last_clicked_at"`
}

func (r siteLinkRow) model() model.SiteLink {
	l := linkRow{r.LinkID, r.SiteID, r.GroupID, r.Code, r.CodeType, r.TargetURL, r.Status,
		r.ExpiresAt, r.CreatedAt, r.CreatedBy, r.UpdatedAt}
	return model.SiteLink{Link: l.model(), BaseURL: r.BaseURL, PurgedAt: fromUnix(r.PurgedAt),
		Clicks: r.Clicks, LastClickedAt: fromUnix(r.LastClickedAt)}
}

const selectSiteLink = `
SELECT l.link_id, l.site_id, l.group_id, l.code, l.code_type, l.target_url, l.status_type,
       COALESCE(l.expires_at, 0) AS expires_at, l.created_at, l.created_by, l.updated_at, s.base_url,
       COALESCE(l.purged_at, 0) AS purged_at, COALESCE(c.clicks, 0) AS clicks,
       COALESCE(c.last_clicked_at, 0) AS last_clicked_at
  FROM link l JOIN site s ON s.site_id = l.site_id LEFT JOIN link_click c ON c.link_id = l.link_id`

func (q *queries) GetLink(ctx context.Context, linkID string) (model.SiteLink, error) {
	r, err := getOne[siteLinkRow](ctx, q, selectSiteLink+` WHERE l.link_id = :id`, dbs.P{"id": linkID})
	if err != nil {
		return model.SiteLink{}, err
	}
	return r.model(), nil
}

// SelectLinks 는 조건에 맞는 열만 WHERE 에 넣는다. (조건이 인덱스를 쓸 수 있게 함)
func (q *queries) SelectLinks(ctx context.Context, f model.LinkFilter) ([]model.SiteLink, error) {
	var where []string
	p := dbs.P{"limit": f.Limit}
	add := func(cond, name string, value any) {
		where = append(where, cond)
		if name != "" {
			p[name] = value
		}
	}
	if f.SiteID != "" {
		add("l.site_id = :site", "site", f.SiteID)
	}
	if f.GroupID != "" {
		add("l.group_id = :grp", "grp", f.GroupID)
	}
	switch f.Status {
	case model.StatusDisabled:
		add("l.status_type = 'disabled'", "", nil)
	case model.StatusActive:
		add("l.status_type = 'active' AND (l.expires_at IS NULL OR l.expires_at > :now)", "now", f.Now.Unix())
	case model.StatusExpired:
		add("l.status_type = 'active' AND l.expires_at <= :now", "now", f.Now.Unix())
	}
	if f.Query != "" {
		add("(substr(l.code, 1, length(:q)) = :q OR instr(l.target_url, :q) > 0)", "q", f.Query)
	}
	if f.Before != "" {
		add("l.link_id < :before", "before", f.Before)
	}
	query := selectSiteLink
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	rows, err := dbs.Select[siteLinkRow](ctx, q.db, query+" ORDER BY l.link_id DESC LIMIT :limit", p)
	if err != nil {
		return nil, fmt.Errorf("sqlite: select links: %w", err)
	}
	out := make([]model.SiteLink, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.model())
	}
	return out, nil
}

type historyRow struct {
	LinkID    string `db:"link_id"`
	Action    string `db:"action_type"`
	OldValue  string `db:"old_value"`
	NewValue  string `db:"new_value"`
	Actor     string `db:"actor"`
	ChangedAt int64  `db:"changed_at"`
}

func (q *queries) SelectHistory(ctx context.Context, linkID string) ([]model.History, error) {
	rows, err := dbs.Select[historyRow](ctx, q.db, `SELECT link_id, action_type, old_value, new_value, actor, changed_at
  FROM link_history WHERE link_id = :id ORDER BY history_id DESC`, dbs.P{"id": linkID})
	if err != nil {
		return nil, fmt.Errorf("sqlite: select history: %w", err)
	}
	out := make([]model.History, 0, len(rows))
	for _, r := range rows {
		out = append(out, model.History{LinkID: r.LinkID, Action: model.Action(r.Action), OldValue: r.OldValue,
			NewValue: r.NewValue, Actor: r.Actor, ChangedAt: fromUnix(r.ChangedAt)})
	}
	return out, nil
}

func (q *queries) UpdateLink(ctx context.Context, l model.Link) error {
	return q.exec(ctx, "update link", `UPDATE link SET target_url = :target, status_type = :status, updated_at = :at,
       disabled_at = CASE WHEN :status = 'disabled' THEN COALESCE(disabled_at, :at) END
 WHERE link_id = :id`, dbs.P{"id": l.LinkID, "target": l.TargetURL, "status": string(l.Status), "at": unix(l.UpdatedAt)})
}

func (q *queries) InsertHistory(ctx context.Context, h model.History) error {
	return q.exec(ctx, "insert history", `INSERT INTO link_history (link_id, action_type, old_value, new_value, actor, changed_at)
VALUES (:id, :action, :old, :new, :actor, :at)`, dbs.P{"id": h.LinkID, "action": string(h.Action),
		"old": h.OldValue, "new": h.NewValue, "actor": h.Actor, "at": unix(h.ChangedAt)})
}

func (q *queries) CountLinks(ctx context.Context, siteID string) (map[string]int, error) {
	rows, err := dbs.Select[struct {
		GroupID string `db:"group_id"`
		N       int    `db:"n"`
	}](ctx, q.db, `SELECT group_id, COUNT(*) AS n FROM link WHERE site_id = :id GROUP BY group_id`, dbs.P{"id": siteID})
	if err != nil {
		return nil, fmt.Errorf("sqlite: count links: %w", err)
	}
	out := make(map[string]int, len(rows))
	for _, r := range rows {
		out[r.GroupID] = r.N
	}
	return out, nil
}

func (q *queries) TouchKey(ctx context.Context, keyID string, at time.Time) error {
	return q.exec(ctx, "touch key",
		`UPDATE api_key SET last_used_at = :at WHERE key_id = :id AND COALESCE(last_used_at, 0) < :at`,
		dbs.P{"id": keyID, "at": unix(at)})
}
