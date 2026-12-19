//go:build !windows

package setup

import (
	"context"
	"errors"
)

// StartEngine is for Windows hosts.
func StartEngine(context.Context) error { return errors.ErrUnsupported }
