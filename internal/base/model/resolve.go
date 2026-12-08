package model

import "time"

// Resolved 는 복원 결과이다. ExpiresAt 이 0 값이면 만료 없음이다.
type Resolved struct {
	TargetURL string
	ExpiresAt time.Time
}
