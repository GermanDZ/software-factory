package tools

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// nextID is the built-in next-id <PREFIX>: the next free id for PREFIX,
// counted over everything an id can already be taken in, so two clones
// asking after one has pushed get different ids (D-007, BUG-004).
type nextID struct{}

func (nextID) Name() string   { return "next-id" }
func (nextID) Source() Source { return BuiltIn }
func (nextID) Args() Args {
	return Args{Check: checkPrefix, Usage: "<PREFIX>",
		Summary: "prints the next free id for PREFIX (T, BUG, D), counted over every branch, worktree and item"}
}

// prefixRe is what an id prefix may be: T, BUG, D.
var prefixRe = regexp.MustCompile(`^[A-Z]+$`)

// checkPrefix takes exactly one argument, a prefix; it names no item.
func checkPrefix(args []string) (string, error) {
	if len(args) != 1 {
		return "", errors.New("next-id takes one prefix")
	}
	if !prefixRe.MatchString(args[0]) {
		return "", fmt.Errorf("%q is not an id prefix (want upper-case letters, e.g. T, BUG, D)", args[0])
	}
	return "", nil
}

// Run fetches the base's remote (a failure is a warning), then counts an id
// as taken when any of these holds it:
//   - every ref under refs/heads and refs/remotes: a file or directory in
//     its items directory or decisions directory whose name starts with
//     the id, or a "# <id>" heading of any level when decisions is one file;
//   - every branch name, where the id is a whole segment (feat/T-7-x);
//   - every worktree of the clone, on disk, committed or not.
//
// It prints PREFIX-<the highest taken + 1>, padded to the widest number
// seen for the prefix (T-7 beside T-1..T-6, T-007 beside T-006); three
// digits when the prefix has no id taken anywhere (D-176 amends D-018
// §3).
func (nextID) Run(env Env) error {
	prefix := env.Args[0]
	a := env.Engine.Adapter
	if remote := remoteOf(a.Base); remote == "" {
		fmt.Fprintf(env.Stderr, "factory: next-id: base %s names no remote to fetch; counting what this clone has\n", a.Base)
	} else if _, err := git(env.Root, "fetch", "--quiet", "--prune", remote); err != nil {
		fmt.Fprintf(env.Stderr, "factory: next-id: %v; counting what this clone has\n", err)
	}
	c := newIDCount(prefix)
	decisionsFile := strings.HasSuffix(a.Decisions, ".md")
	dirs := []string{a.ItemsDir}
	if a.Decisions != "" && !decisionsFile {
		dirs = append(dirs, a.Decisions)
	}

	out, err := git(env.Root, "for-each-ref", "--format=%(refname)", "refs/heads", "refs/remotes")
	if err != nil {
		return err
	}
	for _, ref := range strings.Fields(string(out)) {
		if strings.HasPrefix(ref, "refs/remotes/") && strings.HasSuffix(ref, "/HEAD") {
			continue // a symbolic ref to a branch counted on its own
		}
		for _, seg := range strings.Split(ref, "/") {
			c.segment(seg)
		}
		args := []string{"ls-tree", "--name-only", ref, "--"}
		for _, d := range dirs {
			args = append(args, strings.TrimSuffix(d, "/")+"/")
		}
		names, err := git(env.Root, args...)
		if err != nil {
			return err
		}
		for _, n := range strings.Fields(string(names)) {
			c.file(path.Base(n))
		}
		if decisionsFile {
			if body, err := git(env.Root, "cat-file", "blob", ref+":"+a.Decisions); err == nil {
				c.headings(body)
			}
		}
	}

	wts, err := worktrees(env.Root)
	if err != nil {
		return err
	}
	for _, wt := range wts {
		for _, d := range dirs {
			entries, _ := os.ReadDir(filepath.Join(wt, d)) // none there: nothing taken
			for _, de := range entries {
				c.file(de.Name())
			}
		}
		if decisionsFile {
			if body, err := os.ReadFile(filepath.Join(wt, a.Decisions)); err == nil {
				c.headings(body)
			}
		}
	}
	_, err = fmt.Fprintln(env.Stdout, c.next())
	return err
}

// idCount is the highest number taken for one prefix, and the widest.
type idCount struct {
	prefix                string
	fileRe, segRe, headRe *regexp.Regexp
	max                   uint64
	width                 int
}

func newIDCount(prefix string) *idCount {
	return &idCount{
		prefix: prefix,
		fileRe: regexp.MustCompile(`^` + prefix + `-(\d+)(?:\D|$)`),
		segRe:  regexp.MustCompile(`^` + prefix + `-(\d+)(?:-|$)`),
		headRe: regexp.MustCompile(`^#+[ \t]+` + prefix + `-(\d+)(?:\D|$)`),
	}
}

func (c *idCount) take(m []string) {
	if m == nil {
		return
	}
	n, err := strconv.ParseUint(m[1], 10, 64)
	if err != nil {
		return // too many digits to be an id anyone handed out
	}
	c.max = max(c.max, n)
	c.width = max(c.width, len(m[1]))
}

// file counts a file or directory name that starts with an id: T-7.md, T-7/.
func (c *idCount) file(name string) { c.take(c.fileRe.FindStringSubmatch(name)) }

// segment counts a branch name's segment that is an id, or an id and a slug.
func (c *idCount) segment(seg string) { c.take(c.segRe.FindStringSubmatch(seg)) }

// headings counts each "## <id>" heading of a one-file decisions log.
func (c *idCount) headings(body []byte) {
	sc := bufio.NewScanner(bytes.NewReader(body))
	for sc.Scan() {
		c.take(c.headRe.FindStringSubmatch(sc.Text()))
	}
}

func (c *idCount) next() string {
	width := c.width
	if width == 0 {
		width = 3 // no id of the prefix yet
	}
	return fmt.Sprintf("%s-%0*d", c.prefix, width, c.max+1)
}
