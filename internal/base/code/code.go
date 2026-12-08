// Package code 는 단축 코드의 문자 규칙과 생성을 담는다. API 서버와 웹 서버가 함께 쓴다.
package code

import (
	"crypto/rand"
	"strings"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
)

const (
	// Alphabet 은 코드에 쓸 수 있는 64자이다. 길이가 2의 거듭제곱이라 난수의 나머지가 치우치지 않는다.
	Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"

	DefaultRandomLength = 7
	MinLength           = 2
	MaxLength           = 128
)

// Valid 는 s 가 코드 형식(길이와 문자)인지 알려 준다. 예약어는 보지 않는다.
func Valid(s string) bool {
	if len(s) < MinLength || len(s) > MaxLength {
		return false
	}
	for i := range len(s) {
		if strings.IndexByte(Alphabet, s[i]) < 0 {
			return false
		}
	}
	return true
}

// ValidateAlias 는 지정 코드를 검사한다. 예약어는 대소문자를 구분하지 않고 거부한다.
func ValidateAlias(s string, reserved []string) error {
	if !Valid(s) {
		return model.ErrInvalidCode
	}
	for _, r := range reserved {
		if strings.EqualFold(s, r) {
			return model.NewError(model.CodeInvalidCode, "reserved code", nil)
		}
	}
	return nil
}

// Random 은 CSPRNG 로 n 자의 임의 코드를 만든다.
func Random(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b) // crypto/rand.Read 는 실패하지 않는다
	for i, v := range b {
		b[i] = Alphabet[int(v)%len(Alphabet)]
	}
	return string(b)
}
