//go:build !windows

package server

func holdAwake(bool) {}

func onMains() bool { return true }
