package tools

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// PathPrefix is what an executable on the path is named to be a tool:
// factory-tool-<name>.
const PathPrefix = "factory-tool-"

// nameRe is what a path tool's name may be.
var nameRe = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// onPath is a factory-tool-<name> executable: run as <file> <args>
// (<file> <ID> for a tool that takes one item), never through a shell, with
// the FACTORY_* environment. Its values reach it as arguments and
// environment only, so they are data whatever they hold.
type onPath struct{ name, file string }

func (p onPath) Name() string   { return p.name }
func (p onPath) Source() Source { return FromPath }
func (p onPath) Run(env Env) error {
	cmd := exec.Command(p.file, env.Args...)
	cmd.Dir = env.Dir
	cmd.Stdout, cmd.Stderr = env.Stdout, env.Stderr
	cmd.Env = childEnv(env)
	return cmd.Run()
}

// scanPath finds the factory-tool-<name> executables in each directory of
// path, a PATH-style list. The first directory holding a name wins, as
// exec.LookPath does. Empty and relative directories are skipped, so a tool
// is never picked up from wherever factory happens to run (D-012). A file
// counts when it is regular (a symlink is followed) and executable by
// someone; a name outside ^[a-z][a-z0-9-]*$ is ignored.
func scanPath(path string) []onPath {
	var found []onPath
	seen := map[string]bool{}
	for _, dir := range filepath.SplitList(path) {
		if dir == "" || !filepath.IsAbs(dir) {
			continue
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, de := range entries {
			name, ok := strings.CutPrefix(de.Name(), PathPrefix)
			if !ok || !nameRe.MatchString(name) || seen[name] {
				continue
			}
			file := filepath.Join(dir, de.Name())
			fi, err := os.Stat(file)
			if err != nil || !fi.Mode().IsRegular() || fi.Mode().Perm()&0o111 == 0 {
				continue
			}
			seen[name] = true
			found = append(found, onPath{name: name, file: file})
		}
	}
	return found
}
