package code

import (
	"errors"
	"strings"
	"testing"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
)

func TestValidateAlias(t *testing.T) {
	reserved := []string{"admin", "health"}
	for s, ok := range map[string]bool{
		"ab": true, "Guide-2026_ko": true, strings.Repeat("a", 128): true,
		"a": false, strings.Repeat("a", 129): false, "": false,
		"a.b": false, "a~b": false, "a/b": false, "안내": false, "a b": false,
		"admin": false, "Admin": false, "admins": true,
	} {
		err := ValidateAlias(s, reserved)
		if (err == nil) != ok {
			t.Errorf("ValidateAlias(%q) = %v, want ok=%v", s, err, ok)
		}
		if err != nil && !errors.Is(err, model.ErrInvalidCode) {
			t.Errorf("ValidateAlias(%q): 오류 코드 = %v", s, err)
		}
	}
}

func TestRandom(t *testing.T) {
	seen := map[string]bool{}
	for range 1000 {
		c := Random(DefaultRandomLength)
		if len(c) != DefaultRandomLength || !Valid(c) || seen[c] {
			t.Fatalf("Random = %q (중복=%v)", c, seen[c])
		}
		seen[c] = true
	}
}
