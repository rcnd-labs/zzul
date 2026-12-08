package config

import (
	"testing"

	"github.com/gtcheols/rcnd-common/apps"
)

func TestValidate(t *testing.T) {
	base := apps.BaseAppConf{AppID: "a"}
	ok := APIConfig{BaseAppConf: base, Listen: "127.0.0.1:0", StorePath: "x.db"}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*APIConfig){
		"app_id":      func(c *APIConfig) { c.AppID = "" },
		"listen":      func(c *APIConfig) { c.Listen = "8080" },
		"store.path":  func(c *APIConfig) { c.StorePath = "" },
		"replica.url": func(c *APIConfig) { c.ReplicaURL = "file:///x" },
	} {
		c := ok
		mutate(&c)
		if c.Validate() == nil {
			t.Errorf("%s: 오류여야 한다", name)
		}
	}
}
