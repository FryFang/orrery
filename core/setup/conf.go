package setup

import (
	"bufio"
	"bytes"
	"encoding/json"
	"strings"
)

// confGet returns the value of key in an engine config file.
func confGet(data []byte, key string) (string, bool) {
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		k, v, ok := strings.Cut(sc.Text(), "=")
		if ok && strings.TrimSpace(k) == key {
			return strings.TrimSpace(v), true
		}
	}
	return "", false
}

// confSet sets key to value, replacing an existing line or appending one. An
// empty value removes the key. Other lines are kept byte for byte.
func confSet(data []byte, key, value string) []byte {
	eol := "\n"
	if bytes.Contains(data, []byte("\r\n")) {
		eol = "\r\n"
	}
	lines := strings.Split(strings.TrimRight(string(data), "\r\n"), "\n")
	if len(lines) == 1 && lines[0] == "" {
		lines = nil
	}
	out := make([]string, 0, len(lines)+1)
	found := false
	for _, line := range lines {
		line = strings.TrimRight(line, "\r")
		k, _, ok := strings.Cut(line, "=")
		if ok && strings.TrimSpace(k) == key {
			if !found && value != "" {
				out = append(out, key+" = "+value)
			}
			found = true
			continue
		}
		out = append(out, line)
	}
	if !found && value != "" {
		out = append(out, key+" = "+value)
	}
	if len(out) == 0 {
		return nil
	}
	return []byte(strings.Join(out, eol) + eol)
}

const prepKey = "global_prep_cmd"

// prepCommand is one entry of the engine's global_prep_cmd list.
type prepCommand = map[string]any

// hookEntry is the prep command that reports sessions to Orrery.
func hookEntry(exe string) prepCommand {
	quoted := `"` + exe + `"`
	return prepCommand{"do": quoted + " hook session-start", "undo": quoted + " hook session-end", "elevated": false}
}

func isHookEntry(c prepCommand) bool {
	do, _ := c["do"].(string)
	return strings.Contains(strings.ToLower(do), "orrery") && strings.HasSuffix(do, " hook session-start")
}

func prepCommands(data []byte) ([]prepCommand, error) {
	v, ok := confGet(data, prepKey)
	if !ok || v == "" {
		return nil, nil
	}
	var cmds []prepCommand
	if err := json.Unmarshal([]byte(v), &cmds); err != nil {
		return nil, err
	}
	return cmds, nil
}

// hasHook reports whether the config already runs exe's hook.
func hasHook(data []byte, exe string) bool {
	cmds, err := prepCommands(data)
	if err != nil {
		return false
	}
	want := hookEntry(exe)["do"]
	for _, c := range cmds {
		if c["do"] == want {
			return true
		}
	}
	return false
}

// withHook replaces any Orrery hook in the config with one for exe, keeping
// the user's other prep commands.
func withHook(data []byte, exe string) ([]byte, error) {
	cmds, err := prepCommands(data)
	if err != nil {
		return nil, err
	}
	kept := []prepCommand{}
	for _, c := range cmds {
		if !isHookEntry(c) {
			kept = append(kept, c)
		}
	}
	kept = append(kept, hookEntry(exe))
	v, err := json.Marshal(kept)
	if err != nil {
		return nil, err
	}
	return confSet(data, prepKey, string(v)), nil
}

// withoutHook removes every Orrery hook from the config.
func withoutHook(data []byte) ([]byte, error) {
	cmds, err := prepCommands(data)
	if err != nil {
		return nil, err
	}
	kept := []prepCommand{}
	for _, c := range cmds {
		if !isHookEntry(c) {
			kept = append(kept, c)
		}
	}
	if len(kept) == 0 {
		return confSet(data, prepKey, ""), nil
	}
	v, err := json.Marshal(kept)
	if err != nil {
		return nil, err
	}
	return confSet(data, prepKey, string(v)), nil
}
