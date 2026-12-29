package statustest

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// emptyPartsBrief is factory brief T-1 --step <step> on a clone holding files,
// with an adapter that sets no read_first, plus extra adapter lines: the text
// the command prints, and what --json prints decoded, which must agree.
func emptyPartsBrief(t *testing.T, files map[string]string, extra, step string) (string, briefJSON) {
	t.Helper()
	dir := clone(t, files)
	tmp := t.TempDir()
	write(t, tmp, "factory.yml", "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\nforge: none\n"+extra)
	cfg := filepath.Join(tmp, "factory.yml")
	text := cliOK(t, dir, cfg, "brief", "T-1", "--step", step)
	var got briefJSON
	if err := json.Unmarshal([]byte(cliOK(t, dir, cfg, "--json", "brief", "T-1", "--step", step)), &got); err != nil {
		t.Fatal(err)
	}
	if text != got.Brief {
		t.Errorf("--step %s: the brief's text differs from --json's brief", step)
	}
	return text, got
}

const barePlan = "# T-1 plan\n\n## Stages\n\nThe whole item, test-first.\n"

func TestBriefSaysNoDecisionIsCited(t *testing.T) {
	t.Parallel()
	const none = "\n## Decisions it cites\n\nThe item and its plan cite no decision.\n"
	files := func(body string) map[string]string {
		return map[string]string{
			"docs/work-items/T-1.md":      item("T-1", "pending") + body,
			"docs/work-items/T-1/plan.md": barePlan,
			"docs/decisions/D-1.md":       "# D-1 — nobody cites it\n",
		}
	}
	t.Run("T-098 AC-1: an item and a plan that name no D-n give the build brief a Decisions it cites section saying they cite none, and --json a decisions part holding it", func(t *testing.T) {
		text, got := emptyPartsBrief(t, files(""), "decisions: docs/decisions\n", "build")
		if !strings.Contains(text, none) {
			t.Errorf("the brief does not say that no decision is cited:\n%s", text)
		}
		if part := readFirstTiles(t, got)["decisions"]; part != none {
			t.Errorf("decisions part %q, want %q", part, none)
		}
	})
	t.Run("a cited decision, found or not, is not said to be none", func(t *testing.T) {
		for _, cite := range []string{"D-1", "D-9"} {
			text, _ := emptyPartsBrief(t, files("\nAs "+cite+" says.\n"), "decisions: docs/decisions\n", "build")
			if strings.Contains(text, "cite no decision") || strings.Count(text, "\n## Decisions it cites\n") != 1 {
				t.Errorf("%s cited, and the brief reads:\n%s", cite, text)
			}
		}
	})
	t.Run("an adapter with no decisions, and a step that does not read them, have no such section", func(t *testing.T) {
		for _, c := range []struct{ extra, step string }{{"", "build"}, {"decisions: docs/decisions\n", "ship"}} {
			if text, _ := emptyPartsBrief(t, files(""), c.extra, c.step); strings.Contains(text, "## Decisions it cites") {
				t.Errorf("adapter %q, --step %s: the section is there", c.extra, c.step)
			}
		}
	})
}

func TestReadFirstFallsBackOnCitedFiles(t *testing.T) {
	t.Parallel()
	const greet, tests = "#!/bin/sh\necho hello\n", "#!/bin/sh\nset -e\n\necho ok\n"
	// files is the fixture: the scripts, a doc with a section, and T-1 and
	// its plan with these bodies.
	files := func(itemBody, planBody string) map[string]string {
		return map[string]string{
			"bin/greet":                   greet,
			"tests/run.sh":                tests,
			"docs/doc.md":                 readsDoc,
			"docs/work-items/T-1.md":      item("T-1", "pending") + itemBody,
			"docs/work-items/T-1/plan.md": barePlan + planBody,
		}
	}
	// listed is the read_first part's bullets, which must be --json's paths.
	listed := func(t *testing.T, got briefJSON) []string {
		t.Helper()
		var out []string
		for _, l := range strings.Split(readFirstTiles(t, got)["read_first"], "\n") {
			if e, ok := strings.CutPrefix(l, "- `"); ok {
				e, _, _ = strings.Cut(e, "`")
				out = append(out, e)
			}
		}
		if p := readFirstPaths(got); !slices.Equal(p, out) {
			t.Errorf("--json read_first %v, the brief lists %v", p, out)
		}
		return out
	}

	t.Run("T-098 AC-2: with no read-first list anywhere, the build brief lists the files the item then its plan cite that the ref holds, each sized, and not one it does not hold", func(t *testing.T) {
		text, got := emptyPartsBrief(t, files("\nChange `bin/greet`; `docs/gone.md` went away.\n", "\nRun `tests/run.sh:3`.\n"), "", "build")
		if l := listed(t, got); !slices.Equal(l, []string{"bin/greet", "tests/run.sh"}) {
			t.Fatalf("listed %v, want bin/greet then tests/run.sh", l)
		}
		if strings.Count(text, "\n## Read first\n") != 1 {
			t.Errorf("not one ## Read first section:\n%s", text)
		}
		for i, want := range []int{len(greet), len(tests)} {
			if f := got.ReadFirst[i]; f.Bytes == nil || *f.Bytes != int64(want) || f.Note != "" {
				t.Errorf("%s: %+v, want %d bytes and no note", f.Path, f, want)
			}
		}
	})

	t.Run("each form of citation is read, each file once, first mention first", func(t *testing.T) {
		for _, c := range []struct {
			name, item, plan string
			want             []string
		}{
			{"repeats and line ranges", "\n`tests/run.sh:1-3`, `bin/greet:2`, `tests/run.sh`\n", "\n`bin/greet`\n", []string{"tests/run.sh", "bin/greet"}},
			{"several lines, and a line with its column", "\n`tests/run.sh:1,3-4`\n", "\n`bin/greet:2:5`\n", []string{"tests/run.sh", "bin/greet"}},
			{"links resolve from the citing file", "\n[g](../../bin/greet)\n", "\n[t](../../../tests/run.sh:2) [no](../../bin/greet) [w](https://example.com/bin/greet) [h](#top)\n", []string{"bin/greet", "tests/run.sh"}},
			{"a heading that resolves is a section, one that does not is the file", "\n`docs/doc.md#B`\n", "\n`docs/doc.md#Nope`\n", []string{"docs/doc.md#B", "docs/doc.md"}},
			{"a path from the root written with ./", "\n`./bin/greet`\n", "", []string{"bin/greet"}},
			// git ends its cat-file on a path outside the repository.
			{"paths outside the repository, a directory and a command", "\n`../x`, [y](../../../y), `/etc/hosts`, `..`, `bin/`, `make`, `bin/greet`\n", "", []string{"bin/greet"}},
		} {
			_, got := emptyPartsBrief(t, files(c.item, c.plan), "", "build")
			if l := listed(t, got); !slices.Equal(l, c.want) {
				t.Errorf("%s: listed %v, want %v", c.name, l, c.want)
			}
			if c.want[0] == "docs/doc.md#B" && !strings.Contains(readFirstTiles(t, got)["section docs/doc.md#B"], "b text") {
				t.Errorf("%s: the cited section is not copied in", c.name)
			}
		}
	})

	t.Run("every item step that reads read_first falls back, the plan step on the item alone", func(t *testing.T) {
		f := func() map[string]string { return files("\n`bin/greet`\n", "\n`tests/run.sh`\n") }
		for step, want := range map[string][]string{
			"judge-tests": {"bin/greet", "tests/run.sh"},
			"ship":        {"bin/greet", "tests/run.sh"},
			"plan":        {"bin/greet"},
		} {
			_, got := emptyPartsBrief(t, f(), "", step)
			if l := listed(t, got); !slices.Equal(l, want) {
				t.Errorf("--step %s: listed %v, want %v", step, l, want)
			}
		}
	})

	t.Run("a list from the adapter, the item or the plan is left as it is", func(t *testing.T) {
		cites := "\n`bin/greet`\n"
		byItem := files(cites, cites)
		byItem["docs/work-items/T-1.md"] = readsItem("feature", "reads: [docs/doc.md]\n") + cites
		for name, c := range map[string]struct {
			files map[string]string
			extra string
		}{
			"adapter": {files(cites, cites), "read_first: [docs/doc.md]\n"},
			"item":    {byItem, ""},
			"plan":    {files(cites, cites+"\n## Read first\n\n- `docs/doc.md`\n"), ""},
		} {
			_, got := emptyPartsBrief(t, c.files, c.extra, "build")
			if l := listed(t, got); !slices.Equal(l, []string{"docs/doc.md"}) {
				t.Errorf("a list from the %s: listed %v, want docs/doc.md alone", name, l)
			}
		}
	})

	t.Run("T-098 AC-3: an item and a plan that name no file the ref holds still give the build brief a Read first section, saying nobody names a file to read first, and --json an empty read_first", func(t *testing.T) {
		for _, body := range []string{"", "\n`docs/gone.md`\n"} {
			text, got := emptyPartsBrief(t, files(body, ""), "", "build")
			const none = "\n## Read first\n\nThe adapter, the item and its plan name no file to read first.\n"
			if !strings.Contains(text, none) {
				t.Errorf("item body %q: the brief does not say that no file is named:\n%s", body, text)
			}
			if part := readFirstTiles(t, got)["read_first"]; part != none {
				t.Errorf("item body %q: read_first part %q, want %q", body, part, none)
			}
			if got.ReadFirst == nil || len(got.ReadFirst) != 0 {
				t.Errorf("item body %q: --json read_first %v, want []", body, got.ReadFirst)
			}
		}
	})
}
