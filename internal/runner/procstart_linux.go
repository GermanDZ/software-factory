package runner

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// userHZ is the clock ticks a second /proc counts in, 100 on every
// architecture Go supports.
const userHZ = 100

// processStart is when the process pid started, by the wall clock; ok is
// false when /proc does not say. It is the system's boot time (btime in
// /proc/stat) and the process's start in ticks since then (the 22nd field
// of /proc/<pid>/stat). btime moves with the wall clock, so a clock step
// moves every start with it (D-266).
func processStart(pid int) (at time.Time, ok bool) {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return time.Time{}, false
	}
	// The 2nd field, the command in parentheses, may hold blanks and
	// parentheses: the 3rd starts after the last one.
	s := string(b)
	f := strings.Fields(s[strings.LastIndexByte(s, ')')+1:])
	if len(f) < 20 {
		return time.Time{}, false
	}
	ticks, err := strconv.ParseInt(f[19], 10, 64)
	if err != nil {
		return time.Time{}, false
	}
	if b, err = os.ReadFile("/proc/stat"); err != nil {
		return time.Time{}, false
	}
	for l := range strings.Lines(string(b)) {
		if v, found := strings.CutPrefix(l, "btime "); found {
			boot, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
			if err != nil {
				return time.Time{}, false
			}
			return time.Unix(boot+ticks/userHZ, ticks%userHZ*int64(time.Second/userHZ)), true
		}
	}
	return time.Time{}, false
}
