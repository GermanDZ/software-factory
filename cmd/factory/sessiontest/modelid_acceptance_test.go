package sessiontest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

// T-146's acceptance tests for AC-1 to AC-3, written before the build from
// the item and its plan: the built binary runs a step with a fake claude
// that prints a stream, and the clone's run log is read as raw JSON, so a
// key that is absent is told from one that is empty.

// t146Hook is a hook's event, which comes before the init event when the
// operator has hooks.
const t146Hook = `{"type":"system","subtype":"hook_started","hook_name":"SessionStart","session_id":"s-146"}`

// t146Init is the event a session says its model in.
func t146Init(model string) string {
	return `{"type":"system","subtype":"init","session_id":"s-146","model":"` + model + `","tools":["Bash"]}`
}

// t146Said is a message of the session, or of a subagent when parent names
// the tool call that started it.
func t146Said(model, parent string) string {
	p := "null"
	if parent != "" {
		p = `"` + parent + `"`
	}
	return `{"type":"assistant","message":{"model":"` + model + `","content":[{"type":"text","text":"working"}]},"parent_tool_use_id":` + p + `,"session_id":"s-146"}`
}

// t146Result is the result event, with usage as its modelUsage.
func t146Result(usage string) string {
	return `{"type":"result","subtype":"success","is_error":false,"session_id":"s-146","total_cost_usd":0.5,"num_turns":2,"result":"done","modelUsage":{` + usage + `}}`
}

func t146Usage(model, in string) string {
	return `"` + model + `":{"inputTokens":` + in + `,"outputTokens":` + in + `,"cacheReadInputTokens":` + in + `,"cacheCreationInputTokens":` + in + `}`
}

// t146Fake puts a claude in a new directory. A new session prints first; it
// builds BUG-1 when resumed is empty. Otherwise it leaves the bug unbuilt,
// and the resumed session builds it and prints resumed.
func t146Fake(t *testing.T, first, resumed []string) string {
	t.Helper()
	dir := t.TempDir()
	plugWrite(t, filepath.Join(dir, "first"), strings.Join(first, "\n")+"\n")
	plugWrite(t, filepath.Join(dir, "resumed"), strings.Join(resumed, "\n")+"\n")
	build := `printf 'package x\n// t.Run("BUG-1 AC-1: fixed")\n' > x_test.go
git add -A && git commit -qm "fix(x): BUG-1"
`
	script := "#!/bin/sh\ncat > /dev/null\n"
	if len(resumed) == 0 {
		script += build + "cat '" + dir + "/first'\n"
	} else {
		script += "case \" $* \" in\n*\" --resume \"*)\n" + build + "cat '" + dir + "/resumed' ;;\n*) cat '" + dir + "/first' ;;\nesac\n"
	}
	if err := testbin.WriteFile(filepath.Join(dir, "claude"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// t146Step runs factory step BUG-1 with the fake and returns the clone, its
// environment, and the run log's start and ending lines.
func t146Step(t *testing.T, first, resumed []string) (repo string, env []string, starts, ends []map[string]any) {
	t.Helper()
	repo = modelsRepo(t)
	env = plugEnv(t.TempDir(), t146Fake(t, first, resumed), "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()))
	if _, stderr, err := plugRun(t, plugBuild(t), env, "--repo", repo, "--offline", "step", "BUG-1"); err != nil {
		t.Fatalf("step: %v\n%s", err, stderr)
	}
	b, err := os.ReadFile(filepath.Join(repo, ".git", "factory", "runs.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("run log line: %v\n%s", err, l)
		}
		if m["outcome"] == "started" {
			starts = append(starts, m)
		} else {
			ends = append(ends, m)
		}
	}
	return repo, env, starts, ends
}

// t146Is checks a line's alias and its exact id.
func t146Is(t *testing.T, line map[string]any, id string) {
	t.Helper()
	if line["model"] != "opus" {
		t.Errorf("model %v, want the step's alias opus", line["model"])
	}
	if got, ok := line["model_id"]; !ok || got != id {
		t.Errorf("model_id %v (present %v), want %s; line %v", got, ok, id, line)
	}
}

func TestAcceptanceT146RunLogNamesTheExactModel(t *testing.T) {
	t.Parallel()
	t.Run("T-146 AC-1: after factory step runs a session whose stream says it started on claude-opus-5-6 while the step names opus, the attempt's line holds model opus and, beside it, the exact id", func(t *testing.T) {
		t.Parallel()
		// The second id shows the line takes what the stream says, not a
		// table from alias to id.
		for _, id := range []string{"claude-opus-5-6", "claude-opus-5-5"} {
			_, _, starts, ends := t146Step(t, []string{t146Hook, t146Init(id), t146Said(id, ""), t146Result(t146Usage(id, "10"))}, nil)
			if len(starts) != 1 || len(ends) != 1 {
				t.Fatalf("%d start and %d ending lines, want 1 and 1", len(starts), len(ends))
			}
			if ends[0]["outcome"] != "advanced" || ends[0]["session"] != "s-146" {
				t.Errorf("the ending line %v, want the session s-146 advanced", ends[0])
			}
			t146Is(t, ends[0], id)
			// No session has said anything yet when a start line is written.
			if got, ok := starts[0]["model_id"]; ok || starts[0]["model"] != "opus" {
				t.Errorf("the start line has model %v and model_id %v, want opus and no key", starts[0]["model"], got)
			}
		}
	})
}

func TestAcceptanceT146OtherModelsUsage(t *testing.T) {
	t.Parallel()
	t.Run("T-146 AC-2: when the session's result also reports usage for another model, the line's exact id is still the one the session itself started on", func(t *testing.T) {
		t.Parallel()
		const own = "claude-opus-5-6"
		for name, c := range map[string]struct{ other, usage string }{
			"a subagent's, listed first and larger": {"claude-haiku-5-5", t146Usage("claude-haiku-5-5", "9000") + "," + t146Usage(own, "10")},
			"a background call's, listed last":      {"claude-sonnet-5-6", t146Usage(own, "10") + "," + t146Usage("claude-sonnet-5-6", "9000")},
			"another model's alone":                 {"claude-haiku-5-5", t146Usage("claude-haiku-5-5", "10")},
		} {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				_, _, _, ends := t146Step(t, []string{t146Hook, t146Init(own), t146Said(own, ""), t146Said(c.other, "toolu_1"), t146Result(c.usage)}, nil)
				if len(ends) != 1 {
					t.Fatalf("%d ending lines, want 1", len(ends))
				}
				t146Is(t, ends[0], own)
			})
		}
	})
}

func TestAcceptanceT146SessionThatNamesNoModel(t *testing.T) {
	t.Parallel()
	t.Run("T-146 AC-3: a session that never says which model it started on leaves the exact id out of its line, and factory log reads a log mixing lines with and without it, with no error", func(t *testing.T) {
		t.Parallel()
		const own = "claude-opus-5-6"
		// What the resumed session prints: its usage names a model in each,
		// and only a guess would put it on the line.
		result := t146Result(t146Usage(own, "20"))
		for name, silent := range map[string][]string{
			"no init event":             {t146Hook, result},
			"an init event of no model": {`{"type":"system","subtype":"init","session_id":"s-146"}`, result},
		} {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				repo, env, _, ends := t146Step(t, []string{t146Init(own), t146Result(t146Usage(own, "10"))}, silent)
				if len(ends) != 2 {
					t.Fatalf("%d ending lines, want the first attempt's and the resumed one's: %v", len(ends), ends)
				}
				t146Is(t, ends[0], own)
				if got, ok := ends[1]["model_id"]; ok || ends[1]["model"] != "opus" {
					t.Errorf("the silent attempt has model %v and model_id %v, want opus and no key", ends[1]["model"], got)
				}

				table, stderr, err := plugRun(t, plugBuild(t), env, "--repo", repo, "log")
				if err != nil || strings.Contains(stderr, "skipped") || !strings.Contains(table, "BUG-1") {
					t.Errorf("factory log: %v, stderr %q, table:\n%s", err, stderr, table)
				}
				out, stderr, err := plugRun(t, plugBuild(t), env, "--repo", repo, "--json", "log")
				if err != nil || strings.Contains(stderr, "skipped") {
					t.Fatalf("factory --json log: %v, stderr %q", err, stderr)
				}
				if !json.Valid([]byte(out)) || !strings.Contains(strings.ReplaceAll(out, " ", ""), `"retries":1`) {
					t.Errorf("factory --json log does not count the second attempt as a retry:\n%s", out)
				}
			})
		}
	})
}
