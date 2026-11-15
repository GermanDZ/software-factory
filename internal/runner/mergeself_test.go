package runner

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/steps"
)

// argvClaude writes its arguments, one per line, to $ARGV and prints a
// result.
const argvClaude = "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$ARGV\"\ncat > /dev/null\necho '{\"session_id\":\"\",\"total_cost_usd\":0,\"num_turns\":1,\"is_error\":false,\"result\":\"ok\"}'\n"

// mergeArgv runs one session under merge with the adapter's allowed tools
// and the operator's --allow-cmd, and returns the fake claude's argv.
func mergeArgv(t *testing.T, merge string, allowed, allowCmd []string) []string {
	t.Helper()
	root := t.TempDir()
	fake, argv := filepath.Join(root, "claude"), filepath.Join(root, "argv")
	if err := os.WriteFile(fake, []byte(argvClaude), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ARGV", argv)
	a := &adapter.Adapter{Merge: merge, Forge: "github"}
	a.Defaults()
	a.Session.AllowedTools = allowed
	r := &Runner{Root: root, Claude: fake, AllowCommands: allowCmd}
	st, err := steps.Get("ship")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.claude(a, root, st, "prompt", "", "T-1"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(argv)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

// flagValues are the values passed after each flag in argv.
func flagValues(argv []string, flag string) []string {
	var out []string
	for i := 0; i+1 < len(argv); i++ {
		if argv[i] == flag {
			out = append(out, argv[i+1])
		}
	}
	return out
}

func TestMergeSelfPermissions(t *testing.T) {
	t.Run("T-035 AC-2: under merge self an adapter rule Bash(gh pr merge:*) is passed with --allow-cmd gh, and nothing denies it", func(t *testing.T) {
		argv := mergeArgv(t, "self", []string{"Bash(gh pr merge:*)", "Bash(git:*)"}, []string{"gh"})
		if got := flagValues(argv, "--allowedTools"); !slices.Contains(got, "Bash(gh pr merge:*)") {
			t.Errorf("--allowedTools %v, want Bash(gh pr merge:*)", got)
		}
		if got := flagValues(argv, "--disallowedTools"); len(got) != 0 {
			t.Errorf("--disallowedTools %v under merge self", got)
		}
		argv = mergeArgv(t, "self", []string{"Bash(gh pr merge:*)"}, nil)
		if got := flagValues(argv, "--allowedTools"); slices.Contains(got, "Bash(gh pr merge:*)") {
			t.Errorf("without --allow-cmd gh the repository allowed gh pr merge: %v", got)
		}
	})

	t.Run("T-035 AC-8: under merge owner gh pr merge is always denied, Bash(gh:*) and --allow-cmd gh included", func(t *testing.T) {
		argv := mergeArgv(t, "owner", []string{"Bash(gh:*)", "Bash(gh pr merge:*)"}, []string{"gh"})
		if got := flagValues(argv, "--disallowedTools"); !slices.Contains(got, "Bash(gh pr merge:*)") {
			t.Errorf("--disallowedTools %v, want Bash(gh pr merge:*)\n%v", got, argv)
		}
		if got := flagValues(argv, "--allowedTools"); slices.Contains(got, "Bash(gh pr merge:*)") {
			t.Errorf("merge owner passes --allowedTools Bash(gh pr merge:*): %v", got)
		}
	})

	t.Run("T-035 AC-2: a rule naming a subcommand is checked by its first word", func(t *testing.T) {
		kept, dropped, _ := checkSession(adapter.Session{PermissionMode: "auto", AllowedTools: []string{"Bash(gh pr merge:*)", "Bash(sh -c:*)", "Bash(gh  pr:*)", "Bash(go test:*)"}}, []string{"gh"})
		if !slices.Equal(kept, []string{"Bash(gh pr merge:*)", "Bash(go test:*)"}) || !slices.Equal(dropped, []string{"Bash(sh -c:*)", "Bash(gh  pr:*)"}) {
			t.Errorf("kept %v, dropped %v", kept, dropped)
		}
	})
}
