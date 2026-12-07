// Package m1 은 Litestream 을 라이브러리로 내장할 수 있는지 확인하는 시험이다. 제품 코드가 아니다.
package m1

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	ls "github.com/benbjohnson/litestream"
	"github.com/benbjohnson/litestream/file"
	_ "modernc.org/sqlite"
)

const dsn = "?_txlock=immediate&_pragma=busy_timeout(5000)&_pragma=journal_mode(wal)&_pragma=synchronous(full)&_pragma=wal_autocheckpoint(0)"

func openSQL(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+path+dsn)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func exec(t *testing.T, db *sql.DB, q string, args ...any) {
	t.Helper()
	if _, err := db.Exec(q, args...); err != nil {
		t.Fatal(err)
	}
}

func count(t *testing.T, path string) (n int) {
	t.Helper()
	db := openSQL(t, path)
	defer db.Close()
	if err := db.QueryRow("SELECT COUNT(*) FROM t").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func restore(t *testing.T, replicaDir, out string) error {
	opt := ls.NewRestoreOptions()
	opt.OutputPath = out
	_, err := ls.NewReplicaWithClient(nil, file.NewReplicaClient(replicaDir)).RestoreWithTXID(t.Context(), opt)
	return err
}

// 백그라운드 복제를 켠 상태에서 (1) 닫지 않고도 주기 안에 복제되고 (2) 닫은 뒤 DB 를 지워도 복원된다.
func TestReplicateDeleteRestore(t *testing.T) {
	dir := t.TempDir()
	dbPath, replicaDir := filepath.Join(dir, "z.db"), filepath.Join(dir, "replica")
	app := openSQL(t, dbPath)
	exec(t, app, "CREATE TABLE t (id INTEGER PRIMARY KEY, v TEXT)")

	ldb := ls.NewDB(dbPath)
	ldb.MonitorInterval = 100 * time.Millisecond
	rep := ls.NewReplicaWithClient(ldb, file.NewReplicaClient(replicaDir))
	rep.SyncInterval = 100 * time.Millisecond
	ldb.Replica = rep
	if err := ldb.Open(); err != nil {
		t.Fatal(err)
	}
	for i := range 100 {
		exec(t, app, "INSERT INTO t (v) VALUES (?)", i)
	}

	// (1) 종료 없이 : 프로세스가 갑자기 죽어도 이 시점의 복제본이 남는다.
	from := time.Now()
	for {
		out := filepath.Join(t.TempDir(), "live.db")
		if restore(t, replicaDir, out) == nil && count(t, out) == 100 {
			break
		}
		if time.Since(from) > 10*time.Second {
			t.Fatal("10초 안에 복제되지 않았다 (NFR-R5)")
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Logf("background replication lag <= %v", time.Since(from))

	// (2) 마지막 변경 → 종료 → 삭제 → 복원
	exec(t, app, "INSERT INTO t (v) VALUES ('last')")
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	if err := errors.Join(ldb.SyncAndWait(ctx), ldb.Close(ctx), app.Close()); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{dbPath, dbPath + "-wal", dbPath + "-shm"} {
		_ = os.Remove(p)
	}
	if err := os.RemoveAll(dbPath + "-litestream"); err != nil {
		t.Fatal(err)
	}
	if err := restore(t, replicaDir, dbPath); err != nil {
		t.Fatal(err)
	}
	if n := count(t, dbPath); n != 101 {
		t.Fatalf("restored rows = %d, want 101", n)
	}
}

// 빈 복제본의 복원이 어떤 오류인지 확인한다. (M3 에서 "복제본이 비었음"을 판정하는 근거)
func TestRestoreEmptyReplica(t *testing.T) {
	dir := t.TempDir()
	err := restore(t, filepath.Join(dir, "replica"), filepath.Join(dir, "z.db"))
	t.Logf("empty replica: %v", err)
	if !errors.Is(err, ls.ErrTxNotAvailable) && !errors.Is(err, ls.ErrNoSnapshots) {
		t.Fatalf("unexpected: %v", err)
	}
}
