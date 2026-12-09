// Package config 는 두 서버의 설정을 읽고 검증한다.
package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"time"

	"github.com/rcnd-labs/rcnd-common/apps"
	"golang.org/x/crypto/bcrypt"

	"github.com/gtcheols/rcnd-zzul/internal/base/code"
)

// 설정 키.
const (
	KeyServerListen = "server.listen"
	KeyStorePath    = "store.path"
	KeyReplicaURL   = "replica.url"
	KeySyncInterval = "replica.sync_interval"
	KeyLagWarn      = "replica.lag_warn"
	KeyRetention    = "replica.retention"

	KeyRandomLength    = "code.random_length"
	KeyReserved        = "code.reserved"
	KeyMinTTL          = "link.min_ttl"
	KeyLinkRetention   = "link.retention"
	KeySessionTTL      = "admin.session_ttl"
	KeySessionKey      = "admin.session_key"
	KeyAccounts        = "admin.accounts"
	EnvAdminSessionKey = "ZZUL_ADMIN_SESSION_KEY"
	KeyFlushInterval   = "click.flush_interval"

	KeyAPIURL             = "api.url"
	KeyAPIKey             = "api.key"
	KeyAPITimeout         = "api.timeout"
	KeyTrustForwardedHost = "trust_forwarded_host"
	KeyTrustedProxyHops   = "trusted_proxy_hops"
	KeyNotFoundPerMinute  = "rate_limit.not_found_per_minute"
	KeyCacheTTL           = "cache.ttl"
	KeyCacheNegativeTTL   = "cache.negative_ttl"
	KeyCacheMaxEntries    = "cache.max_entries"
	KeyReportInterval     = "click.report_interval"
	KeyMaxPending         = "click.max_pending"
	EnvAPIKey             = "ZZUL_API_KEY"
)

// 기본값.
const (
	DefaultAPIListen = "127.0.0.1:8080"
	DefaultWebListen = "127.0.0.1:8090"
	DefaultStorePath = "./data/zzul.db"

	DefaultAPIURL            = "http://127.0.0.1:8080"
	DefaultAPITimeout        = 2 * time.Second
	DefaultTrustedProxyHops  = 1
	DefaultNotFoundPerMinute = 30

	DefaultMinTTL     = 5 * time.Minute
	DefaultSessionTTL = 12 * time.Hour

	DefaultFlushInterval = time.Minute

	DefaultLinkRetention = 90 * 24 * time.Hour
	MinLinkRetention     = 24 * time.Hour
	MaxLinkRetention     = 365 * 24 * time.Hour

	DefaultCacheTTL         = 30 * time.Second
	DefaultCacheNegativeTTL = 10 * time.Second
	DefaultCacheMaxEntries  = 10000
	DefaultReportInterval   = 30 * time.Second
	DefaultMaxPending       = 10000

	DefaultSyncInterval = time.Second
	DefaultLagWarn      = time.Minute
	DefaultRetention    = 72 * time.Hour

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

	SyncInterval time.Duration
	LagWarn      time.Duration
	Retention    time.Duration

	RandomLength int
	Reserved     []string
	MinTTL       time.Duration

	LinkRetention time.Duration // 만료·중지한 링크의 목적지와 이력을 지우기까지의 기간
	FlushInterval time.Duration // 모아 둔 값(클릭, 키 사용 시각)을 저장하는 간격

	SessionTTL time.Duration
	SessionKey string
	Accounts   map[string]string // 관리자 id → bcrypt 해시. 비면 관리 API 를 쓸 수 없다
}

// WebConfig 는 웹 서버의 설정이다.
type WebConfig struct {
	apps.BaseAppConf
	Listen     string
	APIURL     string
	APIKey     string
	APITimeout time.Duration

	TrustForwardedHost bool
	TrustedProxyHops   int
	NotFoundPerMinute  int // 0 이면 제한하지 않는다

	CacheTTL         time.Duration // 0 이면 캐시하지 않는다
	CacheNegativeTTL time.Duration // 없음·중지·만료의 보관 시간
	CacheMaxEntries  int
	ReportInterval   time.Duration // 모은 클릭을 보내는 간격
	MaxPending       int           // 보내지 못한 단축 URL 의 상한
}

// LoadAPI 는 로딩된 설정에서 APIConfig 를 만들고 검증한다.
func LoadAPI(base *apps.BaseAppConf) (*APIConfig, error) {
	c, err := read(base)
	if err != nil {
		return c, err
	}
	return c, c.Validate()
}

// LoadStore 는 저장·복제 설정만 검증한다. 운영 도구는 관리자 비밀값 없이 쓴다.
func LoadStore(base *apps.BaseAppConf) (*APIConfig, error) {
	c, err := read(base)
	if err != nil {
		return c, err
	}
	return c, c.validateStore()
}

func read(base *apps.BaseAppConf) (*APIConfig, error) {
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
	if c.SyncInterval, err = duration(KeySyncInterval, DefaultSyncInterval); err != nil {
		return c, err
	}
	if c.LagWarn, err = duration(KeyLagWarn, DefaultLagWarn); err != nil {
		return c, err
	}
	if c.Retention, err = duration(KeyRetention, DefaultRetention); err != nil {
		return c, err
	}
	if c.MinTTL, err = duration(KeyMinTTL, DefaultMinTTL); err != nil {
		return c, err
	}
	if c.SessionTTL, err = duration(KeySessionTTL, DefaultSessionTTL); err != nil {
		return c, err
	}
	if c.LinkRetention, err = duration(KeyLinkRetention, DefaultLinkRetention); err != nil {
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
	if c.FlushInterval, err = duration(KeyFlushInterval, DefaultFlushInterval); err != nil {
		return c, err
	}
	return c, nil
}

// LoadWeb 은 로딩된 설정에서 WebConfig 를 만들고 검증한다.
func LoadWeb(base *apps.BaseAppConf) (*WebConfig, error) {
	c := &WebConfig{
		BaseAppConf: *base,
		Listen:      apps.GetConfStr(KeyServerListen, DefaultWebListen),
		APIURL:      apps.GetConfStr(KeyAPIURL, DefaultAPIURL),
		APIKey:      apps.GetConfStr(KeyAPIKey, ""),

		TrustForwardedHost: apps.GetConfBool(KeyTrustForwardedHost, false),
		TrustedProxyHops:   apps.GetConfInt(KeyTrustedProxyHops, DefaultTrustedProxyHops),
		NotFoundPerMinute:  apps.GetConfInt(KeyNotFoundPerMinute, DefaultNotFoundPerMinute),

		CacheMaxEntries: apps.GetConfInt(KeyCacheMaxEntries, DefaultCacheMaxEntries),
		MaxPending:      apps.GetConfInt(KeyMaxPending, DefaultMaxPending),
	}
	var err error
	if c.APITimeout, err = duration(KeyAPITimeout, DefaultAPITimeout); err != nil {
		return c, err
	}
	if c.CacheTTL, err = duration(KeyCacheTTL, DefaultCacheTTL); err != nil {
		return c, err
	}
	if c.CacheNegativeTTL, err = duration(KeyCacheNegativeTTL, DefaultCacheNegativeTTL); err != nil {
		return c, err
	}
	if c.ReportInterval, err = duration(KeyReportInterval, DefaultReportInterval); err != nil {
		return c, err
	}
	return c, c.Validate()
}

// Validate 는 API 서버의 설정을 검사한다.
func (c *APIConfig) Validate() error {
	if err := c.validateStore(); err != nil {
		return err
	}
	if c.RandomLength < code.MinLength || c.RandomLength > code.MaxLength {
		return fmt.Errorf("config: %s must be %d to %d", KeyRandomLength, code.MinLength, code.MaxLength)
	}
	if c.MinTTL < time.Second {
		return fmt.Errorf("config: %s must be 1s or longer", KeyMinTTL)
	}
	if c.FlushInterval < time.Second {
		return fmt.Errorf("config: %s must be 1s or longer", KeyFlushInterval)
	}
	if c.LinkRetention < MinLinkRetention || c.LinkRetention > MaxLinkRetention {
		return fmt.Errorf("config: %s must be 24h to 8760h", KeyLinkRetention)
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

func (c *APIConfig) validateStore() error {
	if c.StorePath == "" {
		return fmt.Errorf("config: %s is required", KeyStorePath)
	}
	if c.ReplicaURL != "" {
		return c.validateReplica()
	}
	return nil
}

// validateReplica 의 오류에는 주소를 넣지 않는다. (주소에 비밀값을 넣었을 수 있음)
func (c *APIConfig) validateReplica() error {
	u, err := url.Parse(c.ReplicaURL)
	if err != nil || (u.Scheme != "file" && u.Scheme != "gs" && u.Scheme != "s3") {
		return fmt.Errorf("config: %s must start with file://, gs:// or s3://", KeyReplicaURL)
	}
	if u.User != nil {
		return fmt.Errorf("config: %s must not contain credentials, use environment variables", KeyReplicaURL)
	}
	if u.Scheme == "file" && (u.Host != "" || len(u.Path) < 2) {
		return fmt.Errorf("config: %s must be file:///absolute/path", KeyReplicaURL)
	}
	if c.SyncInterval < 100*time.Millisecond || c.LagWarn < c.SyncInterval || c.Retention < time.Hour {
		return fmt.Errorf("config: replica needs %s >= 100ms, %s >= %s, %s >= 1h",
			KeySyncInterval, KeyLagWarn, KeySyncInterval, KeyRetention)
	}
	return nil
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
func (c *WebConfig) Validate() error {
	u, err := url.Parse(c.APIURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return fmt.Errorf("config: %s must be http(s)://host", KeyAPIURL)
	}
	if c.APIKey == "" {
		return fmt.Errorf("config: %s (or %s) is required", KeyAPIKey, EnvAPIKey)
	}
	if c.APITimeout <= 0 {
		return fmt.Errorf("config: %s must be positive", KeyAPITimeout)
	}
	if c.TrustedProxyHops < 0 || c.NotFoundPerMinute < 0 {
		return fmt.Errorf("config: %s and %s must not be negative", KeyTrustedProxyHops, KeyNotFoundPerMinute)
	}
	if c.CacheTTL < 0 || c.CacheNegativeTTL < 0 || c.CacheMaxEntries < 1 {
		return fmt.Errorf("config: %s and %s must not be negative, %s must be positive", KeyCacheTTL, KeyCacheNegativeTTL, KeyCacheMaxEntries)
	}
	if c.ReportInterval < time.Second || c.MaxPending < 1 {
		return fmt.Errorf("config: %s must be 1s or longer, %s must be positive", KeyReportInterval, KeyMaxPending)
	}
	return validateCommon(c.AppID, c.Listen)
}

func validateCommon(appID, listen string) error {
	if appID == "" {
		return errors.New("config: app_id is required")
	}
	if _, _, err := net.SplitHostPort(listen); err != nil {
		return fmt.Errorf("config: %s: %w", KeyServerListen, err)
	}
	return nil
}
