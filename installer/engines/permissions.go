package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/connect-orrery/orrery/core/engine"
)

// The engine keeps what a device may do as one number. If its bits came to mean
// something else, a device that may only see could start to type, and no answer
// of the engine would show it. So the bits are compared with the engine's source.

// permissions are the engine's names for the bits Orrery knows.
var permissions = map[string]engine.Perm{
	"input_controller": engine.PermController, "input_touch": engine.PermTouch, "input_pen": engine.PermPen,
	"input_mouse": engine.PermMouse, "input_kbd": engine.PermKeyboard,
	"clipboard_set": engine.PermClipboardSet, "clipboard_read": engine.PermClipboardRead,
	"file_upload": engine.PermFileUpload, "file_dwnload": engine.PermFileDownload, "server_cmd": engine.PermServerCommand,
	"list": engine.PermList, "view": engine.PermView, "launch": engine.PermLaunch,
}

// permissionFiles is where the engine's versions define the bits.
var permissionFiles = []string{"src/crypto_perm.h", "src/crypto.h"}

func checkPermissions(ctx context.Context, version string) error {
	for _, file := range permissionFiles {
		source, err := fetch(ctx, "https://raw.githubusercontent.com/Nonary/Vibepollo/"+version+"/"+file)
		if errors.Is(err, errNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		if strings.Contains(string(source), "enum class PERM") {
			return comparePermissions(string(source))
		}
	}
	return errors.New("the engine's source does not define its permissions where it did")
}

var (
	permissionEnum = regexp.MustCompile(`(?s)enum class PERM : uint32_t \{(.*?)\};`)
	comment        = regexp.MustCompile(`//[^\n]*`)
	shift          = regexp.MustCompile(`^(\w+)<<(\d+)$`)
)

// comparePermissions reads the bits from the engine's source and holds them to
// the ones Orrery knows. It also fails for a bit that Orrery does not know,
// because someone has to decide which devices get it.
func comparePermissions(source string) error {
	enum := permissionEnum.FindStringSubmatch(source)
	if enum == nil {
		return errors.New("the engine's permissions are written in a new way")
	}
	values := map[string]uint64{}
	found := 0
	for _, line := range strings.Split(comment.ReplaceAllString(enum[1], ""), ",") {
		name, value, ok := strings.Cut(strings.Join(strings.Fields(line), ""), "=")
		if name == "" {
			continue
		}
		if !ok {
			return fmt.Errorf("the engine's permission %q has no value", name)
		}
		if n, err := strconv.ParseUint(value, 0, 32); err == nil {
			values[name] = n
		} else if m := shift.FindStringSubmatch(value); m != nil {
			from, known := values[m[1]]
			by, _ := strconv.Atoi(m[2])
			if !known || by > 31 {
				return fmt.Errorf("the engine's permission %s is %s", name, value)
			}
			values[name] = from << by
		} else if !strings.HasPrefix(name, "_") {
			return fmt.Errorf("the engine's permission %s is %s", name, value)
		}
		if strings.HasPrefix(name, "_") {
			continue // a group of permissions
		}
		want, known := permissions[name]
		if !known {
			return fmt.Errorf("the engine has a new permission, %s", name)
		}
		if values[name] != uint64(want) {
			return fmt.Errorf("the engine's permission %s is %#x, and Orrery takes it for %#x", name, values[name], uint32(want))
		}
		found++
	}
	if found != len(permissions) {
		return fmt.Errorf("the engine has %d of the %d permissions Orrery knows", found, len(permissions))
	}
	return nil
}

var errNotFound = errors.New("not found")

// fetch gets a small file.
func fetch(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
		return io.ReadAll(io.LimitReader(res.Body, 4<<20))
	case http.StatusNotFound:
		return nil, errNotFound
	}
	return nil, fmt.Errorf("%s: HTTP %d", url, res.StatusCode)
}
