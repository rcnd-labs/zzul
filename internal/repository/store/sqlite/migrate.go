package sqlite

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/rcnd-labs/rcnd-common/dbs"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

type migration struct {
	version int
	name    string
	sql     string
}

func loadMigrations() ([]migration, error) {
	entries, err := migrationFiles.ReadDir("migrations")
	if err != nil {
		return nil, err
	}
	var out []migration
	for _, e := range entries {
		num, _, ok := strings.Cut(e.Name(), "_")
		v, err := strconv.Atoi(num)
		if !ok || err != nil {
			return nil, fmt.Errorf("sqlite: bad migration file name %q", e.Name())
		}
		b, err := migrationFiles.ReadFile("migrations/" + e.Name())
		if err != nil {
			return nil, err
		}
		out = append(out, migration{version: v, name: e.Name(), sql: string(b)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].version < out[j].version })
	if err := checkMigrations(out); err != nil {
		return nil, err
	}
	return out, nil
}

// checkMigrations 는 번호가 1 이상이고 서로 달라야 한다고 확인한다. 번호는 이어지지 않아도 된다.
// 오래된 파일을 지우고 기준 스키마 하나로 합치면 번호가 중간부터 시작할 수 있기 때문이다. 목록은 번호 순이어야 한다.
func checkMigrations(all []migration) error {
	for i, m := range all {
		if m.version < 1 {
			return fmt.Errorf("sqlite: migration number must be 1 or more: %s", m.name)
		}
		if i > 0 && m.version <= all[i-1].version {
			return fmt.Errorf("sqlite: migration numbers must be unique and increasing: %s", m.name)
		}
	}
	return nil
}

type versionRow struct {
	UserVersion int `db:"user_version"`
}

// migrate 는 PRAGMA user_version 보다 큰 번호의 파일을 차례로 적용한다.
func migrate(ctx context.Context, db *dbs.DB) error {
	all, err := loadMigrations()
	if err != nil {
		return err
	}
	return applyMigrations(ctx, db, all)
}

// applyMigrations 는 파일 개수가 아니라 파일의 번호로 DB 의 버전과 비교한다.
// DB 의 버전이 가장 높은 번호보다 크면 이 실행 파일이 모르는 스키마이므로 거부한다.
// 가장 낮은 번호의 앞 번호보다도 낮은 기존 DB 는 건너뛴 변경을 알 수 없어 거부한다. (새 DB 는 0 이다)
func applyMigrations(ctx context.Context, db *dbs.DB, all []migration) error {
	if err := checkMigrations(all); err != nil {
		return err
	}
	if len(all) == 0 {
		return errors.New("sqlite: no migrations")
	}
	cur, err := dbs.SelectOne[versionRow](ctx, db, `PRAGMA user_version`, nil)
	if err != nil {
		return fmt.Errorf("sqlite: read schema version: %w", err)
	}
	latest := all[len(all)-1].version
	if cur.UserVersion > latest {
		return fmt.Errorf("sqlite: db schema version %d is newer than this binary knows (%d)", cur.UserVersion, latest)
	}
	if first := all[0].version; cur.UserVersion != 0 && cur.UserVersion < first-1 {
		return fmt.Errorf("sqlite: db schema version %d is older than the oldest migration %d can upgrade", cur.UserVersion, first)
	}
	for _, m := range all {
		if m.version <= cur.UserVersion {
			continue
		}
		err := dbs.RunTx(ctx, db, func(ctx context.Context) error {
			if _, err := dbs.Exec(ctx, db, m.sql, nil); err != nil {
				return err
			}
			_, err := dbs.Exec(ctx, db, fmt.Sprintf("PRAGMA user_version = %d", m.version), nil)
			return err
		})
		if err != nil {
			return fmt.Errorf("sqlite: apply migration %s: %w", m.name, err)
		}
	}
	return nil
}
