package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

// T-146's acceptance test for AC-4, written before the build from the item
// and its plan.

// t146Claude stands in for every session of the run. A judge session runs in
// <out>/cases/<case>/repo-worktrees/<ID>: it answers with the verdict word
// $FAKE_DIR/<case>.verdict holds, or not at all when there is no such file,
// and prints a stream whose init event names the model $FAKE_DIR/<case>.id
// holds, or no init event when there is none. Its usage always lists another
// model too. A grader prints one object, as --output-format json does, and
// names a model of its own in it.
const t146Claude = `#!/bin/sh
first=$(head -n 1)
cat > /dev/null
case "$first" in
"# judge-eval grade"*)
  printf -- '---\nnamed: yes\n---\nit does\n' > grade.md
  echo '{"type":"result","session_id":"g","total_cost_usd":0.1,"num_turns":1,"is_error":false,"result":"done","modelUsage":{"claude-sonnet-5-6":{"inputTokens":5}}}'
  exit 0 ;;
esac
name=$(basename "$(dirname "$(dirname "$PWD")")")
if [ -f "$FAKE_DIR/$name.verdict" ]; then
  mkdir -p docs/work-items/T-1/judgments
  case "$(cat "$FAKE_DIR/$name.verdict")" in
  fail) echo '{"verdict":"fail","body":"no","findings":[{"severity":"Important","text":"the defect"}]}' ;;
  *) echo '{"verdict":"pass","body":"All criteria hold.","findings":[]}' ;;
  esac > docs/work-items/T-1/judgments/tests.answer.json
fi
echo '{"type":"system","subtype":"hook_started","session_id":"s-146"}'
[ -f "$FAKE_DIR/$name.id" ] && echo "{\"type\":\"system\",\"subtype\":\"init\",\"session_id\":\"s-146\",\"model\":\"$(cat "$FAKE_DIR/$name.id")\"}"
echo '{"type":"result","subtype":"success","session_id":"s-146","total_cost_usd":0.25,"num_turns":1,"is_error":false,"result":"done","modelUsage":{"claude-haiku-5-5":{"inputTokens":9000,"outputTokens":9000},"claude-opus-5-6":{"inputTokens":1,"outputTokens":1}}}'
`

func TestAcceptanceT146JudgeEvalReport(t *testing.T) {
	t.Parallel()
	t.Run("T-146 AC-4: make judge-eval's report.json gives, for each case it ran, the exact id the judged step's session ran on, beside the model it gives today", func(t *testing.T) {
		t.Parallel()
		fakeDir, _, env := evalEnv(t)
		if err := testbin.WriteFile(filepath.Join(fakeDir, "claude"), []byte(t146Claude), 0o755); err != nil {
			t.Fatal(err)
		}
		src, _, built := sourceRepo(t)
		evals := t.TempDir()
		// id is what the case's judge session says it started on; empty, it
		// says nothing and the report has no key.
		cases := map[string]struct{ kind, verdict, id, result string }{
			"a-new":       {"control", "pass", "claude-opus-5-6", "clean"},
			"b-old":       {"control", "pass", "claude-opus-5-5", "clean"},
			"c-graded":    {"incident", "fail", "claude-opus-5-5", "flagged"},
			"d-noverdict": {"control", "", "claude-opus-5-6", "error"},
			"e-silent":    {"control", "pass", "", "clean"},
		}
		for name, c := range cases {
			key := ""
			if c.kind == "incident" {
				key = "the defect"
			}
			evalCase(t, evals, "tune", name, src, built, c.kind, key)
			if c.verdict != "" {
				write(t, filepath.Join(fakeDir, name+".verdict"), c.verdict)
			}
			if c.id != "" {
				write(t, filepath.Join(fakeDir, name+".id"), c.id)
			}
		}
		// A case that never ran a session has no id to give.
		evalCase(t, evals, "tune", "f-skipped", filepath.Join(t.TempDir(), "nowhere"), built, "control", "")

		out := filepath.Join(t.TempDir(), "out")
		if _, stderr, err := run(t, env, "-evals", evals, "-judge", "tests", "-set", "tune", "-out", out); err != nil {
			t.Fatalf("%v\n%s", err, stderr)
		}
		b, err := os.ReadFile(filepath.Join(out, "report.json"))
		if err != nil {
			t.Fatal(err)
		}
		var rep struct {
			Cases []map[string]any `json:"cases"`
		}
		if err := json.Unmarshal(b, &rep); err != nil {
			t.Fatalf("report.json: %v\n%s", err, b)
		}
		if len(rep.Cases) != len(cases)+1 {
			t.Fatalf("%d cases, want %d:\n%s", len(rep.Cases), len(cases)+1, b)
		}
		for _, got := range rep.Cases {
			name, _ := got["name"].(string)
			id, has := got["model_id"]
			want, ran := cases[name]
			if !ran {
				if got["result"] != "skipped" || has {
					t.Errorf("case %s: result %v, model_id %v; want skipped and no key", name, got["result"], id)
				}
				continue
			}
			if got["result"] != want.result {
				t.Errorf("case %s: result %v, want %s (%v)", name, got["result"], want.result, got["reason"])
			}
			if got["model"] != "opus" {
				t.Errorf("case %s: model %v, want the alias opus", name, got["model"])
			}
			switch {
			case want.id == "" && has:
				t.Errorf("case %s: model_id %v, want no key: its session named no model", name, id)
			case want.id != "" && id != want.id:
				t.Errorf("case %s: model_id %v (present %v), want %s", name, id, has, want.id)
			}
		}
		if t.Failed() {
			t.Logf("report.json:\n%s", strings.TrimSpace(string(b)))
		}
	})
}
