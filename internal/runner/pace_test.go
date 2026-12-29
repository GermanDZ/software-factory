package runner

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// paceFake is a claude that changes nothing and reports a session costing
// $0.75, counting its calls in $FAKE_CALLS; it refuses the first
// $FAKE_REFUSALS calls with a 429 whose result is $FAKE_RESULT, and on a
// call after them claims BUG-1 and names its criterion when $FAKE_WORK is
// set, so the build reaches built. $FAKE_STATUSES, when set, is a status
// per call, space-separated: the nth call is refused with the nth word,
// and runs when that word is "ok" or missing (BUG-043).
const paceFake = `#!/bin/sh
cat > /dev/null
echo x >> "$FAKE_CALLS"
n=$(wc -l < "$FAKE_CALLS")
n=$((n))
if [ -n "$FAKE_STATUSES" ]; then
  s=$(echo "$FAKE_STATUSES" | awk -v n="$n" '{print $n}')
  if [ -n "$s" ] && [ "$s" != ok ]; then
    printf '{"type":"result","subtype":"success","is_error":true,"session_id":"r%s","total_cost_usd":0,"num_turns":1,"api_error_status":%s,"result":"%s"}\n' "$n" "$s" "$FAKE_RESULT"
    exit 1
  fi
elif [ "$n" -le "${FAKE_REFUSALS:-0}" ]; then
  printf '{"type":"result","subtype":"success","is_error":true,"session_id":"r%s","total_cost_usd":0,"num_turns":1,"api_error_status":%s,"result":"%s"}\n' "$n" "${FAKE_STATUS:-429}" "$FAKE_RESULT"
  exit 1
fi
if [ -n "$FAKE_WORK" ]; then
  : # the runner claimed it (before: [claim], T-041)
  printf 'package x\n// t.Run("BUG-1 AC-1: fixed")\n' > x_test.go
  git add -A && git commit -qm "fix(x): BUG-1"
fi
echo '{"session_id":"s9","total_cost_usd":0.75,"num_turns":4,"is_error":false,"result":"done"}'
`

// paced is a runner over bugRepo with BUG-1 and BUG-2 ready, paceFake as
// its claude, no retries, budget b, a fake clock that starts now and a
// Sleep that only moves it, recording what it was asked to wait for.
type paced struct {
	r         *Runner
	root, dir string
	out       *strings.Builder
	t0        time.Time
	clock     time.Time
	untils    []time.Time // the time each sleep ended at
	callsAt   []int       // the sessions started before each sleep
}

func newPaced(t *testing.T, b adapter.Budget) *paced {
	t.Helper()
	root, dir := bugRepo(t)
	if err := os.WriteFile(filepath.Join(dir, "docs/work-items/BUG-2.md"), []byte("---\nid: BUG-2\ntitle: another bug\nstatus: pending\nkind: bug\npriority: low\nacceptance: [\"AC-1 fixed\"]\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "BUG-2")
	sh(t, dir, "git", "push", "-q", "origin", "main")
	fake := filepath.Join(root, "claude")
	if err := testbin.WriteFile(fake, []byte(paceFake), 0o755); err != nil {
		t.Fatal(err)
	}
	a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self", Budget: b}
	a.Defaults()
	a.Judges = []string{"questions", "tests"}
	a.Session.Retries = 0
	p := &paced{root: root, dir: dir, out: &strings.Builder{}}
	p.t0 = time.Now().Round(0).Truncate(time.Second)
	p.clock = p.t0
	// The fake's settings go to it alone, through Env; those a test sets
	// later are appended and override these.
	env := []string{"FAKE_CALLS=" + filepath.Join(root, "calls"), "FAKE_REFUSALS=", "FAKE_WORK=", "FAKE_STATUS=", "FAKE_STATUSES=", "FAKE_RESULT="}
	p.r = &Runner{Env: env, Root: dir, Claude: fake, Out: p.out, Engine: func() (*state.Engine, error) { return state.New(dir, a, nil) }}
	// The account's limits and usage command reach the runner through
	// Environ, never the process's, so the pace tests run side by side
	// (T-085, D-153); setEnv adds a test's own.
	for _, kv := range os.Environ() {
		switch k, _, _ := strings.Cut(kv, "="); k {
		case "FACTORY_USAGE_COMMAND", "FACTORY_BLOCK_USD", "FACTORY_WEEKLY_USD":
		default:
			p.r.Environ = append(p.r.Environ, kv)
		}
	}
	p.r.Now = func() time.Time { return p.clock }
	p.r.Sleep = func(ctx context.Context, d time.Duration) error {
		p.callsAt = append(p.callsAt, calls(t, root))
		p.clock = p.clock.Add(d)
		p.untils = append(p.untils, p.clock)
		return nil
	}
	return p
}

// setEnv sets a variable in the environment p's runner was given, the
// later entry winning.
func (p *paced) setEnv(kv string) { p.r.Environ = append(p.r.Environ, kv) }

// waits are the run log's wait lines.
func waits(t *testing.T, r *Runner) []Entry {
	t.Helper()
	var w []Entry
	for _, e := range readEntries(t, r) {
		if e.Wait != nil {
			w = append(w, e)
		}
	}
	return w
}

func TestFactoryRunPacesToTheBudgets(t *testing.T) {
	t.Parallel()
	t.Run("T-032 AC-1: entries in the last hour already cost hourly_usd; factory run starts no session, prints when the window opens, waits until then, and runs the next item", func(t *testing.T) {
		t.Parallel()
		p := newPaced(t, adapter.Budget{HourlyUSD: 5, DailyUSD: 40})
		p.r.record(Entry{Time: p.t0.Add(-10 * time.Minute), Item: "-", Step: "retro", Attempt: 1, CostUSD: 5, Outcome: "advanced"})
		if _, err := p.r.Run(context.Background(), 2, 0); err != nil {
			t.Fatal(err)
		}
		want := p.t0.Add(50 * time.Minute) // the $5 entry leaves the hour
		if len(p.untils) != 1 || !p.untils[0].Equal(want) || p.callsAt[0] != 0 {
			t.Fatalf("slept until %v with %v sessions started, want once until %v before any session", p.untils, p.callsAt, want)
		}
		if n := calls(t, p.root); n != 2 {
			t.Errorf("%d sessions after the wait, want 2: BUG-1, then BUG-2", n)
		}
		if line := "waiting until " + want.Format("2006-01-02 15:04 MST") + " (hourly budget $5.00)"; !strings.Contains(p.out.String(), line) {
			t.Errorf("the output lacks %q:\n%s", line, p.out)
		}
	})

	t.Run("T-032 AC-1: entries in the last 24 hours already cost daily_usd; the run waits until enough age out of the day", func(t *testing.T) {
		t.Parallel()
		p := newPaced(t, adapter.Budget{HourlyUSD: 5, DailyUSD: 40})
		p.r.record(Entry{Time: p.t0.Add(-5 * time.Hour), Item: "-", Step: "retro", Attempt: 1, CostUSD: 30, Outcome: "advanced"})
		p.r.record(Entry{Time: p.t0.Add(-3 * time.Hour), Item: "-", Step: "retro", Attempt: 1, CostUSD: 10, Outcome: "advanced"})
		if _, err := p.r.Run(context.Background(), 2, 0); err != nil {
			t.Fatal(err)
		}
		// The first entry ageing out leaves $10 of $40: room.
		if want := p.t0.Add(19 * time.Hour); len(p.untils) != 1 || !p.untils[0].Equal(want) || p.callsAt[0] != 0 {
			t.Fatalf("slept until %v, want once until %v before any session", p.untils, want)
		}
		if !strings.Contains(p.out.String(), "daily budget $40.00") || calls(t, p.root) != 2 {
			t.Errorf("want the daily budget named and two sessions after the wait:\n%s", p.out)
		}
	})

	t.Run("T-032 AC-1: the window must have room for the step's estimated cost, not only for any spend", func(t *testing.T) {
		t.Parallel()
		p := newPaced(t, adapter.Budget{HourlyUSD: 5})
		// A bug's build has cost $1; $4.50 spent ten minutes ago leaves $0.50.
		p.r.record(Entry{Time: p.t0.Add(-3 * time.Hour), Item: "BUG-1", Step: "build", Attempt: 1, CostUSD: 1, Outcome: "stuck"})
		p.r.record(Entry{Time: p.t0.Add(-10 * time.Minute), Item: "-", Step: "retro", Attempt: 1, CostUSD: 4.5, Outcome: "advanced"})
		if _, err := p.r.Run(context.Background(), 1, 0); err != nil {
			t.Fatal(err)
		}
		if want := p.t0.Add(50 * time.Minute); len(p.untils) != 1 || !p.untils[0].Equal(want) {
			t.Fatalf("slept until %v, want %v", p.untils, want)
		}
	})

	t.Run("T-032 AC-1: with no budget in the adapter factory run waits for nothing", func(t *testing.T) {
		t.Parallel()
		p := newPaced(t, adapter.Budget{})
		p.r.record(Entry{Time: p.t0.Add(-10 * time.Minute), Item: "-", Step: "retro", Attempt: 1, CostUSD: 500, Outcome: "advanced"})
		if _, err := p.r.Run(context.Background(), 2, 0); err != nil {
			t.Fatal(err)
		}
		if len(p.untils) != 0 || calls(t, p.root) != 2 || len(waits(t, p.r)) != 0 {
			t.Errorf("slept %v, %d sessions: want no wait and two sessions", p.untils, calls(t, p.root))
		}
	})

	t.Run("T-032 AC-1: --budget still stops the run once that many USD are spent", func(t *testing.T) {
		t.Parallel()
		p := newPaced(t, adapter.Budget{HourlyUSD: 5, DailyUSD: 40})
		res, err := p.r.Run(context.Background(), 10, 0.5)
		if err != nil {
			t.Fatal(err)
		}
		if len(res) != 1 || calls(t, p.root) != 1 || !strings.Contains(p.out.String(), "budget of $0.50 spent") {
			t.Errorf("results %+v, %d sessions, want one and the run stopped:\n%s", res, calls(t, p.root), p.out)
		}
	})
}

func TestFactoryRunWaitsOnA429(t *testing.T) {
	t.Parallel()
	madrid, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}
	// The session starts at a fixed time on Runner.Now (BUG-017): the
	// reset is read against it, so the wall clock, and the 15 minutes after
	// 18:40 and 08:00 Madrid when a reset reads as stale, change nothing.
	for _, c := range []struct {
		name, result string
		start        time.Time // the session's start, on Runner.Now
		want         time.Time // its reset
	}{
		{"T-032 AC-2: a 429 whose result reads resets 6:40pm (Europe/Madrid) records 18:40 Madrid as its reset, waits until then and runs the same step again", "You've hit your 5-hour limit · resets 6:40pm (Europe/Madrid)",
			time.Date(2026, 11, 10, 18, 20, 0, 0, madrid), time.Date(2026, 11, 10, 18, 40, 0, 0, madrid)},
		{"T-032 AC-2: a 429 whose result reads resets 8am (Europe/Madrid), with no minutes, waits until 8:00 Madrid", "You've hit your weekly limit · resets 8am (Europe/Madrid)",
			time.Date(2026, 11, 10, 8, 16, 0, 0, madrid), time.Date(2026, 11, 11, 8, 0, 0, 0, madrid)},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			p := newPaced(t, adapter.Budget{})
			p.t0, p.clock = c.start, c.start
			p.r.Env = append(p.r.Env, "FAKE_REFUSALS=1", "FAKE_RESULT="+c.result, "FAKE_WORK=1")
			res, err := p.r.Run(context.Background(), 1, 0)
			if err != nil {
				t.Fatalf("Run returned %v, want it to wait and go on\n%s", err, p.out)
			}
			e := readEntries(t, p.r)
			t.Run(fmt.Sprintf("BUG-017 AC-1: the reset is the next %s Madrid after a session started on Runner.Now at %s Madrid, whatever the wall clock reads", c.want.Format("15:04"), c.start.Format("15:04")), func(t *testing.T) {
				t.Parallel()
				if len(e) == 0 || e[0].Reset == nil || !e[0].Reset.Equal(c.want) {
					t.Fatalf("run log %+v, want the first entry's reset %v", e, c.want)
				}
			})
			t.Run("BUG-017 AC-2: the first entry carries the 429 and a reset strictly after the session's start and less than 24 hours after it, then a wait and BUG-1's same step advanced", func(t *testing.T) {
				t.Parallel()
				if len(e) != 3 || e[0].APIStatus != 429 || e[0].Reset == nil || e[1].Wait == nil || e[2].Item != "BUG-1" || e[2].Step != e[0].Step || e[2].Attempt != 1 || e[2].Outcome != "advanced" {
					t.Fatalf("run log %+v, want the refusal with its reset, a wait, then BUG-1's same step advanced", e)
				}
				// The entry's Time is the real clock (a real session's line
				// is dated by it); the reset is read against Runner.Now.
				if r := *e[0].Reset; !r.After(c.start) || r.Sub(c.start) >= 24*time.Hour {
					t.Errorf("reset %v, want strictly after the session's start %v and less than 24 hours after it", r, c.start)
				}
			})
			if len(e) != 3 || e[0].Reset == nil {
				return
			}
			reset := *e[0].Reset
			local := reset.In(madrid)
			if lines, _ := runLog(t, p.r); !strings.Contains(lines[0], fmt.Sprintf(`"reset":"%s`, local.Format("2006-01-02T15:04:05-07:00"))) {
				t.Errorf("the line does not record the reset in Madrid's zone: %s", lines[0])
			}
			if len(p.untils) != 1 || !p.untils[0].Equal(reset) || p.callsAt[0] != 1 {
				t.Errorf("slept until %v after %v sessions, want once until %v after the refused one", p.untils, p.callsAt, reset)
			}
			if w := "waiting until " + local.Format("2006-01-02 15:04 MST"); !strings.Contains(p.out.String(), w) {
				t.Errorf("the output lacks %q:\n%s", w, p.out)
			}
			if e[1].Wait.Reason != WaitRefused || len(res) != 2 {
				t.Errorf("wait %+v, results %+v: want a refused wait and two steps", e[1].Wait, res)
			}
		})
	}
	for _, c := range []struct {
		result string
		start  time.Time
	}{
		{"You've hit your 5-hour limit · resets 6:40pm (Europe/Madrid)", time.Date(2026, 11, 10, 18, 43, 0, 0, madrid)},
		{"You've hit your weekly limit · resets 8am (Europe/Madrid)", time.Date(2026, 11, 10, 8, 5, 0, 0, madrid)},
	} {
		t.Run(fmt.Sprintf("BUG-017 AC-1: a session started on Runner.Now at %s Madrid reads its reset as stale and waits the back-off, whatever the wall clock reads", c.start.Format("15:04")), func(t *testing.T) {
			t.Parallel()
			p := newPaced(t, adapter.Budget{})
			p.t0, p.clock = c.start, c.start
			p.r.Env = append(p.r.Env, "FAKE_REFUSALS=1", "FAKE_RESULT="+c.result, "FAKE_WORK=1")
			if _, err := p.r.Run(context.Background(), 1, 0); err != nil {
				t.Fatalf("Run returned %v\n%s", err, p.out)
			}
			e := readEntries(t, p.r)
			if len(e) != 3 || e[0].APIStatus != 429 || e[0].Reset != nil || e[1].Wait == nil || e[2].Outcome != "advanced" {
				t.Fatalf("run log %+v, want the refusal with no reset, a wait, then the step advanced", e)
			}
			if want := c.start.Add(backoffFirst); len(p.untils) != 1 || !p.untils[0].Equal(want) {
				t.Errorf("slept until %v, want once until %v, the first back-off", p.untils, want)
			}
		})
	}

	t.Run("T-032 AC-2: a 429 with no reset it can read waits the back-off, doubling, and the run never stops on it", func(t *testing.T) {
		t.Parallel()
		p := newPaced(t, adapter.Budget{})
		p.r.Env = append(p.r.Env, "FAKE_REFUSALS=2", "FAKE_RESULT=Rate limited, try later", "FAKE_WORK=1")
		if _, err := p.r.Run(context.Background(), 1, 0); err != nil {
			t.Fatalf("Run returned %v\n%s", err, p.out)
		}
		w := waits(t, p.r)
		if len(w) != 2 || w[0].Wait.Until.Sub(w[0].Wait.Started) != 15*time.Minute || w[1].Wait.Until.Sub(w[1].Wait.Started) != 30*time.Minute {
			t.Fatalf("waits %+v, want 15 minutes then 30", w)
		}
		if n := calls(t, p.root); n != 3 {
			t.Errorf("%d sessions, want two refused and one that built", n)
		}
		if e := readEntries(t, p.r); e[0].Reset != nil {
			t.Errorf("a reset %v recorded from a result that names none", e[0].Reset)
		}
	})

	for _, status := range []int{403, 401} {
		t.Run(fmt.Sprintf("T-032 AC-2: a refusal with %d ends the run with the status in its error and waits for nothing", status), func(t *testing.T) {
			t.Parallel()
			p := newPaced(t, adapter.Budget{HourlyUSD: 5})
			p.r.Env = append(p.r.Env, "FAKE_REFUSALS=1", "FAKE_STATUS="+fmt.Sprint(status), "FAKE_RESULT=Failed to authenticate")
			_, err := p.r.Run(context.Background(), 5, 0)
			var api *APIError
			if !errors.As(err, &api) || api.Status != status || !strings.Contains(err.Error(), fmt.Sprint(status)) {
				t.Fatalf("Run returned %v, want the %d", err, status)
			}
			if calls(t, p.root) != 1 || len(waits(t, p.r)) != 0 || len(p.untils) != 0 {
				t.Errorf("%d sessions, %d waits, want one session and no wait", calls(t, p.root), len(waits(t, p.r)))
			}
		})
	}
}

// usageFile writes the usage command's output and points
// FACTORY_USAGE_COMMAND at a script that counts its reads and prints it.
func usageFile(t *testing.T, p *paced, body string) {
	t.Helper()
	f := filepath.Join(p.root, "blocks.json")
	if err := os.WriteFile(f, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	p.setEnv("FACTORY_USAGE_COMMAND=echo x >> '" + filepath.Join(p.root, "reads") + "'; cat '" + f + "'")
}

func (p *paced) reads(t *testing.T) int {
	b, _ := os.ReadFile(filepath.Join(p.root, "reads"))
	return strings.Count(string(b), "x")
}

func block(start, end time.Time, active, gap bool, cost float64) string {
	return fmt.Sprintf(`{"id":"b","startTime":%q,"endTime":%q,"actualEndTime":null,"isActive":%t,"isGap":%t,"entries":3,"tokenCounts":{"inputTokens":1},"totalTokens":9,"costUSD":%g,"models":["opus"]}`,
		start.UTC().Format(time.RFC3339), end.UTC().Format(time.RFC3339), active, gap, cost)
}

func TestFactoryRunPacesToTheAccountsUsage(t *testing.T) {
	t.Parallel()
	t.Run("T-032 AC-3: with block_usd and weekly_usd, factory run reads the usage command before each session and waits for the active block's end, or for the oldest counted block to leave the 7 days", func(t *testing.T) {
		t.Parallel()
		t.Run("the active block is over block_usd", func(t *testing.T) {
			t.Parallel()
			p := newPaced(t, adapter.Budget{BlockUSD: 20, WeeklyUSD: 1000})
			end := p.t0.Add(4 * time.Hour)
			usageFile(t, p, `{"blocks":[`+block(p.t0.Add(-time.Hour), end, true, false, 25)+`]}`)
			if _, err := p.r.Run(context.Background(), 1, 0); err != nil {
				t.Fatal(err)
			}
			if len(p.untils) != 1 || !p.untils[0].Equal(end) || p.callsAt[0] != 0 || calls(t, p.root) != 1 {
				t.Fatalf("slept until %v, %d sessions; want once until the block's end %v, then one session", p.untils, calls(t, p.root), end)
			}
			if !strings.Contains(p.out.String(), "block $25.00 of $20.00") {
				t.Errorf("the output does not name the block limit:\n%s", p.out)
			}
			if w := waits(t, p.r); len(w) != 1 || w[0].Wait.Reason != WaitUsage {
				t.Errorf("waits %+v, want one usage wait", w)
			}
		})

		t.Run("the week is over weekly_usd; a gap block does not count", func(t *testing.T) {
			t.Parallel()
			p := newPaced(t, adapter.Budget{BlockUSD: 20, WeeklyUSD: 100})
			old := p.t0.Add(-6 * 24 * time.Hour)
			usageFile(t, p, `{"blocks":[`+block(old, old.Add(5*time.Hour), false, false, 60)+","+
				block(p.t0.Add(-3*24*time.Hour), p.t0.Add(-3*24*time.Hour+5*time.Hour), false, true, 1000)+","+
				block(p.t0.Add(-2*24*time.Hour), p.t0.Add(-2*24*time.Hour+5*time.Hour), false, false, 50)+`]}`)
			if _, err := p.r.Run(context.Background(), 1, 0); err != nil {
				t.Fatal(err)
			}
			if want := old.Add(7 * 24 * time.Hour); len(p.untils) != 1 || !p.untils[0].Equal(want) || calls(t, p.root) != 1 {
				t.Fatalf("slept until %v, want once until %v (the oldest block out of the week)", p.untils, want)
			}
			if !strings.Contains(p.out.String(), "weekly $110.00 of $100.00") {
				t.Errorf("the output does not name the weekly limit:\n%s", p.out)
			}
		})

		t.Run("both under: no wait, and the command is read before each session", func(t *testing.T) {
			t.Parallel()
			p := newPaced(t, adapter.Budget{BlockUSD: 20, WeeklyUSD: 100})
			usageFile(t, p, `{"blocks":[`+block(p.t0.Add(-time.Hour), p.t0.Add(4*time.Hour), true, false, 5)+`]}`)
			if _, err := p.r.Run(context.Background(), 2, 0); err != nil {
				t.Fatal(err)
			}
			if len(p.untils) != 0 || calls(t, p.root) != 2 || p.reads(t) != 2 {
				t.Errorf("slept %v, %d sessions, %d reads; want no wait, two sessions, two reads", p.untils, calls(t, p.root), p.reads(t))
			}
		})

		t.Run("the environment's limits override the adapter's", func(t *testing.T) {
			t.Parallel()
			p := newPaced(t, adapter.Budget{BlockUSD: 100})
			end := p.t0.Add(2 * time.Hour)
			usageFile(t, p, `{"blocks":[`+block(p.t0.Add(-3*time.Hour), end, true, false, 25)+`]}`)
			p.setEnv("FACTORY_BLOCK_USD=20")
			if _, err := p.r.Run(context.Background(), 1, 0); err != nil {
				t.Fatal(err)
			}
			if len(p.untils) != 1 || !p.untils[0].Equal(end) {
				t.Errorf("slept until %v, want %v", p.untils, end)
			}
		})

		t.Run("no limit set: the command never runs", func(t *testing.T) {
			t.Parallel()
			p := newPaced(t, adapter.Budget{HourlyUSD: 5})
			usageFile(t, p, `{"blocks":[]}`)
			if _, err := p.r.Run(context.Background(), 1, 0); err != nil {
				t.Fatal(err)
			}
			if p.reads(t) != 0 {
				t.Errorf("the usage command ran %d times with no limit set", p.reads(t))
			}
		})

		for _, c := range []struct{ name, command string }{
			{"a command not installed", "no-such-ccusage-t032 blocks --json"},
			{"output that does not parse", "echo not json"},
			{"output with no blocks", `echo '{"other":1}'`},
		} {
			t.Run(c.name+" is noted once over two sessions and the run paces on the run log alone", func(t *testing.T) {
				t.Parallel()
				p := newPaced(t, adapter.Budget{HourlyUSD: 5, BlockUSD: 20})
				p.setEnv("FACTORY_USAGE_COMMAND=" + c.command)
				p.r.record(Entry{Time: p.t0.Add(-10 * time.Minute), Item: "-", Step: "retro", Attempt: 1, CostUSD: 5, Outcome: "advanced"})
				if _, err := p.r.Run(context.Background(), 2, 0); err != nil {
					t.Fatal(err)
				}
				if n := strings.Count(p.out.String(), "account usage not read"); n != 1 {
					t.Errorf("noted %d times, want once:\n%s", n, p.out)
				}
				if calls(t, p.root) != 2 || len(p.untils) != 1 || !p.untils[0].Equal(p.t0.Add(50*time.Minute)) {
					t.Errorf("%d sessions, slept until %v; want the hourly wait and two sessions", calls(t, p.root), p.untils)
				}
			})
		}
	})
}

func TestEveryWaitIsARunLogLine(t *testing.T) {
	t.Parallel()
	t.Run("T-032 AC-5: a wait is a run log line naming its reason, start and end; the report keeps it apart from the sessions' seconds", func(t *testing.T) {
		t.Parallel()
		p := newPaced(t, adapter.Budget{HourlyUSD: 5})
		p.r.record(Entry{Time: p.t0.Add(-10 * time.Minute), Item: "BUG-1", Step: "build", Attempt: 1, CostUSD: 5, Outcome: "stuck"})
		if _, err := p.r.Run(context.Background(), 1, 0); err != nil {
			t.Fatal(err)
		}
		entries := readEntries(t, p.r)
		w := waits(t, p.r)
		if len(w) != 1 {
			t.Fatalf("wait lines %+v, want one", w)
		}
		got := w[0]
		until := p.t0.Add(50 * time.Minute)
		if got.Item != "-" || got.Step != "wait" || got.Wait.Reason != WaitBudget || !got.Wait.Started.Equal(p.t0) || !got.Wait.Until.Equal(until) || !got.Wait.Ended.Equal(until) || got.Seconds != 3000 || got.Wait.Interrupted {
			t.Errorf("wait line %+v %+v, want budget from %v to %v, 3000 seconds", got, got.Wait, p.t0, until)
		}
		for _, row := range Report(entries) {
			if row.Item == "-" {
				t.Errorf("the wait reads as a row: %+v", row)
			}
			if row.Item == "BUG-1" && row.Seconds >= 3000 {
				t.Errorf("BUG-1's seconds %v hold the wait", row.Seconds)
			}
		}
		if wt := Waited(entries); wt.Seconds != 3000 || wt.ByReason[WaitBudget] != 3000 {
			t.Errorf("waited %+v, want 3000 seconds of budget", wt)
		}
	})

	t.Run("T-032 AC-5: a run interrupted during a wait records the wait as interrupted and starts no session", func(t *testing.T) {
		t.Parallel()
		p := newPaced(t, adapter.Budget{HourlyUSD: 5})
		p.r.record(Entry{Time: p.t0.Add(-10 * time.Minute), Item: "-", Step: "retro", Attempt: 1, CostUSD: 5, Outcome: "advanced"})
		ctx, cancel := context.WithCancel(context.Background())
		p.r.Sleep = func(ctx context.Context, d time.Duration) error {
			cancel()
			p.clock = p.clock.Add(time.Minute)
			return ctx.Err()
		}
		_, err := p.r.Run(ctx, 2, 0)
		if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "interrupted while waiting") {
			t.Fatalf("Run returned %v, want interrupted while waiting", err)
		}
		if n := calls(t, p.root); n != 0 {
			t.Errorf("%d sessions started", n)
		}
		if w := waits(t, p.r); len(w) != 1 || !w[0].Wait.Interrupted || w[0].Seconds != 60 {
			t.Errorf("wait lines %+v, want one interrupted after 60 seconds", w)
		}
	})
}

func TestParseReset(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 11, 14, 19, 0, 0, 0, time.UTC) // 20:00 in Madrid
	got, ok := parseReset("resets 6:40pm (Europe/Madrid)", at)
	if want := time.Date(2026, 11, 15, 17, 40, 0, 0, time.UTC); !ok || !got.Equal(want) {
		t.Errorf("after 18:40 Madrid: %v %v, want the next day's %v", got, ok, want)
	}
	for _, bad := range []string{"resets soon", "resets 13pm (Europe/Madrid)", "resets 6pm (Nowhere/Land)", ""} {
		if _, ok := parseReset(bad, at); ok {
			t.Errorf("%q parsed", bad)
		}
	}
	if got, ok := parseReset("resets 12am (UTC)", at); !ok || !got.Equal(time.Date(2026, 11, 15, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("12am: %v", got)
	}
}

func TestARunInterruptedBetweenSessions(t *testing.T) {
	t.Parallel()
	t.Run("a run whose context has ended starts no further session, budget or not", func(t *testing.T) {
		t.Parallel()
		p := newPaced(t, adapter.Budget{})
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := p.r.Run(ctx, 5, 0)
		if !errors.Is(err, context.Canceled) || calls(t, p.root) != 0 {
			t.Errorf("Run returned %v after %d sessions, want interrupted before any", err, calls(t, p.root))
		}
	})
}

func TestAStaleResetIsNotADayAway(t *testing.T) {
	t.Parallel()
	madrid, _ := time.LoadLocation("Europe/Madrid")
	at := time.Date(2026, 11, 14, 18, 0, 30, 0, madrid)
	if got, ok := parseReset("resets 6pm (Europe/Madrid)", at); ok {
		t.Errorf("a reset 30 seconds past read as %v; want the back-off", got)
	}
	if got, ok := parseReset("resets 5pm (Europe/Madrid)", at); !ok || !got.Equal(time.Date(2026, 11, 15, 17, 0, 0, 0, madrid)) {
		t.Errorf("an hour past: %v %v, want tomorrow 17:00", got, ok)
	}
}

// spans are the lengths of the run log's waits, in order.
func spans(w []Entry) []time.Duration {
	var d []time.Duration
	for _, e := range w {
		d = append(d, e.Wait.Until.Sub(e.Wait.Started))
	}
	return d
}

func TestFactoryRunWaitsOutAServerError(t *testing.T) {
	t.Parallel()
	for _, status := range []int{500, 503, 529} {
		t.Run(fmt.Sprintf("BUG-043 AC-1: a session refused with %d waits the 429 back-off, logs the wait, and runs the item's step again", status), func(t *testing.T) {
			t.Parallel()
			p := newPaced(t, adapter.Budget{})
			p.r.Env = append(p.r.Env, fmt.Sprintf("FAKE_STATUSES=%d %d", status, status), "FAKE_RESULT=API Error: Overloaded", "FAKE_WORK=1")
			res, err := p.r.Run(context.Background(), 1, 0)
			if err != nil {
				t.Fatalf("Run returned %v\n%s", err, p.out)
			}
			w := waits(t, p.r)
			if got := spans(w); len(got) != 2 || got[0] != backoffFirst || got[1] != 2*backoffFirst {
				t.Fatalf("waits %v, want %v then %v", got, backoffFirst, 2*backoffFirst)
			}
			for _, e := range w {
				if e.Wait.Reason != WaitRefused || !strings.Contains(e.Wait.Detail, fmt.Sprint(status)) {
					t.Errorf("wait %+v, want a refused wait naming %d", e.Wait, status)
				}
			}
			if !strings.Contains(p.out.String(), fmt.Sprintf("the API refused BUG-1's session (%d)", status)) || !strings.Contains(p.out.String(), "waiting until") {
				t.Errorf("the output does not name the refusal and the wait:\n%s", p.out)
			}
			e := readEntries(t, p.r)
			if n := calls(t, p.root); n != 3 || e[len(e)-1].Item != "BUG-1" || e[len(e)-1].Outcome != "advanced" {
				t.Errorf("%d sessions, last entry %+v: want two refused and BUG-1's step again, advanced", n, e[len(e)-1])
			}
			if len(p.callsAt) != 2 || p.callsAt[0] != 1 || p.callsAt[1] != 2 || len(res) != 3 {
				t.Errorf("slept after %v sessions, %d results: want a wait after each refusal", p.callsAt, len(res))
			}
		})
	}
	t.Run("BUG-043 AC-1: a 4xx other than 429 is no server error and is not waited out", func(t *testing.T) {
		t.Parallel()
		p := newPaced(t, adapter.Budget{})
		p.r.Env = append(p.r.Env, "FAKE_STATUSES=499", "FAKE_WORK=1")
		var api *APIError
		if _, err := p.r.Run(context.Background(), 1, 0); !errors.As(err, &api) || api.Status != 499 {
			t.Fatalf("Run returned %v, want the 499", err)
		}
		if len(p.untils) != 0 || calls(t, p.root) != 1 {
			t.Errorf("%d waits, %d sessions: want none and one", len(p.untils), calls(t, p.root))
		}
	})
}

func TestFactoryRunStillStopsOnARefusedLogin(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ statuses, last string }{{"401", "401"}, {"403", "403"}, {"503 401", "401"}, {"529 500 403", "403"}} {
		t.Run(fmt.Sprintf("BUG-043 AC-2: refusals %s end the run at once on the %s and name it", c.statuses, c.last), func(t *testing.T) {
			t.Parallel()
			p := newPaced(t, adapter.Budget{})
			p.r.Env = append(p.r.Env, "FAKE_STATUSES="+c.statuses, "FAKE_RESULT=Failed to authenticate", "FAKE_WORK=1")
			_, err := p.r.Run(context.Background(), 5, 0)
			var api *APIError
			if !errors.As(err, &api) || fmt.Sprint(api.Status) != c.last || !strings.Contains(err.Error(), c.last) {
				t.Fatalf("Run returned %v, want the %s", err, c.last)
			}
			n := len(strings.Fields(c.statuses))
			if calls(t, p.root) != n || len(waits(t, p.r)) != n-1 {
				t.Errorf("%d sessions, %d waits; want %d and %d: no wait after the %s", calls(t, p.root), len(waits(t, p.r)), n, n-1, c.last)
			}
			if want := fmt.Sprintf("run stopped: the API refused BUG-1's session (%s)", c.last); !strings.Contains(p.out.String(), want) {
				t.Errorf("the output lacks %q:\n%s", want, p.out)
			}
		})
	}
}

func TestFactoryRunStopsAfterFiveServerErrors(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, statuses string
		sessions       int
		waits          []time.Duration
	}{
		{"five in a row", "500 503 529 500 529", 5, []time.Duration{15 * time.Minute, 30 * time.Minute, time.Hour, 2 * time.Hour}},
		{"a 429 among them neither counts nor resets", "500 503 429 529 500 529", 6, []time.Duration{15 * time.Minute, 30 * time.Minute, 15 * time.Minute, time.Hour, 2 * time.Hour}},
	} {
		t.Run("BUG-043 AC-3: after five sessions in a row refused with 500 or above, factory run stops and says so with the last status: "+c.name, func(t *testing.T) {
			t.Parallel()
			p := newPaced(t, adapter.Budget{})
			p.r.Env = append(p.r.Env, "FAKE_STATUSES="+c.statuses+" ok", "FAKE_RESULT=API Error: Overloaded", "FAKE_WORK=1")
			_, err := p.r.Run(context.Background(), 5, 0)
			var api *APIError
			if !errors.As(err, &api) || api.Status != 529 {
				t.Fatalf("Run returned %v, want the last 529\n%s", err, p.out)
			}
			if n := calls(t, p.root); n != c.sessions {
				t.Errorf("%d sessions, want %d: none after the fifth server error", n, c.sessions)
			}
			if got := spans(waits(t, p.r)); fmt.Sprint(got) != fmt.Sprint(c.waits) {
				t.Errorf("waits %v, want %v: none after the fifth", got, c.waits)
			}
			if want := "run stopped: the API refused five sessions in a row (last status 529)"; !strings.Contains(p.out.String(), want) {
				t.Errorf("the output lacks %q:\n%s", want, p.out)
			}
		})
	}
	t.Run("BUG-043 AC-3: a session that runs between server errors starts the count and the back-off again", func(t *testing.T) {
		t.Parallel()
		p := newPaced(t, adapter.Budget{})
		// No work: the session that runs leaves BUG-1 stuck, and BUG-2 is next.
		p.r.Env = append(p.r.Env, "FAKE_STATUSES=500 500 500 500 ok 503 503 503 503 ok")
		if _, err := p.r.Run(context.Background(), 10, 0); err != nil {
			t.Fatalf("Run returned %v, want no stop: no five in a row\n%s", err, p.out)
		}
		q := []time.Duration{15 * time.Minute, 30 * time.Minute, time.Hour, 2 * time.Hour}
		if got := spans(waits(t, p.r)); fmt.Sprint(got) != fmt.Sprint(append(q, q...)) {
			t.Errorf("waits %v, want %v twice", got, q)
		}
		if n := calls(t, p.root); n != 10 {
			t.Errorf("%d sessions, want 10", n)
		}
	})
}

func TestAServerErrorsItemMovedDuringTheWait(t *testing.T) {
	t.Parallel()
	t.Run("BUG-043 AC-1: an item that owes no step after the wait is not run again, and the run goes on to the next", func(t *testing.T) {
		t.Parallel()
		refusedThenParked(t, "503")
	})
	t.Run("BUG-045 AC-1: after a 429 and the wait, an item that owes no step is not run again, and the run picks the next", func(t *testing.T) {
		t.Parallel()
		refusedThenParked(t, "429")
	})
}

// refusedThenParked runs the queue with BUG-1's first session refused with
// status, the owner parking BUG-1 on the base during the wait, and checks
// the run picks BUG-2 next instead of running BUG-1 again.
func refusedThenParked(t *testing.T, status string) {
	t.Helper()
	p := newPaced(t, adapter.Budget{})
	p.r.Env = append(p.r.Env, "FAKE_STATUSES="+status)
	sleep := p.r.Sleep
	p.r.Sleep = func(ctx context.Context, d time.Duration) error {
		f := filepath.Join(p.dir, "docs/work-items/BUG-1.md")
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(strings.Replace(string(b), "status: pending", "status: parked", 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		sh(t, p.dir, "git", "commit", "-qam", "park BUG-1")
		sh(t, p.dir, "git", "push", "-q", "origin", "main")
		return sleep(ctx, d)
	}
	res, err := p.r.Run(context.Background(), 5, 0)
	if err != nil {
		t.Fatalf("Run returned %v, want it to go on past the parked item\n%s", err, p.out)
	}
	if len(res) != 2 || res[0].Item != "BUG-1" || res[1].Item != "BUG-2" {
		t.Errorf("results %+v, want BUG-1's refused step and BUG-2's", res)
	}
	if n := calls(t, p.root); n != 2 || len(p.untils) != 1 {
		t.Errorf("%d sessions, %d waits: want BUG-1's refused one, one wait, then BUG-2's", n, len(p.untils))
	}
	if want := fmt.Sprintf("the API refused BUG-1's session (%s)", status); !strings.Contains(p.out.String(), want) {
		t.Errorf("the output lacks %q:\n%s", want, p.out)
	}
}
