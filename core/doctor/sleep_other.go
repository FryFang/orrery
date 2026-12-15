//go:build !windows

package doctor

import "time"

// sleepAfter is for Windows hosts; elsewhere nothing is reported.
func sleepAfter() (time.Duration, error) { return 0, nil }
