//go:build !windows

// Command orrery-desktop is Orrery's desktop app. It runs on Windows only.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "orrery-desktop runs on Windows only; use the orrery command instead")
	os.Exit(1)
}
