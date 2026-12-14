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

// SelectPurgeable 은 두 조건을 따로 찾아 합친다. (조건마다 부분 인덱스를 쓰며, OR 로 묶으면 전체를 훑는다)
// IS NOT NULL 은 부분 인덱스의 조건과 같아야 인덱스를 쓴다.
func (q *queries) SelectPurgeable(ctx context.Context, cutoff time.Time, limit int) ([]string, error) {
	rows, err := dbs.Select[struct {
		LinkID string `db:"link_id"`
	}](ctx, q.db, `
SELECT link_id FROM link WHERE purged_at IS NULL AND expires_at IS NOT NULL AND expires_at <= :cutoff
UNION
SELECT link_id FROM link WHERE purged_at IS NULL AND status_type = 'disabled' AND disabled_at IS NOT NULL AND disabled_at <= :cutoff
LIMIT :limit`, dbs.P{"cutoff": cutoff.Unix(), "limit": limit})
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
