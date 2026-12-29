package runner

import (
	"math"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

func TestARetriedStepCountsItsCostOnce(t *testing.T) {
	t.Parallel()
	t.Run("BUG-009 AC-1: a resumed attempt's run log entry, and the step's result, carry the cost that attempt added, so factory log counts a retried step's cost once", func(t *testing.T) {
		near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
		step := func(t *testing.T, script string) (*Runner, *Result) {
			t.Helper()
			root, dir := bugRepo(t)
			fake := filepath.Join(root, "claude")
			if err := testbin.WriteFile(fake, []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self"}
			a.Defaults()
			a.Judges = []string{"questions", "tests"} // not about the spec judge
			r := &Runner{Root: dir, Claude: fake, Engine: func() (*state.Engine, error) { return state.New(dir, a, nil) }}
			res, err := r.Step("BUG-1", "")
			if err != nil {
				t.Fatal(err)
			}
			if res.Attempts != 2 || res.To != state.Built {
				t.Fatalf("result %+v, want built on the second attempt", res)
			}
			return r, res
		}
		check := func(t *testing.T, r *Runner, res *Result, attempts []float64, total float64) {
			t.Helper()
			_, entries := runLog(t, r)
			if len(entries) != len(attempts) {
				t.Fatalf("%d entries, want %d", len(entries), len(attempts))
			}
			for i, en := range entries {
				if !near(en.CostUSD, attempts[i]) {
					t.Errorf("attempt %d cost_usd %v, want %v", en.Attempt, en.CostUSD, attempts[i])
				}
			}
			if !near(res.CostUSD, total) {
				t.Errorf("result cost %v, want %v", res.CostUSD, total)
			}
			rows := Report(entries)
			if len(rows) != 1 || !near(rows[0].CostUSD, total) {
				t.Errorf("report rows %+v, want BUG-1 at $%v", rows, total)
			}
		}

		t.Run("the session's total minus what it reported on the previous attempt", func(t *testing.T) {
			// The fake reports $0.50, then the resumed session's $0.90.
			r, res := step(t, fakeClaudeUsage)
			check(t, r, res, []float64{0.5, 0.4}, 0.9)
		})

		t.Run("a session that reports the same total added nothing", func(t *testing.T) {
			r, res := step(t, fakeClaude)
			check(t, r, res, []float64{0.5, 0}, 0.5)
		})

		t.Run("a total that went down is taken as it is, as the tokens are", func(t *testing.T) {
			script := strings.Replace(fakeClaudeUsage, `"total_cost_usd":0.9`, `"total_cost_usd":0.3`, 1)
			if script == fakeClaudeUsage {
				t.Fatal("the fake's resumed cost was not replaced")
			}
			r, res := step(t, script)
			check(t, r, res, []float64{0.5, 0.3}, 0.8)
		})
	})
}
