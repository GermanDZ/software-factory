package statustest

import (
	"encoding/json"
	"strings"
	"testing"
)

// T-102: factory status says, under its table, how many items it left out
// by state and that --all shows them. leftOutRepo is cliRepo (T-1 claimed
// by a pushed branch, T-2 ready) with T-3 ready and T-4 done.
func leftOutRepo(t *testing.T) (dir, cfg string) {
	t.Helper()
	return cliRepo(t, map[string]string{
		"docs/work-items/T-3.md": item("T-3", "pending"),
		"docs/work-items/T-4.md": item("T-4", "done"),
	})
}

// leftOutLines are the lines of out that start "left out:".
func leftOutLines(out string) []string {
	var got []string
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "left out:") {
			got = append(got, l)
		}
	}
	return got
}

func TestStatusLeftOut(t *testing.T) {
	t.Parallel()
	dir, cfg := leftOutRepo(t)
	t.Run("T-102 AC-1: factory status prints the in-flight row and under the table one line counting the ready and done items it left out and naming --all", func(t *testing.T) {
		t.Parallel()
		out := cliOK(t, dir, cfg, "status")
		_, rows := cliTable(t, out)
		if len(rows) != 1 || rows[0][0] != "T-1" || rows[0][1] != "claimed" {
			t.Errorf("status rows %q, want only T-1 claimed", rows)
		}
		lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
		want := "left out: 2 ready, 1 done; factory status --all shows them"
		if last := lines[len(lines)-1]; last != want {
			t.Errorf("status's last line %q, want %q; output:\n%s", last, want, out)
		}
		if got := leftOutLines(out); len(got) != 1 {
			t.Errorf("left out lines %q, want one", got)
		}
	})
	t.Run("T-102 AC-1: a state with no left-out item is not named", func(t *testing.T) {
		t.Parallel()
		d, c := cliRepo(t, nil) // T-1 claimed, T-2 ready, nothing done
		want := []string{"left out: 1 ready; factory status --all shows them"}
		if got := leftOutLines(cliOK(t, d, c, "status")); strings.Join(got, "|") != strings.Join(want, "|") {
			t.Errorf("left out lines %q, want %q", got, want)
		}
	})
	t.Run("T-102 AC-2: factory status --all prints every item's row and no left out line", func(t *testing.T) {
		t.Parallel()
		out := cliOK(t, dir, cfg, "status", "--all")
		_, rows := cliTable(t, out)
		var ids []string
		for _, r := range rows {
			ids = append(ids, r[0])
		}
		if strings.Join(ids, ",") != "T-1,T-2,T-3,T-4" {
			t.Errorf("status --all ids %q, want T-1..T-4", ids)
		}
		if got := leftOutLines(out); len(got) != 0 {
			t.Errorf("status --all prints %q", got)
		}
	})
	t.Run("T-102 AC-2: with every item in flight factory status prints no left out line", func(t *testing.T) {
		t.Parallel()
		d, c := cliRepo(t, nil)
		sh(t, d, "git", "switch", "-q", "-c", "feat/T-2-claimed")
		write(t, d, "docs/work-items/T-2.md", item("T-2", "in-progress"))
		sh(t, d, "git", "commit", "-qam", "claim T-2")
		sh(t, d, "git", "push", "-q", "-u", "origin", "feat/T-2-claimed")
		sh(t, d, "git", "switch", "-q", "main")
		out := cliOK(t, d, c, "status")
		if _, rows := cliTable(t, out); len(rows) != 2 {
			t.Errorf("status rows %q, want T-1 and T-2", rows)
		}
		if got := leftOutLines(out); len(got) != 0 {
			t.Errorf("status with everything in flight prints %q", got)
		}
	})
	t.Run("T-102 AC-3: factory status --json prints the in-flight rows only, with no extra field and no left out text", func(t *testing.T) {
		t.Parallel()
		out := cliOK(t, dir, cfg, "--json", "status")
		if strings.Contains(out, "left out") || strings.Contains(out, "left_out") {
			t.Errorf("--json status carries the left out count:\n%s", out)
		}
		var v any
		if err := json.Unmarshal([]byte(out), &v); err != nil {
			t.Fatalf("--json status is not one JSON value: %v\n%s", err, out)
		}
		// One in-flight row encodes as one object (p.print), as before T-102.
		row, ok := v.(map[string]any)
		if !ok || row["id"] != "T-1" {
			t.Errorf("--json status %v, want the one T-1 row", v)
		}
		got := states(t, out)
		if len(got) != 1 || got["T-1"].State != "claimed" {
			t.Errorf("--json status: %+v", got)
		}
	})
	t.Run("T-102 AC-3: with nothing in flight factory status --json prints what it printed before: [] when open items are left out, null when every item is done", func(t *testing.T) {
		t.Parallel()
		open := clone(t, map[string]string{
			"docs/work-items/T-1.md": item("T-1", "pending"),
			"docs/work-items/T-2.md": item("T-2", "done"),
		})
		if out := cliOK(t, open, cfg, "--json", "status"); out != "[]\n" {
			t.Errorf("--json status with a ready item left out %q, want %q", out, "[]\n")
		}
		if got := leftOutLines(cliOK(t, open, cfg, "status")); strings.Join(got, "|") != "left out: 1 ready, 1 done; factory status --all shows them" {
			t.Errorf("left out lines %q", got)
		}
		done := clone(t, map[string]string{"docs/work-items/T-1.md": item("T-1", "done")})
		if out := cliOK(t, done, cfg, "--json", "status"); out != "null\n" {
			t.Errorf("--json status with every item done %q, want %q", out, "null\n")
		}
	})
}

func TestStatusHelpLeftOut(t *testing.T) {
	t.Parallel()
	dir, cfg := cliRepo(t, nil)
	t.Run("T-102 AC-4: factory status --help says what status leaves out without --all and that --all lists every item, ready and done ones included", func(t *testing.T) {
		t.Parallel()
		out := cliOK(t, dir, cfg, "status", "--help")
		for _, want := range []string{
			"usage: factory status [--all] [--base <origin/branch>]",
			"Without --all, status shows only what is in flight or waits on a judge or a person",
			"--all lists every item, ready and done ones included",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("status --help lacks %q:\n%s", want, out)
			}
		}
	})
}
