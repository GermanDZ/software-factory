// Package items reads work items: one markdown file per item with YAML
// frontmatter, as studiolo's and kaze's docs/process.md §1 define them.
package items

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/GermanDZ/software-factory/internal/gitcat"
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
	// Finding is the study finding the item was filed from, "<date>/F-n",
	// empty for none (T-081). Like Issue it is read, never routed on; only
	// its form is checked, by Parse.
	Finding string `yaml:"finding,omitempty"`
	// Fields are the frontmatter keys no field above reads, as YAML
	// decoded them: the adapter's item_base.field names one of them, the
	// item's group (T-140). Nil when there are none.
	Fields map[string]any `yaml:",inline" json:"-"`
}

// Field is the text of the frontmatter key name when it holds a scalar:
// false when the item has no such key or it is null; an error when it is
// a list or a mapping, which names no one value (T-140).
func (it Item) Field(name string) (string, bool, error) {
	v, ok := it.Fields[name]
	if !ok || v == nil {
		return "", false, nil
	}
	switch v.(type) {
	case []any, map[string]any, map[any]any:
		return "", true, fmt.Errorf("%s is a list or a mapping, not one value", name)
	}
	return fmt.Sprint(v), true, nil
}

// FindingRe is the form of an item's finding: a study's date and a
// finding's F-n under it (T-081).
var FindingRe = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})/F-(\d+)$`)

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
	it, err := ParseAs(id, b)
	if err != nil {
		bad[id] = fmt.Errorf("%s: %w", path, err)
		return
	}
	good[id] = it
}

// ParseAs reads the item filed as <id>.md: Parse, then the frontmatter's
// id, when it has one, must be id. A file with no id takes its name's. A
// file holding another item's id is its own file's error, so it never
// stands in for that item (BUG-042).
func ParseAs(id string, b []byte) (Item, error) {
	it, err := Parse(b)
	if err != nil {
		return it, err
	}
	if it.ID == "" {
		it.ID = id
	}
	if it.ID != id {
		return it, fmt.Errorf("id %q is not the file's name, %s", it.ID, id)
	}
	return it, nil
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

// LoadRef reads every <ID>.md under dir as git ref holds it, through one
// `git cat-file --batch` so a repository of hundreds of items stays fast.
// A file that does not parse goes into Broken; the error is for git.
func LoadRef(root, ref, dir string) (map[string]Item, Broken, error) {
	cat := gitcat.New(root)
	defer cat.Close()
	return LoadCat(cat, ref, dir)
}

// LoadCat is LoadRef through a reader the caller holds, the engine's
// (T-062): the tree of dir at ref, then each item's blob, with no process
// of its own.
func LoadCat(cat *gitcat.Reader, ref, dir string) (map[string]Item, Broken, error) {
	dir = strings.Trim(dir, "/")
	tree := ref + ":" + dir
	entries, ok, err := cat.Tree(tree)
	if err != nil {
		return nil, nil, err
	}
	if !ok {
		// A ref that names nothing is an error; a base with no items
		// directory has no items, as git ls-tree says.
		_, found, err := cat.Info(ref + "^{commit}")
		if err != nil {
			return nil, nil, err
		}
		if !found {
			return nil, nil, fmt.Errorf("%s names no commit, so no items under %s", ref, dir)
		}
		return map[string]Item{}, Broken{}, nil
	}
	items, bad := map[string]Item{}, Broken{}
	for _, en := range entries {
		if !fileRe.MatchString(en.Name) {
			continue
		}
		p := dir + "/" + en.Name
		obj, ok, err := cat.Read(en.SHA)
		if err != nil {
			return nil, nil, err
		}
		if !ok {
			return nil, nil, fmt.Errorf("%s: %s missing", p, en.SHA)
		}
		add(items, bad, p, obj.Body)
	}
	return items, bad, nil
}

// Statuses are the four values an item's status takes (docs/process.md §1).
var Statuses = []string{"pending", "in-progress", "done", "parked"}

// Parse reads an item's frontmatter. A status outside Statuses, a missing
// one included, is the item's parse error (BUG-042).
func Parse(b []byte) (Item, error) {
	var it Item
	if _, err := Frontmatter(b, &it); err != nil {
		return it, err
	}
	if !slices.Contains(Statuses, it.Status) {
		return it, fmt.Errorf("status %q is not one of %s", it.Status, strings.Join(Statuses, ", "))
	}
	if it.Finding != "" && !FindingRe.MatchString(it.Finding) {
		return it, fmt.Errorf("finding %q is not of the form <date>/F-n, as 2026-12-01/F-3", it.Finding)
	}
	return it, nil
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
