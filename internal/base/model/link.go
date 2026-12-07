package model

import "time"

// Status 는 사이트, 업무 그룹, 링크의 저장 상태이다. 만료는 저장하지 않고 ExpiresAt 으로 판정한다.
type Status string

const (
	StatusActive   Status = "active"
	StatusDisabled Status = "disabled"
)

// CodeType 은 코드 유형이다.
type CodeType string

const (
	CodeTypeRandom CodeType = "random"
	CodeTypeAlias  CodeType = "alias"
)

// Site 는 단축 URL 을 배포하는 최상위 단위이다.
type Site struct {
	SiteID         string
	Name           string
	BaseURL        string // scheme://host
	Host           string // BaseURL 의 호스트. 사이트마다 다르다
	AllowedDomains []string
	Status         Status
	CreatedAt      time.Time
}

// Group 은 업무 그룹이다.
type Group struct {
	SiteID    string
	GroupID   string
	Name      string
	LinkTTL   time.Duration
	Status    Status
	CreatedAt time.Time
}

// Link 는 단축 코드와 목적지 URL 의 대응 한 건이다.
type Link struct {
	LinkID    string
	SiteID    string
	GroupID   string
	Code      string
	CodeType  CodeType
	TargetURL string
	Status    Status
	ExpiresAt time.Time // 0 값이면 만료 없음
	CreatedAt time.Time
	CreatedBy string
	UpdatedAt time.Time
}
