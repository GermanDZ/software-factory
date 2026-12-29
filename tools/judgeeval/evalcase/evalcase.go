// Package evalcase reads the eval cases a judge is measured against
// (T-056, D-114): one directory per case,
// <evals>/<judge>/<tune|test>/<case>/case.md. It is part of this
// repository's tools, not of the engine; nothing in the engine reads it.
//
// Beside the judges' cases it reads the build's (BuildCase, build.go) and the
// arms (Arm, arm.go): overlays of one step's model or text, or, for the replay
// alone, plan and build joined into one session (join.go). It also makes what
// an arm's cases run with, the factory and the adapter (prepare.go), which
// judge-eval and make bench B=replay share.
package evalcase

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/items"
)

// Sets are the two sets a judge's cases are kept in.
var Sets = []string{"tune", "test"}

// Case is one eval case: the frontmatter of its case.md, and where it sits.
type Case struct {
	Repository string `yaml:"repository"` // "self", or a git URL or path
	Commit     string `yaml:"commit"`     // the commit to judge, 40 hex digits
	Item       string `yaml:"item"`       // the item, or a decision D-NNN
	Kind       string `yaml:"kind"`       // incident or control
	AnswerKey  string `yaml:"answer_key"` // the defect, one sentence; incidents only
	Base       string `yaml:"base"`       // optional: the base's commit
	Branch     string `yaml:"branch"`     // optional: the item branch's name

	Judge, Set, Name, Dir string `yaml:"-"`
}

var (
	shaRe  = regexp.MustCompile(`^[0-9a-f]{40}$`)
	itemRe = regexp.MustCompile(`^[A-Z]+-[0-9]+$`)
)

// IsDecision says whether the case judges a decision, not an item.
func (c Case) IsDecision() bool { return strings.HasPrefix(c.Item, "D-") }

// Read reads the case in dir, its judge, set and name taken from the path.
// A case that reads but is not well formed is returned with its error.
func Read(dir string) (Case, error) {
	c := Case{Dir: dir, Name: filepath.Base(dir)}
	c.Set = filepath.Base(filepath.Dir(dir))
	c.Judge = filepath.Base(filepath.Dir(filepath.Dir(dir)))
	b, err := os.ReadFile(filepath.Join(dir, "case.md"))
	if err != nil {
		return c, fmt.Errorf("no case.md")
	}
	if _, err := items.Frontmatter(b, &c); err != nil {
		return c, fmt.Errorf("case.md: %v", err)
	}
	return c, c.check()
}

func (c Case) check() error {
	var bad []string
	if strings.TrimSpace(c.Repository) == "" {
		bad = append(bad, "no repository")
	}
	if !shaRe.MatchString(c.Commit) {
		bad = append(bad, fmt.Sprintf("commit %q is not 40 hex digits", c.Commit))
	}
	if !itemRe.MatchString(c.Item) {
		bad = append(bad, fmt.Sprintf("item %q is not an item id", c.Item))
	}
	if c.Base != "" && !shaRe.MatchString(c.Base) {
		bad = append(bad, fmt.Sprintf("base %q is not 40 hex digits", c.Base))
	}
	key := strings.TrimSpace(c.AnswerKey)
	switch c.Kind {
	case "incident":
		if key == "" || strings.Contains(key, "\n") {
			bad = append(bad, "an incident needs a one-line answer_key")
		}
	case "control":
		if key != "" {
			bad = append(bad, "a control has no answer_key")
		}
	default:
		bad = append(bad, fmt.Sprintf("kind %q is neither incident nor control", c.Kind))
	}
	if len(bad) > 0 {
		return fmt.Errorf("%s", strings.Join(bad, "; "))
	}
	return nil
}

// caseDirs are the directories directly under dir, sorted; files (a README)
// and dot-directories are skipped.
func caseDirs(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out, nil
}

// LoadSet reads the cases of one judge's set, opening only
// <evals>/<judge>/<set>/ (AC-3): the other set is never listed. A case that
// does not read is a problem, naming its directory.
func LoadSet(evals, judge, set string) ([]Case, []string) {
	dir := filepath.Join(evals, judge, set)
	names, err := caseDirs(dir)
	if err != nil {
		return nil, []string{dir + ": " + err.Error()}
	}
	var cases []Case
	var problems []string
	for _, n := range names {
		c, err := Read(filepath.Join(dir, n))
		if err != nil {
			problems = append(problems, c.Dir+": "+err.Error())
			continue
		}
		cases = append(cases, c)
	}
	return cases, problems
}

func known(list []string, s string) bool {
	for _, k := range list {
		if k == s {
			return true
		}
	}
	return false
}

// Problems walks every judge and set under evals, and the build cases
// under evals/build/ by BuildCase's rules (T-071), and returns what is wrong,
// each naming its directory: a judge that is not one of the four, a set
// that is neither tune nor test, a case that does not read, and a case name
// in both sets of a judge. A missing evals directory has no problems.
func Problems(evals string) []string {
	judges, err := caseDirs(evals)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return []string{evals + ": " + err.Error()}
	}
	var out []string
	for _, j := range judges {
		jdir := filepath.Join(evals, j)
		if j == ArmsDir {
			// The arms are files, checked by ArmProblems (T-071).
			continue
		}
		if !known(adapter.KnownJudges, j) && j != BuildSubject {
			out = append(out, fmt.Sprintf("%s: judge %q is not one of %s, nor %s", jdir, j, strings.Join(adapter.KnownJudges, ", "), BuildSubject))
			continue
		}
		sets, err := caseDirs(jdir)
		if err != nil {
			out = append(out, jdir+": "+err.Error())
			continue
		}
		seen := map[string]string{}
		for _, s := range sets {
			if !known(Sets, s) {
				out = append(out, fmt.Sprintf("%s: set %q is neither tune nor test", filepath.Join(jdir, s), s))
				continue
			}
			var problems []string
			if j == BuildSubject {
				_, problems = LoadBuildSet(evals, s)
			} else {
				_, problems = LoadSet(evals, j, s)
			}
			out = append(out, problems...)
			names, _ := caseDirs(filepath.Join(jdir, s))
			for _, n := range names {
				if other, ok := seen[n]; ok {
					out = append(out, fmt.Sprintf("%s: the case %s is in both %s and %s", filepath.Join(jdir, s, n), n, other, s))
				}
				seen[n] = s
			}
		}
	}
	return out
}
