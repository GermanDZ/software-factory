package dashboard

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// productAdapter names M1 and not M2 (T-133, D-203 §1).
const productAdapter = `items_dir: docs/work-items
base: origin/main
test_globs: ["*_test.go"]
decisions: docs/decisions
judges: [spec, owner, questions, tests]
forge: github
merge: self
order: [milestone, priority, id]
milestones:
  - id: M1
    name: Shared shopping lists
    delivers: A family keeps one shopping list that everyone can change.
`

// productFix is T-133's fixture: the clone, each item's title, and what
// the test expects of each, decided from what the fixture wrote.
type productFix struct {
	dir     string
	titles  map[string]string // id: title
	section map[string]string // id: ready, progress, coming, held
	words   map[string]string // id: the words after its title
	ms      map[string]string // id: milestone
}

// productItem is an item file with a title in a person's words.
func productItem(id, title, status, ms, deps string) string {
	return "---\nid: " + id + "\ntitle: " + title + "\nstatus: " + status + "\nkind: chore\npriority: medium\nmilestone: " + ms + "\ndepends_on: [" + deps + "]\nacceptance: [\"AC-1 works\"]\n---\n\n# " + id + "\n"
}

// productRepo builds a bare origin and its clone, every commit dated:
//   - M1 (named by the adapter): T-1 done on day 1 and T-9 done on day 2
//     (by merges), T-2 being built on a pushed branch, T-3 checked (a
//     pushed branch whose test names its criterion, a tests pass at its
//     head), T-4 ready, T-5 blocked on T-4, T-6 waiting on a person, T-7
//     parked;
//   - M2 (not named): T-8 ready;
//   - D-1 proposed;
//   - a run log with two sessions that cost money.
func productRepo(t *testing.T) *productFix {
	t.Helper()
	root := t.TempDir()
	up := filepath.Join(root, "o.git")
	dir := filepath.Join(root, "repo")
	f := &productFix{dir: dir, titles: map[string]string{}, section: map[string]string{}, words: map[string]string{}, ms: map[string]string{}}
	run := func(when time.Time, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if args[0] == "init" || args[0] == "clone" {
			cmd.Dir = root
		}
		d := when.Format(time.RFC3339)
		cmd.Env = append(os.Environ(), "GIT_COMMITTER_DATE="+d, "GIT_AUTHOR_DATE="+d,
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	commit := func(when time.Time, msg string) {
		t.Helper()
		run(when, "add", "-A")
		run(when, "commit", "-qm", msg)
	}
	item := func(id, title, status, ms, deps, section, words string) {
		write(t, dir, "docs/work-items/"+id+".md", productItem(id, title, status, ms, deps))
		f.titles[id], f.section[id], f.words[id], f.ms[id] = title, section, words, ms
	}
	// done merges a branch that makes id done, as a pull request would.
	done := func(when time.Time, id string, pr int) {
		branch := "feat/" + id + "-x"
		run(when, "switch", "-q", "-c", branch)
		write(t, dir, "docs/work-items/"+id+".md", productItem(id, f.titles[id], "done", f.ms[id], ""))
		write(t, dir, strings.ToLower(id)+".go", "package x\n")
		commit(when.Add(-time.Hour), "feat("+id+"): x")
		run(when, "switch", "-q", "main")
		run(when, "merge", "-q", "--no-ff", "-m", fmt.Sprintf("Merge pull request #%d from o/%s", pr, branch), branch)
		run(when, "branch", "-qD", branch)
	}
	run(day1, "init", "-q", "--bare", "-b", "main", up)
	run(day1, "clone", "-q", up, dir)
	write(t, dir, ".claude/factory.yml", productAdapter)
	write(t, dir, "README.md", "x\n")
	write(t, dir, "docs/decisions/D-1.md", boardDecision("D-1", "proposed"))
	item("T-1", "Everyone in a family sees the same list", "pending", "M1", "", "ready", "")
	item("T-2", "A list can be shared by a link", "pending", "M1", "", "progress", "being built")
	item("T-3", "Items on a list can be ticked off", "pending", "M1", "", "progress", "being checked")
	item("T-4", "Lists can be sorted by shop", "pending", "M1", "", "coming", "")
	item("T-5", "Each shop's aisle order is remembered", "pending", "M1", "T-4", "held", "waits on Lists can be sorted by shop")
	item("T-6", "A list can be printed", "pending", "M1", "", "held", "waiting on the owner's call")
	item("T-7", "A list can be read aloud", "parked", "M1", "", "held", "on hold")
	item("T-8", "Recipes add their ingredients to a list", "pending", "M2", "", "coming", "")
	item("T-9", "A list keeps working with no network", "pending", "M1", "", "ready", "")
	commit(day1.Add(-48*time.Hour), "file")
	// T-6: the spec judge kept it for the owner, the owner judge passed it to a person.
	blob := run(day1, "hash-object", "docs/work-items/T-6.md")
	write(t, dir, "docs/work-items/T-6/judgments/spec.md", "---\njudge: spec\nverdict: owner\nsha: "+blob+"\n---\n\n- the owner decides\n")
	write(t, dir, "docs/work-items/T-6/judgments/owner.md", "---\njudge: owner\nverdict: person\nsha: "+blob+"\n---\n\n- only a person can sign it\n")
	commit(day1.Add(-47*time.Hour), "T-6 person")
	done(day1, "T-1", 3)
	done(day2, "T-9", 4)
	run(day2, "push", "-q", "origin", "main")
	// T-2 is claimed and has work, no test naming its criterion.
	run(day2, "switch", "-q", "-c", "feat/T-2-y")
	write(t, dir, "docs/work-items/T-2.md", productItem("T-2", f.titles["T-2"], "in-progress", "M1", ""))
	write(t, dir, "y.go", "package y\n")
	commit(day2, "feat(T-2): y")
	run(day2, "push", "-q", "-u", "origin", "feat/T-2-y")
	run(day2, "switch", "-q", "main")
	// T-3's test names its criterion, and the tests judge passed its head.
	run(day2, "switch", "-q", "-c", "feat/T-3-z")
	write(t, dir, "docs/work-items/T-3.md", productItem("T-3", f.titles["T-3"], "in-progress", "M1", ""))
	write(t, dir, "z.go", "package z\n")
	write(t, dir, "z_test.go", "package z\n\n// T-3 AC-1\n")
	commit(day2, "feat(T-3): z")
	head := run(day2, "rev-parse", "HEAD")
	write(t, dir, "docs/work-items/T-3/judgments/tests.md", "---\njudge: tests\nverdict: pass\nsha: "+head+"\n---\n\n| AC | verdict |\n|---|---|\n| AC-1 | proved |\n")
	commit(day2, "docs(T-3): tests judged")
	run(day2, "push", "-q", "-u", "origin", "feat/T-3-z")
	run(day2, "switch", "-q", "main")

	var b strings.Builder
	for i, when := range []time.Time{day1, day2} {
		fmt.Fprintf(&b, `{"time":%q,"item":"T-2","step":"sf-build","attempt":1,"model":"opus","turns":3,"cost_usd":%v,"seconds":60,"outcome":"built"}`+"\n", when.Format(time.RFC3339), 1.5+float64(i))
	}
	write(t, dir, ".git/factory/runs.jsonl", b.String())
	return f
}

// productBoard runs the real binary's factory board --out on the fixture
// and returns the file it wrote.
func productBoard(t *testing.T, f *productFix) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "board.html")
	if s := boardRun(t, &boardFix{dir: f.dir}, nil, "board", "--out", out); s != "" {
		t.Fatalf("board --out printed on stdout: %q", s)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

var groupOpenRe = regexp.MustCompile(`<section class="group" data-milestone="([^"]+)"`)

// groupsOf cuts the page's milestone groups, by milestone id.
func groupsOf(page string) map[string]string {
	out := map[string]string{}
	idx := groupOpenRe.FindAllStringSubmatchIndex(page, -1)
	for i, m := range idx {
		end := len(page)
		if i+1 < len(idx) {
			end = idx[i+1][0]
		}
		body := page[m[0]:end]
		body, _, _ = strings.Cut(body, "</section><!-- group -->")
		out[page[m[2]:m[3]]] = body
	}
	return out
}

// text is s with its tags taken out and its spaces folded, so a test reads
// what a person reads.
func text(s string) string {
	s = regexp.MustCompile(`(?s)<[^>]*>`).ReplaceAllString(s, " ")
	s = strings.NewReplacer("&#39;", "'", "&amp;", "&", "&lt;", "<", "&gt;", ">", "&quot;", `"`, "&middot;", "·").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

func TestBoardProduct(t *testing.T) {
	t.Parallel()
	t.Run("T-133 AC-1: a milestone the adapter names is headed by its name with its sentence under it, and one it does not name keeps its id and says the adapter gives it no name", func(t *testing.T) {
		t.Parallel()
		f := productRepo(t)
		page := productBoard(t, f)
		groups := groupsOf(page)
		if len(groups) != 2 {
			t.Fatalf("%d milestone groups, want 2 (M1, M2)", len(groups))
		}
		m1 := groups["M1"]
		h := regexp.MustCompile(`(?s)<h3[^>]*>(.*?)</h3>`).FindStringSubmatch(m1)
		if h == nil {
			t.Fatalf("M1's group has no heading:\n%s", m1)
		}
		if got := text(h[1]); got != "Shared shopping lists M1" && got != "Shared shopping lists" {
			t.Errorf("M1's heading reads %q, want its name with the id at most beside it", got)
		}
		_, after, _ := strings.Cut(m1, "</h3>")
		if !strings.HasPrefix(text(after), "A family keeps one shopping list that everyone can change.") {
			t.Errorf("M1's sentence is not under its heading:\n%.300s", after)
		}
		if strings.Contains(text(m1), "no name") {
			t.Errorf("M1 is named, yet its group says it has no name")
		}
		m2 := groups["M2"]
		h = regexp.MustCompile(`(?s)<h3[^>]*>(.*?)</h3>`).FindStringSubmatch(m2)
		if h == nil || text(h[1]) != "M2" {
			t.Errorf("M2's heading %v, want its id", h)
		}
		if !strings.Contains(text(m2), "the adapter gives this milestone no name") {
			t.Errorf("M2's group does not say the adapter gives it no name:\n%s", m2)
		}
	})
}
