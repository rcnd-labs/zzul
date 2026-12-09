package model

import "time"

// Resolved 는 복원 결과이다. ExpiresAt 이 0 값이면 만료 없음이다.
type Resolved struct {
	TargetURL string
	ExpiresAt time.Time
}

// ClickCount 는 웹 서버가 모은 단축 URL 하나의 클릭이다.
type ClickCount struct {
	ShortURL      string    `json:"short_url"`
	Clicks        int64     `json:"clicks"`
	LastClickedAt time.Time `json:"last_clicked_at"`
}
