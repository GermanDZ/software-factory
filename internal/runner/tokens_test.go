package runner

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/brief"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
	"github.com/GermanDZ/software-factory/internal/tools"
)

// A fake claude that reports modelUsage the way claude -p does: per model,
// subagents included, and cumulative over a resumed session. The runner claims
// the bug; the resumed attempt writes the test and reports the session's
// totals so far.
const fakeClaudeUsage = `#!/bin/sh
cat > /dev/null
case "$*" in
*--resume*)
  printf 'package x\n// t.Run("BUG-1 AC-1: fixed")\n' > x_test.go
  git add -A && git commit -qm "fix(x): BUG-1"
  echo '{"session_id":"s1","total_cost_usd":0.9,"num_turns":5,"is_error":false,"result":"done",
"usage":{"input_tokens":1,"output_tokens":1,"cache_read_input_tokens":1},
"modelUsage":{"claude-opus":{"inputTokens":90,"outputTokens":15,"cacheReadInputTokens":1800,"cacheCreationInputTokens":8,"costUSD":0.6},
"claude-sonnet":{"inputTokens":60,"outputTokens":10,"cacheReadInputTokens":800,"cacheCreationInputTokens":4,"costUSD":0.3}}}' ;;
*)
  echo '{"session_id":"s1","total_cost_usd":0.5,"num_turns":3,"is_error":false,"result":"short",
"usage":{"input_tokens":1,"output_tokens":1,"cache_read_input_tokens":1},
"modelUsage":{"claude-opus":{"inputTokens":60,"outputTokens":6,"cacheReadInputTokens":700,"cacheCreationInputTokens":3,"costUSD":0.35},
"claude-sonnet":{"inputTokens":40,"outputTokens":4,"cacheReadInputTokens":300,"cacheCreationInputTokens":2,"costUSD":0.15}}}' ;;
esac
`

// runLog reads back the raw lines and the entries of the run log r wrote.
func runLog(t *testing.T, r *Runner) ([]string, []Entry) {
	t.Helper()
	p, err := r.LogPath()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := readEndedFile(p)
	if err != nil {
		t.Fatalf("no run log: %v", err)
	}
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	entries, skipped, err := readEnded(f)
	if err != nil || skipped != 0 {
		t.Fatalf("ReadLog: %d skipped, %v", skipped, err)
	}
	return strings.Split(strings.TrimSpace(string(raw)), "\n"), entries
}

func TestTheRunLogRecordsTokensAndBriefBytes(t *testing.T) {
	t.Parallel()
	t.Run("T-020 AC-1: every run log entry of a session records the input, output and cache-read tokens the session reported and the brief's size in bytes", func(t *testing.T) {
		step := func(t *testing.T, script string) (*Runner, int) {
			t.Helper()
			root, dir := bugRepo(t)
			fake := filepath.Join(root, "claude")
			if err := testbin.WriteFile(fake, []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self"}
			a.Defaults()
			a.Judges = []string{"questions", "tests"} // not about the spec judge
			engine := func() (*state.Engine, error) { return state.New(dir, a, nil) }
			// The build claims before its session (T-041), and the brief the
			// session gets is built after the claim, naming its branch.
			e, err := engine()
			if err != nil {
				t.Fatal(err)
			}
			if err := tools.Run(tools.New(a, "", nil), tools.Env{Engine: e, Stdout: io.Discard, Stderr: io.Discard}, "claim", []string{"BUG-1"}); err != nil {
				t.Fatal(err)
			}
			if e, err = engine(); err != nil {
				t.Fatal(err)
			}
			b, err := brief.Build(e, "BUG-1", "")
			if err != nil {
				t.Fatal(err)
			}
			r := &Runner{Env: []string{"FAKE_IS_ERROR="}, Root: dir, Claude: fake, Engine: engine}
			if _, err := r.Step("BUG-1", ""); err != nil {
				t.Fatal(err)
			}
			return r, len(b.Text)
		}

		t.Run("each attempt records what it added to the session, summed over every model", func(t *testing.T) {
			r, size := step(t, fakeClaudeUsage)
			_, entries := runLog(t, r)
			if len(entries) != 2 {
				t.Fatalf("%d entries, want two attempts", len(entries))
			}
			want := []Tokens{
				{Input: 100, Output: 10, CacheRead: 1000, CacheCreation: 5},
				{Input: 50, Output: 15, CacheRead: 1600, CacheCreation: 7},
			}
			for i, en := range entries {
				if en.Tokens == nil || *en.Tokens != want[i] {
					t.Errorf("attempt %d tokens %+v, want %+v", en.Attempt, en.Tokens, want[i])
				}
				if en.BriefBytes == nil || *en.BriefBytes != size || size == 0 {
					t.Errorf("attempt %d brief_bytes %v, want %d", en.Attempt, en.BriefBytes, size)
				}
			}
		})

		t.Run("a session that reports no modelUsage is logged with no tokens, not zero", func(t *testing.T) {
			r, size := step(t, fakeSession)
			lines, entries := runLog(t, r)
			if len(entries) == 0 {
				t.Fatal("no entries")
			}
			for i, l := range lines {
				var m map[string]json.RawMessage
				if err := json.Unmarshal([]byte(l), &m); err != nil {
					t.Fatal(err)
				}
				if _, ok := m["tokens"]; ok {
					t.Errorf("line %d has a tokens key: %s", i+1, l)
				}
				if string(m["brief_bytes"]) == "" || entries[i].BriefBytes == nil || *entries[i].BriefBytes != size {
					t.Errorf("line %d brief_bytes %s, want %d", i+1, m["brief_bytes"], size)
				}
			}
		})

		t.Run("inception records its prompt's size", func(t *testing.T) {
			dir, fake, prompt := newRepo(t, "main")
			r := &Runner{Root: dir, Claude: fake}
			if err := r.Inception(filepath.Join(filepath.Dir(dir), "brief.md")); err != nil {
				t.Fatalf("inception: %v", err)
			}
			p, err := os.ReadFile(prompt)
			if err != nil {
				t.Fatal(err)
			}
			_, entries := runLog(t, r)
			if len(entries) != 1 || entries[0].BriefBytes == nil || *entries[0].BriefBytes != len(p) || entries[0].Tokens != nil {
				t.Errorf("entries %+v, want one with brief_bytes %d and no tokens", entries, len(p))
			}
		})
	})
}

func TestAttemptTokens(t *testing.T) {
	t.Parallel()
	prev := Tokens{Input: 100, Output: 10, CacheRead: 1000, CacheCreation: 5}
	if got := attemptTokens(Tokens{Input: 150, Output: 25, CacheRead: 2600, CacheCreation: 12}, &prev); got != (Tokens{50, 15, 1600, 7}) {
		t.Errorf("cumulative: %+v", got)
	}
	// A count that went down means the CLI reported the invocation alone.
	if got := attemptTokens(Tokens{Input: 40, Output: 30, CacheRead: 1200, CacheCreation: 6}, &prev); got != (Tokens{40, 30, 1200, 6}) {
		t.Errorf("per invocation: %+v", got)
	}
	if got := attemptTokens(prev, nil); got != prev {
		t.Errorf("first attempt: %+v", got)
	}
}
