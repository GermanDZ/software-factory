package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/GermanDZ/software-factory/tools/judgeeval/evalcase"
)

// armStep is the step each subject's arms must overlay.
var armStep = map[string]string{"tests": "judge-tests", evalcase.BuildSubject: "build"}

// pickArms resolves -arms against the arms under evals; anything wrong is
// the usage error, before any case is read (AC-3).
func pickArms(evals, judge, names string) ([]evalcase.Arm, error) {
	if strings.TrimSpace(names) == "" {
		return nil, nil
	}
	step, ok := armStep[judge]
	if !ok {
		return nil, fmt.Errorf("arms run with J=tests or J=build only, not J=%s\n%s", judge, usage)
	}
	all, problems := evalcase.LoadArms(evals)
	if len(problems) > 0 {
		return nil, fmt.Errorf("%s\n%s", strings.Join(problems, "\n"), usage)
	}
	byName := map[string]evalcase.Arm{}
	for _, a := range all {
		byName[a.Name] = a
	}
	var out []evalcase.Arm
	seen := map[string]bool{}
	for _, n := range strings.Split(names, ",") {
		n = strings.TrimSpace(n)
		a, ok := byName[n]
		switch {
		case n == "baseline":
			return nil, fmt.Errorf("baseline is the current step, not an arm\n%s", usage)
		case !ok:
			return nil, fmt.Errorf("no arm %q under %s\n%s", n, filepath.Join(evals, evalcase.ArmsDir), usage)
		case a.Step != step:
			return nil, fmt.Errorf("arm %s overlays %s, and J=%s runs %s\n%s", n, a.Step, judge, step, usage)
		case seen[n]:
			return nil, fmt.Errorf("arm %q named twice\n%s", n, usage)
		}
		seen[n] = true
		out = append(out, a)
	}
	return out, nil
}

func lastLines(s string, n int) string {
	l := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(l) > n {
		l = l[len(l)-n:]
	}
	return strings.Join(l, "\n")
}

