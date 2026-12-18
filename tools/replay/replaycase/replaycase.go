// Package replaycase reads and checks make bench B=replay's pinned cases
// (T-128): merged items of a repository, each replayed from its merge's first
// parent and scored with the tests its merge added and those of the later
// bug fixes that changed lines its merge wrote. tools/replay runs them;
// tools/process checks this repository's pins against its history.
package replaycase

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// File is a benchmark's cases.yml.
type File struct {
	// Source is the repository the cases come from: a path, or self for
	// the repository the tool runs in.
	Source string `yaml:"source"`
	// Until is the commit the cases were pinned at: the later bugs are
	// read up to it.
	Until string `yaml:"until"`
	Cases []Case `yaml:"cases"`
}

// Case is one merged item.
type Case struct {
	Item  string   `yaml:"item"`
	Merge string   `yaml:"merge"`
	Own   []string `yaml:"own"`
	Bugs  []Bug    `yaml:"bugs"`
}

// Bug is a later bug whose fix changed a line the case's merge wrote, and
// the cmd/factory tests its merge added.
type Bug struct {
	Item  string   `yaml:"item"`
	Merge string   `yaml:"merge"`
	Tests []string `yaml:"tests"`
}

// Load reads a cases.yml.
func Load(path string) (File, error) {
	var f File
	b, err := os.ReadFile(path)
	if err != nil {
		return f, err
	}
	if err := yaml.Unmarshal(b, &f); err != nil {
		return f, fmt.Errorf("%s: %v", path, err)
	}
	if f.Source == "" || !sha.MatchString(f.Until) || len(f.Cases) == 0 {
		return f, fmt.Errorf("%s: wants source, until (40 hex) and cases", path)
	}
	return f, nil
}

// Resolve gives the source's directory: self is the git directory of the
// repository at module.
func Resolve(source, module string) (string, error) {
	if source != "self" {
		return filepath.Abs(source)
	}
	d, err := Git(module, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", err
	}
	return d, nil
}

var (
	sha     = regexp.MustCompile(`^[0-9a-f]{40}$`)
	bugID   = regexp.MustCompile(`(?:^|[/\s])(BUG-\d+)(?:-|$|\s)`)
	hunkOld = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? `)
	blameSH = regexp.MustCompile(`^([0-9a-f]{40}) `)
)

// ItemsDir is where a source's items are, read from its adapter at rev.
func ItemsDir(src, rev string) string {
	b, err := Git(src, "show", rev+":.claude/factory.yml")
	if err == nil {
		var a struct {
			ItemsDir string `yaml:"items_dir"`
		}
		if yaml.Unmarshal([]byte(b), &a) == nil && a.ItemsDir != "" {
			return strings.Trim(a.ItemsDir, "/")
		}
	}
	return "docs/work-items"
}

// ItemFile is the item's file at rev, <dir>/<ID>.md or <dir>/<ID>-<slug>.md,
// or "".
func ItemFile(src, rev, id string) string {
	dir := ItemsDir(src, rev)
	ls, err := Git(src, "ls-tree", "--name-only", rev, dir+"/")
	if err != nil {
		return ""
	}
	for _, p := range strings.Split(ls, "\n") {
		base := strings.TrimPrefix(p, dir+"/")
		if base == id+".md" || strings.HasPrefix(base, id+"-") && strings.HasSuffix(base, ".md") {
			return p
		}
	}
	return ""
}

// Checker checks cases against one source's history up to until.
type Checker struct {
	Src, Until string
	first      map[string]bool // first-parent commits of until
}

// NewChecker reads until's first-parent history.
func NewChecker(src, until string) (*Checker, error) {
	out, err := Git(src, "rev-list", "--first-parent", until)
	if err != nil {
		return nil, err
	}
	c := &Checker{Src: src, Until: until, first: map[string]bool{}}
	for _, l := range strings.Fields(out) {
		c.first[l] = true
	}
	return c, nil
}

// Check says what is wrong with a case's pin, each fault naming the case
// and the field; nil when the pin is what the history and the rule give.
func (k *Checker) Check(c Case) error {
	var bad []string
	fail := func(field, f string, a ...any) {
		bad = append(bad, fmt.Sprintf("%s: %s: %s", c.Item, field, fmt.Sprintf(f, a...)))
	}
	if !sha.MatchString(c.Merge) {
		fail("merge", "%q is not 40 hex", c.Merge)
		return join(bad)
	}
	if !k.first[c.Merge] {
		fail("merge", "%s is not a first-parent commit of %s", c.Merge, k.Until)
		return join(bad)
	}
	subj, _ := Git(k.Src, "log", "-1", "--format=%s", c.Merge)
	if !names(subj, c.Item) {
		fail("merge", "the subject %q does not name %s", subj, c.Item)
	}
	parent, err := Git(k.Src, "rev-parse", "--verify", "-q", c.Merge+"^2")
	if err != nil || parent == "" {
		fail("merge", "%s is not a merge", c.Merge)
		return join(bad)
	}
	p1 := c.Merge + "^1"
	if f := ItemFile(k.Src, p1, c.Item); f == "" {
		fail("item", "no item file at the merge's first parent")
	} else if b, _ := Git(k.Src, "show", p1+":"+f); !regexp.MustCompile(`(?m)^status:\s*pending\s*$`).MatchString(b) {
		fail("item", "%s does not read status: pending at the merge's first parent", f)
	}
	added, err := Added(k.Src, c.Merge)
	if err != nil {
		fail("own", "%v", err)
	}
	if len(c.Own) == 0 {
		fail("own", "no held-out file")
	}
	for _, p := range c.Own {
		if !added[p] {
			fail("own", "%s is not a file the merge added", p)
		}
	}
	got, err := k.Bugs(c.Merge)
	if err != nil {
		fail("bugs", "%v", err)
	} else if want, have := bugKey(got), bugKey(c.Bugs); want != have {
		fail("bugs", "pinned %s, the rule gives %s", have, want)
	}
	return join(bad)
}

func join(bad []string) error {
	if len(bad) == 0 {
		return nil
	}
	return fmt.Errorf("%s", strings.Join(bad, "\n"))
}

func bugKey(bs []Bug) string {
	var parts []string
	for _, b := range bs {
		t := append([]string{}, b.Tests...)
		sort.Strings(t)
		parts = append(parts, fmt.Sprintf("%s@%s%v", b.Item, b.Merge, t))
	}
	sort.Strings(parts)
	return "[" + strings.Join(parts, " ") + "]"
}

// names says whether a merge's subject names id as a whole segment.
func names(subject, id string) bool {
	return regexp.MustCompile(`(?:^|[/\s])` + regexp.QuoteMeta(id) + `(?:-|$|\s)`).MatchString(subject)
}

// Added is the set of paths a merge added against its first parent.
func Added(src, merge string) (map[string]bool, error) {
	out, err := Git(src, "diff", "--no-renames", "--name-only", "--diff-filter=A", merge+"^1", merge)
	if err != nil {
		return nil, err
	}
	m := map[string]bool{}
	for _, p := range strings.Split(out, "\n") {
		if p != "" {
			m[p] = true
		}
	}
	return m, nil
}

// Bugs gives, by decision §3's rule, the later bugs of the item merged at
// merge: each first-parent merge after it up to until whose subject names a
// BUG item and whose fix changed or removed a line of a non-test file that
// the item's merge wrote (git blame at the bug's first parent), with the
// cmd/factory tests that bug's merge added.
func (k *Checker) Bugs(merge string) ([]Bug, error) {
	own, err := Git(k.Src, "rev-list", merge+"^1.."+merge)
	if err != nil {
		return nil, err
	}
	mine := map[string]bool{}
	for _, l := range strings.Fields(own) {
		mine[l] = true
	}
	// A line the merge wrote is in a file the merge changed: only those
	// are blamed (a file renamed since is not followed).
	changed, err := Git(k.Src, "diff", "--no-renames", "--name-only", merge+"^1", merge)
	if err != nil {
		return nil, err
	}
	files := map[string]bool{}
	for _, p := range strings.Split(changed, "\n") {
		files[p] = true
	}
	later, err := Git(k.Src, "rev-list", "--first-parent", "--merges", "--reverse", merge+".."+k.Until)
	if err != nil {
		return nil, err
	}
	var bugs []Bug
	for _, m := range strings.Fields(later) {
		subj, _ := Git(k.Src, "log", "-1", "--format=%s", m)
		id := bugID.FindStringSubmatch(subj)
		if id == nil {
			continue
		}
		hit, err := k.touches(m, mine, files)
		if err != nil {
			return nil, err
		}
		if !hit {
			continue
		}
		added, err := Added(k.Src, m)
		if err != nil {
			return nil, err
		}
		b := Bug{Item: id[1], Merge: m, Tests: []string{}}
		for p := range added {
			if strings.HasPrefix(p, "cmd/factory/") && strings.HasSuffix(p, "_test.go") {
				b.Tests = append(b.Tests, p)
			}
		}
		sort.Strings(b.Tests)
		bugs = append(bugs, b)
	}
	return bugs, nil
}

// touches says whether the merge m changed or removed a line of a non-test
// file of files that one of mine wrote, read by git blame at m's first
// parent, one blame per file over every changed range.
func (k *Checker) touches(m string, mine, files map[string]bool) (bool, error) {
	diff, err := Git(k.Src, "diff", "--no-ext-diff", "--no-renames", "--src-prefix=a/", "--dst-prefix=b/", "-U0", m+"^1", m)
	if err != nil {
		return false, err
	}
	ranges := map[string][]string{}
	var order []string
	var file string
	sc := bufio.NewScanner(strings.NewReader(diff))
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		l := sc.Text()
		switch {
		case strings.HasPrefix(l, "--- "):
			file = ""
			if p, ok := strings.CutPrefix(l, "--- a/"); ok && !strings.HasSuffix(p, "_test.go") && files[p] {
				file = p
			}
		case strings.HasPrefix(l, "@@ ") && file != "":
			h := hunkOld.FindStringSubmatch(l)
			if h == nil {
				continue
			}
			start, _ := strconv.Atoi(h[1])
			n := 1
			if h[2] != "" {
				n, _ = strconv.Atoi(h[2])
			}
			if n == 0 {
				continue
			}
			if ranges[file] == nil {
				order = append(order, file)
			}
			ranges[file] = append(ranges[file], "-L", fmt.Sprintf("%d,+%d", start, n))
		}
	}
	if err := sc.Err(); err != nil {
		return false, err
	}
	for _, f := range order {
		args := append(append([]string{"blame", "--porcelain"}, ranges[f]...), m+"^1", "--", f)
		bl, err := Git(k.Src, args...)
		if err != nil {
			return false, err
		}
		for _, bline := range strings.Split(bl, "\n") {
			if s := blameSH.FindStringSubmatch(bline); s != nil && mine[s[1]] {
				return true, nil
			}
		}
	}
	return false, nil
}

// Git runs git in dir with no hooks and returns its trimmed stdout.
func Git(dir string, args ...string) (string, error) {
	full := append([]string{"-C", dir, "-c", "core.hooksPath=/dev/null"}, args...)
	cmd := exec.Command("git", full...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	b, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimRight(string(b), "\n"), nil
}
