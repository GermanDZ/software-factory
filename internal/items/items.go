// Package items reads work items: one markdown file per item with YAML
// frontmatter, as studiolo's and kaze's docs/process.md §1 define them.
package items

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Priorities in rank order.
var Priorities = []string{"critical", "high", "medium", "low"}

// Item is a work item's frontmatter.
type Item struct {
	ID         string   `yaml:"id"`
	Title      string   `yaml:"title"`
	Status     string   `yaml:"status"`
	Kind       string   `yaml:"kind"`
	Priority   string   `yaml:"priority"`
	Milestone  string   `yaml:"milestone"`
	DependsOn  []string `yaml:"depends_on"`
	Acceptance []string `yaml:"acceptance"`
	// Reads are what every step of this item reads first, after the
	// adapter's read_first: paths or path#heading sections (T-021, D-027 §5).
	// Not a step's reads, which names parts of the brief.
	Reads []string `yaml:"reads"`
	// Issue is the forge issue the item was filed from, 0 for none: the
	// inbox reads it to file an issue once, and pr closes it (T-034).
	Issue int `yaml:"issue,omitempty"`
}

// ACRe finds a criterion's AC-n id at the start of its acceptance line.
var ACRe = regexp.MustCompile(`^\s*(AC-\d+)\b`)

var acRe = ACRe

// Criteria are the AC-n ids of the item's acceptance list.
func (it Item) Criteria() []string {
	var out []string
	for _, a := range it.Acceptance {
		if m := acRe.FindStringSubmatch(a); m != nil {
			out = append(out, m[1])
		}
	}
	return out
}

// TriedRe finds a criterion marked as tried by a person: "AC-n [tried] …"
// (T-037, D-085, D-086). No test names it; a person's recorded try closes it.
var TriedRe = regexp.MustCompile(`^\s*(AC-\d+)\s+\[tried\]`)

// Tried are the AC-n ids of the criteria marked [tried].
func (it Item) Tried() []string {
	var out []string
	for _, a := range it.Acceptance {
		if m := TriedRe.FindStringSubmatch(a); m != nil {
			out = append(out, m[1])
		}
	}
	return out
}

// Untried are the criteria a test must name: Criteria less Tried.
func (it Item) Untried() []string {
	tried := map[string]bool{}
	for _, ac := range it.Tried() {
		tried[ac] = true
	}
	var out []string
	for _, ac := range it.Criteria() {
		if !tried[ac] {
			out = append(out, ac)
		}
	}
	return out
}

var fileRe = regexp.MustCompile(`^[A-Z]+-\d+\.md$`)

// Broken are the item files that do not parse, by the id their file name
// gives, each with an error that names the file. One bad file is that
// item's problem, not every other item's (BUG-002).
type Broken map[string]error

// add files b's parse error, or the item, under the id its file name gives.
func add(good map[string]Item, bad Broken, path string, b []byte) {
	id := strings.TrimSuffix(filepath.Base(path), ".md")
	it, err := Parse(b)
	if err != nil {
		bad[id] = fmt.Errorf("%s: %w", path, err)
		return
	}
	if it.ID == "" {
		it.ID = id
	}
	good[it.ID] = it
}

// Load reads every <ID>.md in dir, skipping templates. A file that does not
// parse goes into Broken; the error is for a directory or file it can't read.
func Load(dir string) (map[string]Item, Broken, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, err
	}
	out, bad := map[string]Item{}, Broken{}
	for _, e := range entries {
		if e.IsDir() || !fileRe.MatchString(e.Name()) {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, nil, err
		}
		add(out, bad, e.Name(), b)
	}
	return out, bad, nil
}

// LoadRef reads every <ID>.md under dir as git ref holds it, in one
// `git cat-file --batch` so a repository of hundreds of items stays fast.
// A file that does not parse goes into Broken; the error is for git.
func LoadRef(root, ref, dir string) (map[string]Item, Broken, error) {
	ls := exec.Command("git", "ls-tree", "--name-only", ref, dir+"/")
	ls.Dir = root
	names, err := ls.Output()
	if err != nil {
		return nil, nil, fmt.Errorf("git ls-tree %s %s: %w", ref, dir, err)
	}
	var paths []string
	for _, p := range strings.Fields(string(names)) {
		if fileRe.MatchString(filepath.Base(p)) {
			paths = append(paths, p)
		}
	}
	var in bytes.Buffer
	for _, p := range paths {
		fmt.Fprintf(&in, "%s:%s\n", ref, p)
	}
	cat := exec.Command("git", "cat-file", "--batch")
	cat.Dir, cat.Stdin = root, &in
	out, err := cat.Output()
	if err != nil {
		return nil, nil, fmt.Errorf("git cat-file: %w", err)
	}
	items, bad := map[string]Item{}, Broken{}
	r := bufio.NewReader(bytes.NewReader(out))
	for _, p := range paths {
		header, err := r.ReadString('\n')
		if err != nil {
			return nil, nil, err
		}
		f := strings.Fields(header) // <sha> blob <size>
		if len(f) != 3 {
			return nil, nil, fmt.Errorf("%s: %s", p, strings.TrimSpace(header))
		}
		size, err := strconv.Atoi(f[2])
		if err != nil {
			return nil, nil, err
		}
		body := make([]byte, size+1) // the content and its trailing newline
		if _, err := io.ReadFull(r, body); err != nil {
			return nil, nil, err
		}
		add(items, bad, p, body[:size])
	}
	return items, bad, nil
}

// Parse reads an item's frontmatter.
func Parse(b []byte) (Item, error) {
	var it Item
	_, err := Frontmatter(b, &it)
	return it, err
}

// Frontmatter decodes the YAML between a file's opening "---" and the next
// one into v, and returns the text after it. Items and verdicts share it.
func Frontmatter(b []byte, v any) (body []byte, err error) {
	b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
	if !bytes.HasPrefix(b, []byte("---\n")) {
		return nil, fmt.Errorf("no frontmatter")
	}
	rest := b[4:]
	end := bytes.Index(rest, []byte("\n---"))
	if end < 0 {
		return nil, fmt.Errorf("frontmatter not closed")
	}
	if err := yaml.Unmarshal(rest[:end], v); err != nil {
		return nil, err
	}
	body = rest[end+len("\n---"):]
	if i := bytes.IndexByte(body, '\n'); i >= 0 {
		body = body[i+1:]
	} else {
		body = nil
	}
	return body, nil
}

// MilestoneRank orders M1, M2, … by number, then "Later", then none.
func MilestoneRank(m string) int {
	if strings.HasPrefix(m, "M") {
		if n, err := strconv.Atoi(m[1:]); err == nil {
			return n
		}
	}
	if m == "Later" {
		return 1 << 20
	}
	return 1 << 21
}

func priorityRank(p string) int {
	for i, q := range Priorities {
		if q == p {
			return i
		}
	}
	return len(Priorities)
}

// idKey sorts T-9 before T-10 and keeps prefixes apart.
func idKey(id string) (string, int) {
	i := strings.LastIndex(id, "-")
	if i < 0 {
		return id, 0
	}
	n, _ := strconv.Atoi(id[i+1:])
	return id[:i], n
}

// Sort orders items by the adapter's keys: milestone, priority, id.
func Sort(list []Item, order []string) {
	sort.SliceStable(list, func(i, j int) bool {
		a, b := list[i], list[j]
		for _, k := range order {
			switch k {
			case "milestone":
				if x, y := MilestoneRank(a.Milestone), MilestoneRank(b.Milestone); x != y {
					return x < y
				}
			case "priority":
				if x, y := priorityRank(a.Priority), priorityRank(b.Priority); x != y {
					return x < y
				}
			case "id":
				pa, na := idKey(a.ID)
				pb, nb := idKey(b.ID)
				if pa != pb {
					return pa < pb
				}
				if na != nb {
					return na < nb
				}
			}
		}
		return false
	})
}
