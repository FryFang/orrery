package state

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Orrery", "state.json")

	s, err := Load(path)
	if err != nil || s.Engine != nil {
		t.Fatalf("missing file: state=%+v err=%v", s, err)
	}

	s.Engine = &Engine{Port: 47990, CertSHA256: "ab", Token: []byte{1, 2, 3}}
	if err := Save(path, s); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.SchemaVersion != SchemaVersion || got.Engine == nil || got.Engine.Port != 47990 || string(got.Engine.Token) != "\x01\x02\x03" {
		t.Fatalf("unexpected state: %+v", got)
	}
}

func TestLoadRejectsNewerSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(path, []byte(`{"schemaVersion": 99}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected an error for a newer schema")
	}
}
