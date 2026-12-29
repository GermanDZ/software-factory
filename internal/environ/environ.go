// Package environ is the environment one factory command was given, read
// and passed on to the processes it starts (T-064). cmd/factory's entry
// point takes its environment as a parameter, so two commands run in one
// process each have their own: a library package reads a variable with Get
// and starts a child with Command, never os.Getenv or a bare exec.Command
// whose lookup and environment are the process's.
//
// The git reads of the engine and its helpers (state, gitcat, adapter,
// outcome, the runner's gitOut, the tools' git.go) keep the process's
// environment. Every git the runner and the tools start, and the command
// line's fetches, turns hooks off (core.hooksPath at /dev/null, BUG-034,
// D-204); config that runs a program another way (core.fsmonitor, filters,
// gpg.program) is not covered (D-204 §4).
package environ

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Get is key's value in env, the last entry winning as it does for a
// child process; a nil env is the process's own.
func Get(env []string, key string) string {
	if env == nil {
		return os.Getenv(key)
	}
	v := ""
	for _, kv := range env {
		if k, val, ok := strings.Cut(kv, "="); ok && k == key {
			v = val
		}
	}
	return v
}

// Of is env, or the process's environment when env is nil.
func Of(env []string) []string {
	if env == nil {
		return os.Environ()
	}
	return env
}

// Command is exec.Command for a child that runs with env as its whole
// environment: a name with no slash is looked up on env's PATH, not the
// process's. A nil env is exec.Command's own behaviour. A name found on no
// directory of PATH leaves the command's Err set, as exec.Command does.
func Command(env []string, name string, args ...string) *exec.Cmd {
	if env == nil {
		return exec.Command(name, args...)
	}
	cmd := exec.Command(name, args...)
	if !strings.Contains(name, "/") {
		p, err := LookPath(Get(env, "PATH"), name)
		cmd = exec.Command(p, args...)
		cmd.Args[0] = name
		cmd.Err = err
	}
	cmd.Env = env
	return cmd
}

// LookPath is exec.LookPath on the given PATH: the first regular,
// executable file named name in its absolute directories.
func LookPath(path, name string) (string, error) {
	for _, dir := range filepath.SplitList(path) {
		if dir == "" || !filepath.IsAbs(dir) {
			continue
		}
		p := filepath.Join(dir, name)
		if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() && fi.Mode()&0o111 != 0 {
			return p, nil
		}
	}
	return name, &exec.Error{Name: name, Err: exec.ErrNotFound}
}
