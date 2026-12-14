// Package state stores what Orrery has learned about this host between runs.
package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// SchemaVersion is the current layout of the state file.
const SchemaVersion = 1

// Engine is how Orrery reaches the engine's admin API.
type Engine struct {
	Port       int    `json:"port"`
	CertSHA256 string `json:"certSha256"`
	// Token is the API token encrypted with the secret package.
	Token []byte `json:"token"`
}

// State is the contents of the state file.
type State struct {
	SchemaVersion int     `json:"schemaVersion"`
	Engine        *Engine `json:"engine,omitempty"`
}

// Path returns the state file location in the user's config directory.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "Orrery", "state.json"), nil
}

// Load reads the state file at path. A missing file yields an empty State.
func Load(path string) (State, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return State{SchemaVersion: SchemaVersion}, nil
	}
	if err != nil {
		return State{}, err
	}
	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		return State{}, fmt.Errorf("%s: %w", path, err)
	}
	if s.SchemaVersion > SchemaVersion {
		return State{}, fmt.Errorf("%s was written by a newer Orrery (schema %d)", path, s.SchemaVersion)
	}
	return s, nil
}

// Save writes s to path atomically, readable only by the current user.
func Save(path string, s State) error {
	s.SchemaVersion = SchemaVersion
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".state-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
