// Package sqlite 는 store 인터페이스의 SQLite 구현이다. SQL 은 이 패키지에만 둔다.
package sqlite

import (
	"context"
	"fmt"
	"strings"

	"github.com/rcnd-labs/rcnd-common/dbs"
	_ "modernc.org/sqlite" // SQLite 드라이버 (cgo 없음)

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/repository/store"
)

const maxOpenConns = 8

// Store 는 SQLite 파일 하나를 연 store.Store 이다.
type Store struct {
	db *dbs.DB
	q  *queries
}

var _ store.Store = (*Store)(nil)

// dsn 은 DB 파일을 여는 연결 문자열이다. 성공 응답을 받은 변경이 남도록 synchronous=FULL 을 쓴다.
// 트랜잭션은 시작할 때 쓰기 잠금을 얻는다(immediate). 읽고 나서 쓰다가 잠금 충돌로 실패하지 않게 함이다.
func dsn(path string) string {
	esc := strings.NewReplacer("%", "%25", "?", "%3F", "#", "%23").Replace(path)
	return "file:" + esc + "?_txlock=immediate" +
		"&_pragma=busy_timeout(5000)&_pragma=journal_mode(wal)&_pragma=synchronous(full)&_pragma=foreign_keys(1)"
}

// Option 은 연결 설정을 바꾼다.
type Option func(dsn string) string

// ExternalCheckpoint 는 자동 checkpoint 를 끈다. 복제 도구가 WAL 을 읽은 뒤 checkpoint 하게 함이다.
func ExternalCheckpoint() Option {
	return func(dsn string) string { return dsn + "&_pragma=wal_autocheckpoint(0)" }
}

// Open 은 DB 파일을 열고 스키마를 최신으로 맞춘다. DB 의 스키마가 이 바이너리가 아는 것보다 새로우면 오류이다.
func Open(ctx context.Context, path string, opts ...Option) (*Store, error) {
	source := dsn(path)
	for _, o := range opts {
		source = o(source)
	}
	db, err := dbs.Open(dbs.Config{Type: "sqlite", DSN: source, MaxOpenConns: maxOpenConns}, dbs.WithLogParams(false))
	if err != nil {
		return nil, fmt.Errorf("sqlite: open: %w", err)
	}
	if err := db.Ping(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("sqlite: ping: %w", err)
	}
	if err := migrate(ctx, db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{db: db, q: &queries{db: db}}, nil
}

// Reader 는 읽기 전용 접근을 돌려준다.
func (s *Store) Reader() store.Reader { return s.q }

// RunTx 는 fn 을 트랜잭션으로 실행한다.
func (s *Store) RunTx(ctx context.Context, fn func(ctx context.Context, tx store.Tx) error) error {
	return dbs.RunTx(ctx, s.db, func(ctx context.Context) error { return fn(ctx, s.q) })
}

// Ping 은 DB 에 접근할 수 있는지 확인한다.
func (s *Store) Ping(ctx context.Context) error {
	if err := s.db.Ping(ctx); err != nil {
		return model.NewError(model.CodeStoreUnavailable, "store unavailable", err)
	}
	return nil
}

// Close 는 DB 를 닫는다.
func (s *Store) Close() error { return s.db.Close() }
