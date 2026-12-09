package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/rcnd-labs/rcnd-common/clocks"
	"golang.org/x/crypto/bcrypt"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
)

const (
	// MinPasswordLength 는 새 비밀번호의 최소 길이이다.
	MinPasswordLength = 8

	maxPasswordBytes = 72 // bcrypt 의 한계

	loginAttempts = 5
	loginWindow   = time.Minute
)

// HashPassword 는 설정파일에 넣을 bcrypt 해시를 만든다.
func HashPassword(password string) (string, error) {
	if len(password) < MinPasswordLength || len(password) > maxPasswordBytes {
		return "", fmt.Errorf("password must be %d to %d bytes", MinPasswordLength, maxPasswordBytes)
	}
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(h), err
}

// 없는 계정도 비밀번호 비교만큼 시간을 쓰게 하는 해시. (계정 존재를 알리지 않음)
var dummyHash = sync.OnceValue(func() []byte {
	h, err := bcrypt.GenerateFromPassword([]byte("no such account"), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	return h
})

type window struct {
	start time.Time
	count int
}

// Sessions 는 관리자 로그인과 서명한 세션 토큰을 다룬다. 서버는 세션을 저장하지 않는다.
type Sessions struct {
	clk      clocks.Clock
	accounts map[string]string // id → bcrypt 해시
	key      []byte
	ttl      time.Duration

	mu    sync.Mutex
	tries map[string]window // 계정별 로그인 시도. 없는 계정은 "" 하나로 센다
}

// NewSessions 는 Sessions 를 만든다.
func NewSessions(clk clocks.Clock, accounts map[string]string, key []byte, ttl time.Duration) *Sessions {
	return &Sessions{clk: clk, accounts: accounts, key: key, ttl: ttl, tries: map[string]window{}}
}

// TTL 은 세션의 유효 시간이다.
func (s *Sessions) TTL() time.Duration { return s.ttl }

// allow 는 시도 횟수를 먼저 센다. (동시에 보낸 요청이 제한을 넘지 않게 함)
func (s *Sessions) allow(slot string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.clk.Now()
	w := s.tries[slot]
	if now.Sub(w.start) >= loginWindow {
		w = window{start: now}
	}
	w.count++
	s.tries[slot] = w
	return w.count <= loginAttempts
}

type claims struct {
	ID  string `json:"id"`
	Exp int64  `json:"exp"`
}

// Login 은 계정과 비밀번호를 확인하고 세션 토큰을 만든다.
func (s *Sessions) Login(id, password string) (string, error) {
	hash, known := s.accounts[id]
	slot := id
	if !known {
		slot = ""
	}
	if !s.allow(slot) {
		return "", model.NewError(model.CodeRateLimited, "too many login attempts", nil)
	}
	compare := []byte(hash)
	if !known {
		compare = dummyHash()
	}
	if err := bcrypt.CompareHashAndPassword(compare, []byte(password)); err != nil || !known {
		return "", model.NewError(model.CodeLoginFailed, "id or password is wrong", nil)
	}
	s.mu.Lock()
	delete(s.tries, slot)
	s.mu.Unlock()
	b, err := json.Marshal(claims{ID: id, Exp: s.clk.Now().Add(s.ttl).Unix()})
	if err != nil {
		return "", errors.New("auth: encode session")
	}
	payload := base64.RawURLEncoding.EncodeToString(b)
	return payload + "." + s.sign(payload), nil
}

func (s *Sessions) sign(payload string) string {
	m := hmac.New(sha256.New, s.key)
	m.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// Verify 는 세션 토큰의 서명, 만료, 계정을 확인하고 계정 ID 를 돌려준다.
func (s *Sessions) Verify(token string) (string, error) {
	required := model.NewError(model.CodeLoginRequired, "login required", nil)
	payload, sig, ok := strings.Cut(token, ".")
	if !ok || len(s.accounts) == 0 || !hmac.Equal([]byte(sig), []byte(s.sign(payload))) {
		return "", required
	}
	b, err := base64.RawURLEncoding.DecodeString(payload)
	var c claims
	if err != nil || json.Unmarshal(b, &c) != nil || !s.clk.Now().Before(time.Unix(c.Exp, 0)) {
		return "", required
	}
	if _, known := s.accounts[c.ID]; !known {
		return "", required
	}
	return c.ID, nil
}
