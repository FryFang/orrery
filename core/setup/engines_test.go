package setup

import (
	"crypto/ed25519"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func tested(version, orrery string) *TestedEngine {
	return &TestedEngine{Version: version, File: "VibepolloSetup.exe", SHA256: strings.Repeat("ab", 32), Orrery: orrery}
}

func TestEngineList(t *testing.T) {
	defer func(r Release) { EngineRelease = r }(EngineRelease)
	EngineRelease = Release{Version: "2.0.0"}
	bad := tested("9.0.0", "1.0.0")
	bad.File = "../../../evil/evil/releases/download/1/VibepolloSetup.exe"
	for _, c := range []struct {
		name   string
		list   EngineList
		orrery string
		early  bool
		want   string
	}{
		{"nothing published", EngineList{}, "1.0.0", true, "2.0.0"},
		{"for everyone", EngineList{tested("2.1.0", "1.0.0"), tested("2.2.0", "1.0.0")}, "1.0.0", false, "2.1.0"},
		{"early", EngineList{tested("2.1.0", "1.0.0"), tested("2.2.0", "1.0.0")}, "1.0.0", true, "2.2.0"},
		{"early is behind", EngineList{tested("2.3.0", "1.0.0"), tested("2.2.0", "1.0.0")}, "1.0.0", true, "2.3.0"},
		{"needs a newer Orrery", EngineList{tested("2.1.0", "1.1.0"), nil}, "1.0.9", false, "2.0.0"},
		{"older than the one built in", EngineList{tested("1.9.0", "1.0.0"), nil}, "1.0.0", false, "2.0.0"},
		{"not Vibepollo's", EngineList{bad, nil}, "1.0.0", false, "2.0.0"},
	} {
		if got := c.list.Best(c.orrery, c.early); got.Version != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got.Version, c.want)
		}
	}
	if got := (EngineList{Stable: tested("2.1.0", "1.0.0")}).Best("1.0.0", false).URL; got != "https://github.com/Nonary/Vibepollo/releases/download/2.1.0/VibepolloSetup.exe" {
		t.Errorf("downloads %s", got)
	}
}

func TestReadEngineList(t *testing.T) {
	public, private, _ := ed25519.GenerateKey(nil)
	_, stranger, _ := ed25519.GenerateKey(nil)
	list := EngineList{Stable: tested("2.1.0", "1.0.0")}
	good, err := list.Sign(private)
	if err != nil {
		t.Fatal(err)
	}
	forged, _ := list.Sign(stranger)
	for _, c := range []struct {
		name string
		data []byte
		want string
		err  error
	}{
		{"genuine", good, "2.1.0", nil},
		{"changed", []byte(strings.Replace(string(good), "2.1.0", "2.9.0", 1)), "", errEngineList},
		{"signed by someone else", forged, "", errEngineList},
		{"empty", []byte{}, "", errEngineList},
		{"not published yet", nil, "", nil},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if c.data == nil {
				http.NotFound(w, r)
			}
			w.Write(c.data)
		}))
		l, err := EngineSource{URL: srv.URL, Key: public, Client: srv.Client()}.Read(t.Context())
		srv.Close()
		got := ""
		if l.Stable != nil {
			got = l.Stable.Version
		}
		if got != c.want || !errors.Is(err, c.err) {
			t.Errorf("%s: got %q, %v", c.name, got, err)
		}
	}
	if _, err := (EngineList{Early: &TestedEngine{Version: "nightly"}}).Sign(private); err == nil {
		t.Error("signed something that is no release")
	}
}
