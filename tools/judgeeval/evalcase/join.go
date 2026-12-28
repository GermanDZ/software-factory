package evalcase

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/steps"
)

// JoinSteps are the steps an arm may join, in the order one session does
// them (T-145).
var JoinSteps = []string{"plan", "build"}

// JoinedStep is the step a joined session runs as: the build, whose
// frontmatter, and so whose model, states and tools, it keeps.
const JoinedStep = "build"

// planEnds is the plan step's sentence that joining contradicts, and
// planGoesOn what stands in its place.
const (
	planEnds   = "Don't build: the next session does."
	planGoesOn = "Then go on to part 2 in this same session."
)

const joinPreamble = `This one session writes the plan of {{.ID}} and then builds it: part 1, then
part 2. Where a part speaks of another session doing the other, that session
is this one.

- Commit the plan alone, as ` + "`docs({{.ID}}): plan`" + `, before any other change.
- No questions judge runs between the parts. Answer each question the plan
  raises yourself, as "(agent's choice)" with its reason, and draft a proposed
  decision for each a later session would reopen; leave ` + "`## Owner questions`" + `
  at exactly ` + "`None.`" + `
- Don't push. The session is finished when the item reads built, not when the
  plan is committed.
`

// checkJoin is check for an arm that joins steps: joining is its one cause.
func (a Arm) checkJoin(allowed []string) error {
	var bad []string
	if !slices.Equal(a.Join, JoinSteps) {
		bad = append(bad, fmt.Sprintf("an arm joins exactly [%s], in that order, not [%s]", strings.Join(JoinSteps, ", "), strings.Join(a.Join, ", ")))
	}
	if a.Step != "" || a.Model != "" || a.Effort != "" || a.Replace != "" || a.Text != "" {
		bad = append(bad, "an arm that joins steps changes no step's model or text")
	}
	if len(bad) == 0 {
		for _, s := range a.Join {
			if !known(allowed, s) {
				bad = append(bad, fmt.Sprintf("an arm here cannot join %s: its steps are %s", s, strings.Join(allowed, ", ")))
			}
		}
	}
	if len(bad) == 0 {
		plan, err := steps.Get(a.Join[0])
		if err != nil {
			return err
		}
		build, err := steps.Get(a.Join[1])
		if err != nil {
			return err
		}
		if _, err := JoinBody(plan, build); err != nil {
			bad = append(bad, err.Error())
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("%s", strings.Join(bad, "; "))
	}
	return nil
}

// JoinBody is the body of the step that does plan and then build in one
// session, made of their two bodies as they are written, templates included:
// the plan's with its last sentence sending the session on, and its judgment,
// which the build's brief does not list, then the build's, unchanged.
func JoinBody(plan, build steps.Step) (string, error) {
	if n := strings.Count(plan.Body, planEnds); n != 1 {
		return "", fmt.Errorf("the steps cannot be joined: %q is %d times in steps/%s.md's current text, want once", planEnds, n, plan.Step)
	}
	var b strings.Builder
	b.WriteString(joinPreamble)
	b.WriteString("\n### Part 1: the plan\n\n")
	b.WriteString(strings.Replace(plan.Body, planEnds, planGoesOn, 1))
	b.WriteString("\n\nWhat a good plan looks like:\n\n")
	for _, j := range plan.Judgment {
		b.WriteString("- " + j + "\n")
	}
	b.WriteString("\n### Part 2: the build\n\n")
	b.WriteString(build.Body)
	return b.String(), nil
}

// PrepareJoin builds a joined arm's factory, as PrepareText does a text
// arm's: its build step is JoinBody of the module's own two steps under the
// build's frontmatter.
func PrepareJoin(env []string, a Arm, module, baseline, dir string) (bin, plugin string, err error) {
	return buildEdited(env, module, baseline, dir, func(src string) error {
		plan, _, err := readStep(src, a.Join[0])
		if err != nil {
			return err
		}
		build, head, err := readStep(src, a.Join[1])
		if err != nil {
			return err
		}
		body, err := JoinBody(plan, build)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(src, "steps", JoinedStep+".md"), []byte(head+"\n"+body+"\n"), 0o644)
	})
}

// readStep reads a step of the module copied at src, and its frontmatter as
// it is written, fences included.
func readStep(src, name string) (st steps.Step, head string, err error) {
	b, err := os.ReadFile(filepath.Join(src, "steps", name+".md"))
	if err != nil {
		return st, "", err
	}
	body, err := items.Frontmatter(b, &st)
	if err != nil {
		return st, "", fmt.Errorf("steps/%s.md: %v", name, err)
	}
	st.Body = strings.TrimSpace(string(body))
	return st, string(bytes.TrimSuffix(b, body)), nil
}

// JoinConfig writes factory-joined.yml beside config, the adapter a joined
// session runs under: config with what the two sessions had together, so the
// arm does not also measure less reading and half the allowance. The build
// reads first the plan's entries and then its own (a read_first that is a
// list serves every step already), and the session's cost cap and time limit
// are doubled, no cap and no limit staying so.
func JoinConfig(config string) (string, error) {
	b, err := os.ReadFile(config)
	if err != nil {
		return "", err
	}
	a, err := adapter.Parse(b, config)
	if err != nil {
		return "", err
	}
	raw := map[string]any{}
	if err := yaml.Unmarshal(b, &raw); err != nil {
		return "", fmt.Errorf("%s: %v", config, err)
	}
	if first, ok := raw["read_first"].(map[string]any); ok {
		var both []string
		for _, s := range JoinSteps {
			for _, e := range a.ReadFirst[s] {
				if !slices.Contains(both, e) {
					both = append(both, e)
				}
			}
		}
		first[JoinedStep] = both
	}
	session, _ := raw["session"].(map[string]any)
	if session == nil {
		session = map[string]any{}
	}
	if c := a.Session.MaxBudgetUSD; c > 0 {
		session["max_budget_usd"] = 2 * c
	}
	if l := a.Session.Limit(); l > 0 {
		session["timeout"] = (2 * l).String()
	}
	raw["session"] = session
	if b, err = yaml.Marshal(raw); err != nil {
		return "", err
	}
	p := filepath.Join(filepath.Dir(config), "factory-joined.yml")
	return p, os.WriteFile(p, b, 0o644)
}
