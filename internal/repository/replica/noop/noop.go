// Package noop 은 복제 설정이 없을 때의 구현이다.
package noop

import (
	"context"
	"time"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/repository/replica"
)

// Replicator 는 아무것도 복원하거나 복제하지 않는다.
type Replicator struct{}

var _ replica.Replicator = Replicator{}

func (Replicator) Restore(context.Context, string, time.Time) (bool, error) { return false, nil }
func (Replicator) Start(context.Context, string) error                      { return nil }
func (Replicator) Status() model.ReplicaStatus                              { return model.ReplicaStatus{} }
func (Replicator) Close(context.Context) error                              { return nil }
func (Replicator) Discard(string) error                                     { return nil }
