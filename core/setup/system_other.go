//go:build !windows

package setup

// Elevated is always false: setup only runs on Windows hosts.
func (OS) Elevated() bool { return false }
