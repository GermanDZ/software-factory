package process

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/brief"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// Scenarios live one per file under docs/architecture/scenarios/, so two items
// adding theirs touch no common lines (T-030, D-052). A scenario's name is its
// file's name without .md: an item's id (T-NNN or BUG-NNN, optionally
// -<slug>), or one of the numbers the scenarios had when they moved there,
// frozen in frozenScenarios.

const scenariosDir = "docs/architecture/scenarios"

// frozenBase is the base the numbered scenarios were moved from; their
// headings there are frozenScenarios, in order (index n-1 is scenario n).
const frozenBase = "e1b3877707b9b3721d64875a22bba827ea7c203b"

var frozenScenarios = []string{
	"1. The owner asks what is in flight and what is next",
	"2. A session builds an item by hand from its brief",
	"3. `factory step`: a session falls short, is resumed, advances",
	"4. A build is committed but not pushed yet",
	"5. An item is filed through a pull request",
	"6. Ship, merge, done",
	"7. A plan leaves owner questions; the questions judge decides which reach the owner",
	"8. An adapter tries to widen what sessions may do",
	"9. A step's text changes",
	"10. A new repository starts from a stakeholder brief",
	"11. `factory run` works through the roadmap",
	"12. A step calls a tool, and a repository or the operator swaps it",
	"13. The owner reads cost, tokens and retries per item",
	"14. An installed `factory` finds the installed plugin",
	"15. The owner cuts a release",
	"16. A built item is judged before ship",
	"17. The ship step's known parts run as tools",
	"18. The owner sees what happened to each pull request after it opened",
	"19. The owner runs the pinned benchmark",
	"20. A session files a work item through the factory",
	"21. An item's criteria are judged before a plan is spent on it",
	"22. A repository runs a step on another model, and a judge is never below its work",
	"23. A review thread on an open pull request sends the item back to the build",
	"24. A branch that no longer merges into the base sends its item back to ship",
	"25. The base's tip is gated after a merge and carries a `factory/gate` status",
	"26. The runner runs a step's before and after tools around its session",
	"27. A retrospective reads the run log and the outcomes and files what it finds",
}

func frozen(name string) bool {
	n, err := strconv.Atoi(name)
	return err == nil && strconv.Itoa(n) == name && n >= 1 && n <= len(frozenScenarios)
}

const nameExpr = `(?:\d+|(?:T|BUG)-\d+(?:-[a-z0-9]+)*)`

var (
	itemScenario = regexp.MustCompile(`^((?:T|BUG)-\d+)(?:-[a-z0-9]+)*$`)
	// "scenario 17", "scenarios 12 and 17", "scenario T-024".
	scenarioRef  = regexp.MustCompile(`\b[Ss]cenarios? (` + nameExpr + `(?:(?:,? and |,? or |, )` + nameExpr + `)*)\b`)
	refSeparator = regexp.MustCompile(`,? and |,? or |, `)
)

// scenarioFiles lists the scenario files under base, recursively, as paths
// relative to base.
func scenarioFiles(base string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(filepath.Join(base, scenariosDir), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.HasPrefix(d.Name(), ".") && p != filepath.Join(base, scenariosDir) {
			// An OS or editor file (.DS_Store, .17.md.swp) is not a scenario.
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.IsDir() {
			rel, _ := filepath.Rel(base, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	return out, err
}

// firstHeading is the text of a file's first "# " line.
func firstHeading(src string) string {
	for _, l := range strings.Split(src, "\n") {
		if h, ok := strings.CutPrefix(l, "# "); ok {
			return strings.TrimSpace(h)
		}
	}
	return ""
}

// scenarioProblems checks every scenario file under base: its name is a frozen
// number or an item id whose item file exists, no two files share a name, and
// its heading starts with its name. It returns the names it found.
func scenarioProblems(base string) (names map[string]string, problems []string) {
	files, err := scenarioFiles(base)
	if err != nil {
		return nil, []string{err.Error()}
	}
	if len(files) == 0 {
		return nil, []string{scenariosDir + " holds no scenarios"}
	}
	names = map[string]string{}
	for _, f := range files {
		name, ok := strings.CutSuffix(filepath.Base(f), ".md")
		if !ok {
			problems = append(problems, f+": a scenario is a .md file")
			continue
		}
		if other, dup := names[name]; dup {
			problems = append(problems, "scenario "+name+": two files share the name, "+other+" and "+f)
			continue
		}
		names[name] = f
		switch m := itemScenario.FindStringSubmatch(name); {
		case frozen(name):
		case m != nil:
			if _, err := os.Stat(filepath.Join(base, "docs/work-items", m[1]+".md")); err != nil {
				problems = append(problems, "scenario "+name+" ("+f+"): no item docs/work-items/"+m[1]+".md")
			}
		default:
			problems = append(problems, "scenario "+name+" ("+f+"): a name is an item id (T-NNN or BUG-NNN, optionally -<slug>) or a frozen number (1 to "+strconv.Itoa(len(frozenScenarios))+")")
			continue // its heading is not checked against a name that is wrong
		}
		b, err := os.ReadFile(filepath.Join(base, f))
		if err != nil {
			problems = append(problems, err.Error())
			continue
		}
		h, sep := firstHeading(string(b)), ": "
		if frozen(name) {
			sep = ". "
		}
		if !strings.HasPrefix(h, name+sep) {
			problems = append(problems, "scenario "+name+" ("+f+"): its first heading is "+strconv.Quote(h)+", not \"# "+name+sep+"<use case>\"")
		}
	}
	return names, problems
}

// referenceFiles are the files whose references to scenarios are checked:
// the architecture views, the scenarios, and docs/process.md.
func referenceFiles(base string) []string {
	var out []string
	for _, g := range []string{"docs/architecture/*.md", "docs/process.md"} {
		m, _ := filepath.Glob(filepath.Join(base, g))
		for _, f := range m {
			rel, _ := filepath.Rel(base, f)
			out = append(out, filepath.ToSlash(rel))
		}
	}
	files, _ := scenarioFiles(base)
	return append(out, files...)
}

// referenceProblems checks every "scenario <name>" and every link into the
// scenarios in files (relative to base) against names.
func referenceProblems(base string, files []string, names map[string]string) (problems []string) {
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(base, f))
		if err != nil {
			problems = append(problems, err.Error())
			continue
		}
		src := string(b)
		for _, m := range scenarioRef.FindAllStringSubmatch(src, -1) {
			for _, n := range refSeparator.Split(m[1], -1) {
				if _, ok := names[n]; !ok {
					problems = append(problems, f+": "+strconv.Quote(m[0])+" names scenario "+n+", which does not exist")
				}
			}
		}
		for _, m := range mdLink.FindAllStringSubmatch(src, -1) {
			target, frag := m[1], m[2]
			if strings.Contains(target, "://") {
				continue
			}
			link := target
			if frag != "" {
				link += "#" + frag
			}
			p := f // a link with no path is to a heading of its own file
			if target != "" {
				p = filepath.ToSlash(filepath.Join(filepath.Dir(f), target))
			}
			switch {
			case strings.HasPrefix(p, scenariosDir+"/"):
				if _, err := os.Stat(filepath.Join(base, p)); err != nil {
					problems = append(problems, f+": link "+link+" names no scenario")
				}
			case p == "docs/architecture/scenarios.md" && frag != "":
				doc, _ := os.ReadFile(filepath.Join(base, p))
				if _, ok := brief.Heading(doc, frag); !ok {
					problems = append(problems, f+": link "+link+" names no heading of scenarios.md (a scenario is a file under "+scenariosDir+")")
				}
			}
		}
	}
	return problems
}

// citationProblems checks the tests the given files quote, as
// "- `file_test.go` `TestFunc` \"t.Run name\"", against the files under base.
func citationProblems(base string, files []string) (cites int, problems []string) {
	for _, f := range files {
		doc, err := os.ReadFile(filepath.Join(base, f))
		if err != nil {
			problems = append(problems, err.Error())
			continue
		}
		for _, c := range citedTest.FindAllStringSubmatch(string(doc), -1) {
			cites++
			file, fn, sub := c[1], c[2], c[3]
			b, err := os.ReadFile(filepath.Join(base, file))
			if err != nil {
				problems = append(problems, f+" cites "+file+": "+err.Error())
				continue
			}
			src := string(b)
			if !regexp.MustCompile(`(?m)^func ` + fn + `\(t \*testing\.T\)`).MatchString(src) {
				problems = append(problems, f+" cites "+fn+" in "+file+", which has no such test")
			}
			if sub != "" && !strings.Contains(src, `t.Run("`+sub+`"`) {
				problems = append(problems, f+" cites "+fn+" "+strconv.Quote(sub)+" in "+file+", which has no such t.Run")
			}
		}
	}
	return cites, problems
}

// scenarioDocs are the files that may quote tests: scenarios.md and every
// scenario file.
func scenarioDocs(t *testing.T, base string) []string {
	t.Helper()
	files, err := scenarioFiles(base)
	if err != nil {
		t.Fatal(err)
	}
	return append([]string{"docs/architecture/scenarios.md"}, files...)
}

// writeFiles writes path → content under base.
func writeFiles(t *testing.T, base string, files map[string]string) {
	t.Helper()
	for p, c := range files {
		full := filepath.Join(base, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// wantProblems fails unless each of want is in some problem and none of
// unwanted is.
func wantProblems(t *testing.T, problems []string, want, unwanted []string) {
	t.Helper()
	all := strings.Join(problems, "\n")
	for _, w := range want {
		if !strings.Contains(all, w) {
			t.Errorf("no problem names %q; problems:\n%s", w, all)
		}
	}
	for _, u := range unwanted {
		if strings.Contains(all, u) {
			t.Errorf("a problem names %q, which is fine; problems:\n%s", u, all)
		}
	}
}

func scenarioGit(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(nextIDEnv(),
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func mustGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := scenarioGit(t, dir, args...)
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return out
}

// copyTree copies the files under root/rel to dst/rel.
func copyTree(t *testing.T, dst, rel string) {
	t.Helper()
	err := filepath.WalkDir(filepath.Join(root, rel), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		r, _ := filepath.Rel(root, p)
		writeFiles(t, dst, map[string]string{r: string(b)})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestScenarios(t *testing.T) {
	t.Parallel()
	t.Run("T-030 AC-1: two branches that each add their item's scenario merge into the base one after the other with no conflict", func(t *testing.T) {
		readme := readDoc(t, "docs/architecture/README.md")
		if !strings.Contains(readme, "`docs/architecture/scenarios/<ID>.md`") {
			t.Fatal("docs/architecture/README.md does not say a new scenario is the file docs/architecture/scenarios/<ID>.md")
		}
		dir := t.TempDir()
		copyTree(t, dir, "docs/architecture")
		// The item files of the scenarios named by an item id, so the merged base checks.
		files, err := scenarioFiles(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			if m := itemScenario.FindStringSubmatch(strings.TrimSuffix(filepath.Base(f), ".md")); m != nil {
				writeFiles(t, dir, map[string]string{"docs/work-items/" + m[1] + ".md": ""})
			}
		}
		writeFiles(t, dir, map[string]string{
			"docs/work-items/T-901.md": "---\nid: T-901\n---\n",
			"docs/work-items/T-902.md": "---\nid: T-902\n---\n",
		})
		gitfixture.Init(t, dir, "-b", "main")
		mustGit(t, dir, "add", "-A")
		mustGit(t, dir, "commit", "-q", "-m", "base")
		for _, id := range []string{"T-901", "T-902"} {
			mustGit(t, dir, "switch", "-q", "-c", id, "main")
			writeFiles(t, dir, map[string]string{
				scenariosDir + "/" + id + ".md": "# " + id + ": a use case of " + id + "\n\n**Trigger.** something.\n",
			})
			mustGit(t, dir, "add", "-A")
			mustGit(t, dir, "commit", "-q", "-m", id)
		}
		mustGit(t, dir, "switch", "-q", "main")
		mustGit(t, dir, "merge", "-q", "--no-ff", "-m", "merge T-901", "T-901")
		if out, err := scenarioGit(t, dir, "merge-tree", "--write-tree", "main", "T-902"); err != nil {
			t.Fatalf("T-902 conflicts with a base that holds T-901: %v\n%s", err, out)
		}
		mustGit(t, dir, "merge", "-q", "--no-ff", "-m", "merge T-902", "T-902")
		names, problems := scenarioProblems(dir)
		if len(problems) > 0 {
			t.Errorf("the merged base's scenarios: %s", strings.Join(problems, "\n"))
		}
		for _, id := range []string{"T-901", "T-902"} {
			if _, ok := names[id]; !ok {
				t.Errorf("scenario %s is not on the merged base", id)
			}
		}

		// The control: two branches that append a section to the same place of
		// scenarios.md, as items did before, conflict; the check above can fail.
		for _, n := range []string{"28a", "28b"} {
			mustGit(t, dir, "switch", "-q", "-c", "old-"+n, "main")
			p := filepath.Join(dir, "docs/architecture/scenarios.md")
			b, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			doc := string(b) + "\n## 28. use case " + n + "\n"
			writeFiles(t, dir, map[string]string{"docs/architecture/scenarios.md": doc})
			mustGit(t, dir, "commit", "-q", "-am", n)
		}
		mustGit(t, dir, "switch", "-q", "main")
		mustGit(t, dir, "merge", "-q", "--no-ff", "-m", "merge 28a", "old-28a")
		if _, err := scenarioGit(t, dir, "merge-tree", "--write-tree", "main", "old-28b"); err == nil {
			t.Error("two insertions at the same place of scenarios.md merged cleanly; the check cannot see a conflict")
		}
	})

	t.Run("T-030 AC-2: a scenario's name is a frozen number or an item id with an item file, and no two scenarios share one", func(t *testing.T) {
		if _, problems := scenarioProblems(root); len(problems) > 0 {
			for _, p := range problems {
				t.Error(p)
			}
		}

		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{
			"docs/work-items/T-001.md":            "",
			"docs/work-items/BUG-002.md":          "",
			scenariosDir + "/3.md":                "# 3. a frozen one\n",
			scenariosDir + "/T-001.md":            "# T-001: an item's\n",
			scenariosDir + "/T-001-second.md":     "# T-001-second: its second use case\n",
			scenariosDir + "/BUG-002.md":          "# BUG-002: a bug's\n",
			scenariosDir + "/28.md":               "# 28. a new number\n",
			scenariosDir + "/03.md":               "# 03. a padded number\n",
			scenariosDir + "/T-999.md":            "# T-999: no item file\n",
			scenariosDir + "/t-001-lower.md":      "# t-001-lower: lower case\n",
			scenariosDir + "/runner.md":           "# runner: a word\n",
			scenariosDir + "/old/BUG-002.md":      "# BUG-002: the same name again\n",
			scenariosDir + "/T-001-heading.md":    "# T-002: a heading that names another\n",
			scenariosDir + "/T-001-no-heading.md": "no heading\n",
			scenariosDir + "/4.md":                "# 4: a frozen one with a colon\n",
			scenariosDir + "/T-001-dot.md":        "# T-001-dot. an item's with a dot\n",
			scenariosDir + "/.DS_Store":           "",
			scenariosDir + "/.17.md.swp":          "",
		})
		_, problems := scenarioProblems(dir)
		wantProblems(t, problems,
			[]string{"scenario 28 ", "scenario 03 ", "scenario T-999 ", "no item docs/work-items/T-999.md", "scenario t-001-lower ",
				"scenario runner ", "scenario BUG-002: two files share the name", "scenario T-001-heading ", "scenario T-001-no-heading ",
				`scenario 4 (docs/architecture/scenarios/4.md): its first heading is "4: a frozen one with a colon", not "# 4. <use case>"`,
				`scenario T-001-dot (docs/architecture/scenarios/T-001-dot.md): its first heading is "T-001-dot. an item's with a dot", not "# T-001-dot: <use case>"`},
			[]string{"scenario 3 ", "scenario T-001 ", "scenario T-001-second ", "DS_Store", "swp"})
		if len(problems) != 10 {
			t.Errorf("want 10 problems, got %d:\n%s", len(problems), strings.Join(problems, "\n"))
		}
	})

	t.Run("T-030 AC-3: a reference to a scenario in the views or process.md names one that exists", func(t *testing.T) {
		names, problems := scenarioProblems(root)
		if len(problems) > 0 {
			t.Fatalf("the scenarios: %s", strings.Join(problems, "\n"))
		}
		for _, p := range referenceProblems(root, referenceFiles(root), names) {
			t.Error(p)
		}

		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{
			"docs/work-items/T-001.md": "",
			scenariosDir + "/3.md":     "# 3. a frozen one\n\nAs in scenario T-001, and [the other](T-001.md); not [this](T-404.md).\n",
			scenariosDir + "/T-001.md": "# T-001: an item's\n\nScenario 3's step, then scenarios 3 and 98.\n",
			"docs/architecture/scenarios.md": "# Scenarios\n\n## The item's life\n\nSee scenario 3, [one](scenarios/3.md), [life](#the-items-life), [self](#17-the-ship-steps-known-parts-run-as-tools), " +
				"[old](scenarios.md#17-the-ship-steps-known-parts-run-as-tools) and [gone](scenarios/17.md).\n",
			"docs/architecture/logical-view.md":   "As in scenario 99 or 3, and scenario T-002; scenarios 3, 3, and 97.\n",
			scenariosDir + "/old/T-001-nested.md": "# T-001-nested: nested\n\nSee scenario 96 and [it](../3.md), not [this](../95.md).\n",
			"docs/process.md":                     "Read [scenario 3](architecture/scenarios/3.md) and [this](architecture/scenarios/T-003.md); scenario BUG-7.\n",
			"docs/decisions/D-001.md":             "History: scenario 77 is not checked.\n",
		})
		names, problems = scenarioProblems(dir)
		if len(problems) > 0 {
			t.Fatalf("fixture: %s", strings.Join(problems, "\n"))
		}
		problems = referenceProblems(dir, referenceFiles(dir), names)
		wantProblems(t, problems, []string{
			`docs/architecture/scenarios/3.md: link T-404.md names no scenario`,
			`docs/architecture/scenarios/T-001.md: "scenarios 3 and 98" names scenario 98`,
			`docs/architecture/scenarios.md: link scenarios.md#17-the-ship-steps-known-parts-run-as-tools names no heading`,
			`docs/architecture/scenarios.md: link scenarios/17.md names no scenario`,
			`docs/architecture/logical-view.md: "scenario 99 or 3" names scenario 99`,
			`docs/architecture/logical-view.md: "scenario T-002" names scenario T-002`,
			`docs/process.md: link architecture/scenarios/T-003.md names no scenario`,
			`docs/process.md: "scenario BUG-7" names scenario BUG-7`,
			`docs/architecture/scenarios.md: link #17-the-ship-steps-known-parts-run-as-tools names no heading`,
			`docs/architecture/logical-view.md: "scenarios 3, 3, and 97" names scenario 97`,
			`docs/architecture/scenarios/old/T-001-nested.md: "scenario 96" names scenario 96`,
			`docs/architecture/scenarios/old/T-001-nested.md: link ../95.md names no scenario`,
		}, []string{"scenario 3,", "scenario 77", "#the-items-life", "scenario T-001\"", "link scenarios/3.md", "names scenario 3,"})
		if len(problems) != 12 {
			t.Errorf("want 12 problems, got %d:\n%s", len(problems), strings.Join(problems, "\n"))
		}
	})

	t.Run("T-030 AC-4: a scenario file in the new layout that quotes a missing test fails the check", func(t *testing.T) {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{
			"x/a_test.go": "package x\n\nfunc TestReal(t *testing.T) {\n\tt.Run(\"real sub\", nil)\n}\n",
			scenariosDir + "/T-001.md": "# T-001: x\n\n" +
				"- `x/a_test.go` `TestReal` \"real sub\"\n" +
				"- `x/a_test.go` `TestGone`\n" +
				"- `x/a_test.go` `TestReal` \"gone sub\"\n" +
				"- `x/missing_test.go` `TestReal`\n",
			"docs/architecture/scenarios.md": "# Scenarios\n",
		})
		cites, problems := citationProblems(dir, scenarioDocs(t, dir))
		if cites != 4 {
			t.Errorf("want 4 cites read from the scenario file, got %d", cites)
		}
		wantProblems(t, problems, []string{
			"docs/architecture/scenarios/T-001.md cites TestGone in x/a_test.go, which has no such test",
			`docs/architecture/scenarios/T-001.md cites TestReal "gone sub" in x/a_test.go, which has no such t.Run`,
			"docs/architecture/scenarios/T-001.md cites x/missing_test.go",
		}, []string{`"real sub"`})
		if len(problems) != 3 {
			t.Errorf("want 3 problems, got %d:\n%s", len(problems), strings.Join(problems, "\n"))
		}
	})

	t.Run("T-030 AC-5: every numbered scenario keeps its number as its name and its heading from the base", func(t *testing.T) {
		for i, want := range frozenScenarios {
			n := strconv.Itoa(i + 1)
			b, err := os.ReadFile(filepath.Join(root, scenariosDir, n+".md"))
			if err != nil {
				t.Errorf("scenario %s: %v", n, err)
				continue
			}
			if got := firstHeading(string(b)); got != want {
				t.Errorf("scenario %s's heading is %q, the base's was %q", n, got, want)
			}
		}
		// The frozen list is the base's headings, when that commit is here.
		if _, err := scenarioGit(t, root, "cat-file", "-e", frozenBase+"^{commit}"); err != nil {
			t.Logf("base %s not in this clone (%v); the frozen list is not compared with it", frozenBase[:7], err)
		} else if out, err := scenarioGit(t, root, "show", frozenBase+":docs/architecture/scenarios.md"); err != nil {
			t.Fatalf("git show %s: %v\n%s", frozenBase[:7], err, out)
		} else {
			var base []string
			for _, l := range strings.Split(out, "\n") {
				if h, ok := strings.CutPrefix(l, "## "); ok && regexp.MustCompile(`^\d+\. `).MatchString(h) {
					base = append(base, h)
				}
			}
			if strings.Join(base, "\n") != strings.Join(frozenScenarios, "\n") {
				t.Errorf("the frozen list differs from the base's headings:\n%s", strings.Join(base, "\n"))
			}
		}
		// scenarios.md:779 on the base named 25 for the runner's lists, which are 26.
		doc := readDoc(t, "docs/architecture/scenarios.md")
		m := regexp.MustCompile(`the runner's lists are scenario (\d+)`).FindStringSubmatch(doc)
		if m == nil {
			return // the planned row was built and removed
		}
		if n, _ := strconv.Atoi(m[1]); n < 1 || n > len(frozenScenarios) || !strings.Contains(frozenScenarios[n-1], "runner runs a step's before and after tools") {
			t.Errorf("the runner's lists are scenario %s, which is not the runner's before and after tools", m[1])
		}
	})
}
