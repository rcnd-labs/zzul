// Command zzul-load 는 성능 측정용 부하 생성기이다.
package main

import (
	"fmt"
	"os"

	"github.com/rcnd-labs/rcnd-common/apps"

	"github.com/gtcheols/rcnd-zzul/internal/runner/load"
)

func main() {
	exitCode, err := apps.CreateAndRun("zzul-load", nil, load.Options()...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "zzul-load: %v\n", err)
	}
	os.Exit(exitCode)
}
