package mergetest

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// The helpers here are prefixed work*: a report over pull requests that
// gained commits after they opened (BUG-052).

// workItems is the fixture's items_dir, not the default, so a rule that
// names docs/work-items fails here.
const workItems = "factory/items"

// workGH answers `gh api graphql` with $GH_PRS and writes its arguments to
// $GH_ARGS; anything else fails.
const workGH = `#!/bin/sh
printf '%s\n' "$*" > "$GH_ARGS"
case "$*" in
  "api graphql --paginate "*) cat "$GH_PRS"; exit 0 ;;
esac
echo "fake gh: unknown call: $*" >&2
exit 1
`

// workGPG signs anything and says every signature is good, as gpg does.
const workGPG = `#!/bin/sh
case "$*" in
  *--verify*) echo "gpg: Good signature" >&2; echo "[GNUPG:] GOODSIG 0 t"; exit 0 ;;
esac
cat > /dev/null
echo "[GNUPG:] SIG_CREATED D" >&2
printf -- '-----BEGIN PGP SIGNATURE-----\n\nx\n-----END PGP SIGNATURE-----\n'
`

// workMissing is a commit no clone holds.
const workMissing = "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef"

// workPR is one item's merged pull request: its merge commit and the
// commits it gained after it opened, oldest first.
type workPR struct {
	merge string
	after []string
}

// workRepo is a clone whose base holds four done items, each merged from a
// branch that gained, after its first (work) commit: a tests verdict, a
// merge of the base bringing a file outside items_dir, and status: done.
// T-2's gained as well, between them, a commit changing a file of
// items_dir and one beside it whose path only starts like it; T-4's one
// moving a file from outside items_dir into it.
func workRepo(t *testing.T) (string, map[string]workPR) {
	t.Helper()
	root := t.TempDir()
	origin, w := filepath.Join(root, "o.git"), filepath.Join(root, "w")
	gitfixture.Init(t, origin, "--bare", "-b", "main")
	gitfixture.Clone(t, origin, w)
	commit := func(msg string, files map[string]string) string {
		for p, b := range files {
			toolsWrite(t, w, p, b, 0o644)
		}
		toolsGit(t, w, "add", "-A")
		toolsGit(t, w, "commit", "-qm", msg)
		return claimGit(w, "rev-parse", "HEAD")
	}
	merge := func(msg, branch string) string {
		toolsGit(t, w, "merge", "-q", "--no-ff", "-m", msg, branch)
		return claimGit(w, "rev-parse", "HEAD")
	}
	ids := []string{"T-1", "T-2", "T-3", "T-4"}
	init := map[string]string{adapter.DefaultPath: "items_dir: " + workItems + "\nbase: origin/main\ntest_globs: [\"*_test.go\"]\n"}
	for _, id := range ids {
		init[workItems+"/"+id+".md"] = claimItem(id, "x", "pending", "feature")
	}
	commit("init", init)

	prs := map[string]workPR{}
	for _, id := range ids {
		branch := "feat/" + id + "-a"
		toolsGit(t, w, "checkout", "-q", "-b", branch)
		commit("feat(a): a ("+id+")", map[string]string{id + ".go": "package a // " + id + "\n"})

		var after []string
		add := func(sha string) { after = append(after, sha) }
		add(commit("docs("+id+"): merge judged", map[string]string{workItems + "/" + id + "/judgments/merge.md": "---\njudge: merge\nverdict: merge\n---\n"}))
		switch id {
		case "T-2":
			// Worded as the factory's own record: files tell, not subjects.
			add(commit("docs("+id+"): merge judged", map[string]string{
				workItems + "/" + id + "/ship-notes.md": "notes\n",
				workItems + "-tool.go":                  "package factory\n",
			}))
		case "T-4":
			toolsGit(t, w, "mv", id+".go", workItems+"/"+id+"/kept.go")
			add(commit("docs("+id+"): keep it", nil))
		}
		toolsGit(t, w, "checkout", "-q", "main")
		commit("feat(b): on the base", map[string]string{"base-" + id + ".go": "package a\n"})
		toolsGit(t, w, "checkout", "-q", branch)
		add(merge("Merge main into "+branch, "main"))
		add(commit("docs("+id+"): done", map[string]string{workItems + "/" + id + ".md": claimItem(id, "x", "done", "feature")}))
		toolsGit(t, w, "checkout", "-q", "main")
		prs[id] = workPR{merge: merge("Merge pull request from x/"+branch, branch), after: after}
	}
	toolsGit(t, w, "push", "-q", "origin", "main")
	toolsGit(t, w, "fetch", "-q", "origin")
	return w, prs
}

// workEnv puts a fake gh answering with the pull requests given first on
// PATH; it returns the environment and the file gh's arguments go to.
func workEnv(t *testing.T, prs map[string]workPR) (env []string, args string) {
	t.Helper()
	s := t.TempDir()
	var b strings.Builder
	for n, id := range []string{"T-1", "T-2", "T-3", "T-4"} {
		pr := prs[id]
		fmt.Fprintf(&b, `{"number":%d,"url":"u","createdAt":"2026-01-01T10:00:00Z","mergedAt":"2026-01-01T12:00:00Z","mergeCommit":{"oid":%q},"headRefOid":"h","commits":[{"oid":%q,"committedDate":"2026-01-01T09:00:00Z"}`, n+1, pr.merge, workMissing)
		for _, sha := range pr.after {
			fmt.Fprintf(&b, `,{"oid":%q,"committedDate":"2026-01-01T11:00:00Z"}`, sha)
		}
		b.WriteString("]}\n")
	}
	toolsWrite(t, s, "prs.json", b.String(), 0o644)
	args = filepath.Join(s, "args")
	return []string{
		"PATH=" + toolsPathDir(t, map[string]string{"gh": workGH}) + string(os.PathListSeparator) + os.Getenv("PATH"),
		"GH_PRS=" + filepath.Join(s, "prs.json"), "GH_ARGS=" + args,
	}, args
}

// workTable is log --outcomes' item rows over the pull requests given
// (outRows), and the arguments gh got.
func workTable(t *testing.T, w string, prs map[string]workPR) (rows map[string][]string, args string) {
	t.Helper()
	env, argsFile := workEnv(t, prs)
	out, errs, code := shipRun(t, w, env, "log", "--outcomes")
	if code != 0 || errs != "" {
		t.Fatalf("exit %d:\n%s%s", code, out, errs)
	}
	return outRows(t, out), outLogged(t, argsFile)
}

// workJSON is log --outcomes --json over the pull requests given: its rows
// by item, and its merged as opened total.
func workJSON(t *testing.T, w string, prs map[string]workPR) (rows map[string]map[string]any, merged outCount) {
	t.Helper()
	env, _ := workEnv(t, prs)
	out, errs, code := shipRun(t, w, env, "log", "--outcomes", "--json")
	if code != 0 || errs != "" {
		t.Fatalf("--json: exit %d:\n%s%s", code, out, errs)
	}
	var got struct {
		Rows   []map[string]any `json:"rows"`
		Totals struct {
			MergedAsOpened outSplit `json:"merged_as_opened"`
		} `json:"totals"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	rows = map[string]map[string]any{}
	for _, r := range got.Rows {
		rows[r["id"].(string)] = r
	}
	return rows, got.Totals.MergedAsOpened.All
}

// workWith is prs with id's commits after opening replaced. Every item keeps
// its pull request: one with none would take the next merged one's (prFor).
func workWith(prs map[string]workPR, id string, after ...string) map[string]workPR {
	with := maps.Clone(prs)
	with[id] = workPR{merge: prs[id].merge, after: after}
	return with
}

func TestOutcomesWork(t *testing.T) {
	t.Parallel()
	w, prs := workRepo(t)

	t.Run("BUG-052 AC-1: a pull request that gained only commits under items_dir and merges of the base after it opened counts as merged as opened", func(t *testing.T) {
		rows, args := workTable(t, w, prs)
		if got := rows["(totals)"][0]; !strings.HasPrefix(got, "merged as opened  2/4 ") {
			t.Errorf("total %q, want 2/4: T-1 and T-3", got)
		}
		for id, want := range map[string]string{"T-1": "T-1 #1 2.0 3 0 - -", "T-3": "T-3 #3 2.0 3 0 - -"} {
			if got := strings.Join(rows[id], " "); got != want {
				t.Errorf("row %q, want %q: 3 commits after opening, 0 of them work", got, want)
			}
		}
		// The fake answers whatever it is asked, so hold the question too.
		if !regexp.MustCompile(`commits\([^)]*\) \{ nodes \{ commit \{[^}]*\boid\b`).MatchString(args) {
			t.Errorf("the forge is not asked for each commit's oid:\n%s", args)
		}
	})

	t.Run("BUG-052 AC-2: a pull request that gained a commit changing any file outside items_dir after it opened is not merged as opened, whatever its other commits are", func(t *testing.T) {
		rows, _ := workTable(t, w, prs)
		if got := rows["(totals)"][0]; !strings.HasPrefix(got, "merged as opened  2/4 ") {
			t.Errorf("total %q, want 2/4: neither T-2 nor T-4", got)
		}
		for id, c := range map[string]struct{ row, what string }{
			"T-2": {"T-2 #2 2.0 4 1 - -", "a commit changing an item file and a path that only starts like items_dir"},
			"T-4": {"T-4 #4 2.0 4 1 - -", "a commit moving a file from outside items_dir into it"},
		} {
			if got := strings.Join(rows[id], " "); got != c.row {
				t.Errorf("%s: row %q, want %q", c.what, got, c.row)
			}
		}
	})

	t.Run("BUG-052 AC-3: a commit after opening that the clone does not hold counts as a change to the work, so a missing commit never raises the measure", func(t *testing.T) {
		// Every way to miss some of T-3's three commits, none of them work.
		for mask := range 1 << len(prs["T-3"].after) {
			after, missing := append([]string{}, prs["T-3"].after...), 0
			for i := range after {
				if mask&(1<<i) != 0 {
					after[i] = fmt.Sprintf("%040x", 0xdead0000+i)
					missing++
				}
			}
			rows, merged := workJSON(t, w, workWith(prs, "T-3", after...))
			want := outCount{1, 4}
			if missing == 0 {
				want.N = 2
			}
			if merged != want || rows["T-3"]["work_commits_after_opening"] != float64(missing) {
				t.Errorf("missing %03b: merged as opened %+v, work %v; want %+v and %d", mask, merged, rows["T-3"]["work_commits_after_opening"], want, missing)
			}
		}
		// Beside a commit that is work, and with no oid from the forge.
		rows, merged := workJSON(t, w, workWith(prs, "T-2", append([]string{workMissing, ""}, prs["T-2"].after...)...))
		if merged != (outCount{2, 4}) || rows["T-2"]["work_commits_after_opening"] != 3.0 {
			t.Errorf("T-2 with two unknown commits: merged %+v, work %v; want 2 of 4 and 3", merged, rows["T-2"]["work_commits_after_opening"])
		}
	})

	t.Run("BUG-052 AC-4: --json still gives commits_after_opening for each row, every commit after opening, and beside it how many changed the work", func(t *testing.T) {
		rows, merged := workJSON(t, w, prs)
		if merged != (outCount{2, 4}) {
			t.Errorf("merged as opened %+v, want 2 of 4", merged)
		}
		for id, want := range map[string][2]float64{"T-1": {3, 0}, "T-2": {4, 1}, "T-3": {3, 0}, "T-4": {4, 1}} {
			if r := rows[id]; r["commits_after_opening"] != want[0] || r["work_commits_after_opening"] != want[1] {
				t.Errorf("%s: %v after opening, %v work; want %v", id, r["commits_after_opening"], r["work_commits_after_opening"], want)
			}
		}
		// With no pull request read, both are null.
		out, errs, code := shipRun(t, w, nil, "--offline", "log", "--outcomes", "--json")
		if code != 0 {
			t.Fatalf("offline: exit %d:\n%s%s", code, out, errs)
		}
		for _, k := range []string{"commits_after_opening", "work_commits_after_opening"} {
			if n := strings.Count(out, `"`+k+`": null`); n != 4 {
				t.Errorf("offline: %d rows with %s null, want 4:\n%s", n, k, out)
			}
		}
	})

	t.Run("BUG-052 AC-1: a signed commit under items_dir is no change to the work when the operator's git log shows signatures", func(t *testing.T) {
		gpg := filepath.Join(toolsPathDir(t, map[string]string{"gpg": workGPG}), "gpg")
		for k, v := range map[string]string{"gpg.program": gpg, "log.showSignature": "true"} {
			toolsGit(t, w, "config", k, v)
			t.Cleanup(func() { toolsGit(t, w, "config", "--unset", k) })
		}
		// T-3's done commit again, signed.
		done := prs["T-3"].after[2]
		signed := claimGit(w, "commit-tree", "-S", "-p", done+"^", "-m", "docs(T-3): done", done+"^{tree}")
		if shown := claimGit(w, "log", "-1", "--format=%H", signed); shown == signed || !strings.HasSuffix(shown, signed) {
			t.Fatalf("git log shows no signature above %q: %q", signed, shown)
		}
		rows, merged := workJSON(t, w, workWith(prs, "T-3", prs["T-3"].after[0], signed))
		if merged != (outCount{2, 4}) || rows["T-3"]["work_commits_after_opening"] != 0.0 {
			t.Errorf("merged as opened %+v, work %v; want 2 of 4 and 0", merged, rows["T-3"]["work_commits_after_opening"])
		}
	})
}
