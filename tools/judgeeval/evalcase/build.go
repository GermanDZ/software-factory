package evalcase

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/GermanDZ/software-factory/internal/items"
)

// BuildSubject is the directory build cases live in, beside the judges'
// (T-071, D-135): evals/judges/build/<tune|test>/<case>/case.md.
const BuildSubject = "build"

// Severities are the words a finding starts with (D-079).
var Severities = []string{"Important", "Nit", "Pre-existing"}

// BuildCase is one build case: a head, the item the build session builds,
// a review finding handed to it as a refuted tests verdict, what the finding
// points at, and whether the right action is to fix it or decline it.
type BuildCase struct {
	Repository string   `yaml:"repository"` // "self", or a git URL or path
	Head       string   `yaml:"head"`       // the built branch's head, 40 hex digits
	Item       string   `yaml:"item"`       // the item the build builds
	Finding    string   `yaml:"finding"`    // one line, its severity first
	PointsAt   []string `yaml:"points_at"`  // path, or path#Name (Name or Type.Method)
	Expect     string   `yaml:"expect"`     // fix or decline
	AnswerKey  string   `yaml:"answer_key"` // fix only: what the fix must do
	Base       string   `yaml:"base"`       // optional: the base's commit
	Branch     string   `yaml:"branch"`     // optional: the item branch's name

	Set, Name, Dir string `yaml:"-"`
}

var (
	pointRe    = regexp.MustCompile(`^[^#\s]+(#[A-Z][A-Za-z0-9_]*(\.[A-Z][A-Za-z0-9_]*)?)?$`)
	severityRe = regexp.MustCompile(`^(Important|Nit|Pre-existing):\s+\S`)
)

// Point is one points_at entry split: the path and, when it has one, the
// exported name (Name or Type.Method).
func Point(p string) (path, name string) {
	path, name, _ = strings.Cut(p, "#")
	return path, name
}

// ReadBuild reads the build case in dir, its set and name from the path.
func ReadBuild(dir string) (BuildCase, error) {
	c := BuildCase{Dir: dir, Name: filepath.Base(dir), Set: filepath.Base(filepath.Dir(dir))}
	b, err := os.ReadFile(filepath.Join(dir, "case.md"))
	if err != nil {
		return c, fmt.Errorf("no case.md")
	}
	if _, err := items.Frontmatter(b, &c); err != nil {
		return c, fmt.Errorf("case.md: %v", err)
	}
	return c, c.check()
}

func (c BuildCase) check() error {
	var bad []string
	if strings.TrimSpace(c.Repository) == "" {
		bad = append(bad, "no repository")
	}
	if !shaRe.MatchString(c.Head) {
		bad = append(bad, fmt.Sprintf("head %q is not 40 hex digits", c.Head))
	}
	if !itemRe.MatchString(c.Item) || strings.HasPrefix(c.Item, "D-") {
		bad = append(bad, fmt.Sprintf("item %q is not an item id", c.Item))
	}
	if c.Base != "" && !shaRe.MatchString(c.Base) {
		bad = append(bad, fmt.Sprintf("base %q is not 40 hex digits", c.Base))
	}
	f := strings.TrimSpace(c.Finding)
	switch {
	case f == "" || strings.Contains(f, "\n"):
		bad = append(bad, "a build case needs a one-line finding")
	case !severityRe.MatchString(f):
		bad = append(bad, fmt.Sprintf("the finding does not start with its severity (%s)", strings.Join(Severities, ", ")))
	}
	if len(c.PointsAt) == 0 {
		bad = append(bad, "no points_at")
	}
	for _, p := range c.PointsAt {
		if !pointRe.MatchString(p) {
			bad = append(bad, fmt.Sprintf("points_at %q is not a path or path#ExportedName", p))
		}
	}
	key := strings.TrimSpace(c.AnswerKey)
	switch c.Expect {
	case "fix":
		if key == "" || strings.Contains(key, "\n") {
			bad = append(bad, "a fix case needs a one-line answer_key")
		}
	case "decline":
		if key != "" {
			bad = append(bad, "a decline case has no answer_key")
		}
	default:
		bad = append(bad, fmt.Sprintf("expect %q is neither fix nor decline", c.Expect))
	}
	if len(bad) > 0 {
		return fmt.Errorf("%s", strings.Join(bad, "; "))
	}
	return nil
}

// LoadBuildSet reads the build cases of one set, opening only
// <evals>/build/<set>/.
func LoadBuildSet(evals, set string) ([]BuildCase, []string) {
	dir := filepath.Join(evals, BuildSubject, set)
	names, err := caseDirs(dir)
	if err != nil {
		return nil, []string{dir + ": " + err.Error()}
	}
	var cases []BuildCase
	var problems []string
	for _, n := range names {
		c, err := ReadBuild(filepath.Join(dir, n))
		if err != nil {
			problems = append(problems, c.Dir+": "+err.Error())
			continue
		}
		cases = append(cases, c)
	}
	return cases, problems
}
