package testbin

import (
	"os"
	"syscall"
)

// WriteFile is os.WriteFile for a file a test may run, a fake claude, gh or
// git, a hook or a script: no command of this process starts while the file
// is open (BUG-056). A child holds a copy of every descriptor until it
// execs, so one forked by a parallel test during the write keeps the program
// open for writing after WriteFile returns, and Linux then refuses to run it
// with "text file busy" (ETXTBSY); macOS runs it, so no Mac shows the race.
// Forks hold syscall.ForkLock for writing, and WriteFile holds it for
// reading. Nothing between the lock and the unlock may start a command: it
// would wait on itself. Every executable a test writes goes through here,
// with its mode given now and not by a later os.Chmod
// (tools/process/execwrites_test.go).
func WriteFile(name string, data []byte, perm os.FileMode) error {
	syscall.ForkLock.RLock()
	defer syscall.ForkLock.RUnlock()
	return os.WriteFile(name, data, perm)
}
