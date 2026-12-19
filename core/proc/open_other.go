//go:build !windows

package proc

import "errors"

// OpenURL is for Windows hosts.
func OpenURL(string) error { return errors.ErrUnsupported }
