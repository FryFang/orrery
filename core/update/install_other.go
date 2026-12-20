//go:build !windows

package update

import (
	"context"
	"errors"
	"os"
	"time"
)

// Hold is for Windows hosts.
func Hold(string, string) (*os.File, error) { return nil, errors.ErrUnsupported }

// WaitForWindows is for Windows hosts.
func WaitForWindows(context.Context, time.Time) error { return nil }

// Install is for Windows hosts.
func Install(string, Release) error { return errors.ErrUnsupported }

// RunChecked is for Windows hosts.
func RunChecked(context.Context, string, string, string) error { return errors.ErrUnsupported }

// RunElevated is for Windows hosts.
func RunElevated(context.Context, string, string) error { return errors.ErrUnsupported }
