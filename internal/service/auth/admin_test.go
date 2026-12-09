package auth

import (
	"errors"
	"testing"
	"time"

	"github.com/rcnd-labs/rcnd-common/clocks"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
)

func wantCode(t *testing.T, err error, want model.ErrorCode) {
	t.Helper()
	if e, ok := errors.AsType[*model.Error](err); !ok || e.Code != want {
		t.Fatalf("error = %v, want %s", err, want)
	}
}

func TestSessions(t *testing.T) {
	hash, err := HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	clk := clocks.NewFakeClock(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	accounts := map[string]string{"admin": hash}
	key := []byte("0123456789012345678901234567890123")
	s := NewSessions(clk, accounts, key, time.Hour)

	token, err := s.Login("admin", "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if id, err := s.Verify(token); err != nil || id != "admin" {
		t.Fatal(id, err)
	}
	_, err = s.Verify(token + "x")
	wantCode(t, err, model.CodeLoginRequired)
	// 설정에서 지운 계정의 세션은 거부한다.
	_, err = NewSessions(clk, map[string]string{"other": hash}, key, time.Hour).Verify(token)
	wantCode(t, err, model.CodeLoginRequired)
	clk.Advance(time.Hour)
	_, err = s.Verify(token)
	wantCode(t, err, model.CodeLoginRequired)

	for range loginAttempts {
		_, err = s.Login("admin", "wrong")
		wantCode(t, err, model.CodeLoginFailed)
	}
	_, err = s.Login("admin", "correct horse")
	wantCode(t, err, model.CodeRateLimited)
	clk.Advance(loginWindow)
	if _, err = s.Login("admin", "correct horse"); err != nil {
		t.Fatal(err)
	}
}
