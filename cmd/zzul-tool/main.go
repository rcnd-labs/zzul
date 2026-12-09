// Command zzul-tool 은 zzul 의 운영 도구이다.
package main

import (
	"fmt"
	"os"

	"github.com/rcnd-labs/rcnd-common/apps"

	"github.com/gtcheols/rcnd-zzul/internal/runner/tool"
)

// version, build 는 빌드할 때 -ldflags 로 바꾼다.
var (
	version = "0.1.0-dev"
	build   = "local"
)

func main() {
	exitCode, err := apps.CreateAndRun("zzul-tool", nil, append(tool.Options(), apps.WithVersion(version, build))...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "zzul-tool: %v\n", err)
	}
	os.Exit(exitCode)
}
