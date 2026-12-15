package core_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const module = "github.com/yulunwang/orrery"

// allowedModules lists every third-party module the repository may depend
// on. Adding one requires a reason in the pull request.
var allowedModules = []string{
	"fyne.io/systray",              // tray icon for the desktop app
	"github.com/jchv/go-webview2",  // WebView2 window for the desktop app
	"github.com/jchv/go-winloader", // required by go-webview2
	"github.com/godbus/dbus/v5",    // required by systray on Linux; not built for Windows
	"golang.org/x/sys",             // required by both desktop libraries
}

// TestCoreImports keeps core free of third-party code and of the rest of the
// repository: core may import the standard library, golang.org/x and other
// core packages only.
func TestCoreImports(t *testing.T) {
	fset := token.NewFileSet()
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			p, _ := strconv.Unquote(imp.Path.Value)
			if !allowedInCore(p) {
				t.Errorf("%s imports %s", path, p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func allowedInCore(path string) bool {
	switch {
	case strings.HasPrefix(path, module+"/core/"):
		return true
	case strings.HasPrefix(path, module+"/"):
		return false
	case strings.HasPrefix(path, "golang.org/x/"):
		return true
	default:
		first, _, _ := strings.Cut(path, "/")
		return !strings.Contains(first, ".")
	}
}

// TestModuleAllowlist fails when go.mod gains a module not in allowedModules.
func TestModuleAllowlist(t *testing.T) {
	out, err := exec.Command("go", "list", "-m", "all").Output()
	if err != nil {
		t.Fatalf("go list -m all: %v", err)
	}
	allowed := map[string]bool{module: true}
	for _, m := range allowedModules {
		allowed[m] = true
	}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		name, _, _ := strings.Cut(line, " ")
		if !allowed[name] {
			t.Errorf("module %s is not in allowedModules", name)
		}
	}
}

// TestCLIHasNoThirdPartyCode keeps the orrery command free of third-party
// modules; only the desktop app uses them.
func TestCLIHasNoThirdPartyCode(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-f", "{{with .Module}}{{.Path}}{{end}}", "../cmd/orrery").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	for _, m := range strings.Fields(string(out)) {
		if m != module && !strings.HasPrefix(m, "golang.org/x/") {
			t.Errorf("orrery depends on %s", m)
		}
	}
}
