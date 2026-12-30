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

	"github.com/GermanDZ/software-factory/internal/state"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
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
	gitfixture.Init(t, up, "--bare", "-b", "main")
	gitfixture.Clone(t, up, dir)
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

	t.Run("T-133 AC-2: a milestone's group lists every item by its title under ready, in progress, coming next and blocked or on hold, each in-progress item with its step in words and each blocked one with why in words", func(t *testing.T) {
		t.Parallel()
		f := productRepo(t)
		page := productBoard(t, f)
		groups := groupsOf(page)
		headings := map[string]string{"ready": "Ready", "progress": "In progress", "coming": "Coming next", "held": "Blocked or on hold"}
		for id, want := range f.section {
			g := groups[f.ms[id]]
			ms := entryRe.FindAllStringSubmatchIndex(g, -1)
			var found [][]int
			for _, m := range ms {
				if g[m[2]:m[3]] == id {
					found = append(found, m)
				}
			}
			if len(found) != 1 {
				t.Errorf("%s: %d entries in %s's group, want 1", id, len(found), f.ms[id])
				continue
			}
			m := found[0]
			if got := g[m[4]:m[5]]; got != want {
				t.Errorf("%s: under %q, want %q", id, got, want)
			}
			// The heading opened last before the entry is its section's.
			heading := ""
			for _, h := range phaseHeadRe.FindAllStringSubmatchIndex(g[:m[0]], -1) {
				heading = text(g[h[2]:h[3]])
			}
			if heading != headings[want] {
				t.Errorf("%s: under the heading %q, want %q", id, heading, headings[want])
			}
			entry := g[m[0]:]
			entry, _, _ = strings.Cut(entry, "</li>")
			title := text(titleRe.FindString(entry))
			words := text(wordsRe.FindString(entry))
			if title != f.titles[id] {
				t.Errorf("%s: title %q, want %q", id, title, f.titles[id])
			}
			if words != f.words[id] {
				t.Errorf("%s: words %q, want %q", id, words, f.words[id])
			}
			if !strings.HasPrefix(text(entry), f.titles[id]) || !strings.HasSuffix(text(entry), id) {
				t.Errorf("%s: the entry reads %q, want its title first and its id last", id, text(entry))
			}
			if bad := engineWord(words); bad != "" {
				t.Errorf("%s: words %q name %q", id, words, bad)
			}
		}
		// Every item is in its group, and nothing else is.
		n := 0
		for _, g := range groups {
			n += len(entryRe.FindAllString(g, -1))
		}
		if n != len(f.section) {
			t.Errorf("%d entries on the page, want %d", n, len(f.section))
		}
	})
	t.Run("T-133 AC-3: the page opens with a summary per milestone, its name, its four counts and the titles ready most recently, and outside its one details section holds no dollar amount, estimate, due day, decision id, step name or run-log term", func(t *testing.T) {
		t.Parallel()
		f := productRepo(t)
		page := productBoard(t, f)
		sums := summaryRe.FindAllStringSubmatchIndex(page, -1)
		first := groupOpenRe.FindStringIndex(page)
		if len(sums) != 2 || first == nil || sums[len(sums)-1][0] > first[0] {
			t.Fatalf("%d summaries before the first group, want 2 (M1, M2)", len(sums))
		}
		want := map[string]map[string]int{"M1": {}, "M2": {}}
		for id, sec := range f.section {
			want[f.ms[id]][sec]++
		}
		for i, m := range sums {
			ms := page[m[2]:m[3]]
			end := len(page)
			if i+1 < len(sums) {
				end = sums[i+1][0]
			}
			sum, _, _ := strings.Cut(page[m[0]:end], "</li>")
			for _, sec := range []string{"ready", "progress", "coming", "held"} {
				c := regexp.MustCompile(`data-n="` + sec + `"><b>(\d+)</b>`).FindStringSubmatch(sum)
				if c == nil || c[1] != fmt.Sprint(want[ms][sec]) {
					t.Errorf("%s: %s count %v, want %d", ms, sec, c, want[ms][sec])
				}
			}
			name := map[string]string{"M1": "Shared shopping lists", "M2": "M2"}[ms]
			if !strings.HasPrefix(text(sum), name+" ") {
				t.Errorf("%s: the summary reads %q, want its name %q first", ms, text(sum), name)
			}
			var recent []string
			for _, r := range recentRe.FindAllStringSubmatch(sum, -1) {
				recent = append(recent, text(r[1]))
			}
			wantRecent := map[string][]string{"M1": {f.titles["T-9"], f.titles["T-1"]}, "M2": nil}[ms]
			if strings.Join(recent, "|") != strings.Join(wantRecent, "|") {
				t.Errorf("%s: ready lately %q, want %q (newest first)", ms, recent, wantRecent)
			}
		}
		if n := strings.Count(page, "<details"); n != 1 {
			t.Fatalf("%d <details> sections, want 1", n)
		}
		before, rest, _ := strings.Cut(page, "<details")
		inside, after, ok := strings.Cut(rest, "</details>")
		if !ok {
			t.Fatalf("the details section is not closed")
		}
		for _, re := range internalsRe {
			for _, part := range []string{before, after} {
				if m := re.FindString(part); m != "" {
					t.Errorf("outside the details section the page holds %q (%s)", m, re)
				}
			}
		}
		// The split is real: the fixture's spend and decision are inside.
		for _, s := range []string{`data-spend="4.00"`, `$4.00`, `D-1`} {
			if !strings.Contains(inside, s) {
				t.Errorf("the details section holds no %q", s)
			}
		}
	})

	t.Run("T-133 AC-4: the spend per day, the open queue with its estimates and the latest decisions are inside one closed details section, the page holds no script and loads nothing from outside itself", func(t *testing.T) {
		t.Parallel()
		f := productRepo(t)
		page := productBoard(t, f)
		details := regexp.MustCompile(`(?s)<details([^>]*)>(.*?)</details>`).FindAllStringSubmatch(page, -1)
		if len(details) != 1 {
			t.Fatalf("%d details sections, want 1", len(details))
		}
		if regexp.MustCompile(`\bopen\b`).MatchString(details[0][1]) {
			t.Errorf("the details section opens itself: <details%s>", details[0][1])
		}
		inside := details[0][2]
		if !strings.Contains(inside, "<summary>") {
			t.Errorf("the details section has no summary line to open it by")
		}
		if strings.Contains(strings.ToLower(page), "<script") {
			t.Errorf("the page holds a script")
		}
		if svg := svgRe.FindAllStringSubmatch(inside, -1); len(svg) != 1 || svg[0][1] != "spend" {
			t.Errorf("the spend chart is not inside the details section: %v", svg)
		}
		if !spendRe.MatchString(inside) {
			t.Errorf("the spend is not inside the details section")
		}
		lists := tables(inside)
		if strings.Join(lists["open"], ",") != "D-1,T-4,T-8" {
			t.Errorf("open queue inside the details section %v, want D-1, T-4, T-8", lists["open"])
		}
		if !rowCostRe.MatchString(inside) {
			t.Errorf("the open queue inside the details section carries no estimate")
		}
		if strings.Join(lists["decisions"], ",") != "D-1" {
			t.Errorf("decisions inside the details section %v, want D-1", lists["decisions"])
		}
		selfContained(t, page)
	})
	t.Run("T-133 AC-2: a blocked item waits on the title of a dependency done on its branch and not yet on the base, and an item with no milestone is not called an unnamed milestone", func(t *testing.T) {
		t.Parallel()
		f := productRepo(t)
		git := func(args ...string) {
			t.Helper()
			cmd := exec.Command("git", args...)
			cmd.Dir = f.dir
			cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
		}
		write(t, f.dir, "docs/work-items/T-10.md", strings.Replace(productItem("T-10", "Lists can be shared with a neighbour", "pending", "M1", ""), "milestone: M1\n", "", 1))
		git("add", "-A")
		git("commit", "-qm", "file T-10")
		git("push", "-q", "origin", "main")
		// T-4 is done on its branch, its pull request not merged.
		git("switch", "-q", "-c", "feat/T-4-w")
		write(t, f.dir, "docs/work-items/T-4.md", productItem("T-4", f.titles["T-4"], "done", "M1", ""))
		write(t, f.dir, "w.go", "package w\n")
		git("add", "-A")
		git("commit", "-qm", "feat(T-4): w")
		git("push", "-q", "-u", "origin", "feat/T-4-w")
		git("switch", "-q", "main")
		page := productBoard(t, f)
		g := groupsOf(page)
		_, entry, _ := strings.Cut(g["M1"], `data-id="T-5"`)
		entry, _, _ = strings.Cut(entry, "</li>")
		if got := text(wordsRe.FindString(entry)); got != "waits on "+f.titles["T-4"] {
			t.Errorf("T-5's words %q, want it to wait on T-4's title", got)
		}
		none, ok := g["no milestone"]
		if !ok || !strings.Contains(none, `data-id="T-10"`) {
			t.Fatalf("T-10 is not in a group of items with no milestone: %v", ok)
		}
		if strings.Contains(none, "no name") {
			t.Errorf("the group of items with no milestone says the adapter gives it no name")
		}
	})
}

var (
	summaryRe   = regexp.MustCompile(`<li class="summary" data-summary="([^"]+)"`)
	recentRe    = regexp.MustCompile(`(?s)<span class="recent">(.*?)</span>`)
	internalsRe = []*regexp.Regexp{
		regexp.MustCompile(`\$\s*\d`),
		regexp.MustCompile(`\bD-\d+`),
		regexp.MustCompile(`sf-`),
		regexp.MustCompile(`(?i)\b(sessions?|spend|spent|costs?|estimates?|due)\b`),
		regexp.MustCompile(`(?i)\best\.`),
	}
	entryRe     = regexp.MustCompile(`<li class="entry" data-id="([^"]+)" data-section="([a-z]+)"`)
	phaseHeadRe = regexp.MustCompile(`(?s)<h4>(.*?)</h4>`)
	titleRe     = regexp.MustCompile(`(?s)<span class="title">.*?</span>`)
	wordsRe     = regexp.MustCompile(`(?s)<span class="words">.*?</span>`)
)

// engineWord is the state name or step words names, "" when none: words
// that are a state name, hold a hyphenated one, or name a skill.
func engineWord(words string) string {
	if strings.Contains(words, "sf-") {
		return "sf-"
	}
	for _, n := range state.Names() {
		if words == string(n) || (strings.Contains(string(n), "-") && strings.Contains(words, string(n))) {
			return string(n)
		}
	}
	return ""
}

func TestBoardPhases(t *testing.T) {
	t.Parallel()
	t.Run("T-133 AC-2: every item state has a section and words, and no words name a state or a step", func(t *testing.T) {
		t.Parallel()
		none := map[state.Name]bool{state.Try: true, state.Proposed: true, state.Judged: true, state.Decided: true, state.ReplyOwed: true, state.Asked: true, state.Settled: true}
		for _, n := range state.Names() {
			sec, words := phaseOf(state.State{State: n, Next: "sf-build"}, []string{"Lists can be sorted by shop"})
			if none[n] {
				if sec != "" {
					t.Errorf("%s: section %q, want none", n, sec)
				}
				continue
			}
			switch sec {
			case "ready", "coming":
			case "progress", "held":
				if words == "" {
					t.Errorf("%s: %s with no words", n, sec)
				}
			default:
				t.Errorf("%s: section %q", n, sec)
			}
			if bad := engineWord(words); bad != "" {
				t.Errorf("%s: words %q name %q", n, words, bad)
			}
		}
		for _, c := range []struct {
			st        state.State
			waits     []string
			sec, want string
		}{
			{state.State{State: state.Done}, nil, "ready", ""},
			{state.State{State: state.Building}, nil, "progress", "being built"},
			{state.State{State: state.Refuted}, nil, "progress", "being built"},
			{state.State{State: state.Planned}, nil, "progress", "being planned"},
			{state.State{State: state.Verified}, nil, "progress", "being checked"},
			{state.State{State: state.Shipped}, nil, "progress", "waiting to be merged"},
			{state.State{State: state.Ready}, nil, "coming", ""},
			{state.State{State: state.Unready}, nil, "coming", "being specified"},
			{state.State{State: state.Blocked}, []string{"A", "B"}, "held", "waits on A and B"},
			{state.State{State: state.NeedsPerson}, nil, "held", "waiting on the owner's call"},
			{state.State{State: state.NeedsOwner, Next: "sf-judge-owner"}, nil, "held", "waiting on the owner's call"},
			{state.State{State: state.Planned, Next: "owner"}, nil, "held", "waiting on the owner's call"},
			{state.State{State: state.Parked}, nil, "held", "on hold"},
		} {
			sec, words := phaseOf(c.st, c.waits)
			if sec != c.sec || words != c.want {
				t.Errorf("%s (next %q): %s %q, want %s %q", c.st.State, c.st.Next, sec, words, c.sec, c.want)
			}
		}
	})
}
