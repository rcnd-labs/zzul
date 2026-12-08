package model

import "time"

// ReplicaStatus 는 복제 상태이다.
type ReplicaStatus struct {
	Enabled    bool
	LastSyncAt time.Time
	Lagging    bool
}

// RepositoryStatus 는 데이터 계층의 상태이다.
type RepositoryStatus struct {
	DBSizeBytes int64
	Replica     ReplicaStatus
}
