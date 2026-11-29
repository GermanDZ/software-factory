package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/environ"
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

// prepareText builds a text arm's factory: a copy of the module at
// <dir>/src with the arm's step overlaid and the skills regenerated from it,
// built to <dir>/bin/factory stamped with the baseline's version (D-131).
// It returns the binary and the plugin directory its sessions load.
func prepareText(env []string, a evalcase.Arm, module, baseline, dir string) (bin, plugin string, err error) {
	src := filepath.Join(dir, "src")
	ls, err := gitOut(module, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	if err != nil {
		return "", "", err
	}
	for _, f := range strings.Split(ls, "\x00") {
		if f == "" {
			continue
		}
		from := filepath.Join(module, filepath.FromSlash(f))
		fi, err := os.Lstat(from)
		if err != nil || !fi.Mode().IsRegular() {
			continue // deleted in the work tree, or a link
		}
		b, err := os.ReadFile(from)
		if err != nil {
			return "", "", err
		}
		to := filepath.Join(src, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return "", "", err
		}
		if err := os.WriteFile(to, b, fi.Mode().Perm()); err != nil {
			return "", "", err
		}
	}
	stepFile := filepath.Join(src, "steps", a.Step+".md")
	b, err := os.ReadFile(stepFile)
	if err != nil {
		return "", "", err
	}
	if b, err = a.Apply(b); err != nil {
		return "", "", err
	}
	if err := os.WriteFile(stepFile, b, 0o644); err != nil {
		return "", "", err
	}
	ver, err := environ.Command(env, baseline, "version").Output()
	if err != nil {
		return "", "", fmt.Errorf("%s version: %v", baseline, err)
	}
	bin = filepath.Join(dir, "bin", "factory")
	for _, args := range [][]string{
		{"test", "-count=1", "-run", "TestSkillsInSync", "./steps", "-update"},
		{"build", "-ldflags", "-X main.version=" + strings.TrimSpace(string(ver)), "-o", bin, "./cmd/factory"},
	} {
		cmd := environ.Command(env, "go", args...)
		cmd.Dir = src
		if out, err := cmd.CombinedOutput(); err != nil {
			return "", "", fmt.Errorf("go %s: %v\n%s", strings.Join(args, " "), err, lastLines(string(out), 10))
		}
	}
	return bin, src, nil
}

func lastLines(s string, n int) string {
	l := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(l) > n {
		l = l[len(l)-n:]
	}
	return strings.Join(l, "\n")
}

// writeConfig writes <dir>/factory.yml: the clone's base adapter, with the
// arm's model for its step when it is a model arm, and forge: none when
// noForge (a build case, whose after tool would reach a forge). It returns
// the path, or "" when nothing differs from the base's adapter.
func writeConfig(repo, dir string, a *evalcase.Arm, noForge bool) (string, error) {
	if (a == nil || !a.IsModel()) && !noForge {
		return "", nil
	}
	raw := map[string]any{}
	if b, err := gitOut(repo, "show", "origin/main:"+adapter.DefaultPath); err == nil {
		if err := yaml.Unmarshal([]byte(b), &raw); err != nil {
			return "", fmt.Errorf("the base's adapter: %v", err)
		}
	}
	if raw == nil {
		raw = map[string]any{}
	}
	if noForge {
		raw["forge"] = "none"
	}
	if a != nil && a.IsModel() {
		models, _ := raw["models"].(map[string]any)
		if models == nil {
			models = map[string]any{}
		}
		o := map[string]any{"model": a.Model}
		if a.Effort != "" {
			o["effort"] = a.Effort
		}
		models[a.Step] = o
		raw["models"] = models
	}
	b, err := yaml.Marshal(raw)
	if err != nil {
		return "", err
	}
	p := filepath.Join(dir, "factory.yml")
	return p, os.WriteFile(p, b, 0o644)
}
