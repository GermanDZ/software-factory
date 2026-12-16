package statustest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

// itemBaseItem is a feature item whose group: field holds group (raw YAML),
// none when group is empty.
func itemBaseItem(id, status, group string) string {
	g := ""
	if group != "" {
		g = "group: " + group + "\n"
	}
	return "---\nid: " + id + "\ntitle: \"" + id + "\"\nstatus: " + status + "\nkind: feature\npriority: high\n" + g + "acceptance: [\"AC-1 x\"]\n---\n\n# " + id + "\n"
}

// itemBaseYAML is the adapter's item_base: with ref and pattern given.
func itemBaseYAML(ref, pattern string) string {
	return "judges: [questions, tests]\nitem_base:\n  field: group\n  ref: \"" + ref + "\"\n  pattern: '" + pattern + "'\n  create_from: origin/main\n"
}

// itemBaseRow is one row of factory status --json with its base.
type itemBaseRow struct {
	ID    string   `json:"id"`
	State string   `json:"state"`
	Next  string   `json:"next"`
	Base  string   `json:"base"`
	Notes []string `json:"notes"`
}

// itemBaseStatus runs factory status --all --json in w with env and the flags
// given, and returns its rows by id and each row's raw JSON.
func itemBaseStatus(t *testing.T, w string, env []string, args ...string) (map[string]itemBaseRow, map[string]string) {
	t.Helper()
	out, errs, code := factorytest.ShipRun(t, w, env, append([]string{"--json"}, append(args, "status", "--all")...)...)
	if code != 0 {
		t.Fatalf("factory status exited %d:\n%s%s", code, out, errs)
	}
	var raw []json.RawMessage
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	rows, raws := map[string]itemBaseRow{}, map[string]string{}
	for _, r := range raw {
		var b itemBaseRow
		if err := json.Unmarshal(r, &b); err != nil {
			t.Fatal(err)
		}
		rows[b.ID], raws[b.ID] = b, string(r)
	}
	return rows, raws
}

// itemBaseRepo is a clone whose origin's main holds an item_base adapter and
// T-1 (group billing-export), T-2 (group search) and T-3 (no group), with
// both groups' branches pushed, search's holding code of its own. T-1's
// branch, made from its group's, says done and is merged into it; T-2's,
// made from search's, holds only its claim; T-3's, from main, holds work.
func itemBaseRepo(t *testing.T) (w string) {
	t.Helper()
	w, _ = factorytest.ClaimRepo(t, itemBaseYAML("origin/integration/{value}", "^[a-z0-9-]+$"), map[string]string{
		"T-1": itemBaseItem("T-1", "pending", "billing-export"),
		"T-2": itemBaseItem("T-2", "pending", "search"),
		"T-3": itemBaseItem("T-3", "pending", ""),
	})
	git := func(args ...string) {
		t.Helper()
		factorytest.ToolsGit(t, w, args...)
	}
	commit := func(msg string, files map[string]string) {
		t.Helper()
		for p, b := range files {
			toolsWrite(t, w, p, b, 0o644)
		}
		git("add", "-A")
		git("commit", "-qm", msg)
	}
	git("push", "-q", "origin", "main:integration/billing-export")
	git("switch", "-q", "-c", "integration/search", "origin/main")
	commit("feat: search's own code", map[string]string{"search/s.go": "package search\n"})
	git("push", "-q", "origin", "integration/search")
	git("fetch", "-q", "origin")

	git("switch", "-q", "-c", "feat/T-1-billing", "origin/integration/billing-export")
	commit("feat(T-1): built", map[string]string{"docs/work-items/T-1.md": itemBaseItem("T-1", "done", "billing-export"), "b/b_test.go": "package b\n// T-1 AC-1: x\n"})
	git("push", "-q", "origin", "feat/T-1-billing")
	git("switch", "-q", "-c", "ib", "origin/integration/billing-export")
	git("merge", "-q", "--no-ff", "-m", "Merge T-1", "feat/T-1-billing")
	git("push", "-q", "origin", "ib:integration/billing-export")

	git("switch", "-q", "-c", "feat/T-2-search", "origin/integration/search")
	commit("docs(T-2): claim", map[string]string{"docs/work-items/T-2.md": itemBaseItem("T-2", "in-progress", "search")})
	git("push", "-q", "origin", "feat/T-2-search")

	git("switch", "-q", "-c", "feat/T-3-plain", "origin/main")
	commit("feat(T-3): work", map[string]string{"docs/work-items/T-3.md": itemBaseItem("T-3", "in-progress", ""), "p/p.go": "package p\n"})
	git("push", "-q", "origin", "feat/T-3-plain")
	git("switch", "-q", "main")
	git("fetch", "-q", "origin")
	return w
}

// itemBasePlainConfig is the clone's adapter without item_base, as a file for
// --config.
func itemBasePlainConfig(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "factory.yml")
	if err := os.WriteFile(p, []byte("items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\njudges: [questions, tests]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestItemBase(t *testing.T) {
	t.Parallel()

	t.Run("T-140 AC-4: an item whose field fails pattern, makes the default branch or no ref name reads unready with a note naming the field and the value", func(t *testing.T) {
		t.Parallel()
		w, _ := factorytest.ClaimRepo(t, itemBaseYAML("origin/integration/{value}", "^[a-z0-9-]+$"), map[string]string{
			"T-1": itemBaseItem("T-1", "pending", `"Billing Export"`),
			"T-2": itemBaseItem("T-2", "pending", "[a, b]"),
			"T-5": itemBaseItem("T-5", "pending", "fine"),
		})
		rows, _ := itemBaseStatus(t, w, nil, "--offline")
		for id, want := range map[string]string{"T-1": `group: "Billing Export"`, "T-2": "group"} {
			r := rows[id]
			if r.State != "unready" || !strings.Contains(strings.Join(r.Notes, "\n"), want) {
				t.Errorf("%s: want unready with a note naming %s, got %+v", id, want, r)
			}
		}
		if r := rows["T-5"]; r.State == "unready" {
			t.Errorf("T-5's value passes: want it read, got %+v", r)
		}

		w2, _ := factorytest.ClaimRepo(t, itemBaseYAML("origin/{value}", `^[a-z.]+$`), map[string]string{
			"T-3": itemBaseItem("T-3", "pending", "main"),
			"T-4": itemBaseItem("T-4", "pending", "a..b"),
		})
		rows, _ = itemBaseStatus(t, w2, nil, "--offline")
		for id, want := range map[string]string{"T-3": `group: "main"`, "T-4": `group: "a..b"`} {
			r := rows[id]
			notes := strings.Join(r.Notes, "\n")
			if r.State != "unready" || !strings.Contains(notes, want) {
				t.Errorf("%s: want unready with a note naming %s, got %+v", id, want, r)
			}
		}
		if n := strings.Join(rows["T-3"].Notes, "\n"); !strings.Contains(n, "default branch") {
			t.Errorf("T-3's note should say it makes the default branch: %s", n)
		}
	})

	t.Run("T-140 AC-3: one status run reads each item against its own base, and an item with no field as it reads with no item_base", func(t *testing.T) {
		t.Parallel()
		w := itemBaseRepo(t)
		rows, raws := itemBaseStatus(t, w, nil, "--offline")
		if r := rows["T-1"]; r.State != "done" || r.Base != "origin/integration/billing-export" {
			t.Errorf("T-1, merged into its group's branch: want done against origin/integration/billing-export, got %+v", r)
		}
		// Against main the search branch's own code would be T-2's work.
		if r := rows["T-2"]; r.State != "claimed" || r.Base != "origin/integration/search" {
			t.Errorf("T-2, a claim on search's branch: want claimed against origin/integration/search, got %+v", r)
		}
		_, plain := itemBaseStatus(t, w, nil, "--offline", "--config", itemBasePlainConfig(t))
		if raws["T-3"] != plain["T-3"] || rows["T-3"].State != "building" {
			t.Errorf("T-3, no field: want building as with no item_base:\n%s\n%s", raws["T-3"], plain["T-3"])
		}
		if r := itemBaseRowsOf(plain); r["T-1"] == "done" || r["T-2"] == "claimed" {
			t.Errorf("against main alone T-1 and T-2 should read otherwise: %v", r)
		}
	})

	t.Run("T-140 AC-5: an item merged into its group's branch reads done before and after that branch merges into main and is deleted", func(t *testing.T) {
		t.Parallel()
		w := itemBaseRepo(t)
		fake := factorytest.ToolsPathDir(t, map[string]string{"gh": prFakeGH})
		merged := []string{"PATH=" + fake + string(os.PathListSeparator) + os.Getenv("PATH"), "PR_STATE=MERGED"}
		check := func(when string) {
			t.Helper()
			for _, run := range []struct {
				env  []string
				args []string
			}{{nil, []string{"--offline"}}, {merged, nil}} {
				rows, _ := itemBaseStatus(t, w, run.env, run.args...)
				if r := rows["T-1"]; r.State != "done" {
					t.Errorf("%s, %v: T-1 want done, got %+v", when, run.args, r)
				}
			}
		}
		check("merged into its group")
		git := func(args ...string) {
			t.Helper()
			factorytest.ToolsGit(t, w, args...)
		}
		git("merge", "-q", "--no-ff", "-m", "Merge billing-export", "origin/integration/billing-export")
		git("push", "-q", "origin", "main")
		git("push", "-q", "origin", "--delete", "integration/billing-export")
		git("fetch", "-q", "--prune", "origin")
		if out := factorytest.ClaimGit(w, "branch", "-r", "--list", "origin/integration/billing-export"); out != "" {
			t.Fatalf("the group's branch is still on the remote: %s", out)
		}
		check("group merged into main and deleted")
	})
}

// itemBaseRowsOf is each raw row's state by id.
func itemBaseRowsOf(raws map[string]string) map[string]string {
	out := map[string]string{}
	for id, r := range raws {
		var b itemBaseRow
		_ = json.Unmarshal([]byte(r), &b)
		out[id] = b.State
	}
	return out
}
