package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProgramInfo(t *testing.T) {
	name, version := programInfo(filepath.Join(os.Getenv("SystemRoot"), "System32", "notepad.exe"))
	if !strings.Contains(name, "Windows") || !strings.HasPrefix(version, "10.") {
		t.Errorf("got %q, %q", name, version)
	}
	if name, version := programInfo("missing.exe"); name+version != "" {
		t.Errorf("a missing file: %q, %q", name, version)
	}
	if name, version := Installed(Config{}); name+version != "" {
		t.Errorf("no engine: %q, %q", name, version)
	}
}
