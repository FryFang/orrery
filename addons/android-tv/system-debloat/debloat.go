// Package systemdebloat is the android-tv/system-debloat add-on. Its guide
// tells an AI how to choose the apps; this code decides what may be turned off
// and remembers how to undo it.
package systemdebloat

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/connect-orrery/orrery/drivers/adb"
	"github.com/connect-orrery/orrery/sdk"
)

// Manifest is the add-on's addon.json, and Guide the text it names.
var (
	//go:embed addon.json
	Manifest []byte
	//go:embed GUIDE.md
	Guide string
)

// Handlers are the add-on's commands.
var Handlers = map[string]sdk.Handler{
	"status":  withTV((*tv).status),
	"verify":  withTV((*tv).verify),
	"disable": withTV((*tv).disable),
	"restore": withTV((*tv).restore),
}

const (
	maxBatch  = 10
	moonlight = "com.limelight"
)

var packageName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z0-9_]+)+$`)

// protected lists packages a TV does not work properly without. A name ending
// in a dot covers everything under it.
var protected = []string{
	"android.", "com.android.systemui", "com.android.settings", "com.android.tv.settings",
	"com.android.providers.", "com.android.shell", "com.android.bluetooth", "com.android.networkstack",
	"com.android.networkstack.", "com.android.wifi.", "com.android.captiveportallogin", "com.android.permissioncontroller",
	"com.android.packageinstaller", "com.android.keychain", "com.android.certinstaller", "com.android.location.fused",
	"com.android.externalstorage", "com.android.webview", "com.android.vending", "com.android.se", "com.android.server.",
	"com.android.ext.", "com.android.tv.remote.service", "com.google.android.gms", "com.google.android.gsf",
	"com.google.android.webview", "com.google.android.packageinstaller", "com.google.android.permissioncontroller",
	"com.google.android.networkstack", "com.google.android.networkstack.", "com.google.android.ext.",
	"com.google.android.modulemetadata", "com.google.android.tv.remote.service", "com.google.android.tv.frameworkpackagestubs",
	"com.tcl.ttvs", // system updates
	moonlight,
}

// vendorCore matches the parts of any maker's software that run the remote,
// the inputs, the settings and updates, whatever the maker calls itself.
var vendorCore = regexp.MustCompile(`(?i)(system\.?server|tv_?input|settings|provider|rcu|remote|bluetooth|factory|update|\bota\b|firmware|hdmi|\bcec\b|tuner|audio)|^com\.\w+\.tv$`)

func isProtected(name string) bool {
	if vendorCore.MatchString(name) {
		return true
	}
	return slices.ContainsFunc(protected, func(p string) bool {
		return name == p || strings.HasSuffix(p, ".") && strings.HasPrefix(name, p)
	})
}

// tv is the device being worked on.
type tv struct {
	shell    func(ctx context.Context, command string) (string, error)
	journal  string
	progress func(string)
}

func withTV(do func(*tv, context.Context, []string) (any, error)) sdk.Handler {
	return func(ctx context.Context, req sdk.Request, progress func(string)) (any, error) {
		if req.Device == nil || req.Device.Address == "" {
			return nil, errors.New("no device address was given")
		}
		var args struct {
			Packages []string `json:"packages"`
		}
		if len(req.Args) > 0 {
			if err := json.Unmarshal(req.Args, &args); err != nil {
				return nil, err
			}
		}
		progress("Connecting to " + req.Device.Name)
		d, err := adb.Connect(ctx, req.Device.Address, func() {
			progress("Accept the debugging prompt on " + req.Device.Name)
		})
		if err != nil {
			return nil, err
		}
		defer d.Close()
		// The serial number, unlike the address, stays with the TV.
		serial, err := d.Shell(ctx, "getprop ro.serialno")
		if err != nil {
			return nil, err
		}
		serial = regexp.MustCompile(`[^A-Za-z0-9]`).ReplaceAllString(serial, "")
		if serial == "" {
			return nil, errors.New("the TV did not give its serial number, so changes could not be undone later")
		}
		t := &tv{shell: d.Shell, journal: filepath.Join(req.DataDir, serial+".json"), progress: progress}
		return do(t, ctx, args.Packages)
	}
}

// journalEntry is an app this add-on turned off.
type journalEntry struct {
	Package string    `json:"package"`
	Time    time.Time `json:"time"`
}

func (t *tv) load() ([]journalEntry, error) {
	data, err := os.ReadFile(t.journal)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var entries []journalEntry
	return entries, json.Unmarshal(data, &entries)
}

func (t *tv) save(entries []journalEntry) error {
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(t.journal+".tmp", data, 0o600); err != nil {
		return err
	}
	return os.Rename(t.journal+".tmp", t.journal)
}

func (t *tv) packages(ctx context.Context, flag string) (map[string]bool, error) {
	out, err := t.shell(ctx, "pm list packages "+flag)
	if err != nil {
		return nil, err
	}
	names := map[string]bool{}
	for line := range strings.Lines(out) {
		if name, ok := strings.CutPrefix(strings.TrimSpace(line), "package:"); ok {
			names[name] = true
		}
	}
	return names, nil
}

// status lists the apps this add-on turned off, oldest first.
func (t *tv) status(ctx context.Context, _ []string) (any, error) {
	entries, err := t.load()
	if err != nil {
		return nil, err
	}
	off, err := t.packages(ctx, "-d")
	if err != nil {
		return nil, err
	}
	type row struct {
		journalEntry
		// BackOn means something else, such as a system update, turned the
		// app on again.
		BackOn bool `json:"backOn,omitempty"`
	}
	rows := []row{}
	for _, e := range entries {
		rows = append(rows, row{e, !off[e.Package]})
	}
	return map[string]any{"turnedOff": rows}, nil
}

var (
	homeActivity = regexp.MustCompile(`(?m)^([\w.]+)/\S+\s*$`)
	component    = regexp.MustCompile(`([A-Za-z][\w]*(?:\.\w+)+)/`)
)

// Health is what must keep working on the TV.
type Health struct {
	OK        bool     `json:"ok"`
	Launcher  string   `json:"launcher"`
	Keyboard  string   `json:"keyboard"`
	Moonlight string   `json:"moonlight"`
	Problems  []string `json:"problems,omitempty"`
}

func (t *tv) health(ctx context.Context) (Health, error) {
	h := Health{Moonlight: "not installed"}
	out, err := t.shell(ctx, "cmd package resolve-activity --brief -a android.intent.action.MAIN -c android.intent.category.HOME")
	if err != nil {
		return h, err
	}
	if m := homeActivity.FindStringSubmatch(strings.ReplaceAll(out, "\r", "")); m != nil && m[1] != "android" {
		h.Launcher = m[1]
	} else {
		h.Problems = append(h.Problems, "no home screen")
	}
	if out, err = t.shell(ctx, "settings get secure default_input_method"); err != nil {
		return h, err
	}
	if m := component.FindStringSubmatch(out); m != nil {
		h.Keyboard = m[1]
	}
	all, err := t.packages(ctx, "")
	if err != nil {
		return h, err
	}
	off, err := t.packages(ctx, "-d")
	if err != nil {
		return h, err
	}
	if h.Keyboard != "" && (!all[h.Keyboard] || off[h.Keyboard]) {
		h.Problems = append(h.Problems, "the keyboard is off")
	}
	if all[moonlight] {
		h.Moonlight = "ready"
		if off[moonlight] {
			h.Moonlight = "off"
			h.Problems = append(h.Problems, "Moonlight is off")
		}
	}
	h.OK = len(h.Problems) == 0
	return h, nil
}

func (t *tv) verify(ctx context.Context, _ []string) (any, error) { return t.health(ctx) }

// disable turns off a batch of apps and puts the batch back when the TV is not
// healthy afterwards.
func (t *tv) disable(ctx context.Context, packages []string) (any, error) {
	if len(packages) == 0 || len(packages) > maxBatch {
		return nil, fmt.Errorf("turn off between 1 and %d apps at a time", maxBatch)
	}
	before, err := t.health(ctx)
	if err != nil {
		return nil, err
	}
	if !before.OK {
		return nil, fmt.Errorf("the TV already has a problem (%s), so nothing was changed", strings.Join(before.Problems, ", "))
	}
	// TV inputs, such as the HDMI ports, are ordinary apps on many models.
	out, err := t.shell(ctx, "dumpsys tv_input")
	if err != nil {
		return nil, err
	}
	inUse := map[string]string{before.Launcher: "the home screen", before.Keyboard: "the keyboard"}
	for _, m := range component.FindAllStringSubmatch(out, -1) {
		inUse[m[1]] = "a TV input"
	}
	all, err := t.packages(ctx, "")
	if err != nil {
		return nil, err
	}
	off, err := t.packages(ctx, "-d")
	if err != nil {
		return nil, err
	}
	var batch []string
	for _, p := range packages {
		switch {
		case !packageName.MatchString(p):
			return nil, fmt.Errorf("%q is not a package name; nothing was changed", p)
		case isProtected(p):
			return nil, fmt.Errorf("%s is protected because the TV needs it; nothing was changed", p)
		case inUse[p] != "":
			return nil, fmt.Errorf("%s is %s; nothing was changed", p, inUse[p])
		case !all[p]:
			return nil, fmt.Errorf("%s is not on this TV; nothing was changed", p)
		case !off[p] && !slices.Contains(batch, p):
			batch = append(batch, p)
		}
	}

	// The journal is written first, so that an interrupted batch can still
	// be undone.
	entries, err := t.load()
	if err != nil {
		return nil, err
	}
	for _, p := range batch {
		if !slices.ContainsFunc(entries, func(e journalEntry) bool { return e.Package == p }) {
			entries = append(entries, journalEntry{Package: p, Time: time.Now().UTC()})
		}
	}
	if err := t.save(entries); err != nil {
		return nil, fmt.Errorf("nothing was changed, because the undo record could not be saved: %w", err)
	}
	var failed error
	for _, p := range batch {
		t.progress("Turning off " + p)
		if out, err := t.shell(ctx, "pm disable-user --user 0 "+p); err != nil || !strings.Contains(out, "disabled") {
			failed = fmt.Errorf("the TV refused to turn off %s", p)
			break
		}
	}
	after, err := t.health(ctx)
	if failed == nil && err == nil && !after.OK {
		failed = fmt.Errorf("the TV was not healthy afterwards (%s)", strings.Join(after.Problems, ", "))
	}
	if failed = errors.Join(failed, err); failed != nil {
		if _, err := t.restore(context.WithoutCancel(ctx), batch); err != nil {
			return nil, fmt.Errorf("%w. Turning the batch back on also failed: %w", failed, err)
		}
		return nil, fmt.Errorf("%w. The whole batch was turned back on", failed)
	}
	return map[string]any{"turnedOff": append([]string{}, batch...), "health": after}, nil
}

// restore turns apps back on: the named ones, or all this add-on turned off.
// It never touches an app it did not turn off.
func (t *tv) restore(ctx context.Context, packages []string) (any, error) {
	entries, err := t.load()
	if err != nil {
		return nil, err
	}
	for _, p := range packages {
		if !slices.ContainsFunc(entries, func(e journalEntry) bool { return e.Package == p }) {
			return nil, fmt.Errorf("%q was not turned off by this add-on; nothing was changed", p)
		}
	}
	restored := []string{}
	var left []journalEntry
	var failed []string
	for _, e := range entries {
		if len(packages) > 0 && !slices.Contains(packages, e.Package) {
			left = append(left, e)
			continue
		}
		t.progress("Turning on " + e.Package)
		if out, err := t.shell(ctx, "pm enable --user 0 "+e.Package); err != nil || !strings.Contains(out, "enabled") {
			failed = append(failed, e.Package)
			left = append(left, e)
			continue
		}
		restored = append(restored, e.Package)
	}
	if err := t.save(left); err != nil {
		return nil, err
	}
	if len(failed) > 0 {
		return nil, fmt.Errorf("these apps could not be turned back on: %s", strings.Join(failed, ", "))
	}
	return map[string]any{"turnedOn": restored}, nil
}
