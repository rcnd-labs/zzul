// Package zzulapi 는 웹 서버가 API 서버를 부르는 인터페이스이다.
package zzulapi

import (
	"context"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
)

// Client 는 API 서버의 호출이다.
type Client interface {
	// Resolve 는 단축 URL 을 복원한다. 링크가 없음·중지·만료이면 그 코드의 model.Error 이고,
	// 그 밖의 실패는 다른 오류이다.
	Resolve(ctx context.Context, shortURL string) (model.Resolved, error)
	// ReportClicks 는 모은 클릭을 보낸다. 한 번에 1,000건까지이다.
	ReportClicks(ctx context.Context, items []model.ClickCount) error
}
