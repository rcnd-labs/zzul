package httpx

import (
	"net/http/httptest"
	"testing"
)

func TestClientIP(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil) // RemoteAddr 192.0.2.1:1234
	r.Header.Add("X-Forwarded-For", "10.0.0.1, 10.0.0.2")
	for hops, want := range map[int]string{0: "192.0.2.1", 1: "10.0.0.2", 2: "10.0.0.1", 3: "192.0.2.1"} {
		if got := ClientIP(r, hops); got != want {
			t.Errorf("hops %d: %s, want %s", hops, got, want)
		}
	}
	if subscriber("2001:db8::1") != subscriber("2001:db8::ffff") || subscriber("10.0.0.1") == subscriber("10.0.0.2") {
		t.Error("subscriber")
	}
}
