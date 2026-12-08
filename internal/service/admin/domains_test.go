package admin

import (
	"slices"
	"testing"
)

func TestParseDomains(t *testing.T) {
	got, err := parseDomains([]string{" Example.COM. ", "", "example.com", "한글.kr", "10.0.0.1"})
	if err != nil || !slices.Equal(got, []string{"example.com", "한글.kr", "10.0.0.1"}) {
		t.Fatal(got, err)
	}
	for _, d := range []string{"https://example.com", "example.com/a", "*.example.com", "a b.com", "example.com:443", ".com", "a..b", "a.com,b.com"} {
		if _, err := parseDomains([]string{d}); err == nil {
			t.Fatal("accepted", d)
		}
	}
}
