package tailnet

import (
	"strings"
	"testing"
)

func TestReadSignIn(t *testing.T) {
	for _, c := range []struct{ name, out, want string }{
		{"signed out", "{\n  \"BackendState\": \"NeedsLogin\"\n}\n{\n  \"AuthURL\": \"https://login.tailscale.com/a/1\",\n  \"QR\": \"data:\"\n}\n{\"BackendState\":\"Running\"}", "https://login.tailscale.com/a/1"},
		{"signed in", "{\"BackendState\":\"Running\"}", ""},
		{"not JSON", "Success.", ""},
	} {
		answer := make(chan string, 1)
		readSignIn(strings.NewReader(c.out), answer)
		got := ""
		select {
		case got = <-answer:
		default:
		}
		if got != c.want {
			t.Errorf("%s: got %q", c.name, got)
		}
	}
}

func TestCheckSignIn(t *testing.T) {
	if err := checkSignIn("https://login.tailscale.com/a/1b2c"); err != nil {
		t.Error(err)
	}
	for _, bad := range []string{"", "http://login.tailscale.com/a/1", "https://login.tailscale.com.example/a", "https://example/@login.tailscale.com", "file:///C:/x", "https://login.tailscale.com:8443/a"} {
		if checkSignIn(bad) == nil {
			t.Errorf("%q passed", bad)
		}
	}
}
