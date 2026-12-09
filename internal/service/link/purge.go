package link

import (
	"context"
	"time"

	"github.com/gtcheols/rcnd-zzul/internal/repository/store"
)

const purgeBatch = 500 // 한 트랜잭션에 정리하는 링크 수. 다른 쓰기를 오래 막지 않는다

// Purge 는 만료했거나 중지한 지 retention 이 지난 링크의 목적지와 변경 이력을 지우고 건수를 돌려준다.
// retention 이 0 이하이면 아무것도 하지 않는다.
func (s *Service) Purge(ctx context.Context, retention time.Duration) (int, error) {
	if retention <= 0 {
		return 0, nil
	}
	now := s.clk.Now().UTC().Truncate(time.Second)
	cutoff := now.Add(-retention)
	purged := 0
	for ctx.Err() == nil {
		var ids []string
		err := s.repo.Read(ctx, func(ctx context.Context, r store.Reader) (err error) {
			ids, err = r.SelectPurgeable(ctx, cutoff, purgeBatch)
			return err
		})
		if err != nil || len(ids) == 0 {
			return purged, err
		}
		n := 0
		err = s.repo.Write(ctx, func(ctx context.Context, tx store.Tx) error {
			n = 0
			for _, id := range ids {
				ok, err := tx.PurgeLink(ctx, id, cutoff, now) // 그 사이에 재개한 링크는 남는다
				if err != nil {
					return err
				}
				if ok {
					n++
				}
			}
			return nil
		})
		if err != nil {
			return purged, err
		}
		purged += n
		if n == 0 { // 읽은 사이에 모두 바뀌었다. 같은 대상을 다시 읽는 반복을 막는다
			return purged, nil
		}
	}
	return purged, ctx.Err()
}
