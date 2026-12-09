// Command zzul-web 는 zzul 의 web 서버를 실행한다.
package main

import (
	"fmt"
	"os"

	"github.com/rcnd-labs/rcnd-common/apps"

	"github.com/gtcheols/rcnd-zzul/internal/runner/web"
)

// version, build 는 빌드할 때 -ldflags 로 바꾼다.
var (
	version = "0.1.0-dev"
	build   = "local"
)

func main() {
	r := web.New()
	opts := append(web.Options(),
		apps.WithVersion(version, build),
		apps.WithPreparer(r.Prepare),
		apps.WithFinalizer(r.Finalize),
	)
	exitCode, err := apps.CreateAndRun("zzul-web", r.Run, opts...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "zzul-web: %v\n", err)
	}
	os.Exit(exitCode)
}
