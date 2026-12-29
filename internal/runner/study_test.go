package runner

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/gitcat"
	"github.com/GermanDZ/software-factory/internal/product"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// A fake session for a study: it tells the walk's prompt from the
// analyst's by its first line. A walk appends "walk <journey> <persona>"
// to calls and writes a record, unless $STUDY_NORECORD names the pair as
// <journey>.<persona>. The analyst appends "study", keeps its prompt and
// its arguments, and, as $STUDY_MODE says, writes the report with a row
// for every journey, persona and expectation the prompt lists (report),
// the same without J-02 owner E-1 (norow), or nothing (none). With
// $STUDY_FILE set it also commits a new item on a local docs/T-9-file.
const fakeStudy = `#!/bin/sh
cat > "$STUDY_OUT/in.md"
first=$(head -n 1 "$STUDY_OUT/in.md")
case "$first" in
"# sf-walk")
	j=$(grep -o 'Do J-[0-9]*' "$STUDY_OUT/in.md" | head -n 1 | cut -c4-)
	p=$(grep -m 1 '^id: ' "$STUDY_OUT/in.md" | cut -c5-)
	echo "walk $j $p" >> "$STUDY_OUT/calls"
	case " $STUDY_NORECORD " in
	*" $j.$p "*) ;;
	*) printf '## What I did\n\nI did %s as %s.\n' "$j" "$p" > record.md ;;
	esac
	echo '{"session_id":"w","total_cost_usd":0.1,"num_turns":1,"is_error":false,"result":"walked"}'
	exit 0
	;;
esac
echo study >> "$STUDY_OUT/calls"
n=$(grep -c study "$STUDY_OUT/calls")
cp "$STUDY_OUT/in.md" "$STUDY_OUT/study-prompt-$n.md"
for a in "$@"; do echo "$a"; done > "$STUDY_OUT/study-args-$n"
date=$(sed -n 's/^.<date>. is \([0-9-]*\) .*/\1/p' "$STUDY_OUT/in.md" | head -n 1)
if [ -n "$STUDY_FILE" ]; then
	git worktree add -q --no-track -B docs/T-9-file "$STUDY_OUT/filewt-$n" origin/main >/dev/null 2>&1
	mkdir -p "$STUDY_OUT/filewt-$n/docs/work-items"
	printf -- '---\nid: T-9\ntitle: a finding\nstatus: pending\nkind: feature\npriority: low\nacceptance: ["AC-1 x"]\n---\n' > "$STUDY_OUT/filewt-$n/docs/work-items/T-9.md"
	git -C "$STUDY_OUT/filewt-$n" add -A && git -C "$STUDY_OUT/filewt-$n" commit -qm "docs(T-9): file"
	git worktree remove --force "$STUDY_OUT/filewt-$n"
fi
if [ "$STUDY_MODE" != none ]; then
	wt="$STUDY_OUT/wt-$n"
	git worktree add -q --no-track -B "docs/study-$date" "$wt" "origin/docs/study-$date" >/dev/null 2>&1
	mkdir -p "$wt/docs/product/studies/$date"
	{
		echo "Analysis $n."; echo; echo "## Expectations"; echo
		echo "| Journey | Persona | Expectation | Kind | Walks | Data | Last study |"
		echo "|---|---|---|---|---|---|---|"
		awk '/^## The journeys/{on=1} /^## The records/{on=0}
			on && /^### J-/{j=$2; sub(":","",j)}
			on && /^Personas: /{p=$0; sub("Personas: ","",p); sub("[.]$","",p); gsub(" ","",p)}
			on && /^- E-[0-9]+ \[/{k=split(p,ps,","); for(i=1;i<=k;i++) print "| " j " | " ps[i] " | " $2 " | x | met | - | new |"}' "$STUDY_OUT/in.md"
	} > "$wt/report.tmp"
	if [ "$STUDY_MODE" = norow ]; then grep -v '| J-02 | owner | E-1 |' "$wt/report.tmp"; else cat "$wt/report.tmp"; fi > "$wt/docs/product/studies/$date/report.md"
	rm "$wt/report.tmp"
	git -C "$wt" add -A && git -C "$wt" commit -qm "docs(study-$date): report"
	git worktree remove --force "$wt"
fi
echo '{"session_id":"s","total_cost_usd":0.5,"num_turns":3,"is_error":false,"result":"analysed"}'
`

type studyFixture struct {
	root, dir, out, tmp string
	r                   *Runner
}

// studyRepo is bugRepo with a base holding personas owner and reviewer,
// journey J-01 (owner and reviewer; E-1 outcome, E-2 experience) and J-02
// (owner; E-1 experience), product.repeats 2 and a stage command that
// marks that it ran; yml is added to the adapter, env to the fake's.
func studyRepo(t *testing.T, yml string, env ...string) studyFixture {
	t.Helper()
	root, dir := bugRepo(t)
	f := studyFixture{root: root, dir: dir, out: filepath.Join(root, "out"), tmp: filepath.Join(root, "t")}
	for _, d := range []string{f.out, f.tmp} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		"docs/product/personas/owner.md":    "---\nid: owner\nname: The owner\n---\n\nRuns the factory.\n",
		"docs/product/personas/reviewer.md": "---\nid: reviewer\nname: A reviewer\n---\n\nReads pull requests.\n",
		"docs/product/journeys/J-01.md":     "---\nid: J-01\ntitle: Do J-01\npersonas: [owner, reviewer]\nseed: empty\nexpectations:\n  - \"E-1 [outcome] ONE-OUTCOME an item exists\"\n  - \"E-02 [experience] ONE-EXPERIENCE it felt quick\"\n---\n\nI want an idea filed.\n",
		"docs/product/journeys/J-02.md":     "---\nid: J-02\ntitle: Do J-02\npersonas: [owner]\nseed: empty\nexpectations:\n  - \"E-1 [experience] TWO-EXPERIENCE the roadmap reads\"\n---\n\nI want to see the roadmap.\n",
	}
	for p, body := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, p), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "product")
	sh(t, dir, "git", "push", "-q", "origin", "main")
	fake := filepath.Join(root, "claude")
	if err := testbin.WriteFile(fake, []byte(fakeStudy), 0o755); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(yml, "product:") {
		yml += "product: {dir: docs/product, repeats: 2}\n"
	}
	full := "forge: none\njudges: []\ncommands:\n  stage: 'touch \"$STUDY_T/staged\"; echo run it here'\n  product_data: 'echo data-ok'\n" + yml
	a, err := adapter.Parse([]byte(full), "factory.yml")
	if err != nil {
		t.Fatal(err)
	}
	day, _ := time.ParseInLocation("2006-01-02", walkDay, time.Local)
	f.r = &Runner{Root: dir, Claude: fake, Env: append([]string{"STUDY_OUT=" + f.out, "STUDY_MODE=report"}, env...),
		Environ: append(os.Environ(), "STUDY_T="+f.tmp), Now: func() time.Time { return day.Add(10 * time.Hour) },
		Engine: func() (*state.Engine, error) { c := *a; return state.New(dir, &c, nil) }}
	return f
}

func (f studyFixture) calls(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(f.out, "calls"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

func (f studyFixture) file(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(f.out, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// studyLines is the run log's study lines.
func (f studyFixture) studyLines(t *testing.T) []Entry {
	t.Helper()
	var out []Entry
	for _, e := range (walkFixture{r: f.r}).entries(t) {
		if e.Step == "study" {
			out = append(out, e)
		}
	}
	return out
}

const studyReport = "docs/product/studies/" + walkDay + "/report.md"

func TestStudy(t *testing.T) {
	t.Parallel()
	t.Run("T-081 AC-1: the analyst's prompt tells it to end each finding's filing sentence with (finding <date>/F-n) and to file that sentence as written", func(t *testing.T) {
		t.Parallel()
		f := studyRepo(t, "")
		if _, err := f.r.Study(context.Background(), StudyOptions{}); err != nil {
			t.Fatal(err)
		}
		prompt := f.file(t, "study-prompt-1.md")
		for _, s := range []string{"ending `(finding <date>/F-n)`", "(finding <date>/F-1)", "`(finding <date>/F-n)` included", "`declined: <reason>`"} {
			if !strings.Contains(prompt, s) {
				t.Errorf("the analyst's prompt lacks %q:\n%s", s, prompt)
			}
		}
	})
	t.Run("T-080 AC-2: factory study runs one walk for each journey, persona and repeat factory journeys lists, then one analyst session whose prompt names every journey with its expectations, every record and data file the walks committed, the walks that left none, and the last study's report on the base (or says there is none)", func(t *testing.T) {
		t.Parallel()
		f := studyRepo(t, "", "STUDY_NORECORD=J-01.reviewer")
		if _, err := f.r.Study(context.Background(), StudyOptions{}); err != nil {
			t.Fatal(err)
		}
		// factory journeys' total, from the base as it reads it.
		cat := gitcat.New(f.dir)
		defer cat.Close()
		p, err := product.Load(cat, "refs/remotes/origin/main", "docs/product")
		if err != nil {
			t.Fatal(err)
		}
		total := 0
		for _, j := range p.Journeys {
			total += j.Walks(2)
		}
		calls := f.calls(t)
		if len(calls) != total+1 || total != 6 || calls[len(calls)-1] != "study" {
			t.Fatalf("calls %q, want %d walks then the analyst", calls, total)
		}
		want := map[string]int{"walk J-01 owner": 2, "walk J-01 reviewer": 2, "walk J-02 owner": 2}
		for _, c := range calls[:total] {
			want[c]--
		}
		for c, n := range want {
			if n != 0 {
				t.Errorf("%s ran %d times too few: %q", c, n, calls)
			}
		}
		prompt := f.file(t, "study-prompt-1.md")
		if !strings.HasPrefix(prompt, "# sf-study\n") {
			t.Errorf("the analyst's prompt is not sf-study's:\n%.200s", prompt)
		}
		dir := "docs/product/studies/" + walkDay
		for _, s := range []string{
			"### J-01: Do J-01", "Personas: owner, reviewer.", "- E-1 [outcome] ONE-OUTCOME an item exists", "- E-02 [experience] ONE-EXPERIENCE it felt quick",
			"### J-02: Do J-02", "- E-1 [experience] TWO-EXPERIENCE the roadmap reads",
			dir + "/walks/J-01.owner.1.md", dir + "/walks/J-01.owner.2.md", dir + "/walks/J-02.owner.1.md", dir + "/walks/J-02.owner.2.md",
			dir + "/data/J-01.owner.1.txt", dir + "/data/J-02.owner.2.txt",
			"- J-01 reviewer: 0 of 2 walks left a record", "J-01 reviewer walk 1: walk J-01 reviewer: no record", "J-01 reviewer walk 2:",
			"There is no earlier study on origin/main: every row's last study is new.",
			"docs/study-" + walkDay, "refs/remotes/origin/docs/study-" + walkDay,
		} {
			if !strings.Contains(prompt, s) {
				t.Errorf("the analyst's prompt lacks %q:\n%s", s, prompt)
			}
		}
		if strings.Contains(prompt, "J-01.reviewer.1.md") || strings.Contains(prompt, "Every walk left a record.") {
			t.Errorf("the prompt names a record no walk left:\n%s", prompt)
		}

		// A second study, on a base holding an earlier report (and a
		// later-named directory with none), names that report.
		g := studyRepo(t, "")
		for p, body := range map[string]string{"docs/product/studies/2026-11-20/report.md": "old\n", "docs/product/studies/2026-11-19/report.md": "older\n", "docs/product/studies/2026-11-21/notes.md": "x\n"} {
			if err := os.MkdirAll(filepath.Dir(filepath.Join(g.dir, p)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(g.dir, p), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		sh(t, g.dir, "git", "add", "-A")
		sh(t, g.dir, "git", "commit", "-qm", "an earlier study")
		sh(t, g.dir, "git", "push", "-q", "origin", "main")
		if _, err := g.r.Study(context.Background(), StudyOptions{}); err != nil {
			t.Fatal(err)
		}
		prompt = g.file(t, "study-prompt-1.md")
		if !strings.Contains(prompt, "`docs/product/studies/2026-11-20/report.md`, on the base") || strings.Contains(prompt, "no earlier study") || !strings.Contains(prompt, "Every walk left a record.") {
			t.Errorf("the prompt does not name the last study:\n%s", prompt)
		}
	})
	t.Run("T-080 AC-3: factory study succeeds only when origin's docs/study-<date> holds <product.dir>/studies/<date>/report.md with a table row for every expectation of every journey and persona; an analyst that leaves none, or leaves a report missing a row, is stuck with one run-log line", func(t *testing.T) {
		t.Parallel()
		f := studyRepo(t, "")
		path, err := f.r.Study(context.Background(), StudyOptions{})
		if err != nil || path != studyReport {
			t.Fatalf("Study = %q, %v; want %s", path, err, studyReport)
		}
		sh(t, f.dir, "git", "show", "refs/remotes/origin/docs/study-"+walkDay+":"+studyReport)
		es := (walkFixture{r: f.r}).entries(t)
		if last := es[len(es)-1]; last.Step != "study" || last.Outcome != "advanced" || last.Item != "-" {
			t.Errorf("the run log's last line is %+v, want - study advanced", last)
		}
		// Run again with no new report: the earlier one is not this run's.
		f.r.Env = append(f.r.Env, "STUDY_MODE=none")
		if _, err := f.r.Study(context.Background(), StudyOptions{}); err == nil || !strings.Contains(err.Error(), "no new report at "+studyReport) {
			t.Errorf("a rerun that wrote no report: %v", err)
		}

		for _, c := range []struct{ mode, norecord, want string }{
			{"none", "", "no new report at " + studyReport + " on origin/docs/study-" + walkDay},
			{"norow", "", "the report has no row for J-02 owner E-1"},
			{"report", "J-01.owner J-01.reviewer J-02.owner", "no walk left a record on origin/docs/study-" + walkDay},
		} {
			t.Run(c.mode+c.norecord, func(t *testing.T) {
				t.Parallel()
				f := studyRepo(t, "", "STUDY_MODE="+c.mode, "STUDY_NORECORD="+c.norecord)
				_, err := f.r.Study(context.Background(), StudyOptions{})
				if err == nil || !strings.Contains(err.Error(), c.want) {
					t.Errorf("err %v, want %q", err, c.want)
				}
				lines := f.studyLines(t)
				if len(lines) != 1 || lines[0].Outcome != "stuck" || !strings.Contains(lines[0].Error, c.want) {
					t.Errorf("study lines %+v, want one stuck line", lines)
				}
				es := (walkFixture{r: f.r}).entries(t)
				if len(es) != 7 || es[len(es)-1].Step != "study" {
					t.Errorf("run log %+v, want the six walks' lines, then the study's", es)
				}
				if c.norecord != "" && strings.Contains(strings.Join(f.calls(t), " "), "study") {
					t.Errorf("the analyst ran with no record: %q", f.calls(t))
				}
			})
		}
	})

	t.Run("T-080 AC-4: with product.filings unset or 0 the analyst's prompt tells it to file nothing and to write each finding with the sentence that would file it, and the session is started without factory among its allowed commands; with product.filings: 3 the prompt tells it to file at most three with factory file and to list the rest", func(t *testing.T) {
		t.Parallel()
		tools := "session:\n  allowed_tools: [\"Bash(factory:*)\", \"Bash(go:*)\"]\n"
		// One journey, one repeat: the adapter's product line is replaced.
		for _, c := range []struct {
			name, product string
			observe       bool
		}{
			{"filings unset", "product: {dir: docs/product, repeats: 1}\n", true},
			{"filings 0", "product: {dir: docs/product, repeats: 1, filings: 0}\n", true},
			{"filings 3", "product: {dir: docs/product, repeats: 1, filings: 3}\n", false},
		} {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				f := studyRepo(t, tools+c.product, "STUDY_FILE=1")
				f.r.AllowCommands = []string{"factory"}
				if _, err := f.r.Study(context.Background(), StudyOptions{Journey: "J-02"}); err != nil {
					t.Fatal(err)
				}
				prompt := f.file(t, "study-prompt-1.md")
				args := "\n" + f.file(t, "study-args-1")
				has := func(flag, rule string) bool { return strings.Contains(args, "\n"+flag+"\n"+rule+"\n") }
				if !has("--allowedTools", "Bash(go:*)") {
					t.Errorf("the session lost Bash(go:*):%s", args)
				}
				remote, _ := exec.Command("git", "-C", f.dir, "ls-remote", "origin", "refs/heads/docs/T-9-file").Output()
				filed := strings.Contains(string(remote), "docs/T-9-file")
				if c.observe {
					for _, s := range []string{"## Filings", "file nothing", "the sentence that would file it"} {
						if !strings.Contains(prompt, s) {
							t.Errorf("the prompt lacks %q:\n%s", s, prompt)
						}
					}
					if has("--allowedTools", "Bash(factory:*)") || !has("--disallowedTools", "Bash(factory:*)") || !has("--disallowedTools", "Bash(./bin/factory:*)") || !has("--disallowedTools", "Bash(bin/factory:*)") {
						t.Errorf("an observed study's session may run factory:%s", args)
					}
					if filed {
						t.Error("an observed study's filing was pushed")
					}
					return
				}
				for _, s := range []string{"## Filings", "at most 3", "factory file", "list the rest"} {
					if !strings.Contains(prompt, s) {
						t.Errorf("the prompt lacks %q:\n%s", s, prompt)
					}
				}
				if strings.Contains(prompt, "file nothing") {
					t.Errorf("the prompt says to file nothing:\n%s", prompt)
				}
				if !has("--allowedTools", "Bash(factory:*)") || has("--disallowedTools", "Bash(factory:*)") {
					t.Errorf("a study with filings 3 may not run factory:%s", args)
				}
				if !filed {
					t.Error("the filing branch the analyst left is not on origin")
				}
			})
		}
	})

	t.Run("T-080 AC-5: factory study --journey J-01 walks only that journey, and factory study --analyze <date> starts no walk and runs the analyst on the walks that date's branch already holds", func(t *testing.T) {
		t.Parallel()
		f := studyRepo(t, "")
		if _, err := f.r.Study(context.Background(), StudyOptions{Journey: "J-01"}); err != nil {
			t.Fatal(err)
		}
		calls := f.calls(t)
		if len(calls) != 5 || calls[4] != "study" {
			t.Fatalf("calls %q, want four walks of J-01 and the analyst", calls)
		}
		for _, c := range calls[:4] {
			if !strings.HasPrefix(c, "walk J-01 ") {
				t.Errorf("--journey J-01 walked %q", c)
			}
		}
		prompt := f.file(t, "study-prompt-1.md")
		if !strings.Contains(prompt, "- J-02 owner: 0 of 2 walks left a record") || !strings.Contains(prompt, "### J-02: Do J-02") {
			t.Errorf("the analyst's prompt does not list J-02 as not walked:\n%s", prompt)
		}

		if err := os.Remove(filepath.Join(f.tmp, "staged")); err != nil {
			t.Fatal(err)
		}
		// The base moves after the walks, adding an expectation no walk was
		// judged against: --analyze reads the commit the walks ran on.
		walked := strings.TrimSpace(string(must(exec.Command("git", "-C", f.dir, "rev-parse", "origin/main").Output())))
		j01 := filepath.Join(f.dir, "docs/product/journeys/J-01.md")
		b, err := os.ReadFile(j01)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(j01, []byte(strings.Replace(string(b), "---\n\nI want", "  - \"E-3 [outcome] LATER-EXPECTATION\"\n---\n\nI want", 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		sh(t, f.dir, "git", "commit", "-qam", "a later expectation")
		sh(t, f.dir, "git", "push", "-q", "origin", "main")
		path, err := f.r.Study(context.Background(), StudyOptions{Analyze: walkDay})
		if err != nil || path != studyReport {
			t.Fatalf("--analyze = %q, %v", path, err)
		}
		if calls := f.calls(t); len(calls) != 6 || calls[5] != "study" {
			t.Errorf("--analyze ran %q, want the analyst alone", calls[5:])
		}
		if _, err := os.Stat(filepath.Join(f.tmp, "staged")); err == nil {
			t.Error("--analyze ran the stage command")
		}
		prompt = f.file(t, "study-prompt-2.md")
		dir := "docs/product/studies/" + walkDay
		for _, s := range []string{dir + "/walks/J-01.owner.1.md", dir + "/walks/J-01.reviewer.2.md", dir + "/data/J-01.owner.2.txt", "- J-02 owner: 0 of 2 walks left a record", "The base's commit `" + walked + "`"} {
			if !strings.Contains(prompt, s) {
				t.Errorf("the --analyze prompt lacks %q:\n%s", s, prompt)
			}
		}
		if strings.Contains(prompt, "LATER-EXPECTATION") {
			t.Errorf("the --analyze prompt holds an expectation the base gained after the walks:\n%s", prompt)
		}
		if n := strings.Count(prompt, dir+"/walks/"); n != 4 {
			t.Errorf("the --analyze prompt names %d records, want the branch's 4:\n%s", n, prompt)
		}

		for _, c := range []struct {
			o    StudyOptions
			want string
		}{
			{StudyOptions{Analyze: "2026-11-30"}, "no study branch docs/study-2026-11-30 on origin"},
			{StudyOptions{Analyze: "30-11-2026"}, "--analyze takes a date YYYY-MM-DD"},
			{StudyOptions{Journey: "J-9"}, "journey J-9 is not under docs/product/journeys"},
			{StudyOptions{Journey: "J-1"}, "journey J-1 is not under docs/product/journeys"},
		} {
			if _, err := f.r.Study(context.Background(), c.o); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("%+v: err %v, want %q", c.o, err, c.want)
			}
		}
		if calls := f.calls(t); len(calls) != 6 {
			t.Errorf("a refused study started a session: %q", calls[6:])
		}
	})
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}
