package model

import "time"

// Permission 은 API 키의 권한이다. write 키는 복원도 할 수 있다.
type Permission string

const (
	PermissionWrite   Permission = "write"
	PermissionResolve Permission = "resolve"
)

// APIKey 는 API 키의 저장 정보이다. 원문은 갖지 않는다.
type APIKey struct {
	KeyID      string
	Hash       []byte
	Name       string
	SiteID     string // 비면 전체 사이트 (resolve 키만)
	GroupID    string // 비면 사이트 전체
	Permission Permission
	CreatedAt  time.Time
	RevokedAt  time.Time // 0 값이면 유효
	LastUsedAt time.Time
}
