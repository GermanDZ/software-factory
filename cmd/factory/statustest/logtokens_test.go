package statustest

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/runner"
)

// logLines marshals entries the way the runner records them, one per line.
func logLines(t *testing.T, entries ...runner.Entry) []byte {
	t.Helper()
	var b bytes.Buffer
	for _, e := range entries {
		j, err := json.Marshal(e)
		if err != nil {
			t.Fatal(err)
		}
		b.Write(append(j, '\n'))
	}
	return b.Bytes()
}

// logOldLine is a run log line as the runner wrote it before T-020: no
// tokens and no brief_bytes keys.
func logOldLine(item string, when time.Time) string {
	return `{"time":"` + when.Format(time.RFC3339) + `","item":"` + item + `","step":"build","attempt":1,"model":"opus","session":"s-old","turns":3,"cost_usd":1.5,"seconds":100,"from":"ready","reached":"built","outcome":"advanced","worktree":"/x"}` + "\n"
}

func TestLogTokens(t *testing.T) {
	t.Parallel()
	t.Run("T-020 AC-3: factory log shows tokens per item and in total beside cost, and an entry written before this change reads as a dash, not as zero", func(t *testing.T) {
		t0 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
		size := 9000
		e := func(item string, when time.Time, attempt int, tok *runner.Tokens) runner.Entry {
			return runner.Entry{Time: when, Item: item, Step: "build", Attempt: attempt, Model: "opus", Session: "s-" + item,
				Turns: 3, CostUSD: 0.5, Seconds: 60, Outcome: "advanced", Tokens: tok, BriefBytes: &size}
		}
		// Out of order: the mixed item's old line first, T-1's attempts reversed.
		body := logOldLine("MIX-1", t0.Add(2*time.Hour)) +
			string(logLines(t,
				e("T-1", t0.Add(time.Minute), 2, &runner.Tokens{Input: 200, Output: 1000, CacheRead: 100000, CacheCreation: 300}),
				e("MIX-1", t0.Add(3*time.Hour), 1, &runner.Tokens{Input: 100, Output: 200, CacheRead: 1000}),
			)) +
			logOldLine("OLD-1", t0.Add(time.Hour)) +
			string(logLines(t, e("T-1", t0, 1, &runner.Tokens{Input: 1000, Output: 2000, CacheRead: 300000, CacheCreation: 500})))
		dir, _ := logRepo(t, []byte(body))

		out, errOut := logRun(t, logBinary(t), dir, "log")
		if errOut != "" {
			t.Errorf("stderr %q", errOut)
		}
		lines := strings.Split(strings.TrimSpace(out), "\n")
		want := []string{
			"ITEM STEPS FIRST RETRIES REFUSED COST IN CACHED OUT SECONDS CYCLE",
			"T-1 1 1 1 0 $1.00 2.0k 400.0k 3.0k 120 -",
			"OLD-1 1 1 0 0 $1.50 - - - 100 -",
			"MIX-1 2 2 0 0 $2.00 0.1k* 1.0k* 0.2k* 160 -",
			"total 4 4/4 1 0 $4.50 2.1k* 401.0k* 3.2k* 380",
		}
		if len(lines) != len(want)+1 {
			t.Fatalf("factory log printed %d lines, want %d and a footnote:\n%s", len(lines), len(want), out)
		}
		for i, w := range want {
			if got := strings.Join(strings.Fields(lines[i]), " "); got != w {
				t.Errorf("line %d: %q, want %q", i, got, w)
			}
		}
		if foot := lines[len(want)]; !strings.HasPrefix(foot, "*") || !strings.Contains(foot, "before") {
			t.Errorf("footnote %q, want one saying what * means", foot)
		}

		js, _ := logRun(t, logBinary(t), dir, "log", "--json")
		var rows []struct {
			Item      string           `json:"item"`
			Tokens    *json.RawMessage `json:"tokens"`
			Untokened int              `json:"untokened"`
		}
		if err := json.Unmarshal([]byte(js), &rows); err != nil {
			t.Fatal(err)
		}
		got := map[string]string{}
		for _, r := range rows {
			v := "absent"
			if r.Tokens != nil {
				v = string(*r.Tokens)
			}
			got[r.Item] = v
		}
		if got["OLD-1"] != "absent" || !strings.Contains(js, `"tokens": null`) {
			t.Errorf("OLD-1's tokens %s, want null:\n%s", got["OLD-1"], js)
		}
		var t1 runner.Tokens
		if err := json.Unmarshal([]byte(got["T-1"]), &t1); err != nil || t1 != (runner.Tokens{Input: 1200, Output: 3000, CacheRead: 400000, CacheCreation: 800}) {
			t.Errorf("T-1's tokens %s, want the four raw sums", got["T-1"])
		}
		for _, r := range rows {
			if want := map[string]int{"MIX-1": 1, "OLD-1": 1}[r.Item]; r.Untokened != want {
				t.Errorf("%s untokened %d, want %d", r.Item, r.Untokened, want)
			}
		}
	})

	t.Run("a log with no tokens at all prints dashes and no footnote", func(t *testing.T) {
		dir, _ := logRepo(t, []byte(logOldLine("OLD-1", time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC))))
		out, _ := logRun(t, logBinary(t), dir, "log")
		lines := strings.Split(strings.TrimSpace(out), "\n")
		if len(lines) != 3 || strings.Join(strings.Fields(lines[2]), " ") != "total 1 1/1 0 0 $1.50 - - - 100" {
			t.Errorf("factory log:\n%s", out)
		}
	})
}
