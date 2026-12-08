// Package replica 는 복제본(복원, 복제)의 인터페이스를 정의한다.
package replica

import (
	"context"
	"time"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
)

// Replicator 는 DB 파일 하나의 복원과 백그라운드 복제를 맡는다.
type Replicator interface {
	// Restore 는 복제본에서 dbPath 로 복원한다. at 이 0 값이면 최신 상태이다.
	// 복제본에 파일이 하나도 없으면 false, nil 이다. 파일이 있는데 복원할 수 없으면 오류이다.
	Restore(ctx context.Context, dbPath string, at time.Time) (restored bool, err error)
	// Start 는 백그라운드 복제를 시작한다.
	Start(ctx context.Context, dbPath string) error
	// Discard 는 dbPath 의 DB 파일을 바꿔 놓기 전에 복제 도구의 로컬 상태를 지운다.
	Discard(dbPath string) error
	Status() model.ReplicaStatus
	// Close 는 마지막 복제를 하고 끝낸다.
	Close(ctx context.Context) error
}
