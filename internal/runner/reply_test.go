package runner

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/tools"
)

func TestReplyWait(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	ago := func(d time.Duration) time.Time { return now.Add(-d) }
	at := func(d time.Duration) *time.Time { u := now.Add(d); return &u }
	put := func(t *testing.T, dir, name, text string) {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	reply := func(e Entry) Entry { e.Item, e.Step, e.Issue = "BUG-1", "discuss", 12; return e }
	const minute, hour = time.Minute, time.Hour
	usage := func(cost string) string {
		return `FACTORY_USAGE_COMMAND=echo '{"blocks":[{"startTime":"2026-12-31T10:00:00Z","endTime":"2026-12-31T15:00:00Z","isActive":true,"costUSD":` + cost + `}]}'`
	}
	// The comment, 42, was made an hour ago.
	for _, c := range []struct {
		name   string
		log    []Entry
		issue  int
		hourly float64
		paused bool
		kept   bool // a reply waits in the discussion's worktree
		env    []string
		want   string
	}{
		{name: "nothing in the way"},
		{name: "another issue's number", issue: 13, want: ReplyNotOwed},
		{name: "paused", paused: true, want: ReplyPaused},
		{name: "this very process runs a session on another item", log: []Entry{{Item: "T-9", Step: "build", Time: time.Now(), PID: os.Getpid(), Outcome: OutcomeStarted}}, want: ReplyBusy},
		{name: "a session whose process is gone", log: []Entry{{Item: "T-9", Step: "build", Time: time.Now().Add(-hour), PID: os.Getpid(), Outcome: OutcomeStarted}}},
		{name: "stuck at this comment", log: []Entry{reply(Entry{Time: ago(minute), Outcome: "stuck", Tip: "comment:42"})}, want: ReplyStuck},
		{name: "stuck at an older one", log: []Entry{reply(Entry{Time: ago(2 * hour), Outcome: "stuck", Tip: "comment:41"})}},
		{name: "stuck and then answered", log: []Entry{reply(Entry{Time: ago(3 * minute), Outcome: "stuck", Tip: "comment:42"}), reply(Entry{Time: ago(minute), Outcome: "advanced"})}},
		{name: "a paid session with no tip since", log: []Entry{reply(Entry{Time: ago(minute), Outcome: "stuck", CostUSD: 1})}, want: ReplyStuck},
		{name: "a paid one whose reply was only not posted", log: []Entry{reply(Entry{Time: ago(minute), Outcome: "stuck", CostUSD: 1})}, kept: true},
		{name: "a paid one before the comment", log: []Entry{reply(Entry{Time: ago(2 * hour), Outcome: "stuck", CostUSD: 1})}},
		{name: "one interrupted, which cost nothing known", log: []Entry{reply(Entry{Time: ago(minute), Outcome: "stuck"})}},
		{name: "refused until later", log: []Entry{{Item: "T-9", Step: "build", Time: ago(hour), Outcome: "stuck", APIStatus: 429, Reset: at(hour)}}, want: ReplyRefused},
		{name: "refused, its reset past", log: []Entry{{Item: "T-9", Step: "build", Time: ago(hour), Outcome: "stuck", APIStatus: 429, Reset: at(-minute)}}},
		{name: "refused, then a session that worked", log: []Entry{{Item: "T-9", Step: "build", Time: ago(hour), Outcome: "stuck", APIStatus: 429, Reset: at(hour)}, {Item: "T-9", Step: "build", Time: ago(minute), Outcome: "advanced"}}},
		{name: "refused a minute ago with no reset", log: []Entry{{Item: "T-9", Step: "build", Time: ago(minute), Outcome: "stuck", APIStatus: 529}}, want: ReplyRefused},
		{name: "refused long ago with no reset", log: []Entry{{Item: "T-9", Step: "build", Time: ago(hour), Outcome: "stuck", APIStatus: 529}}},
		{name: "the hour's budget spent", hourly: 1, log: []Entry{{Item: "T-9", Step: "build", Time: ago(10 * minute), Outcome: "advanced", CostUSD: 2}}, want: ReplyBudget},
		{name: "the hour's budget with room", hourly: 5, log: []Entry{{Item: "T-9", Step: "build", Time: ago(10 * minute), Outcome: "advanced", CostUSD: 2}}},
		{name: "the account's block spent", env: []string{"FACTORY_BLOCK_USD=10", usage("11")}, want: ReplyBudget},
		{name: "the account's block with room", env: []string{"FACTORY_BLOCK_USD=10", usage("1")}},
		{name: "the account's usage not read", env: []string{"FACTORY_BLOCK_USD=10", "FACTORY_USAGE_COMMAND=false"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r, _, out := soleBug(t)
			r.Now = func() time.Time { return now }
			r.Environ = append(append([]string{"PATH=" + os.Getenv("PATH")}, r.Environ...), c.env...)
			e, err := r.Engine()
			if err != nil {
				t.Fatal(err)
			}
			e.Adapter.Forge, e.Adapter.Discussions, e.Adapter.Budget.HourlyUSD = "github", true, c.hourly
			e.LookupDiscussions = func() ([]state.Issue, error) {
				return []state.Issue{{Number: 12, Body: state.CoveredMarker("BUG-1"), Comments: []state.IssueComment{{ID: 42, Body: "why?", At: ago(hour)}}}}, nil
			}
			if c.paused {
				put(t, r.Root, PausedPath, "paused by a test\n")
				sh(t, r.Root, "git", "add", "-A")
				sh(t, r.Root, "git", "commit", "-qm", "pause")
				sh(t, r.Root, "git", "push", "-q", "origin", "HEAD:main")
				sh(t, r.Root, "git", "fetch", "-q", "origin")
			}
			if c.kept {
				b, _ := json.Marshal(map[string]any{"issue": 12, "read": 42, "body": "factory: answer\n\nso"})
				put(t, tools.DiscussPath(r.Root, e.Adapter, "BUG-1"), filepath.Join(e.Adapter.ItemsDir, "BUG-1", "discuss.json"), string(b))
			}
			for _, en := range c.log {
				r.record(en)
			}
			n := c.issue
			if n == 0 {
				n = 12
			}
			word, why, err := r.ReplyWait(context.Background(), e, "BUG-1", n)
			if err != nil || word != c.want || (why == "") != (word == "") {
				t.Errorf("ReplyWait says %q (%s), %v, want %q\n%s", word, why, err, c.want, out)
			}
		})
	}
}
