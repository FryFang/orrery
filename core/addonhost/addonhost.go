// Package addonhost runs add-ons: separate programs that act on the owner's
// screens. The protocol is described in sdk/PROTOCOL.md.
package addonhost

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"time"

	"github.com/connect-orrery/orrery/core/proc"
	"github.com/connect-orrery/orrery/core/state"
)

// API is the protocol version this host speaks.
const API = 1

// Manifest declares what an add-on does and what it needs. An add-on gets
// nothing it has not declared.
type Manifest struct {
	ID          string `json:"id"`
	API         int    `json:"api"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// Targets are patterns for the kinds of device it works on.
	Targets []string `json:"targets"`
	// Needs names the access it is given: "adb" is the device's address.
	Needs    []string           `json:"needs,omitempty"`
	Commands map[string]Command `json:"commands"`
	// Guide names the file that tells an AI how to do the add-on's job with
	// its commands. An add-on without one works on its own.
	Guide string `json:"guide,omitempty"`
	// Prompt is what the owner says to their AI to start the guide, with
	// {device} for the device's name.
	Prompt string `json:"prompt,omitempty"`
	// Uses lists add-ons the guide works with. They are installed along.
	Uses []string `json:"uses,omitempty"`
}

// Command is one thing an add-on can be asked to do.
type Command struct {
	Title string `json:"title"`
	// Writes marks a command that changes the device.
	Writes bool `json:"writes,omitempty"`
	// Summary names the parts of the result worth showing at a glance.
	Summary []string `json:"summary,omitempty"`
	// Args are the command's arguments by name.
	Args map[string]Arg `json:"args,omitempty"`
}

// Arg is an argument: a text, or a list of texts.
type Arg struct {
	Type        string `json:"type"`
	Description string `json:"description"`
	Required    bool   `json:"required,omitempty"`
}

// The types an argument can have.
const (
	TypeString  = "string"
	TypeStrings = "strings"
)

// CheckArgs checks args against the command's declaration and returns them in
// a fixed form.
func (c Command) CheckArgs(args json.RawMessage) (json.RawMessage, error) {
	given := map[string]json.RawMessage{}
	if len(args) > 0 {
		if err := json.Unmarshal(args, &given); err != nil {
			return nil, errors.New("the arguments are not a JSON object")
		}
	}
	checked := map[string]any{}
	for name, raw := range given {
		arg, ok := c.Args[name]
		if !ok {
			return nil, fmt.Errorf("there is no argument %q", name)
		}
		var text string
		var list []string
		switch {
		case arg.Type == TypeString && json.Unmarshal(raw, &text) == nil:
			checked[name] = text
		case arg.Type == TypeStrings && json.Unmarshal(raw, &list) == nil && len(list) > 0:
			checked[name] = list
		default:
			return nil, fmt.Errorf("argument %q must be of type %s and not empty", name, arg.Type)
		}
	}
	for name, arg := range c.Args {
		if _, ok := checked[name]; arg.Required && !ok {
			return nil, fmt.Errorf("argument %q is required", name)
		}
	}
	if len(checked) == 0 {
		return nil, nil
	}
	return json.Marshal(checked)
}

var (
	idPattern      = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*/[a-z0-9]+(-[a-z0-9]+)*$`)
	commandPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	knownNeeds     = []string{"adb"}
)

// ParseManifest reads and checks an addon.json.
func ParseManifest(data []byte) (Manifest, error) {
	var m Manifest
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return Manifest{}, fmt.Errorf("addon.json: %w", err)
	}
	if !idPattern.MatchString(m.ID) {
		return Manifest{}, fmt.Errorf("addon.json: id %q is not platform/feature", m.ID)
	}
	if m.API != API {
		return Manifest{}, fmt.Errorf("%s uses add-on API %d; this Orrery supports %d", m.ID, m.API, API)
	}
	if m.Name == "" || m.Description == "" {
		return Manifest{}, fmt.Errorf("%s needs a name and a description", m.ID)
	}
	if (m.Guide == "") != (m.Prompt == "") {
		return Manifest{}, fmt.Errorf("%s needs both a guide and a prompt, or neither", m.ID)
	}
	for _, id := range m.Uses {
		if !idPattern.MatchString(id) {
			return Manifest{}, fmt.Errorf("%s uses %q, which is not an add-on id", m.ID, id)
		}
	}
	if len(m.Commands) == 0 {
		return Manifest{}, fmt.Errorf("%s declares no commands", m.ID)
	}
	for name, c := range m.Commands {
		if !commandPattern.MatchString(name) {
			return Manifest{}, fmt.Errorf("%s: invalid command name %q", m.ID, name)
		}
		for arg, a := range c.Args {
			if !commandPattern.MatchString(arg) || a.Type != TypeString && a.Type != TypeStrings {
				return Manifest{}, fmt.Errorf("%s: %s has an invalid argument %q", m.ID, name, arg)
			}
		}
	}
	for _, need := range m.Needs {
		if !slices.Contains(knownNeeds, need) {
			return Manifest{}, fmt.Errorf("%s needs %q, which this Orrery cannot give", m.ID, need)
		}
	}
	if len(m.Targets) == 0 {
		return Manifest{}, fmt.Errorf("%s names no kind of device it works on", m.ID)
	}
	for _, target := range m.Targets {
		if _, err := path.Match(target, ""); err != nil {
			return Manifest{}, fmt.Errorf("%s: target %q: %w", m.ID, target, err)
		}
	}
	return m, nil
}

// Supports reports whether the add-on works on a kind of device.
func (m Manifest) Supports(kind string) bool {
	return slices.ContainsFunc(m.Targets, func(target string) bool {
		ok, _ := path.Match(target, kind)
		return ok
	})
}

// Request is the line an add-on reads from its standard input.
type Request struct {
	API     int             `json:"api"`
	Command string          `json:"command"`
	Args    json.RawMessage `json:"args,omitempty"`
	Device  Device          `json:"device"`
	DataDir string          `json:"dataDir"`
}

// Device is the part of a device an add-on is told about. Address is empty
// unless the add-on's needs include access to it.
type Device struct {
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Address string `json:"address,omitempty"`
}

// message is a line an add-on writes to its standard output.
type message struct {
	Type string          `json:"type"`
	Text string          `json:"text,omitempty"`
	Data json.RawMessage `json:"data,omitempty"`
}

// Addon is an add-on and the program that runs it.
type Addon struct {
	Manifest Manifest
	// Guide is the text of the manifest's guide file.
	Guide string
	Exec  []string
}

// Host runs add-ons.
type Host struct {
	// DataDir holds one private directory per add-on.
	DataDir string
	// Timeout limits each command.
	Timeout time.Duration
}

const (
	defaultTimeout = 2 * time.Minute
	maxMessage     = 4 << 20
	maxStderr      = 16 << 10
)

// Run asks a to do command with args, which CheckArgs has checked, reporting its progress to progress, and returns
// the command's result.
func (h Host) Run(ctx context.Context, a Addon, command string, args json.RawMessage, device state.Device, progress func(string)) (json.RawMessage, error) {
	m := a.Manifest
	if _, ok := m.Commands[command]; !ok {
		return nil, fmt.Errorf("%s has no command %q", m.ID, command)
	}
	if !m.Supports(device.Kind) {
		return nil, fmt.Errorf("%s does not work on %s devices", m.ID, device.Kind)
	}
	req := Request{
		API: API, Command: command, Args: args, Device: Device{Name: device.Name, Kind: device.Kind},
		DataDir: filepath.Join(h.DataDir, filepath.FromSlash(m.ID)),
	}
	if slices.Contains(m.Needs, "adb") {
		req.Device.Address = device.Address
	}
	if err := os.MkdirAll(req.DataDir, 0o700); err != nil {
		return nil, err
	}
	line, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	timeout := h.Timeout
	if timeout == 0 {
		timeout = defaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := proc.Command(ctx, a.Exec[0], a.Exec[1:]...)
	cmd.Dir = req.DataDir
	cmd.Stdin = bytes.NewReader(append(line, '\n'))
	stderr := &tail{limit: maxStderr}
	cmd.Stderr = stderr
	// Helpers an add-on leaves running must not hold its pipes open.
	cmd.WaitDelay = 2 * time.Second
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("starting %s: %w", m.ID, err)
	}
	result, readErr := readMessages(stdout, progress)
	if readErr != nil {
		cancel()
	}
	waitErr := cmd.Wait()
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return nil, fmt.Errorf("%s did not finish within %s", m.ID, timeout)
	case readErr != nil:
		return nil, fmt.Errorf("%s: %w", m.ID, readErr)
	case result != nil:
		return result, nil
	case waitErr != nil:
		return nil, fmt.Errorf("%s stopped: %w: %s", m.ID, waitErr, bytes.TrimSpace(stderr.data))
	default:
		return nil, fmt.Errorf("%s ended without a result", m.ID)
	}
}

// readMessages reads an add-on's output up to its result or error.
func readMessages(r interface{ Read([]byte) (int, error) }, progress func(string)) (json.RawMessage, error) {
	lines := bufio.NewScanner(r)
	lines.Buffer(nil, maxMessage)
	for lines.Scan() {
		var msg message
		if err := json.Unmarshal(lines.Bytes(), &msg); err != nil {
			return nil, fmt.Errorf("invalid message: %w", err)
		}
		switch msg.Type {
		case "progress":
			if progress != nil {
				progress(msg.Text)
			}
		case "error":
			return nil, errors.New(msg.Text)
		case "result":
			if msg.Data == nil {
				msg.Data = json.RawMessage("null")
			}
			return msg.Data, nil
		}
	}
	return nil, lines.Err()
}

// tail keeps the last limit bytes written to it.
type tail struct {
	data  []byte
	limit int
}

func (t *tail) Write(p []byte) (int, error) {
	t.data = append(t.data, p...)
	if extra := len(t.data) - t.limit; extra > 0 {
		t.data = t.data[extra:]
	}
	return len(p), nil
}
