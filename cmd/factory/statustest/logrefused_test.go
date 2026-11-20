package statustest

import (
	"encoding/json"
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/runner"
)

// refusedEntry is a run log entry with a session's numbers; status is the
// api_error the runner logs since BUG-013, 0 for none.
func refusedEntry(at time.Time, item, step string, attempt int, outcome string, status, turns int, cost, secs float64, errText string) runner.Entry {
	return runner.Entry{Time: at, Item: item, Step: step, Attempt: attempt, Model: "sonnet", Session: "s-" + item,
		Turns: turns, CostUSD: cost, Seconds: secs, Outcome: outcome, APIStatus: status, Error: errText}
}

// refusedTable runs factory log over entries and returns its lines, split
// into fields and keyed by their first.
func refusedTable(t *testing.T, entries []runner.Entry) (header []string, rows map[string][]string) {
	t.Helper()
	dir, _ := logRepo(t, logLines(t, entries...))
	out, _ := logRun(t, logBinary(t), dir, "log")
	rows = map[string][]string{}
	for i, l := range strings.Split(strings.TrimSpace(out), "\n") {
		f := strings.Fields(l)
		if i == 0 {
			header = f
			continue
		}
		rows[f[0]] = f
	}
	return header, rows
}

// refusedCols is a row's ITEM to SECONDS columns, the token columns dropped
// (the entries have none).
func refusedCols(t *testing.T, header, row []string) string {
	t.Helper()
	var keep []string
	for i, h := range header {
		if h == "IN" || h == "CACHED" || h == "OUT" || h == "CYCLE" || i >= len(row) {
			continue
		}
		keep = append(keep, h+"="+row[i])
	}
	return strings.Join(keep, " ")
}

func TestLogRefused(t *testing.T) {
	t.Parallel()
	t0 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	at := func(d time.Duration) time.Time { return t0.Add(d) }

	t.Run("BUG-013 AC-2: a step whose attempt 1 the API refused and whose attempt 2 advanced is one step, first-attempt advanced, no retry, one refused, in any line order", func(t *testing.T) {
		entries := []runner.Entry{
			// T-1: build refused, then advanced on attempt 2.
			refusedEntry(at(0), "T-1", "build", 1, "retry", 429, 1, 0.10, 2, "exit status 1: the API refused the session: API error 429: limit"),
			refusedEntry(at(time.Minute), "T-1", "build", 2, "advanced", 0, 12, 1.00, 300, ""),
			// BUG-2: build refused, a retry, advanced on attempt 3; a later
			// build runs again and advances on attempt 1.
			refusedEntry(at(time.Hour), "BUG-2", "build", 1, "retry", 403, 1, 0, 1, "exit status 1: the API refused the session: API error 403: blocked"),
			refusedEntry(at(time.Hour+time.Minute), "BUG-2", "build", 2, "retry", 0, 5, 0.50, 100, ""),
			refusedEntry(at(time.Hour+2*time.Minute), "BUG-2", "build", 3, "advanced", 0, 5, 0.50, 100, ""),
			refusedEntry(at(2*time.Hour), "BUG-2", "build", 1, "advanced", 0, 5, 0.50, 100, ""),
			// The same second for a refused attempt 1 and its attempt 2: ties go by attempt.
			refusedEntry(at(3*time.Hour), "T-3", "plan", 2, "advanced", 0, 4, 0.20, 50, ""),
			refusedEntry(at(3*time.Hour), "T-3", "plan", 1, "retry", 429, 1, 0, 1, "exit status 1: the API refused the session: API error 429: limit"),
			// T-4: the API refused a session that had already done the
			// step's work: it advanced, so it is the step's first attempt.
			refusedEntry(at(4*time.Hour), "T-4", "build", 1, "advanced", 429, 4, 0.30, 60, "exit status 1: the API refused the session: API error 429: limit"),
			// T-6: two attempts 2 at the same second: outcome breaks the tie.
			refusedEntry(at(5*time.Hour), "T-6", "plan", 1, "retry", 429, 1, 0, 1, "exit status 1: the API refused the session: API error 429: limit"),
			refusedEntry(at(5*time.Hour+time.Minute), "T-6", "plan", 2, "retry", 0, 3, 0.10, 10, ""),
			refusedEntry(at(5*time.Hour+time.Minute), "T-6", "plan", 2, "advanced", 0, 3, 0.10, 10, ""),
		}
		want := map[string]string{
			"T-1":   "ITEM=T-1 STEPS=1 FIRST=1 RETRIES=0 REFUSED=1 COST=$1.10 SECONDS=302",
			"BUG-2": "ITEM=BUG-2 STEPS=2 FIRST=1 RETRIES=1 REFUSED=1 COST=$1.50 SECONDS=301",
			"T-3":   "ITEM=T-3 STEPS=1 FIRST=1 RETRIES=0 REFUSED=1 COST=$0.20 SECONDS=51",
			"T-4":   "ITEM=T-4 STEPS=1 FIRST=1 RETRIES=0 REFUSED=0 COST=$0.30 SECONDS=60",
			"T-6":   "ITEM=T-6 STEPS=1 FIRST=1 RETRIES=1 REFUSED=1 COST=$0.20 SECONDS=21",
			"total": "ITEM=total STEPS=6 FIRST=5/6 RETRIES=2 REFUSED=4 COST=$3.30 SECONDS=735",
		}
		orders := [][]runner.Entry{entries}
		rev := make([]runner.Entry, len(entries))
		for i, e := range entries {
			rev[len(entries)-1-i] = e
		}
		orders = append(orders, rev)
		rnd := rand.New(rand.NewSource(13))
		for i := 0; i < 3; i++ {
			s := append([]runner.Entry(nil), entries...)
			rnd.Shuffle(len(s), func(a, b int) { s[a], s[b] = s[b], s[a] })
			orders = append(orders, s)
		}
		for n, order := range orders {
			header, rows := refusedTable(t, order)
			for item, w := range want {
				if got := refusedCols(t, header, rows[item]); got != w {
					t.Errorf("order %d, %s: %s\nwant %s", n, item, got, w)
				}
			}
		}
	})

	t.Run("BUG-013 AC-3: a line from before BUG-012 with error exactly exit status 1, at most one turn and zero cost is refused; with more turns or a cost it counts as before", func(t *testing.T) {
		header, rows := refusedTable(t, []runner.Entry{
			// OLD-1: three old refusals, then the step advances on attempt 4.
			refusedEntry(at(0), "OLD-1", "judge-tests", 1, "retry", 0, 1, 0, 1.5, "exit status 1"),
			refusedEntry(at(time.Minute), "OLD-1", "judge-tests", 2, "retry", 0, 0, 0, 1.5, "exit status 1"),
			refusedEntry(at(2*time.Minute), "OLD-1", "judge-tests", 3, "retry", 0, 1, 0, 1.5, "exit status 1"),
			refusedEntry(at(3*time.Minute), "OLD-1", "judge-tests", 4, "advanced", 0, 9, 0.40, 200, ""),
			// OLD-2: a session that did work and then failed, and one that
			// cost money in one turn: both as before.
			refusedEntry(at(time.Hour), "OLD-2", "judge-tests", 1, "retry", 0, 4, 0.52, 60, "exit status 1"),
			refusedEntry(at(time.Hour+time.Minute), "OLD-2", "judge-tests", 2, "retry", 0, 1, 0.01, 5, "exit status 1"),
			refusedEntry(at(time.Hour+2*time.Minute), "OLD-2", "judge-tests", 3, "stuck", 0, 1, 0, 5, "exit status 1: the socket closed"),
			// MID-1: a line written after BUG-012 and before the field: its
			// error names the refusal.
			refusedEntry(at(2*time.Hour), "MID-1", "plan", 1, "stuck", 0, 1, 0, 2, "exit status 1: the API refused the session: API error 429: You've hit your limit"),
		})
		for item, w := range map[string]string{
			"OLD-1": "ITEM=OLD-1 STEPS=1 FIRST=1 RETRIES=0 REFUSED=3 COST=$0.40 SECONDS=204",
			"OLD-2": "ITEM=OLD-2 STEPS=1 FIRST=0 RETRIES=2 REFUSED=0 COST=$0.53 SECONDS=70",
			"MID-1": "ITEM=MID-1 STEPS=0 FIRST=0 RETRIES=0 REFUSED=1 COST=$0.00 SECONDS=2",
		} {
			if got := refusedCols(t, header, rows[item]); got != w {
				t.Errorf("%s: %s\nwant %s", item, got, w)
			}
		}
	})

	t.Run("BUG-013 AC-4: factory log --json gives each row a refused count, and the total's REFUSED sums the rows", func(t *testing.T) {
		entries := []runner.Entry{
			refusedEntry(at(0), "T-1", "build", 1, "stuck", 429, 1, 0, 2, "exit status 1: the API refused the session: API error 429: limit"),
			refusedEntry(at(time.Hour), "T-1", "build", 1, "advanced", 0, 8, 1, 100, ""),
			refusedEntry(at(2*time.Hour), "T-1", "ship", 1, "stuck", 0, 1, 0, 2, "exit status 1"),
			refusedEntry(at(3*time.Hour), "BUG-2", "build", 1, "advanced", 0, 8, 1, 100, ""),
			refusedEntry(at(4*time.Hour), "T-5", "plan", 1, "stuck", 403, 1, 0, 2, "exit status 1: the API refused the session: API error 403: blocked"),
		}
		dir, _ := logRepo(t, logLines(t, entries...))
		out, _ := logRun(t, logBinary(t), dir, "log", "--json")
		var rows []map[string]any
		if err := json.Unmarshal([]byte(out), &rows); err != nil {
			t.Fatalf("factory log --json: %v\n%s", err, out)
		}
		want := map[string]float64{"T-1": 2, "BUG-2": 0, "T-5": 1}
		if len(rows) != len(want) {
			t.Fatalf("%d rows, want %d:\n%s", len(rows), len(want), out)
		}
		for _, r := range rows {
			got, ok := r["refused"].(float64)
			if !ok || got != want[r["item"].(string)] {
				t.Errorf("row %v: refused %v (present %v), want %v", r["item"], r["refused"], ok, want[r["item"].(string)])
			}
		}
		if steps := rows[2]["steps"]; steps != float64(0) {
			t.Errorf("T-5, whose one step the API refused, has steps %v, want 0", steps)
		}
		header, table := refusedTable(t, entries)
		if got := refusedCols(t, header, table["total"]); got != "ITEM=total STEPS=2 FIRST=2/2 RETRIES=0 REFUSED=3 COST=$2.00 SECONDS=206" {
			t.Errorf("total: %s", got)
		}
	})

	t.Run("BUG-013 AC-5: a run log with no refused entry gives the same steps, first and retries as before, with refused 0 on every row", func(t *testing.T) {
		// logSample is T-004's log: its counts are TestLogReportsPerItem's.
		dir, _ := logRepo(t, logSample(t))
		out, _ := logRun(t, logBinary(t), dir, "log")
		lines := strings.Split(strings.TrimSpace(out), "\n")
		header := strings.Fields(lines[0])
		want := []string{
			"ITEM=- STEPS=1 FIRST=1 RETRIES=0 REFUSED=0 COST=$3.00 SECONDS=1800",
			"ITEM=T-1 STEPS=4 FIRST=3 RETRIES=1 REFUSED=0 COST=$4.90 SECONDS=2641",
			"ITEM=BUG-2 STEPS=2 FIRST=0 RETRIES=2 REFUSED=0 COST=$1.00 SECONDS=360",
			"ITEM=total STEPS=7 FIRST=4/7 RETRIES=3 REFUSED=0 COST=$8.90 SECONDS=4801",
		}
		if len(lines) != len(want)+1 {
			t.Fatalf("factory log printed %d lines, want %d:\n%s", len(lines), len(want)+1, out)
		}
		for i, w := range want {
			if got := refusedCols(t, header, strings.Fields(lines[i+1])); got != w {
				t.Errorf("line %d: %s\nwant %s", i+1, got, w)
			}
		}
		js, _ := logRun(t, logBinary(t), dir, "log", "--json")
		var rows []map[string]any
		if err := json.Unmarshal([]byte(js), &rows); err != nil {
			t.Fatal(err)
		}
		for _, r := range rows {
			if r["refused"] != float64(0) {
				t.Errorf("row %v: refused %v, want 0", r["item"], r["refused"])
			}
		}
	})
}
