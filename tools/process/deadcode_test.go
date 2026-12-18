package process

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// T-135: make lint runs deadcode, pinned in go.mod as staticcheck is (D-210),
// so an exported function no main package and no test reaches fails the gate.

func TestLintDeadcode(t *testing.T) {
	t.Parallel()

	t.Run("T-135 AC-1: make lint fails, naming the function and its file, on a tree with an exported function nothing reaches, and passes on this tree", func(t *testing.T) {
		t.Parallel()
		env := offlineGo()
		// A cold module cache is filled once, online, with every module
		// go.mod requires (deadcode also builds golang.org/x/telemetry);
		// every run below is offline, so an unpinned tool fails instead of
		// fetching.
		dl := exec.Command("go", "mod", "download")
		dl.Dir = root
		if out, err := dl.CombinedOutput(); err != nil {
			t.Fatalf("go mod download: %v\n%s", err, out)
		}

		t.Run("this tree", func(t *testing.T) {
			t.Parallel()
			if out, err := runIn(checkoutCopy(t), env, "make", "lint"); err != nil {
				t.Fatalf("make lint on this tree: %v\n%s", err, out)
			}
		})

		t.Run("an exported function nothing reaches", func(t *testing.T) {
			t.Parallel()
			dir := checkoutCopy(t)
			src := "package items\n\n// T135Dead is called by nothing.\nfunc T135Dead() int { return 1 }\n"
			if err := os.WriteFile(filepath.Join(dir, "internal/items/t135_dead.go"), []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			// staticcheck does not report an exported function, so a
			// failure below is the dead-code check's.
			if out, err := runIn(dir, env, "go", "tool", "staticcheck", "./internal/items"); err != nil {
				t.Fatalf("staticcheck reports the exported function, so it proves nothing about the dead-code check: %v\n%s", err, out)
			}
			out, err := runIn(dir, env, "make", "lint")
			if err == nil {
				t.Fatalf("make lint passed on a tree with an exported function nothing reaches:\n%s", out)
			}
			if !regexp.MustCompile(`internal/items/t135_dead\.go:\d+:\d+: unreachable func: T135Dead`).MatchString(out) {
				t.Errorf("make lint failed without naming T135Dead and its file:\n%s", out)
			}
		})

		t.Run("a function only a test calls is reached", func(t *testing.T) {
			t.Parallel()
			dir := checkoutCopy(t)
			src := "package items\n\n// T135TestOnly is called by a test alone.\nfunc T135TestOnly() int { return 1 }\n"
			test := "package items\n\nimport \"testing\"\n\nfunc TestT135TestOnly(t *testing.T) { _ = T135TestOnly() }\n"
			if err := os.WriteFile(filepath.Join(dir, "internal/items/t135_testonly.go"), []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "internal/items/t135_testonly_test.go"), []byte(test), 0o644); err != nil {
				t.Fatal(err)
			}
			if out, err := runIn(dir, env, "make", "lint"); err != nil {
				t.Fatalf("make lint fails on a function a test reaches: %v\n%s", err, out)
			}
		})
	})

	t.Run("T-135 AC-2: go.mod pins the dead-code tool and make lint runs it from that pin, never by a version on the command line", func(t *testing.T) {
		t.Parallel()
		mod, err := os.ReadFile(filepath.Join(root, "go.mod"))
		if err != nil {
			t.Fatal(err)
		}
		if !goModTool(mod, "golang.org/x/tools/cmd/deadcode") {
			t.Errorf("go.mod names no tool golang.org/x/tools/cmd/deadcode:\n%s", mod)
		}
		if !regexp.MustCompile(`(?m)^\s*(require\s+)?golang\.org/x/tools v\d+\.\d+\.\d+\b`).Match(mod) {
			t.Errorf("go.mod requires golang.org/x/tools at no version:\n%s", mod)
		}

		lint := makeDryEnv(t, nil, "lint")
		var runs []string
		for _, line := range strings.Split(lint, "\n") {
			if strings.Contains(line, "deadcode") {
				runs = append(runs, line)
			}
		}
		if len(runs) == 0 {
			t.Fatalf("make lint runs no deadcode:\n%s", lint)
		}
		for _, line := range runs {
			if !regexp.MustCompile(`\bgo tool deadcode\b`).MatchString(line) {
				t.Errorf("make lint runs deadcode other than through go tool, from go.mod's pin: %q", line)
			}
			if strings.Contains(line, "@") || strings.Contains(line, "go run") || strings.Contains(line, "go install") {
				t.Errorf("make lint names deadcode's version on the command line: %q", line)
			}
			if !strings.Contains(line, "-test") {
				t.Errorf("make lint's deadcode reads no test as a root (-test): %q", line)
			}
		}
	})
}
