package tool

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/rcnd-labs/rcnd-common/apps"

	"github.com/gtcheols/rcnd-zzul/internal/base/config"
	"github.com/gtcheols/rcnd-zzul/internal/repository"
	runnerapi "github.com/gtcheols/rcnd-zzul/internal/runner/api"
	"github.com/gtcheols/rcnd-zzul/internal/runner/lock"
)

// restorer 는 설정을 Prepare 에서 받아 Run 에서 쓴다.
type restorer struct{ conf *config.APIConfig }

func (r *restorer) prepare(_ context.Context, base *apps.BaseAppConf) (err error) {
	r.conf, err = config.LoadStore(base)
	return err
}

func (r *restorer) run(ctx context.Context) (err error) {
	conf := r.conf
	if conf.ReplicaURL == "" {
		return errors.New("replica.url is not configured")
	}
	var at time.Time
	if s := strings.TrimSpace(apps.GetConfStr("restore_at", "")); s != "" {
		if at, err = time.Parse(time.RFC3339, s); err != nil {
			return fmt.Errorf("--at must be RFC 3339, such as 2026-01-02T15:04:05+09:00: %w", err)
		}
	}
	dbPath, err := filepath.Abs(conf.StorePath)
	if err != nil {
		return err
	}
	unlock, err := lock.File(conf.StorePath + ".lock")
	if err != nil {
		return fmt.Errorf("stop zzul-api first: %w", err)
	}
	defer func() { _ = unlock() }()

	rep, err := runnerapi.Replicator(conf)
	if err != nil {
		return err
	}
	kept, err := repository.RestoreAt(ctx, dbPath, rep, at, ".before-restore-"+time.Now().UTC().Format("20060102T150405Z"))
	if err != nil {
		return err
	}
	fmt.Println("restored:", dbPath)
	if kept != "" {
		fmt.Println("previous database:", kept)
	}
	return nil
}
