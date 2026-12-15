package words

import (
	"os"
	"strings"
	"testing"
)

// TestInstallerHasEveryLanguage keeps the uninstaller in step with the
// languages here.
func TestInstallerHasEveryLanguage(t *testing.T) {
	script, err := os.ReadFile("../../installer/orrery.iss")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range Languages() {
		if !strings.Contains(string(script), `Name: "`+l.Code+`"; MessagesFile:`) {
			t.Errorf("installer/orrery.iss has no entry for %q", l.Code)
		}
	}
}
