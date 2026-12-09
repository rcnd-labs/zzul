package archtest

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	module = "github.com/gtcheols/rcnd-zzul/"
	common = "github.com/rcnd-labs/rcnd-common/"
)

var base = []string{"internal/base/model", "internal/base/code"}

func with(more ...string) []string { return append(slices.Clone(base), more...) }

func service(more ...string) []string {
	return with(append(more, "internal/repository", "internal/repository/store")...)
}

// allowed 는 internal 의 패키지마다 import 할 수 있는 internal 패키지이다. runner 는 제한이 없다.
// 패키지를 만들면 여기에 더한다. 표에 없는 패키지는 위반이다.
var allowed = map[string][]string{
	"internal/server/httpx": base,
	"internal/server/api":   with("internal/server/httpx", "internal/service/link", "internal/service/auth", "internal/service/admin", "internal/service/status", "internal/service/click"),
	"internal/server/web":   with("internal/server/httpx", "internal/service/forward"),

	"internal/exts/zzulapi":            {"internal/base/model"},
	"internal/exts/zzulapi/httpclient": {"internal/base/model", "internal/exts/zzulapi"},

	"internal/repository":                    with("internal/repository/store", "internal/repository/replica"),
	"internal/repository/store":              {"internal/base/model"},
	"internal/repository/store/sqlite":       {"internal/base/model", "internal/repository/store"},
	"internal/repository/replica":            {"internal/base/model"},
	"internal/repository/replica/noop":       {"internal/base/model", "internal/repository/replica"},
	"internal/repository/replica/litestream": {"internal/base/model", "internal/repository/replica"},

	"internal/service/link":    service(),
	"internal/service/status":  service(),
	"internal/service/click":   service(),
	"internal/service/auth":    service(),
	"internal/service/admin":   service("internal/service/link", "internal/service/auth"),
	"internal/service/forward": with("internal/exts/zzulapi"),

	"internal/base/config": base,
	"internal/base/code":   {"internal/base/model"},
	"internal/base/model":  {},
}

// confined 는 import 경로의 앞부분마다 그것을 쓸 수 있는 폴더이다.
var confined = map[string][]string{
	common + "apps":             {"cmd", "internal/runner", "internal/base/config"},
	common + "dbs":              {"internal/repository/store/sqlite"},
	"modernc.org/sqlite":        {"internal/repository/store/sqlite"},
	"github.com/benbjohnson/":   {"internal/repository/replica/litestream"},
	"github.com/labstack/echo/": {"internal/server"},
}

func under(pkg, dir string) bool { return pkg == dir || strings.HasPrefix(pkg, dir+"/") }

// violation 은 pkg 가 imp 를 import 하는 것이 규칙에 어긋나면 이유를 돌려준다.
func violation(pkg, imp string) string {
	for prefix, owners := range confined {
		if strings.HasPrefix(imp, prefix) && !slices.ContainsFunc(owners, func(o string) bool { return under(pkg, o) }) {
			return imp + " 는 " + strings.Join(owners, ", ") + " 만 쓸 수 있다"
		}
	}
	if imp == "net/http" && under(pkg, "internal/service") {
		return "service 는 net/http 를 import 하지 않는다"
	}
	target, ok := strings.CutPrefix(imp, module)
	if !ok || under(pkg, "internal/runner") {
		return ""
	}
	if under(pkg, "cmd") {
		if !under(target, "internal/runner") {
			return "cmd 는 runner 만 import 한다"
		}
		return ""
	}
	if !slices.Contains(allowed[pkg], target) {
		return target + " 를 import 할 수 없다"
	}
	return ""
}

func TestImports(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, top := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return err
			}
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return err
			}
			pkg := path.Dir(filepath.ToSlash(rel))
			if _, known := allowed[pkg]; !known && top == "internal" &&
				!under(pkg, "internal/runner") && pkg != "internal/archtest" {
				t.Errorf("%s: 의존 규칙 표에 없는 패키지", rel)
			}
			f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			for _, spec := range f.Imports {
				imp, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					return err
				}
				if why := violation(pkg, imp); why != "" {
					t.Errorf("%s: %s", rel, why)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestViolationFinds(t *testing.T) {
	for _, c := range [][2]string{
		{"internal/server/api", module + "internal/repository"},
		{"internal/server/web", module + "internal/base/config"},
		{"internal/repository", module + "internal/repository/replica/noop"},
		{"internal/repository", common + "dbs"},
		{"cmd/zzul-api", module + "internal/repository"},
		{"internal/service/link", "net/http"},
	} {
		if violation(c[0], c[1]) == "" {
			t.Errorf("%s → %s 는 위반이어야 한다", c[0], c[1])
		}
	}
}

// zzul-web 에는 저장소 코드가 들어가지 않는다.
func TestWebHasNoStorage(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", module+"cmd/zzul-web").Output()
	if err != nil {
		t.Fatal(err)
	}
	for dep := range strings.Lines(string(out)) {
		for _, banned := range []string{module + "internal/repository", "modernc.org/sqlite", "github.com/benbjohnson/"} {
			if strings.HasPrefix(dep, banned) {
				t.Errorf("zzul-web 이 %s 에 의존한다", strings.TrimSpace(dep))
			}
		}
	}
}
