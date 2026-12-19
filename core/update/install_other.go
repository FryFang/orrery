//go:build !windows

package update

import "errors"

// Install is for Windows hosts.
func Install(string, Release) error { return errors.ErrUnsupported }
