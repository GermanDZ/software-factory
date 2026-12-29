//go:build !darwin && !linux

package runner

import "time"

// processStart is unknown here: a live pid counts as the run that wrote it.
func processStart(int) (time.Time, bool) { return time.Time{}, false }
