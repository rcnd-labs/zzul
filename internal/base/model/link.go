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

// StatusExpired 는 저장하지 않는 표시용 상태이다. 목록의 조건과 응답에 쓴다.
const StatusExpired Status = "expired"

// StatusAt 은 now 에 보이는 상태이다. 중지는 만료보다 먼저 판정한다.
func (l Link) StatusAt(now time.Time) Status {
	if l.Status == StatusActive && !l.ExpiresAt.IsZero() && !now.Before(l.ExpiresAt) {
		return StatusExpired
	}
	return l.Status
}

// SiteLink 는 단축 URL 을 만들 수 있게 사이트의 BaseURL 을 함께 담은 링크이다.
type SiteLink struct {
	Link
	BaseURL       string
	PurgedAt      time.Time // 0 값이 아니면 목적지와 변경 이력을 지운 링크이다
	Clicks        int64
	LastClickedAt time.Time // 0 값이면 접속한 적이 없다
}

// ShortURL 은 단축 URL 이다.
func (l SiteLink) ShortURL() string { return l.BaseURL + "/" + l.Code }

// LinkFilter 는 링크 목록의 조건이다. 빈 값은 조건이 없다.
type LinkFilter struct {
	SiteID  string
	GroupID string
	Status  Status    // active, disabled, expired
	Query   string    // 코드 앞부분 또는 목적지 일부 (대소문자 구분)
	Before  string    // 이 link_id 보다 먼저 만든 것
	Now     time.Time // 만료 판정 시각
	Limit   int
}

// Action 은 변경 이력의 종류이다.
type Action string

const (
	ActionTarget  Action = "target"
	ActionDisable Action = "disable"
	ActionEnable  Action = "enable"
)

// History 는 링크의 변경 한 건이다.
type History struct {
	LinkID    string
	Action    Action
	OldValue  string
	NewValue  string
	Actor     string // key:<key_id> 또는 admin:<계정>
	ChangedAt time.Time
}
