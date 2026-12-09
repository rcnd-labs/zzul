package sqlite

import (
	"context"
	"fmt"
	"time"

	"github.com/rcnd-labs/rcnd-common/dbs"
)

func (q *queries) AddClicks(ctx context.Context, linkID string, clicks int64, last time.Time) error {
	return q.exec(ctx, "add clicks", `INSERT INTO link_click (link_id, clicks, last_clicked_at) VALUES (:id, :n, :at)
ON CONFLICT (link_id) DO UPDATE SET clicks = clicks + excluded.clicks,
       last_clicked_at = max(last_clicked_at, excluded.last_clicked_at)`,
		dbs.P{"id": linkID, "n": clicks, "at": unix(last)})
}

// purgeable 은 정리 대상의 조건이다. 만료 시각이나 중지한 시각이 :cutoff 이전이다.
const purgeable = `purged_at IS NULL AND (expires_at <= :cutoff OR (status_type = 'disabled' AND disabled_at <= :cutoff))`

func (q *queries) SelectPurgeable(ctx context.Context, cutoff time.Time, after string, limit int) ([]string, error) {
	rows, err := dbs.Select[struct {
		LinkID string `db:"link_id"`
	}](ctx, q.db, `SELECT link_id FROM link WHERE link_id > :after AND `+purgeable+` ORDER BY link_id LIMIT :limit`,
		dbs.P{"cutoff": cutoff.Unix(), "after": after, "limit": limit})
	if err != nil {
		return nil, fmt.Errorf("sqlite: select purgeable: %w", err)
	}
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.LinkID
	}
	return ids, nil
}

func (q *queries) PurgeLink(ctx context.Context, linkID string, cutoff, at time.Time) (bool, error) {
	n, err := dbs.Update(ctx, q.db, `UPDATE link SET target_url = '', purged_at = :at WHERE link_id = :id AND `+purgeable,
		dbs.P{"id": linkID, "cutoff": cutoff.Unix(), "at": unix(at)})
	if err != nil {
		return false, fmt.Errorf("sqlite: purge link: %w", err)
	}
	if n == 0 {
		return false, nil
	}
	return true, q.exec(ctx, "purge history", `DELETE FROM link_history WHERE link_id = :id`, dbs.P{"id": linkID})
}
