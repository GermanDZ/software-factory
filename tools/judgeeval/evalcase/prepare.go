package evalcase

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/environ"
)

// PrepareText builds a text arm's factory: the module's copy with the arm's
// step overlaid (buildEdited). Both make judge-eval and make bench B=replay
// call it (T-071, T-128).
func PrepareText(env []string, a Arm, module, baseline, dir string) (bin, plugin string, err error) {
	return buildEdited(env, module, baseline, dir, func(src string) error {
		stepFile := filepath.Join(src, "steps", a.Step+".md")
		b, err := os.ReadFile(stepFile)
		if err != nil {
			return err
		}
		if b, err = a.Apply(b); err != nil {
			return err
		}
		return os.WriteFile(stepFile, b, 0o644)
	})
}

// buildEdited builds an arm's factory: a copy of the module at <dir>/src,
// edited by edit and its skills regenerated, built to <dir>/bin/factory
// stamped with the baseline's version (D-131). It returns the binary and the
// plugin directory its sessions load.
func buildEdited(env []string, module, baseline, dir string, edit func(src string) error) (bin, plugin string, err error) {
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
	if err := edit(src); err != nil {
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
			return "", "", fmt.Errorf("go %s: %v\n%s", strings.Join(args, " "), err, tail(string(out), 10))
		}
	}
	return bin, src, nil
}

// WriteConfig writes <dir>/factory.yml: the clone's base adapter, with the
// arm's model for its step when it is a model arm, and each key of set
// (forge: none for a case whose after tools would reach a forge, which
// takes gate_owner_exit out: adapter.Parse refuses the two together). It
// returns the path, or "" when nothing differs from the base's adapter.
func WriteConfig(repo, dir string, a *Arm, set map[string]any) (string, error) {
	if (a == nil || !a.IsModel()) && len(set) == 0 {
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
	for k, v := range set {
		raw[k] = v
	}
	if raw["forge"] == "none" {
		delete(raw, "gate_owner_exit")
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

func gitOut(dir string, args ...string) (string, error) {
	if dir != "" {
		args = append([]string{"-C", dir}, args...)
	}
	cmd := exec.Command("git", args...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	b, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return string(b), nil
}

func tail(s string, n int) string {
	l := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(l) > n {
		l = l[len(l)-n:]
	}
	return strings.Join(l, "\n")
}
