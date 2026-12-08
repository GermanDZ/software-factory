package statustest

import (
	"bytes"
	"encoding/json"
	"errors"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The read-only commands end to end (T-002): the binary the package's
// TestMain builds, run with --repo, --config and --offline from outside the
// fixture, asserting on stdout, stderr and the exit status. The helpers
// here are prefixed cli*; clone, item, sh and write are main_test.go's and
// factorytest's.

// cliAdapter is the adapter --config names. It differs from the one clone
// commits in skip_plan_kinds and in judges, which leaves out spec, so a
// feature's next step reads sf-build only when --config is the adapter read
// (the committed one sends it to sf-judge-spec).
const cliAdapter = "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\norder: [priority, id]\nforge: none\nskip_plan_kinds: [feature]\njudges: [questions, tests]\n"

// cliClaim is the branch that claims T-1 in cliRepo.
const cliClaim = "feat/T-1-claimed"

// cliRepo is a clone with a bare origin holding T-1, claimed by the pushed
// branch cliClaim, and T-2, ready, plus any further items given; and an
// adapter outside it for --config.
func cliRepo(t *testing.T, more map[string]string) (dir, cfg string) {
	t.Helper()
	files := map[string]string{
		"docs/work-items/T-1.md": item("T-1", "pending"),
		"docs/work-items/T-2.md": item("T-2", "pending"),
	}
	for p, body := range more {
		files[p] = body
	}
	dir = clone(t, files)
	sh(t, dir, "git", "switch", "-q", "-c", cliClaim)
	write(t, dir, "docs/work-items/T-1.md", item("T-1", "in-progress"))
	sh(t, dir, "git", "commit", "-qam", "claim T-1")
	sh(t, dir, "git", "push", "-q", "-u", "origin", cliClaim)
	sh(t, dir, "git", "switch", "-q", "main")
	tmp := t.TempDir()
	write(t, tmp, "factory.yml", cliAdapter)
	return dir, filepath.Join(tmp, "factory.yml")
}

// cliRun runs the binary from a directory outside dir, so only --repo
// points at it, and returns stdout, stderr and the exit status.
func cliRun(t *testing.T, dir, cfg string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	cmd := exec.Command(bin, append([]string{"--repo", dir, "--config", cfg, "--offline"}, args...)...)
	cmd.Dir = t.TempDir()
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exit):
		code = exit.ExitCode()
	default:
		t.Fatalf("factory %v: %v", args, err)
	}
	return out.String(), errb.String(), code
}

// cliOK is cliRun for a command that must succeed and print nothing on
// stderr; it returns stdout.
func cliOK(t *testing.T, dir, cfg string, args ...string) string {
	t.Helper()
	out, errs, code := cliRun(t, dir, cfg, args...)
	if code != 0 || errs != "" {
		t.Fatalf("factory %v: exit %d, stderr %q", args, code, errs)
	}
	return out
}

// cliTable splits status's table into its header and rows, each cut into
// whitespace-separated fields. The table ends at the first blank line;
// status's left-out line comes after it (T-102).
func cliTable(t *testing.T, out string) (header []string, rows [][]string) {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	header = strings.Fields(lines[0])
	for _, l := range lines[1:] {
		if l == "" {
			break
		}
		rows = append(rows, strings.Fields(l))
	}
	return header, rows
}

func TestReadOnlyCommands(t *testing.T) {
	t.Parallel()
	dir, cfg := cliRepo(t, nil)

	t.Run("T-002 AC-1: factory status --offline on a fixture with one claimed and one ready item prints one row, for the claimed item, with its state and next step; --all adds the ready one.", func(t *testing.T) {
		header, rows := cliTable(t, cliOK(t, dir, cfg, "status"))
		if want := []string{"ID", "STATE", "NEXT", "BRANCH", "COST", "DUE", "DETAIL"}; !reflect.DeepEqual(header, want) {
			t.Fatalf("header %q, want %q", header, want)
		}
		if want := [][]string{{"T-1", "claimed", "sf-build", cliClaim, "-", "-", "unnamed:", "AC-1"}}; !reflect.DeepEqual(rows, want) {
			t.Errorf("status rows %q, want %q", rows, want)
		}

		_, rows = cliTable(t, cliOK(t, dir, cfg, "status", "--all"))
		want := [][]string{{"T-1", "claimed", "sf-build", cliClaim, "-", "-", "unnamed:", "AC-1"}, {"T-2", "ready", "sf-build", "-", "-"}}
		if !reflect.DeepEqual(rows, want) {
			t.Errorf("status --all rows %q, want %q", rows, want)
		}

		// The same filter holds for --json.
		if got := states(t, cliOK(t, dir, cfg, "--json", "status")); len(got) != 1 || got["T-1"].State != "claimed" {
			t.Errorf("--json status: %+v", got)
		}
	})

	t.Run("T-002 AC-2: factory next --offline prints the ready item's bare id and nothing else on stdout.", func(t *testing.T) {
		if out := cliOK(t, dir, cfg, "next"); out != "T-2\n" {
			t.Errorf("next printed %q, want %q", out, "T-2\n")
		}
		// --json gives the item's state instead of the bare id.
		if got := states(t, cliOK(t, dir, cfg, "--json", "next")); len(got) != 1 || got["T-2"].State != "ready" {
			t.Errorf("--json next: %+v", got)
		}
	})

	t.Run("factory next with no ready item exits non-zero and prints nothing on stdout", func(t *testing.T) {
		none, ncfg := cliRepo(t, nil)
		sh(t, none, "git", "rm", "-q", "docs/work-items/T-2.md")
		sh(t, none, "git", "commit", "-qm", "drop the ready item")
		sh(t, none, "git", "push", "-q", "origin", "main")
		out, errs, code := cliRun(t, none, ncfg, "next")
		if code == 0 || out != "" || !strings.Contains(errs, "no item or decision is ready") {
			t.Errorf("next: exit %d, stdout %q, stderr %q", code, out, errs)
		}
	})

	t.Run("T-002 AC-3: factory brief --offline on a done item exits non-zero and says on stderr that no step is owed.", func(t *testing.T) {
		done, dcfg := cliRepo(t, map[string]string{"docs/work-items/T-3.md": item("T-3", "done")})
		out, errs, code := cliRun(t, done, dcfg, "brief", "T-3")
		if code == 0 {
			t.Errorf("brief T-3 exited 0")
		}
		if out != "" {
			t.Errorf("brief T-3 printed on stdout: %q", out)
		}
		if !strings.Contains(errs, "T-3 is done: no step is owed") {
			t.Errorf("stderr %q does not say no step is owed", errs)
		}
		// An item a step is owed to is briefed, on stdout.
		if b := cliOK(t, done, dcfg, "brief", "T-2"); !strings.HasPrefix(b, "# sf-build T-2:") {
			t.Errorf("brief T-2 starts %q", strings.SplitN(b, "\n", 2)[0])
		}
	})

	t.Run("T-002 AC-4: factory state --offline --json prints an object whose id, state, next and branch fields match the fixture.", func(t *testing.T) {
		for id, want := range map[string]map[string]any{
			"T-1": {"id": "T-1", "state": "claimed", "next": "sf-build", "branch": cliClaim},
			"T-2": {"id": "T-2", "state": "ready", "next": "sf-build", "branch": nil},
		} {
			out := cliOK(t, dir, cfg, "--json", "state", id)
			var got map[string]any
			if err := json.Unmarshal([]byte(out), &got); err != nil {
				t.Fatalf("state %s printed no JSON object: %v\n%s", id, err, out)
			}
			for k, v := range want {
				if got[k] != v {
					t.Errorf("state %s: %s = %v, want %v (%s)", id, k, got[k], v, out)
				}
			}
		}
	})

	t.Run("factory state on an unknown id or with no id exits non-zero with the reason on stderr", func(t *testing.T) {
		for args, want := range map[string]string{
			"state T-99": "no work item T-99 in docs/work-items",
			"state":      "usage: factory state <ID>",
		} {
			out, errs, code := cliRun(t, dir, cfg, strings.Fields(args)...)
			if code == 0 || out != "" || !strings.Contains(errs, want) {
				t.Errorf("%s: exit %d, stdout %q, stderr %q, want %q", args, code, out, errs, want)
			}
		}
	})
}
