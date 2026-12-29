package runner

import (
	"time"

	"golang.org/x/sys/unix"
)

// processStart is when the process pid started, by the wall clock; ok is
// false when the system does not say.
func processStart(pid int) (at time.Time, ok bool) {
	k, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil || int(k.Proc.P_pid) != pid {
		return time.Time{}, false
	}
	return time.Unix(k.Proc.P_starttime.Unix()), true
}
