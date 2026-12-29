package runner

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/GermanDZ/software-factory/internal/environ"
)

// sessionTmp gives an unsandboxed session, cmd, whose Env is final, a
// TMPDIR of its own under the one its environment names (and GOTMPDIR,
// when that names one), as Runner.sandboxed gives a sandboxed one: what
// the session and its builds and tests leave there goes when done removes
// it, after the session (BUG-049).
func sessionTmp(cmd *exec.Cmd) (done func(), err error) {
	tmp, err := environ.MkdirTemp(cmd.Env, "factory-session-")
	if err != nil {
		return nil, err
	}
	env := append(slices.Clip(cmd.Env), "TMPDIR="+tmp)
	if environ.Get(cmd.Env, "GOTMPDIR") != "" {
		env = append(env, "GOTMPDIR="+tmp)
	}
	cmd.Env = env
	return func() { environ.RemoveAll(tmp) }, nil
}

// gocachePrefix names a run's Go build cache under the operator's TMPDIR:
// factory-gocache-<the run's pid>, with a suffix when one of that name is
// there already.
const gocachePrefix = "factory-gocache-"

// gocacheCapVar is the variable that caps a run's Go build cache, in
// bytes; gocacheCapDefault is the cap when it is unset or not a positive
// number.
const (
	gocacheCapVar     = "FACTORY_GOCACHE_CAP"
	gocacheCapDefault = int64(8) << 30
)

// staticcheckCache is the directory, in a run's cache or a sandboxed
// session's TMPDIR, that STATICCHECK_CACHE names: staticcheck does not
// read GOCACHE, and keeps its cache in the user's when the variable is
// unset (BUG-054).
const staticcheckCache = "staticcheck"

// runCache is the Go build cache one factory run gives every session and
// tool it starts (BUG-049), staticcheck's cache inside it (BUG-054): never
// the operator's, bounded by cap between steps, and removed when the run
// ends.
type runCache struct {
	dir string
	cap int64
}

// startCache removes the caches of runs that are no longer alive, makes
// this run's under the operator's TMPDIR and points r.Environ's GOCACHE at
// it and STATICCHECK_CACHE inside it. done restores r.Environ and removes the cache.
func (r *Runner) startCache() (c *runCache, done func(), err error) {
	env := environ.Of(r.Environ)
	tmp := environ.Get(env, "TMPDIR")
	if tmp == "" {
		tmp = os.TempDir()
	}
	r.sweepCaches(tmp)
	dir := filepath.Join(tmp, gocachePrefix+strconv.Itoa(os.Getpid()))
	if err := os.Mkdir(dir, 0o700); err != nil {
		if !os.IsExist(err) {
			return nil, nil, err
		}
		// another run of this process (a test's), or a stale one of a
		// reused pid: a name of its own
		if dir, err = os.MkdirTemp(tmp, gocachePrefix+strconv.Itoa(os.Getpid())+"-"); err != nil {
			return nil, nil, err
		}
	}
	c = &runCache{dir: dir, cap: gocacheCapDefault}
	if v := environ.Get(env, gocacheCapVar); v != "" {
		if n, perr := strconv.ParseInt(v, 10, 64); perr == nil && n > 0 {
			c.cap = n
		} else {
			r.logf("%s=%q is not a positive number of bytes: the run's Go build cache is capped at %d", gocacheCapVar, v, gocacheCapDefault)
		}
	}
	old := r.Environ
	r.Environ = append(slices.Clip(env), "GOCACHE="+dir, "STATICCHECK_CACHE="+filepath.Join(dir, staticcheckCache))
	return c, func() { r.Environ = old; environ.RemoveAll(dir) }, nil
}

// sweepCaches removes every factory-gocache-<pid> under tmp whose pid is
// not a live process, or one that started after the directory was last
// modified (aliveSince, BUG-055): a killed run's. A live run's, or a name
// with no pid, is left alone.
func (r *Runner) sweepCaches(tmp string) {
	ents, err := os.ReadDir(tmp)
	if err != nil {
		return
	}
	for _, e := range ents {
		rest, ok := strings.CutPrefix(e.Name(), gocachePrefix)
		if !ok || !e.IsDir() {
			continue
		}
		rest, _, _ = strings.Cut(rest, "-")
		pid, err := strconv.Atoi(rest)
		if err != nil || pid <= 0 {
			continue
		}
		fi, err := e.Info()
		if err != nil || aliveSince(pid, fi.ModTime()) {
			continue
		}
		environ.RemoveAll(filepath.Join(tmp, e.Name()))
		r.logf("removed %s, the Go build cache of run %d, which is no longer running", e.Name(), pid)
	}
}

// trim empties the cache when it holds more than its cap, before a step.
// It removes what is in the directory and keeps the directory itself: its
// name is predictable, so one removed and made again could be another
// user's, made in between, on a shared TMPDIR.
func (c *runCache) trim(r *Runner) {
	n := dirSize(c.dir)
	if n <= c.cap {
		return
	}
	ents, err := os.ReadDir(c.dir)
	if err != nil {
		r.logf("the run's Go build cache could not be read to empty it: %v", err)
		return
	}
	for _, e := range ents {
		environ.RemoveAll(filepath.Join(c.dir, e.Name()))
	}
	r.logf("the run's Go build cache held %s, over its cap of %s: emptied", mib(n), mib(c.cap))
}

// dirSize is the bytes of every regular file under dir.
func dirSize(dir string) int64 {
	var n int64
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if fi, ierr := d.Info(); ierr == nil {
				n += fi.Size()
			}
		}
		return nil
	})
	return n
}

// mib is n bytes in MiB, for the run's lines.
func mib(n int64) string { return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20)) }
