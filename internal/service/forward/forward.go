// Package forward 는 웹 서버가 접속한 주소를 목적지로 바꾸는 일을 맡는다.
package forward

import (
	"context"
	"strings"

	"github.com/gtcheols/rcnd-zzul/internal/base/code"
	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/exts/zzulapi"
)

// Service 는 전달 판정이다.
type Service struct{ api zzulapi.Client }

// New 는 Service 를 만든다.
func New(api zzulapi.Client) *Service { return &Service{api: api} }

// Valid 는 경로가 코드 형식인지 본다. 아니면 API 를 부를 것이 없다.
func Valid(path string) bool {
	c, ok := strings.CutPrefix(path, "/")
	return ok && code.Valid(c)
}

// Target 은 접속한 host 와 경로의 목적지를 돌려준다.
func (s *Service) Target(ctx context.Context, host, path string) (string, error) {
	if host == "" || !Valid(path) {
		return "", model.ErrLinkNotFound
	}
	// API 는 scheme 의 기본 포트만 떼므로, 80 을 붙여 온 접속은 http 로 보낸다.
	scheme := "https://"
	if strings.HasSuffix(host, ":80") {
		scheme = "http://"
	}
	r, err := s.api.Resolve(ctx, scheme+host+path)
	return r.TargetURL, err
}
