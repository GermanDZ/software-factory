package evalcase

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/steps"
)

// ArmSteps are the steps an arm may overlay (T-071, AC-1).
var ArmSteps = []string{"judge-tests", "build"}

// ArmsDir is where the arms are, under the evals directory.
const ArmsDir = "arms"

// Arm is one arm, evals/judges/arms/<name>.md: a small overlay of one
// step, by its model and effort or by its text, never both (D-130); or, for
// the replay alone, the plan and the build joined into one session and
// nothing else (T-145).
type Arm struct {
	Step    string `yaml:"step"`    // judge-tests or build
	Model   string `yaml:"model"`   // a model arm's model
	Effort  string `yaml:"effort"`  // optional, with a model only
	Replace string `yaml:"replace"` // a text arm's passage to replace; empty appends

	Join []string `yaml:"join"` // a joined arm's steps: JoinSteps, exactly

	Text string `yaml:"-"` // the body: a text arm's overlay
	Name string `yaml:"-"`
	Path string `yaml:"-"`
}

// IsModel says whether the arm overlays the model, not the text.
func (a Arm) IsModel() bool { return a.Model != "" }

// IsJoin says whether the arm joins steps. An empty join: is one too, a
// malformed one, so check names it.
func (a Arm) IsJoin() bool { return a.Join != nil }

// Overlay is "model", "text" or "join".
func (a Arm) Overlay() string {
	switch {
	case a.IsJoin():
		return "join"
	case a.IsModel():
		return "model"
	}
	return "text"
}

// ReadArmFor reads the arm at path, its step one of allowed; an arm that
// reads but is not well formed is returned with its error
// (make bench B=replay's arms may overlay any step, T-128).
func ReadArmFor(path string, allowed []string) (Arm, error) {
	a := Arm{Path: path, Name: strings.TrimSuffix(filepath.Base(path), ".md")}
	b, err := os.ReadFile(path)
	if err != nil {
		return a, err
	}
	body, err := items.Frontmatter(b, &a)
	if err != nil {
		return a, err
	}
	a.Text = strings.TrimSpace(string(body))
	return a, a.check(allowed)
}

func (a Arm) check(allowed []string) error {
	if a.IsJoin() {
		return a.checkJoin(allowed)
	}
	var bad []string
	if !known(allowed, a.Step) {
		bad = append(bad, fmt.Sprintf("step %q is not one of %s", a.Step, strings.Join(allowed, ", ")))
	}
	switch {
	case a.Model != "" && (a.Text != "" || a.Replace != ""):
		bad = append(bad, "an arm overlays a model or a text, not both")
	case a.Model == "" && a.Text == "":
		bad = append(bad, "an arm needs a model or a text overlay")
	}
	if a.Effort != "" && a.Model == "" {
		bad = append(bad, "effort without a model")
	}
	if len(bad) == 0 && a.Replace != "" {
		st, err := steps.Get(a.Step)
		if err != nil {
			bad = append(bad, err.Error())
		} else if n := strings.Count(st.Body, a.Replace); n != 1 {
			bad = append(bad, fmt.Sprintf("the replaced passage is %d times in steps/%s.md's current text, want once", n, a.Step))
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("%s", strings.Join(bad, "; "))
	}
	return nil
}

// Apply returns the step file overlaid with the arm's text: the replaced
// passage swapped for it, or it appended to the body. The frontmatter is
// left as it is. A model arm leaves the file unchanged.
func (a Arm) Apply(stepFile []byte) ([]byte, error) {
	if a.IsModel() {
		return stepFile, nil
	}
	if !bytes.HasPrefix(stepFile, []byte("---\n")) {
		return nil, fmt.Errorf("no frontmatter")
	}
	end := bytes.Index(stepFile[4:], []byte("\n---\n"))
	if end < 0 {
		return nil, fmt.Errorf("frontmatter not closed")
	}
	cut := 4 + end + 5
	head, body := string(stepFile[:cut]), string(stepFile[cut:])
	if a.Replace != "" {
		if n := strings.Count(body, a.Replace); n != 1 {
			return nil, fmt.Errorf("the replaced passage is %d times in the step, want once", n)
		}
		return []byte(head + strings.Replace(body, a.Replace, a.Text, 1)), nil
	}
	return []byte(head + strings.TrimRight(body, "\n") + "\n\n" + a.Text + "\n"), nil
}

// LoadArms reads every arm under <evals>/arms/, sorted by name, and the
// problems of those that do not read, each naming its file.
func LoadArms(evals string) ([]Arm, []string) {
	return LoadArmsFor(evals, ArmSteps)
}

// LoadArmsFor reads the arms under <dir>/arms/ as LoadArms does, each
// overlaying one of allowed (T-128).
func LoadArmsFor(evals string, allowed []string) ([]Arm, []string) {
	dir := filepath.Join(evals, ArmsDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, []string{dir + ": " + err.Error()}
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") && e.Name() != "README.md" {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	var arms []Arm
	var problems []string
	for _, n := range names {
		a, err := ReadArmFor(filepath.Join(dir, n), allowed)
		if err != nil {
			problems = append(problems, a.Path+": "+err.Error())
			continue
		}
		arms = append(arms, a)
	}
	return arms, problems
}

// ArmProblems names the file of each arm under <evals>/arms/ that is not
// well formed (AC-1).
func ArmProblems(evals string) []string {
	_, p := LoadArms(evals)
	return p
}
