//go:build !windows

package secret

import "errors"

// Protect is not available on this platform.
func Protect([]byte) ([]byte, error) { return nil, errors.ErrUnsupported }

// Unprotect is not available on this platform.
func Unprotect([]byte) ([]byte, error) { return nil, errors.ErrUnsupported }
