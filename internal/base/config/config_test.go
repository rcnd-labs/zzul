package config

import (
	"strings"
	"testing"
	"time"

	"github.com/rcnd-labs/rcnd-common/apps"
)

func TestValidate(t *testing.T) {
	base := apps.BaseAppConf{AppID: "a"}
	ok := APIConfig{BaseAppConf: base, Listen: "127.0.0.1:0", StorePath: "x.db", RandomLength: 7, MinTTL: time.Minute, FlushInterval: time.Minute, LinkRetention: DefaultLinkRetention}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*APIConfig){
		"app_id":            func(c *APIConfig) { c.AppID = "" },
		"listen":            func(c *APIConfig) { c.Listen = "8080" },
		"store.path":        func(c *APIConfig) { c.StorePath = "" },
		"replica.url":       func(c *APIConfig) { c.ReplicaURL = "ftp://x" },
		"replica.retention": func(c *APIConfig) { c.ReplicaURL = "file:///x" },
		"random_length":     func(c *APIConfig) { c.RandomLength = 1 },
		"min_ttl":           func(c *APIConfig) { c.MinTTL = 0 },
		"link.retention":    func(c *APIConfig) { c.LinkRetention = MaxLinkRetention + time.Hour },
		"session_key": func(c *APIConfig) {
			c.Accounts, c.SessionTTL, c.SessionKey = map[string]string{"a": "x"}, time.Hour, "short"
		},
		"password_hash": func(c *APIConfig) {
			c.Accounts, c.SessionTTL, c.SessionKey = map[string]string{"a": "plain"}, time.Hour, strings.Repeat("k", 32)
		},
	} {
		c := ok
		mutate(&c)
		if c.Validate() == nil {
			t.Errorf("%s: 오류여야 한다", name)
		}
	}
}
