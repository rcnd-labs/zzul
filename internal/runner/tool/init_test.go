package tool

import (
	"strings"
	"testing"
)

const sampleYAML = `admin:
  session_ttl: 12h
  accounts:                       # 비우면 관리자 화면을 쓸 수 없다
    - id: admin
      password_hash: ""           # zzul-tool hash-password 의 출력 (bcrypt)
    - id: ops
      password_hash: "$2a$10$existing"
`

func TestSetPasswordHash(t *testing.T) {
	got, err := setPasswordHash(sampleYAML, "admin", "$2a$10$new", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `password_hash: "$2a$10$new"           # zzul-tool`) {
		t.Fatalf("hash not set with comment kept:\n%s", got)
	}
	if !strings.Contains(got, `"$2a$10$existing"`) || !strings.Contains(got, "session_ttl: 12h") {
		t.Fatalf("other lines changed:\n%s", got)
	}
}

func TestSetPasswordHashRefusesExisting(t *testing.T) {
	if _, err := setPasswordHash(sampleYAML, "ops", "$2a$10$new", false); err == nil {
		t.Fatal("must refuse to replace an existing hash without force")
	}
	got, err := setPasswordHash(sampleYAML, "ops", "$2a$10$new", true)
	if err != nil || !strings.Contains(got, `"$2a$10$new"`) || strings.Contains(got, "existing") {
		t.Fatalf("force must replace: err=%v\n%s", err, got)
	}
}

func TestSetPasswordHashUnknownAccount(t *testing.T) {
	if _, err := setPasswordHash(sampleYAML, "nobody", "h", true); err == nil {
		t.Fatal("unknown account must fail")
	}
	if _, err := setPasswordHash("app_id: x\n", "admin", "h", true); err == nil {
		t.Fatal("missing accounts must fail")
	}
}

func TestSetEnvValue(t *testing.T) {
	if got := setEnvValue("", "K", "v"); got != "K=v\n" {
		t.Fatalf("empty: %q", got)
	}
	in := "AWS_REGION=ap\nK=\nAWS_SECRET=s\n"
	if got := setEnvValue(in, "K", "v"); got != "AWS_REGION=ap\nK=v\nAWS_SECRET=s\n" {
		t.Fatalf("replace: %q", got)
	}
	if got := setEnvValue("A=1\n", "K", "v"); got != "A=1\nK=v\n" {
		t.Fatalf("append: %q", got)
	}
	if hasEnvValue("K=\n", "K") || !hasEnvValue("A=1\nK=v\n", "K") {
		t.Fatal("hasEnvValue")
	}
}
