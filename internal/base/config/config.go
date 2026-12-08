// Package config 는 두 서버의 설정을 읽고 검증한다.
package config

import (
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/gtcheols/rcnd-common/apps"
	"golang.org/x/crypto/bcrypt"

	"github.com/gtcheols/rcnd-zzul/internal/base/code"
)

// 설정 키.
const (
	KeyServerListen = "server.listen"
	KeyStorePath    = "store.path"
	KeyReplicaURL   = "replica.url"

	KeyRandomLength    = "code.random_length"
	KeyReserved        = "code.reserved"
	KeyMinTTL          = "link.min_ttl"
	KeySessionTTL      = "admin.session_ttl"
	KeySessionKey      = "admin.session_key"
	KeyAccounts        = "admin.accounts"
	EnvAdminSessionKey = "ZZUL_ADMIN_SESSION_KEY"
)

// 기본값.
const (
	DefaultAPIListen = "127.0.0.1:8080"
	DefaultWebListen = "127.0.0.1:8090"
	DefaultStorePath = "./data/zzul.db"

	DefaultMinTTL     = 5 * time.Minute
	DefaultSessionTTL = 12 * time.Hour

	minSessionKeyLength = 32
)

// DefaultReserved 는 기본 예약어이다.
func DefaultReserved() []string { return []string{"admin", "api", "health", "help", "login"} }

// APIConfig 는 API 서버의 설정이다.
type APIConfig struct {
	apps.BaseAppConf
	Listen     string
	StorePath  string
	ReplicaURL string // 비우면 백업하지 않는다

	RandomLength int
	Reserved     []string
	MinTTL       time.Duration

	SessionTTL time.Duration
	SessionKey string
	Accounts   map[string]string // 관리자 id → bcrypt 해시. 비면 관리 API 를 쓸 수 없다
}

// WebConfig 는 웹 서버의 설정이다.
type WebConfig struct {
	apps.BaseAppConf
	Listen string
}

// LoadAPI 는 로딩된 설정에서 APIConfig 를 만들고 검증한다.
func LoadAPI(base *apps.BaseAppConf) (*APIConfig, error) {
	c := &APIConfig{
		BaseAppConf: *base,
		Listen:      apps.GetConfStr(KeyServerListen, DefaultAPIListen),
		StorePath:   apps.GetConfStr(KeyStorePath, DefaultStorePath),
		ReplicaURL:  apps.GetConfStr(KeyReplicaURL, ""),

		RandomLength: apps.GetConfInt(KeyRandomLength, code.DefaultRandomLength),
		Reserved:     apps.GetConfStrs(KeyReserved, DefaultReserved()),
		SessionKey:   apps.GetConfStr(KeySessionKey, ""),
		Accounts:     map[string]string{},
	}
	var err error
	if c.MinTTL, err = duration(KeyMinTTL, DefaultMinTTL); err != nil {
		return c, err
	}
	if c.SessionTTL, err = duration(KeySessionTTL, DefaultSessionTTL); err != nil {
		return c, err
	}
	for _, a := range apps.GetConfMaps(KeyAccounts) {
		id, _ := a["id"].(string)
		hash, _ := a["password_hash"].(string)
		if _, dup := c.Accounts[id]; id == "" || dup {
			return c, fmt.Errorf("config: %s: id is required and must be unique", KeyAccounts)
		}
		c.Accounts[id] = hash
	}
	return c, c.Validate()
}

// LoadWeb 은 로딩된 설정에서 WebConfig 를 만들고 검증한다.
func LoadWeb(base *apps.BaseAppConf) (*WebConfig, error) {
	c := &WebConfig{BaseAppConf: *base, Listen: apps.GetConfStr(KeyServerListen, DefaultWebListen)}
	return c, c.Validate()
}

// Validate 는 API 서버의 설정을 검사한다.
func (c *APIConfig) Validate() error {
	if c.StorePath == "" {
		return fmt.Errorf("config: %s is required", KeyStorePath)
	}
	// 복제를 아직 지원하지 않는다. 설정했는데 백업되지 않는 상태로 동작하지 않게 한다.
	if c.ReplicaURL != "" {
		return fmt.Errorf("config: %s is not supported yet, leave it empty", KeyReplicaURL)
	}
	if c.RandomLength < code.MinLength || c.RandomLength > code.MaxLength {
		return fmt.Errorf("config: %s must be %d to %d", KeyRandomLength, code.MinLength, code.MaxLength)
	}
	if c.MinTTL < time.Second {
		return fmt.Errorf("config: %s must be 1s or longer", KeyMinTTL)
	}
	if len(c.Accounts) > 0 {
		if len(c.SessionKey) < minSessionKeyLength {
			return fmt.Errorf("config: %s (or %s) must be %d characters or longer", KeySessionKey, EnvAdminSessionKey, minSessionKeyLength)
		}
		if c.SessionTTL < time.Minute {
			return fmt.Errorf("config: %s must be 1m or longer", KeySessionTTL)
		}
		for id, hash := range c.Accounts {
			if _, err := bcrypt.Cost([]byte(hash)); err != nil {
				return fmt.Errorf("config: %s: password_hash of %q is not a bcrypt hash (zzul-tool hash-password)", KeyAccounts, id)
			}
		}
	}
	return validateCommon(c.AppID, c.Listen)
}

func duration(key string, def time.Duration) (time.Duration, error) {
	s := apps.GetConfStr(key, "")
	if s == "" {
		return def, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, fmt.Errorf("config: %s: %w", key, err)
	}
	return d, nil
}

// Validate 는 웹 서버의 설정을 검사한다.
func (c *WebConfig) Validate() error { return validateCommon(c.AppID, c.Listen) }

func validateCommon(appID, listen string) error {
	if appID == "" {
		return errors.New("config: app_id is required")
	}
	if _, _, err := net.SplitHostPort(listen); err != nil {
		return fmt.Errorf("config: %s: %w", KeyServerListen, err)
	}
	return nil
}
