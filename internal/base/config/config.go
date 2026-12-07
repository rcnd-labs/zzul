// Package config 는 두 서버의 설정을 읽고 검증한다.
package config

import (
	"errors"
	"fmt"
	"net"

	"github.com/gtcheols/rcnd-common/apps"
)

// 설정 키.
const (
	KeyServerListen = "server.listen"
	KeyStorePath    = "store.path"
	KeyReplicaURL   = "replica.url"
)

// 기본값.
const (
	DefaultAPIListen = "127.0.0.1:8080"
	DefaultWebListen = "127.0.0.1:8090"
	DefaultStorePath = "./data/zzul.db"
)

// APIConfig 는 API 서버의 설정이다.
type APIConfig struct {
	apps.BaseAppConf
	Listen     string
	StorePath  string
	ReplicaURL string // 비우면 백업하지 않는다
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
	return validateCommon(c.AppID, c.Listen)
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
