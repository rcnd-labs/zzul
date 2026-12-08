// Package store 는 저장 인터페이스(DAO)를 정의한다. 업무 규칙은 담지 않는다.
package store

import (
	"context"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
)

// Reader 는 쓰기 메서드가 없는 읽기 전용 접근이다. 없는 링크는 model.ErrLinkNotFound 이다.
type Reader interface {
	GetLinkByCode(ctx context.Context, host, code string) (model.Link, error)
}

// Tx 는 트랜잭션 안의 읽기와 쓰기이다.
type Tx interface {
	Reader
	InsertSite(ctx context.Context, s model.Site) error
	InsertGroup(ctx context.Context, g model.Group) error
	// InsertLink 는 같은 사이트에 같은 코드가 있으면 model.ErrCodeAlreadyUsed 를 돌려준다.
	InsertLink(ctx context.Context, l model.Link) error
}

// Store 는 repository 와 runner 만 다룬다.
type Store interface {
	Reader() Reader
	// RunTx 는 fn 을 트랜잭션으로 실행한다. fn 이 오류를 돌려주면 반영하지 않는다.
	RunTx(ctx context.Context, fn func(ctx context.Context, tx Tx) error) error
	Ping(ctx context.Context) error
	Close() error
}
