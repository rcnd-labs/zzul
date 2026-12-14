package tool

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/rcnd-labs/rcnd-common/apps"

	"github.com/rcnd-labs/zzul/internal/base/config"
	"github.com/rcnd-labs/zzul/internal/service/auth"
)

const (
	confInitAdmin = "init_admin"
	confInitForce = "init_force"
)

var (
	accountIDLine = regexp.MustCompile(`^\s*-?\s*id:\s*["']?([^"'\s#]+)["']?\s*(#.*)?$`)
	hashLine      = regexp.MustCompile(`^(\s*password_hash:\s*)("[^"]*"|'[^']*'|[^\s#]*)(\s*#.*)?$`)
)

// initConfig 는 관리자 비밀번호 해시와 세션 키를 설정 파일에 넣는다.
// <configPath>/<configName>.yaml 은 이미 있어야 하고(packaging/config 의 예시를 복사한다),
// 세션 키는 같은 폴더의 <configName>.env 에 쓴다.
func initConfig(_ context.Context) error {
	dir := apps.GetConfStr("config_path", "./config/")
	name := apps.GetConfStr("config_name", "api")
	id := strings.TrimSpace(apps.GetConfStr(confInitAdmin, "admin"))
	force := apps.GetConfBool(confInitForce, false)
	yamlPath := filepath.Join(dir, name+".yaml")
	envPath := filepath.Join(dir, name+".env")

	yamlText, err := os.ReadFile(yamlPath)
	if err != nil {
		return fmt.Errorf("%w (copy packaging/config/api.yaml.example first)", err)
	}
	if _, err := setPasswordHash(string(yamlText), id, "x", force); err != nil {
		return fmt.Errorf("%s: %w", yamlPath, err) // 비밀번호를 받기 전에 확인한다
	}
	envText, err := os.ReadFile(envPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	newKey := !hasEnvValue(string(envText), config.EnvAdminSessionKey) || force

	password, err := readPassword(os.Stdin, os.Stderr)
	if err != nil {
		return err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	updated, err := setPasswordHash(string(yamlText), id, hash, force)
	if err != nil {
		return fmt.Errorf("%s: %w", yamlPath, err)
	}
	if newKey {
		key, err := newSessionKey()
		if err != nil {
			return err
		}
		envText = []byte(setEnvValue(string(envText), config.EnvAdminSessionKey, key))
		if err := writeKeepingMode(envPath, envText, 0o600); err != nil {
			return err
		}
	}
	if err := writeKeepingMode(yamlPath, []byte(updated), 0o640); err != nil {
		return err
	}
	fmt.Println("admin password:", yamlPath)
	if newKey {
		fmt.Println("session key:   ", envPath)
	} else {
		fmt.Println("session key:    kept (already set in", envPath+")")
	}
	return nil
}

// setPasswordHash 는 admin.accounts 에서 id 계정의 password_hash 값을 바꾼다. (주석과 나머지 줄은 그대로 둔다)
// 이미 해시가 있으면 force 일 때만 바꾼다.
func setPasswordHash(text, id, hash string, force bool) (string, error) {
	lines := strings.Split(text, "\n")
	inAccount := false
	for i, line := range lines {
		if m := accountIDLine.FindStringSubmatch(line); m != nil {
			inAccount = m[1] == id
			continue
		}
		if !inAccount {
			continue
		}
		m := hashLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		if strings.Trim(m[2], `"'`) != "" && !force {
			return "", fmt.Errorf("account %q already has a password_hash (use --force to replace it)", id)
		}
		lines[i] = m[1] + `"` + hash + `"` + m[3]
		return strings.Join(lines, "\n"), nil
	}
	return "", fmt.Errorf("account %q with password_hash not found in admin.accounts", id)
}

func hasEnvValue(text, key string) bool {
	for line := range strings.SplitSeq(text, "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(line), "="); ok && k == key && strings.TrimSpace(v) != "" {
			return true
		}
	}
	return false
}

// setEnvValue 는 KEY=VALUE 줄을 바꾸거나 끝에 더한다. 다른 줄(복제 인증 정보 등)은 그대로 둔다.
func setEnvValue(text, key, value string) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if len(lines) == 1 && lines[0] == "" {
		lines = nil
	}
	for i, line := range lines {
		if k, _, ok := strings.Cut(strings.TrimSpace(line), "="); ok && k == key {
			lines[i] = key + "=" + value
			return strings.Join(lines, "\n") + "\n"
		}
	}
	return strings.Join(append(lines, key+"="+value), "\n") + "\n"
}

func newSessionKey() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// writeKeepingMode 는 파일이 이미 있으면 권한과 소유자를 유지한 채 내용만 바꾼다. 없으면 mode 로 만든다.
func writeKeepingMode(path string, data []byte, mode os.FileMode) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
