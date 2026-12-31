// Package runner starts the sessions: one headless `claude -p` per step of
// one item, in the item's own worktree. It judges a step only by the state
// the engine reads afterwards, never by what the session says; when the
// state isn't reached it resumes the session naming what is missing, up to
// the adapter's retries, then calls the item stuck (D-001).
//
// The runner adds no checks of its own. What it records is the run log, one
// line per session, kept in the git directory so it is never committed and
// never read as state.
package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/GermanDZ/software-factory/internal/environ"
	"io"
	"maps"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/brief"
	"github.com/GermanDZ/software-factory/internal/sandbox"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/tools"
	"github.com/GermanDZ/software-factory/steps"
)

// Runner runs steps in one repository.
type Runner struct {
	Root      string           // the repository's main checkout
	Adapter   *adapter.Adapter // nil: read from Root after inception
	PluginDir string           // the factory plugin, loaded into each session
	Claude    string           // the claude binary (default "claude")
	// AllowCommands are commands the operator lets adapters allow beyond
	// SafeCommands.
	AllowCommands []string
	Out           io.Writer // progress lines
	// Engine builds a fresh engine; each check re-reads the repository.
	Engine func() (*state.Engine, error)
	// Tools is the registry a step's before: and after: tools resolve in,
	// as `factory <tool> <ID>` resolves them; nil means tools.New with the
	// operator's PATH and no command shadowing a tool.
	Tools func(a *adapter.Adapter) *tools.Registry
	// Now is the clock that dates a retrospective and that factory run
	// paces by; nil means time.Now.
	Now func() time.Time
	// Sleep waits d or until ctx ends, for factory run's waits (T-032);
	// nil means wallSleep, which follows the wall clock.
	Sleep func(ctx context.Context, d time.Duration) error
	// Env holds extra environment entries ("KEY=value") for the claude
	// child alone, appended after the environment the runner inherited, so
	// an entry overrides an inherited one of the same name. No other child
	// sees them: the tools, the adopt flow's scripts, gh and git start as
	// before. factory step and factory run leave it empty; tests pass their
	// fakes' settings through it (T-060).
	Env []string
	// Environ is the environment the runner was given: every child's but
	// git's, and the one its lookups (claude, gh, a tool on PATH) and its
	// FACTORY_* limits read. factory's entry point passes its own (T-064);
	// nil is the process's.
	Environ []string

	// stepOverride, set only by tests, changes the step once it is
	// resolved, so a test lists tools on a real step without editing its
	// file. A field, not a package variable, so such tests run in parallel.
	stepOverride func(*steps.Step)
	// The sandbox's seams (T-126): nil finds sandbox-exec, listens with
	// net.Listen and dials with a net.Dialer.
	sandboxFind   func() (sandbox.Wrapper, error)
	sandboxListen func(network, addr string) (net.Listener, error)
	sandboxDial   func(ctx context.Context, network, addr string) (net.Conn, error)
}

// Session is what one claude -p call reported.
//
// On a resumed session total_cost_usd and every modelUsage count are
// cumulative over the whole session, while usage counts only the latest
// invocation and leaves out subagents and other models; the modelUsage
// costs sum to total_cost_usd (checked against real outputs, T-020's plan).
// So tokens are summed over ModelUsage, and an attempt's tokens and cost
// are what the session added since the previous attempt (D-026, BUG-009).
type Session struct {
	ID       string  `json:"session_id"`
	Cost     float64 `json:"total_cost_usd"`
	Turns    int     `json:"num_turns"`
	Duration int     `json:"duration_ms"`
	IsError  bool    `json:"is_error"`
	Result   string  `json:"result"`
	Subtype  string  `json:"subtype"`
	// APIErrorStatus: the HTTP status of the API error the session ended
	// on (429, 403), null when it ended on none (BUG-012).
	// Decoded by sessionJSON, which drops a value that is not a number.
	APIErrorStatus *int                  `json:"-"`
	ModelUsage     map[string]ModelUsage `json:"modelUsage"`
	// Transcript: where the runner kept the session's stream, relative to
	// the factory directory (sessions/<name>.jsonl); empty when it could
	// not write it (T-124).
	Transcript string `json:"-"`
	// ModelID: the exact model the session started on (startedOn); empty
	// when its stream did not say (T-146).
	ModelID string `json:"-"`
}

// resultJSON reads a session's result from what claude printed: with
// --output-format stream-json, the last line whose type is result; a
// single object with no type, or of type result, is that result itself
// (--output-format json, and the fakes written before T-124).
func resultJSON(b []byte, s *Session) error {
	b = bytes.TrimSpace(b)
	var head struct {
		Type string `json:"type"`
	}
	if json.Unmarshal(b, &head) == nil {
		if head.Type != "" && head.Type != "result" {
			return fmt.Errorf("the session printed no result event")
		}
		return sessionJSON(b, s)
	}
	lines := bytes.Split(b, []byte("\n"))
	for i := len(lines) - 1; i >= 0; i-- {
		l := bytes.TrimSpace(lines[i])
		head.Type = ""
		if json.Unmarshal(l, &head) == nil && head.Type == "result" {
			return sessionJSON(l, s)
		}
	}
	return fmt.Errorf("the session printed no result event")
}

// startedOn is the exact model a session says it started on: the model of
// its stream's first init event, which a hook's events may precede. Empty
// when there is none or it names no model, never a guess from modelUsage,
// which lists subagents' models too (T-146, D-250).
func startedOn(stream []byte) string {
	for l := range bytes.Lines(stream) {
		var ev struct {
			Type    string `json:"type"`
			Subtype string `json:"subtype"`
			Model   string `json:"model"`
		}
		if json.Unmarshal(l, &ev) == nil && ev.Type == "system" && ev.Subtype == "init" {
			return ev.Model
		}
	}
	return ""
}

// sessionJSON decodes a session's result. Its api_error_status is nil
// when null, absent or not a number: a field the CLI changes must not lose
// the session's id and cost (BUG-012).
func sessionJSON(b []byte, s *Session) error {
	var raw struct {
		Session
		Status json.RawMessage `json:"api_error_status"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	*s = raw.Session
	var n *int // stays nil on null
	if json.Unmarshal(raw.Status, &n) == nil {
		s.APIErrorStatus = n
	}
	return nil
}

// ModelUsage is one model's counts in a session's modelUsage.
type ModelUsage struct {
	InputTokens              int64 `json:"inputTokens"`
	OutputTokens             int64 `json:"outputTokens"`
	CacheReadInputTokens     int64 `json:"cacheReadInputTokens"`
	CacheCreationInputTokens int64 `json:"cacheCreationInputTokens"`
}

// Tokens are the tokens one attempt used, over every model of the session.
type Tokens struct {
	Input         int64 `json:"input"`
	Output        int64 `json:"output"`
	CacheRead     int64 `json:"cache_read"`
	CacheCreation int64 `json:"cache_creation"`
}

// tokens sums the session's modelUsage; nil when it reported none.
func (s *Session) tokens() *Tokens {
	if s == nil || len(s.ModelUsage) == 0 {
		return nil
	}
	var t Tokens
	for _, u := range s.ModelUsage {
		t.Input += u.InputTokens
		t.Output += u.OutputTokens
		t.CacheRead += u.CacheReadInputTokens
		t.CacheCreation += u.CacheCreationInputTokens
	}
	return &t
}

// attemptTokens is what an attempt added: the session's cumulative sums
// minus the previous attempt's. If any count went down the CLI reported
// the invocation alone, and the sums are taken as they are (D-026 §2).
func attemptTokens(now Tokens, prev *Tokens) Tokens {
	if prev == nil {
		return now
	}
	if now.Input < prev.Input || now.Output < prev.Output || now.CacheRead < prev.CacheRead || now.CacheCreation < prev.CacheCreation {
		return now
	}
	return Tokens{now.Input - prev.Input, now.Output - prev.Output, now.CacheRead - prev.CacheRead, now.CacheCreation - prev.CacheCreation}
}

// attemptCost is what an attempt added to total_cost_usd, which is
// cumulative over a resumed session like the tokens: the session's total
// minus what it reported on the previous attempt, or the total as it is
// when it went down (BUG-009, D-026 §2).
func attemptCost(now float64, prev *Session) float64 {
	if prev == nil || now < prev.Cost {
		return now
	}
	return now - prev.Cost
}

// Entry is one line of the run log.
type Entry struct {
	Time    time.Time `json:"time"`
	Item    string    `json:"item"`
	Step    string    `json:"step"`
	Attempt int       `json:"attempt"`
	Model   string    `json:"model"`
	// Effort is the --effort the session ran with; absent on a line
	// written before T-010 (D-040 §8).
	Effort string `json:"effort,omitempty"`
	// ModelID: the exact model the session said it started on, beside the
	// name the step asked for in Model (T-146, D-250); absent on a line
	// written before T-146, on a start line, and when the session said none.
	ModelID string   `json:"model_id,omitempty"`
	Session string   `json:"session,omitempty"`
	Turns   int      `json:"turns"`
	CostUSD float64  `json:"cost_usd"`
	Seconds float64  `json:"seconds"`
	From    string   `json:"from"`
	Reached string   `json:"reached"`
	Outcome string   `json:"outcome"` // advanced, sent back, retry or stuck; Error says what failed
	Missing []string `json:"missing,omitempty"`
	Error   string   `json:"error,omitempty"`
	// APIError: the api_error_status the session's result carried (429,
	// 403), absent when it carried none; factory log counts the entry as
	// refused (BUG-013).
	APIStatus int    `json:"api_error,omitempty"`
	Worktree  string `json:"worktree,omitempty"`
	// Transcript: the session's whole stream, every event it printed, kept
	// under the factory directory as sessions/<name>.jsonl (T-124); absent
	// on a line written before T-124 or a session that printed no result.
	Transcript string `json:"transcript,omitempty"`
	// Tokens: what the session reported for this attempt; nil for an entry
	// written before T-020 or a session that printed no modelUsage.
	Tokens *Tokens `json:"tokens,omitempty"`
	// BriefBytes: the size of the brief the session started from (the
	// prompt, for inception), on every attempt of the step.
	BriefBytes *int `json:"brief_bytes,omitempty"`
	// Tools: the step's before tools (on attempt 1) and the attempt's after
	// tools, in the order they ran (T-014, D-047 §5). Turns and CostUSD
	// stay the session's alone.
	Tools []ToolRun `json:"tools,omitempty"`
	// Reset: when a 429's result says the limit resets, read from its
	// text (T-032, D-056); absent when it says none it can read.
	Reset *time.Time `json:"reset,omitempty"`
	// Wait: set only on a wait line (item "-", step "wait"), what
	// factory run waited for (T-032).
	Wait *Wait `json:"wait,omitempty"`
	// PID: set only on a start line (outcome "started"), the factory
	// process that started the session (T-033, D-064 §2).
	PID int `json:"pid,omitempty"`
	// Tip: set only on a stuck line, what the item's work stood at when it
	// stuck: its branch's commit, or "blob:" and its item file's blob on
	// the base when no branch claims it. factory run starts no session on
	// an item whose last line is stuck at its next step with the same tip;
	// a line with none skips nothing (BUG-040). A reply's is "comment:"
	// and the comment it was owed to, which no commit moves (T-149).
	Tip string `json:"tip,omitempty"`
	// Issue: set only on a discussion's reply, the issue it was owed on.
	Issue int `json:"issue,omitempty"`
}

// ToolRun is one before or after tool the runner ran.
type ToolRun struct {
	Name    string  `json:"name"`
	Seconds float64 `json:"seconds"`
	Result  string  `json:"result"` // ok or failed
	Error   string  `json:"error,omitempty"`
}

// ToolError is a before tool's failure, or the item's worktree that could
// not be made or filled (commands.worktree, D-110 §4): no session started.
// factory run counts the item stuck and goes on (D-047 §2).
type ToolError struct{ Err error }

func (e *ToolError) Error() string { return e.Err.Error() }
func (e *ToolError) Unwrap() error { return e.Err }

// APIError is a session the API refused: its result carried an
// api_error_status (a 429 rate limit, a 403, a 529). The step ends stuck after
// that attempt (BUG-012). factory run waits on a 429, until Reset when its
// result named one (T-032), and a back-off on 500 or above, up to five in a
// row (BUG-043); it stops on any other status, since the next session runs
// on the same account.
type APIError struct {
	Status int
	Err    error
	// Reset is when a 429's result says the limit resets; zero when it
	// says none the runner can read.
	Reset time.Time
}

func (e *APIError) Error() string {
	if e.Err == nil {
		return fmt.Sprintf("the API refused the session: API error %d", e.Status)
	}
	return e.Err.Error()
}
func (e *APIError) Unwrap() error { return e.Err }

// neverRan: the session ended in an APIError and its attempt added at
// most one turn and no cost, so the API refused it before it did anything.
// The turns and cost are the attempt's own, the session's totals minus
// what it reported on the previous attempt (prev), since a resumed
// session reports totals (BUG-009); a session with no report ran, as far
// as the runner knows. It is narrower than IsRefused, which counts any
// api_error line for factory log (D-051 §2): a session that worked before
// the refusal ran (BUG-044, D-197).
func neverRan(apiErr *APIError, sess, prev *Session) bool {
	if apiErr == nil || sess == nil {
		return false
	}
	turns := sess.Turns
	if prev != nil && turns >= prev.Turns {
		turns -= prev.Turns
	}
	return turns <= 1 && attemptCost(sess.Cost, prev) == 0
}

// Result is how one step ended.
type Result struct {
	Item, Step string
	From, To   state.Name
	Advanced   bool
	// SentBack: the step ended at one of its back states (steps.Step.Back),
	// not where it started; Advanced is true too, so factory run goes on
	// to the item's next step.
	SentBack bool
	// Held: under merge: self, a ship that left its pull request open
	// (a draft, a red check, or a merge refused): logged advanced, not
	// resumed, and factory run skips the item for the rest of the run
	// (T-035, D-071 §4). A ship whose gate tool failed is resumed instead
	// (T-147, D-251).
	Held bool
	// NotPosted is why a discussion's last refused reply did not reach its
	// issue, when no attempt's did (T-149): factory step fails with it, and
	// factory run goes on, as for any stuck step.
	NotPosted error
	Attempts  int
	CostUSD   float64
}

func (r *Runner) logf(format string, args ...any) {
	if r.Out != nil {
		fmt.Fprintf(r.Out, "factory: "+format+"\n", args...)
	}
}

// Step runs one step of one item: the step named, or the item's next.
func (r *Runner) Step(id, stepName string) (*Result, error) {
	return r.step(target{id: id, step: stepName})
}

// step is Step on a target, which names the issue of a discussion's reply.
func (r *Runner) step(t target) (*Result, error) {
	id, stepName := t.id, t.step
	// An item a live run of this clone holds starts nothing here, and
	// nothing is logged, so its start line stays the last (BUG-039).
	if err := r.heldError(id); err != nil {
		return nil, err
	}
	e, err := r.Engine()
	if err != nil {
		return nil, err
	}
	if err := r.checkModels(e.Adapter); err != nil {
		return nil, err
	}
	if err := r.checkSandbox(e.Adapter); err != nil {
		return nil, err
	}
	b, err := brief.BuildOn(e, id, stepName, t.issue)
	if err != nil {
		return nil, err
	}
	st := b.Step
	if r.stepOverride != nil {
		r.stepOverride(&st)
	}
	from := b.State.State // the state before any tool ran (D-047 §4)
	res := &Result{Item: id, Step: st.Step, From: from}
	var before []ToolRun
	if len(st.Before) > 0 {
		start := time.Now()
		runs, terr := r.runTools(id, st.Before)
		if terr != nil {
			// No session starts; the attempt is logged stuck with the
			// tool's error, and the item is not marked (D-007 §5).
			entry := Entry{Time: start, Item: id, Step: st.Step, Attempt: 1, Model: st.Model, Effort: st.Effort,
				From: string(from), Seconds: time.Since(start).Seconds(), Outcome: "stuck", Error: terr.Error(), Tools: runs}
			if now, err := r.reread(id); err == nil {
				res.To = now.State
				entry.Reached, entry.Missing = string(now.State), now.Missing
			}
			r.recordStuck(entry) // a claim that failed: tried again once the item moves (BUG-040)
			r.logf("%s: no session started: %v", id, terr)
			return res, &ToolError{Err: terr}
		}
		before = runs
		// The tools ran (a claim may have pushed): anything that ends the
		// step before a session is logged with them.
		noSession := func(now *state.State, outcome string, err error) {
			entry := Entry{Time: start, Item: id, Step: st.Step, Attempt: 1, Model: st.Model, Effort: st.Effort,
				From: string(from), Seconds: time.Since(start).Seconds(), Outcome: outcome, Tools: runs}
			if err != nil {
				entry.Error = err.Error()
			}
			if now != nil {
				res.To = now.State
				entry.Reached, entry.Missing = string(now.State), now.Missing
			}
			r.record(entry)
		}
		// The tools changed the repository (a claim's branch): the brief
		// is built again from a fresh engine, for the step first resolved.
		if e, err = r.Engine(); err != nil {
			noSession(nil, "stuck", err)
			return res, err
		}
		if b, err = brief.Build(e, id, st.Step); err != nil {
			noSession(nil, "stuck", err)
			return res, err
		}
		st = b.Step
		if r.stepOverride != nil {
			r.stepOverride(&st)
		}
		// A tool that moved the item off the step's from states (a claim
		// that found another clone's work) leaves no session owed: done at
		// a to state, else stuck (D-047 §4).
		if now := b.State; now.State != from && !slices.Contains(st.From, string(now.State)) {
			if slices.Contains(st.To, string(now.State)) && now.Next != st.Skill {
				res.Advanced = true
				noSession(&now, "advanced", nil)
				r.logf("%s: the before tools left it at %s; no session needed", id, now.State)
				return res, nil
			}
			err := fmt.Errorf("after the before tools %s reads %s, which %s does not start from; no session started", id, now.State, st.Skill)
			noSession(&now, "stuck", err)
			r.logf("%s: %v", id, err)
			return res, nil
		}
	}
	// A discussion's reply has a worktree and a reading of its own (T-149).
	talk := st.Step == brief.Discuss
	makeWorktree := r.worktree
	if talk {
		makeWorktree = r.discussWorktree
		// Read again before the worktree is replaced: another run may
		// have started its session there while this one read the forge.
		if err := r.heldError(id); err != nil {
			return nil, err
		}
		if done := r.postKept(e, b, res); done {
			return res, nil
		}
	}
	wt, err := makeWorktree(e, id)
	if err != nil {
		// No session starts in a worktree that could not be made or filled
		// (commands.worktree): logged stuck, with the before tools' runs
		// when they ran, and a ToolError, so factory run goes on (D-110 §4).
		entry := Entry{Time: time.Now(), Item: id, Step: st.Step, Attempt: 1, Model: st.Model, Effort: st.Effort,
			From: string(from), Outcome: "stuck", Error: err.Error(), Tools: before}
		if now, rerr := r.reread(id); rerr == nil {
			res.To = now.State
			entry.Reached, entry.Missing = string(now.State), now.Missing
		}
		r.record(entry)
		r.logf("%s: no session started: %v", id, err)
		return res, &ToolError{Err: err}
	}
	// The ids the engine reads before the first session, once: a new item a
	// session leaves on a local branch (a split's later slice, T-046) is
	// pushed after each attempt, and one whose push failed is tried again
	// after the next (D-121).
	known := knownIDs(e)
	// Read again after the tools and the worktree, which can take
	// minutes: a run that wrote its start line meanwhile holds the item,
	// and this one writes nothing (BUG-039).
	if err := r.heldError(id); err != nil {
		return nil, err
	}
	if talk { // after the held check: a holder's worktree is the same path
		defer func() {
			if err := tools.DropDiscussWorktree(r.Root, e.Adapter, id); err != nil {
				r.logf("%s: removing the discussion's worktree %s: %v", id, wt, err)
			}
		}()
	}
	prompt := b.Text
	briefBytes := len(b.Text)
	sessionID := ""
	var prev *Session         // what the session reported on the previous attempt
	var sessionTokens *Tokens // the session's cumulative token sums, as last reported
	for attempt := 1; attempt <= e.Adapter.Session.Retries+1; attempt++ {
		r.logf("%s: %s from %s, attempt %d, in %s, %s", id, st.Skill, from, attempt, wt, limitText(e.Adapter.Session.Limit()))
		start := time.Now().Round(0)
		// The reset of a 429 is read against the session's start on the
		// runner's clock, so a test fixes it (BUG-017); the line keeps the
		// real clock, which windows over the log read.
		startNow := r.now()
		r.record(Entry{Time: start, Item: id, Step: st.Step, Issue: b.State.Issue, Attempt: attempt, Model: st.Model, Effort: st.Effort,
			From: string(from), Outcome: OutcomeStarted, Worktree: wt, PID: os.Getpid()})
		// Every session Step starts is fenced when the adapter says so
		// (T-126, D-217 §1); the other callers' are not yet.
		sess, runErr := r.claudeWith(e.Adapter, wt, st, prompt, sessionID, id, sessionOpts{sandbox: e.Adapter.Session.Sandbox})
		entry := Entry{Time: start, Item: id, Step: st.Step, Issue: b.State.Issue, Attempt: attempt, Model: st.Model, Effort: st.Effort,
			From: string(from), Seconds: time.Since(start).Seconds(), Worktree: wt, BriefBytes: &briefBytes}
		if attempt == 1 {
			entry.Tools = before
		}
		lastReport := prev // what the session reported before this attempt
		entry.fromStream(sess, runErr)
		if sess != nil {
			sessionID = sess.ID
			entry.Session, entry.Turns, entry.CostUSD = sess.ID, sess.Turns, attemptCost(sess.Cost, prev)
			res.CostUSD += entry.CostUSD
			if now := sess.tokens(); now != nil {
				t := attemptTokens(*now, sessionTokens)
				entry.Tokens, sessionTokens = &t, now
			}
			prev = sess
		}
		res.Attempts = attempt
		var apiErr *APIError // a refused session is not resumed (BUG-012)
		if runErr != nil {
			entry.Error = runErr.Error()
			if errors.As(runErr, &apiErr) {
				entry.APIStatus = apiErr.Status
				if apiErr.Status == 429 && sess != nil {
					if t, ok := parseReset(sess.Result, startNow); ok {
						apiErr.Reset, entry.Reset = t, &t
					}
				}
			}
			r.logf("%s: the session ended: %v", id, runErr)
		}
		var interrupted *InterruptError
		if errors.As(runErr, &interrupted) {
			// The operator asked factory to stop: no after tools, no
			// pushes, no retry (T-110, D-189 §2).
			entry.Outcome = "stuck"
			r.record(entry) // no tip: the operator stopped it, and the next run tries it (BUG-040)
			r.logf("%s: stuck; an interrupted session is not resumed and its after tools do not run", id)
			return res, interrupted
		}
		// The after tools run on what the session left, before the state
		// is read; a failure stops them and is reported, and the state
		// still decides (D-047 §3). A session that never ran leaves
		// nothing for them, and they do not run (BUG-044).
		var runs []ToolRun
		var toolErr error
		never := neverRan(apiErr, sess, lastReport)
		if never && len(st.After) > 0 {
			r.logf("%s: the session never ran; its after tools do not run", id)
		}
		if !never {
			runs, toolErr = r.runTools(id, st.After)
		}
		entry.Tools = append(entry.Tools, runs...)
		failed := "" // the after tool that failed
		if toolErr != nil {
			failed = runs[len(runs)-1].Name
		}
		if toolErr != nil {
			entry.Error = strings.TrimPrefix(entry.Error+"; "+toolErr.Error(), "; ")
			if talk {
				res.NotPosted = toolErr // until an attempt's reply stands
			}
		}
		// A session holds no credentials, so an item it filed is pushed
		// here, as after factory file's session (D-121). A reply's files
		// nothing.
		if !talk {
			r.pushFiled(&entry, known, true)
		}

		var now state.State
		if talk {
			now, err = r.rereadDiscussion(id, b.State.Issue)
		} else {
			now, err = r.reread(id)
		}
		if err != nil && talk {
			// The forge did not answer after the session: whether the
			// reply stands is not known, and the next run reads it.
			entry.Outcome = "stuck"
			entry.Error = strings.TrimPrefix(entry.Error+"; "+err.Error(), "; ")
			r.record(entry)
			r.logf("%s: stuck; its discussion could not be read after the session: %v", id, err)
			return res, refused(apiErr)
		}
		if err != nil {
			// The session ran and cost money: log it before giving up, so
			// factory log counts it (BUG-003). Nothing was reached.
			err = fmt.Errorf("reading %s after the session: %w", id, err)
			entry.Outcome = "stuck"
			entry.Error = strings.TrimPrefix(entry.Error+"; "+err.Error(), "; ")
			r.record(entry)
			if apiErr != nil { // factory run still stops on it
				err = fmt.Errorf("%w; %w", err, apiErr)
			}
			return res, err
		}
		res.To = now.State
		entry.Reached, entry.Missing = string(now.State), now.Missing
		// A to state counts only once the engine no longer names this
		// step as next: a judge routed through the next step leaves the
		// state as it found it, verdict or not (D-037).
		// A session that never ran moved nothing: where the item reads is
		// what an earlier attempt or run left, and the attempt is the
		// refusal's, logged stuck below (BUG-044, D-197).
		// A reply to what the brief gave is one round done, though a
		// comment made meanwhile is owed the next (T-149).
		replied := talk && now.Discussion != nil && now.Discussion.Answered > b.State.Discussion.Answered
		if !never && (replied || slices.Contains(st.To, string(now.State)) && now.Next != st.Skill) {
			entry.Outcome = "advanced"
			res.Advanced, res.NotPosted = true, nil
			r.record(entry)
			r.logf("%s: %s reached %s ($%.2f, %d turns)", id, st.Skill, now.State, entry.CostUSD, entry.Turns)
			return res, refused(apiErr)
		}
		// A red gate is the session's to fix, as from any other state: the
		// ship step leaves a clean merge of the base to the runner's gate
		// (T-147, D-251), so this is the first the session hears of it.
		// With no gate command the tool ran nothing there is to fix.
		redGate := failed == "gate" && e.Adapter.Commands["gate"] != ""
		if !never && st.Step == "ship" && now.State == state.Shipped && now.Next == st.Skill && e.MergesSelf() && !redGate {
			entry.Outcome = "advanced"
			res.Advanced, res.Held = true, true
			r.record(entry)
			r.logf("%s: %s left its pull request open at %s%s; not resumed, skipped for the rest of the run ($%.2f, %d turns)", id, st.Skill, now.State, notes(now), entry.CostUSD, entry.Turns)
			return res, refused(apiErr)
		}
		if !never && slices.Contains(st.Back, string(now.State)) && now.State != from {
			entry.Outcome = "sent back"
			res.Advanced, res.SentBack = true, true
			r.record(entry)
			r.logf("%s: %s sent it back to %s, next %s%s ($%.2f, %d turns)", id, st.Skill, now.State, now.Next, notes(now), entry.CostUSD, entry.Turns)
			return res, refused(apiErr)
		}
		var timedOut *TimeoutError
		if errors.As(runErr, &timedOut) {
			// Resuming would meet the same hang: one attempt, stuck, and
			// no error, so factory run goes on (T-110).
			entry.Outcome = "stuck"
			if unsent := talk && toolErr != nil && r.hasReply(e, id); unsent {
				r.record(entry) // the next run posts it
			} else {
				entry.Tip = commentTip(b.State)
				r.recordStuck(entry)
			}
			r.logf("%s: stuck at %s; a session that timed out is not resumed", id, now.State)
			return res, nil
		}
		if apiErr != nil {
			// Resuming would meet the same refusal: one attempt, stuck,
			// and an error factory run stops on (BUG-012).
			entry.Outcome = "stuck"
			r.record(entry)
			r.logf("%s: stuck at %s after %d attempts; a refused session is not resumed", id, now.State, attempt)
			return res, apiErr
		}
		if attempt == e.Adapter.Session.Retries+1 || sessionID == "" {
			entry.Outcome = "stuck"
			// A reply the tool refused is the session's doing; one the
			// forge did not take is still in the worktree.
			refusedReply := talk && toolErr != nil && !r.hasReply(e, id)
			if sessionID != "" && (toolErr == nil || refusedReply) {
				entry.Tip = commentTip(b.State)
				r.recordStuck(entry)
			} else {
				// No session id (claude missing, logged out, no JSON) or an
				// after tool that failed (a push, the network): the
				// machine stopped it, and the next run tries it (BUG-040).
				r.record(entry)
			}
			r.logf("%s: stuck at %s after %d attempts%s", id, now.State, attempt, notes(now))
			return res, nil
		}
		entry.Outcome = "retry"
		r.record(entry)
		if talk {
			prompt = retryReply(id, now, runErr, toolErr)
		} else {
			prompt = retryPrompt(id, st, now, runErr, failed, toolErr)
		}
		r.logf("%s: reads %s, not %s%s; resuming the session", id, now.State, strings.Join(st.To, " or "), notes(now))
	}
	return res, nil
}

// limitText names a session's time limit on the attempt's progress line
// (T-110).
func limitText(limit time.Duration) string {
	if limit == 0 {
		return "no time limit"
	}
	return "limit " + limit.String()
}

// apiStatus is the status of the *APIError err wraps, for the run log's
// api_error; 0 when it wraps none (BUG-013).
func apiStatus(err error) int {
	var api *APIError
	if errors.As(err, &api) {
		return api.Status
	}
	return 0
}

// refused is a step's error when its last session was refused: nil, or
// the *APIError, which factory run stops on even when the session reached
// the step's state before the refusal (D-049 §3).
func refused(e *APIError) error {
	if e == nil {
		return nil
	}
	return e
}

// notes is what the engine noted about s, for a log line: "" or ": a; b".
// A ship that left the item done on its branch with no pull request says
// so here (BUG-011).
func notes(s state.State) string {
	if len(s.Notes) == 0 {
		return ""
	}
	return ": " + strings.Join(s.Notes, "; ")
}

// runTools runs each named tool with the item's id, as `factory <name>
// <ID>` would, each on a fresh engine since the one before may have moved
// the repository (a claim fetches and commits). It stops at the first
// failure and returns it; the runs so far, the failing one included, are
// returned either way. A tool's output goes to the progress output, never
// to factory step's stdout (D-047 §1).
func (r *Runner) runTools(id string, names []string) ([]ToolRun, error) {
	var out io.Writer = io.Discard
	if r.Out != nil {
		// A tool's stdout and stderr are two writers over this one, and
		// os/exec copies each in its own goroutine (BUG-018).
		out = &lockedWriter{w: r.Out}
	}
	var runs []ToolRun
	for _, name := range names {
		start := time.Now()
		var stderr tail
		err := func() error {
			e, err := r.Engine()
			if err != nil {
				return fmt.Errorf("tool %s: %w", name, err)
			}
			reg := tools.New(e.Adapter, environ.Get(r.Environ, "PATH"), nil)
			if r.Tools != nil {
				reg = r.Tools(e.Adapter)
			}
			env := tools.Env{Engine: e, Stdout: out, Stderr: io.MultiWriter(out, &stderr), Environ: r.Environ, Step: brief.ToolStep, Busy: r.Busy}
			return tools.Run(reg, env, name, []string{id})
		}()
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			if l := stderr.last(); l != "" {
				err = fmt.Errorf("%w: %s", err, l) // a bare exit status says nothing on its own
			}
		}
		run := ToolRun{Name: name, Seconds: time.Since(start).Seconds(), Result: "ok"}
		if err != nil {
			run.Result, run.Error = "failed", err.Error()
		}
		runs = append(runs, run)
		if err != nil {
			r.logf("%s: tool %s failed: %v", id, name, err)
			return runs, err
		}
		r.logf("%s: tool %s ok", id, name)
	}
	return runs, nil
}

// lockedWriter lets a tool's stdout and stderr copy goroutines share the
// progress output: one Write at a time, so neither interleaves inside the
// other's chunk and an output not safe for concurrent use stays intact.
type lockedWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (l *lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}

// tail keeps the last line a tool wrote to stderr, up to a bound.
type tail struct{ b []byte }

func (t *tail) Write(p []byte) (int, error) {
	t.b = append(t.b, p...)
	if len(t.b) > 4096 {
		t.b = t.b[len(t.b)-4096:]
	}
	return len(p), nil
}

func (t *tail) last() string { return lastLine(string(t.b)) }

// lastLine is s's last non-blank line, trimmed.
func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

// reread derives the item's state with a fresh engine, as the judge of the
// session just run.
func (r *Runner) reread(id string) (state.State, error) {
	e, err := r.Engine()
	if err != nil {
		return state.State{}, err
	}
	return e.Of(id)
}

// retryPrompt names what the engine found, in the session that was meant
// to fix it.
func retryPrompt(id string, st steps.Step, now state.State, runErr error, tool string, toolErr error) string {
	var b strings.Builder
	fmt.Fprintf(&b, "The factory read the repository after your turn: `factory state %s` is %s, and this step must reach %s.\n",
		id, now.State, strings.Join(st.To, " or "))
	if now.Branch != "" {
		fmt.Fprintf(&b, "It read branch `%s`.\n", now.Branch)
	} else {
		b.WriteString("No branch claims the item: create and push its branch.\n")
	}
	if len(now.Missing) > 0 {
		fmt.Fprintf(&b, "No test on the branch names: %s (the id and criterion together, e.g. \"%s %s\").\n",
			strings.Join(now.Missing, ", "), id, now.Missing[0])
	}
	for _, n := range now.Notes {
		fmt.Fprintf(&b, "Note: %s.\n", n)
	}
	if runErr != nil {
		fmt.Fprintf(&b, "The session ended with: %s.\n", runErr)
	}
	if toolErr != nil {
		fix := "Fix what it names and commit."
		if tool == "verdict" { // the judge commits nothing; the tool reads its answer (T-112)
			fix = "Fix what it names: write the answer again."
		}
		fmt.Fprintf(&b, "After your turn the factory ran `factory %s %s`, and it failed: %s. %s\n", tool, id, toolErr, fix)
	}
	if slices.Contains(st.After, "verdict") { // the judge commits nothing; its verdict tool commits (T-112)
		b.WriteString("Finish the step as the brief says, commit nothing, and end your turn. If you cannot, say exactly what blocks you.")
	} else {
		b.WriteString("Finish the step as the brief says, commit, and end your turn. If you cannot, say exactly what blocks you.")
	}
	return b.String()
}

// Run steps items until none needs a session, max steps have run, or the
// budget is spent: replies owed on discussions first (T-149), then
// in-flight items, in the adapter's order, then the
// next ready one. An item that sticks is skipped for the rest of the run.
// Each of those ends prints one line; at max, the item it left (BUG-026).
// Before each session it paces itself (T-032): it waits for room in the
// adapter's hourly and daily budgets over the run log, and for the
// account's usage limits when the adapter or the environment sets them; a
// 429 waits until its reset, or a back-off, and the same item's step runs
// again, not counted toward max. A refusal with 500 or above waits its own
// back-off and runs the step again, and five in a row end the run
// (BUG-043). Any other refusal (*APIError) ends the run (BUG-012). An
// interrupted wait returns before any session starts.
func (r *Runner) Run(ctx context.Context, max int, budget float64) ([]Result, error) {
	var out []Result
	skip := map[string]bool{}
	waitNoted := map[string]bool{}   // held items whose waits line printed: not skip, so a drained queue starts them (T-090)
	unreadNoted := map[string]bool{} // items whose forge-unread line printed (BUG-041)
	heldNoted := map[string]bool{}   // items a live run holds whose line printed (BUG-039)
	stuckNoted := map[string]bool{}  // items an earlier run left stuck whose line printed (BUG-040)
	// Items whose step's own read owed no session (BUG-048): left for the
	// next pick only, read again after it, and left for the run the
	// second time.
	passLeft := map[string]bool{}
	timesLeft := map[string]int{}
	spent := 0.0
	steps := 0                     // the steps counted toward max: not a refusal that did not advance (D-059)
	var again target               // the step a 429 or a 5xx refused, run again after the wait
	talkNoted := map[string]bool{} // items a discussion holds whose line printed (T-149)
	discussionsNoted := false      // discussions that could not be read are noted once per run
	backoff := time.Duration(0)
	serverBackoff := time.Duration(0) // a 5xx's own back-off (BUG-043)
	serverRefusals := 0               // sessions refused with 500 or above in a row
	usageNoted := false               // a usage command that failed is noted once per run
	var blockEnd time.Time
	fetchNoted := false                           // a fetch that failed is noted once per run
	inboxNoted := false                           // issues that could not be read are noted once per run
	skipIssues := map[int]bool{}                  // issues whose filing was stuck this run
	sweep := &sweepNotes{seen: map[string]bool{}} // the sweep's lines and its failure, each printed once per run
	agreed := &agreedMerges{said: map[string]bool{}}
	pruned := false // kept sessions are pruned once per run (T-124)
	// One Go build cache, staticcheck's inside it, for every session and
	// tool of the run, never the operator's, capped between steps and
	// removed at the end (BUG-049, BUG-054).
	cache, cacheDone, err := r.startCache()
	if err != nil {
		return out, fmt.Errorf("the run's Go build cache: %w", err)
	}
	defer cacheDone()
	for {
		if steps >= max {
			// The limit ends the run as before (D-059); one more pick, with
			// the same skips and nothing run, says whether it cut work
			// short, so every end of a run prints a line (BUG-026).
			r.endAtMax(ctx, max, skip, heldNoted, stuckNoted, &fetchNoted)
			return out, nil
		}
		if ctx.Err() != nil { // a signal between sessions ends the run before the next
			return out, fmt.Errorf("interrupted: %w", ctx.Err())
		}
		if budget > 0 && spent >= budget {
			r.logf("budget of $%.2f spent", budget)
			break
		}
		e, err := r.unpaused(ctx, &fetchNoted)
		if err != nil {
			return out, err
		}
		if len(out) == 0 { // before the first pick: a refused adapter picks nothing
			if err := r.checkModels(e.Adapter); err != nil {
				return out, err
			}
		}
		if !pruned { // once, when the run starts (T-124)
			pruned = true
			r.pruneSessions(e.Adapter.Session.KeepDays)
		}
		// The adapter's sweep, every pass, the last one included (T-088).
		if e, err = r.sweep(e, sweep); err != nil {
			return out, err
		}
		// Changes agreed in a discussion merge as they turn green, before
		// anything starts on their items (T-150).
		if e, err = r.mergeAgreed(e, agreed, skip); err != nil {
			return out, err
		}
		// What this pass does not pick: the items a live run of this clone
		// holds, each said once per run (BUG-039); those left this pass
		// (BUG-048); and those an earlier run left stuck, with nothing
		// moved since, each said once per run (BUG-040).
		leaving := func() (map[string]bool, error) {
			left, err := r.leaveHeld(e, skip, heldNoted)
			if err != nil {
				return nil, err
			}
			if len(passLeft) > 0 {
				left = maps.Clone(left)
				if left == nil {
					left = map[string]bool{}
				}
				maps.Copy(left, passLeft)
			}
			return r.leaveStuck(e, left, stuckNoted)
		}
		// A reply owed comes before an issue to file and before the step
		// a refusal left (T-149).
		reply := target{}
		if e.Adapter.DiscussionsOff() == "" {
			if _, err := e.Discussions(); err != nil && !discussionsNoted {
				r.logf("discussions not read (%s)", firstLine(err.Error()))
				discussionsNoted = true
			}
			left, err := leaving()
			if err != nil {
				return out, err
			}
			reply = pickReply(e, left)
		}
		if again.id == "" && reply.id == "" && e.Adapter.InboxOff() == "" {
			// The inbox before each pick: at most one issue filed per
			// pass, a step toward max and budget like any other (D-069).
			filed, res, err := r.inboxStep(ctx, e, skipIssues, &inboxNoted)
			if err != nil {
				return out, err
			}
			if res != nil {
				out = append(out, *res)
				spent += res.CostUSD
				steps++
			}
			if filed {
				continue // the new item is picked by order: like any other
			}
		}
		next := again
		if next.id != "" {
			// The wait was long: another run, a person or the refused
			// session itself may have moved the item to where it owes no
			// step, or the owner opened a discussion on it; then it is
			// picked, or not, as any other, after a 429 as after a 5xx
			// (BUG-043, BUG-045).
			if reply.id != "" || !stillOwed(e, next) {
				next = target{}
			}
		}
		if next.id == "" {
			left, err := leaving()
			if err != nil {
				return out, err
			}
			p, err := pick(e, left)
			if err != nil {
				return out, err
			}
			for _, h := range p.held {
				if !waitNoted[h] { // once per run, however many passes hold it
					r.logf("%s", p.waits(h))
					waitNoted[h] = true
				}
			}
			for _, u := range p.unread {
				if !unreadNoted[u.id] { // once per run, as a held item's line
					r.logf("%s waits: the forge could not be read (%s); no session starts on it until it answers", u.id, firstLine(u.note))
					unreadNoted[u.id] = true
				}
			}
			for _, h := range p.talks {
				if !talkNoted[h.ID] {
					r.logf("%s", talkWaits(h, r.now()))
					talkNoted[h.ID] = true
				}
			}
			for _, a := range p.agreed {
				if !agreed.said[a.ID] {
					r.logf("%s waits: its agreed change is in %s", a.ID, a.Where())
					agreed.said[a.ID] = true
				}
			}
			next = p.target
			if next.id == "" && len(passLeft) > 0 {
				// The items left this pass are read again, on the next
				// pass's fetch, before the run ends (BUG-048).
				clear(passLeft)
				continue
			}
			clear(passLeft) // a pass that picked: read them again after it
		}
		if next.id == "" && agreed.unsettled != "" && agreed.waits < agreedWaitsMax {
			agreed.waits++
			if err := r.wait(ctx, WaitMerge, agreed.unsettled, r.now().Add(agreedWait)); err != nil {
				return out, err
			}
			continue
		}
		if next.id == "" {
			r.logf("no item needs a session")
			break
		}
		id, key := next.id, next.key()
		b := budgetFor(e.Adapter, r.Environ)
		if b.HourlyUSD > 0 || b.DailyUSD > 0 {
			entries, err := r.readLog()
			if err != nil {
				return out, err
			}
			need := 0.0
			step := next.step
			if s, err := e.Of(id); err == nil && step == "" {
				step = strings.TrimPrefix(s.Next, "sf-")
			}
			if step != "" {
				need, _, _, _ = NewMedians(entries, kindsOf(e)).Of(kindOf(e, id), step)
			}
			if at, why := windowOpen(entries, r.now(), need, b); at.After(r.now()) {
				if err := r.wait(ctx, WaitBudget, why, at); err != nil {
					return out, err
				}
				continue // the windows and the pick are read again
			}
		}
		if b.BlockUSD > 0 || b.WeeklyUSD > 0 {
			blocks, err := readUsage(ctx, r.Environ, b.UsageCommand)
			switch {
			case err != nil && ctx.Err() != nil:
				return out, fmt.Errorf("interrupted while reading the account's usage: %w", ctx.Err())
			case err != nil:
				if !usageNoted {
					r.logf("account usage not read (%s); pacing on the run log's budgets", firstLine(err.Error()))
					usageNoted = true
				}
			default:
				now := r.now()
				blockEnd = activeEnd(blocks, now)
				if at, why := usageOpen(blocks, now, b.BlockUSD, b.WeeklyUSD); at.After(now) {
					if err := r.wait(ctx, WaitUsage, why, at); err != nil {
						return out, err
					}
					continue
				}
			}
		}
		again = target{}
		cache.trim(r)
		stood := e.Tip(id)
		res, err := r.step(next)
		if next.step == brief.Discuss && skip[id] && res != nil && res.Advanced {
			// An applied change moved the item: a step left for the run,
			// a ship held above all, is no longer the one owed (T-150).
			if now, err := r.Engine(); err == nil {
				if now.Tip(id) != stood {
					delete(skip, id)
				}
				now.Close()
			}
		}
		if res != nil {
			out = append(out, *res) // a step that failed after its session still cost money
			spent += res.CostUSD
		}
		var api *APIError
		if errors.As(err, &api) && api.Status == 429 {
			// The account's limit: wait for it, then run the item's next
			// step, which is the same one when the refusal left the state
			// as it was (D-056).
			until, why := api.Reset, "429 reset"
			if until.IsZero() {
				if backoff == 0 {
					backoff = backoffFirst
				} else {
					backoff *= 2
				}
				cap := backoffMax
				if !blockEnd.IsZero() && blockEnd.Sub(r.now()) > 0 {
					cap = blockEnd.Sub(r.now())
				}
				until, why = r.now().Add(min(backoff, cap)), "429 back-off "+min(backoff, cap).String()
			}
			if res != nil && res.Advanced {
				steps++
			}
			r.logf("the API refused %s's session (429)", id)
			if err := r.wait(ctx, WaitRefused, why, until); err != nil {
				return out, err
			}
			if res == nil || !res.Advanced {
				again = next // the same step; an advanced item is picked as any other
			}
			continue
		}
		if errors.As(err, &api) && api.Status >= 500 {
			// An overloaded or failing API, which passes in minutes: wait
			// its own back-off and run the item's step again, as a 429
			// with no reset; five in a row end the run (BUG-043). A 429
			// between them neither counts nor resets the count.
			if res != nil && res.Advanced {
				steps++
			}
			if res != nil && res.Held {
				skip[key] = true // a ship left held is not tried again this run (D-071)
			}
			serverRefusals++
			if serverRefusals >= serverRefusalsMax {
				r.logf("run stopped: the API refused %s sessions in a row (last status %d); run again once the API answers", inWords(serverRefusals), api.Status)
				return out, err
			}
			if serverBackoff == 0 {
				serverBackoff = backoffFirst
			} else {
				serverBackoff = min(2*serverBackoff, backoffMax)
			}
			r.logf("the API refused %s's session (%d)", id, api.Status)
			if err := r.wait(ctx, WaitRefused, fmt.Sprintf("%d back-off %s", api.Status, serverBackoff), r.now().Add(serverBackoff)); err != nil {
				return out, err
			}
			if res == nil || !res.Advanced {
				again = next
			}
			continue
		}
		if errors.As(err, &api) {
			// A 401 or a 403: the next session runs on the same account
			// and meets the same refusal: stop, leaving every other item
			// as it was.
			r.logf("run stopped: the API refused %s's session (%d); run again once the account can start sessions", id, api.Status)
			return out, err
		}
		var he *HeldError
		if errors.As(err, &he) {
			// Taken by a live run between the pick and the session: no
			// session ran, so no step counts and the back-off stays; the
			// next pick leaves it while it is held and takes it after
			// (BUG-039).
			if !heldNoted[id] {
				r.logf("%s is held by pid %d, a live factory run in this clone; left to it", id, he.PID)
				heldNoted[id] = true
			}
			continue
		}
		var ns *brief.NoSessionError
		if errors.As(err, &ns) && res == nil {
			// The step's own read owes no session, though the pick's
			// did (a forge lookup that failed between them, BUG-041): no
			// session started, so no step counts. The item is left for
			// this pass and read again on a later one; twice, for the run.
			r.logf("%s left this pass: %v", id, err)
			if timesLeft[key]++; timesLeft[key] >= 2 {
				r.logf("%s left for the rest of the run: its step's read owed no session twice", id)
				skip[key] = true
			} else {
				passLeft[key] = true
			}
			continue
		}
		backoff = 0 // a session that was not refused
		steps++
		var te *ToolError
		if errors.As(err, &te) {
			// A before tool failed: stuck, as an item that did not
			// advance, and the run goes on (D-047 §2). No session ran,
			// so the 5xx count stays (D-198 §3).
			skip[key] = true
			continue
		}
		serverBackoff, serverRefusals = 0, 0
		if err != nil {
			return out, err
		}
		if !res.Advanced || res.Held {
			skip[key] = true
		}
	}
	return out, nil
}

// endAtMax prints the line of a run that reached max steps: the item the
// next pick takes, with the run's skips, and its next step, or that none
// needs a session (BUG-026). It fetches first, as each pass does, runs no
// sweep and no inbox, and starts nothing; its pick asks the forge as any
// pick does. The limit is a normal end: a read that fails is printed, not
// returned, and after a signal it prints nothing, as before.
func (r *Runner) endAtMax(ctx context.Context, max int, skip, heldNoted, stuckNoted map[string]bool, fetchNoted *bool) {
	if ctx.Err() != nil {
		return
	}
	if _, err := gitOut(r.Root, "fetch", "-q", "origin"); err != nil && !*fetchNoted {
		r.logf("fetch failed (%s); reading the last fetched base", firstLine(err.Error()))
		*fetchNoted = true
	}
	id, next, err := r.nextPick(skip, heldNoted, stuckNoted)
	switch {
	case err != nil:
		r.logf("--max %d steps run; the next item not read (%s): run again to go on", max, firstLine(err.Error()))
	case id == "":
		r.logf("no item needs a session")
	default:
		r.logf("--max %d steps run; %s next %s: run again to go on", max, id, next)
	}
}

// nextPick is the item pick takes with skip, the held items and the items
// left stuck left, and its next step; a held or stuck item not yet noted
// prints its line.
func (r *Runner) nextPick(skip, heldNoted, stuckNoted map[string]bool) (id, next string, err error) {
	e, err := r.Engine()
	if err != nil {
		return "", "", err
	}
	left, err := r.leaveHeld(e, skip, heldNoted)
	if err != nil {
		return "", "", err
	}
	if left, err = r.leaveStuck(e, left, stuckNoted); err != nil {
		return "", "", err
	}
	p, err := pick(e, left)
	if err != nil || p.id == "" {
		return "", "", err
	}
	id = p.id
	if p.step != "" {
		return id, "sf-" + p.step, nil
	}
	s, err := e.Of(id)
	if err != nil {
		return "", "", err
	}
	return id, s.Next, nil
}

// leaveHeld is skip with every item a live run of this clone holds added,
// skip itself unchanged, so an item is picked again once its holder ends
// (BUG-039). Each held item not yet in noted prints its line once, and is
// added to it; a done item's prints none, since nothing is left to do on it
// (BUG-055). A nil noted prints nothing.
func (r *Runner) leaveHeld(e *state.Engine, skip, noted map[string]bool) (map[string]bool, error) {
	held, err := r.held()
	if err != nil || len(held) == 0 {
		return skip, err
	}
	left := maps.Clone(skip)
	if left == nil {
		left = map[string]bool{}
	}
	ids := slices.Sorted(maps.Keys(held))
	for _, id := range ids {
		left[id], left[replyKey(id, 0)] = true, true // one session per item at a time
		if noted != nil && !noted[id] {
			if s, err := e.Of(id); err == nil && s.State == state.Done {
				continue
			}
			r.logf("%s is held by pid %d, a live factory run in this clone; left to it", id, held[id])
			noted[id] = true
		}
	}
	return left, nil
}

// leaveStuck is left with every item an earlier run left stuck added, left
// itself unchanged: an item whose last run log line is stuck at the step
// the engine names next, with the tip that line recorded still the item's
// (Engine.Tip). A new commit on its branch, or with no branch an edit to
// its item file on the base, brings it back; a line with no tip, written
// before BUG-040, skips nothing. factory step still runs it. Each item not
// yet in noted prints its line once, and is added to it.
func (r *Runner) leaveStuck(e *state.Engine, left, noted map[string]bool) (map[string]bool, error) {
	entries, err := r.readLog()
	if err != nil {
		return left, err
	}
	stuck := stuckAt(entries)
	var out map[string]bool
	for _, id := range slices.Sorted(maps.Keys(stuck)) {
		en := stuck[id]
		if left[id] || e.Tip(id) != en.Tip {
			continue
		}
		s, err := e.Of(id)
		if err != nil || s.Next == "" {
			continue
		}
		if st, err := steps.Get(s.Next); err != nil || st.Step != en.Step {
			continue
		}
		if out == nil {
			out = maps.Clone(left)
			if out == nil {
				out = map[string]bool{}
			}
		}
		out[id] = true
		if noted != nil && !noted[id] {
			r.logf("%s is stuck at %s (last tried %s), its work where it was (%s); `factory step %s` tries it again", id, en.Step, en.Time.Format(time.DateTime), short(en.Tip), id)
			noted[id] = true
		}
	}
	if out == nil {
		out = left
	}
	return r.leaveStuckReplies(e, entries, out, noted), nil
}

// stuckAt is each item whose newest run log line is stuck with a tip
// recorded, with that line (BUG-040). A discussion's lines are its own
// (stuckReplies): neither hides that the other is stuck (T-149).
func stuckAt(entries []Entry) map[string]Entry {
	last := map[string]Entry{}
	for _, en := range entries {
		// The newest by time, the later line on a tie (a start line and
		// its ending line share one): no reliance on the file's order
		// beyond that (D-013).
		if en.Step == brief.Discuss {
			continue
		}
		if l, ok := last[en.Item]; en.Item != "" && en.Item != "-" && (!ok || !en.Time.Before(l.Time)) {
			last[en.Item] = en
		}
	}
	for id, en := range last {
		if en.Outcome != "stuck" || en.Tip == "" {
			delete(last, id)
		}
	}
	return last
}

// short is a tip as a log line names it: a sha's first 7 characters.
func short(tip string) string {
	pre, sha, found := strings.Cut(tip, ":")
	if !found {
		pre, sha = "", tip
	} else {
		pre += ":"
	}
	if len(sha) > 7 {
		sha = sha[:7]
	}
	return pre + sha
}

// readLog reads this clone's run log; none is an empty log.
func (r *Runner) readLog() ([]Entry, error) {
	p, err := r.LogPath()
	if err != nil {
		return nil, err
	}
	f, err := os.Open(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	entries, _, err := ReadLog(f)
	return entries, err
}

// ReadLogFile is the run log at the runner's root, for factory status's
// estimates; none is an empty log.
func (r *Runner) ReadLogFile() ([]Entry, error) { return r.readLog() }

// kindsOf names each item the engine reads by its kind.
func kindsOf(e *state.Engine) map[string]string {
	k := map[string]string{}
	for id, it := range e.Items {
		k[id] = it.Kind
	}
	return k
}

func kindOf(e *state.Engine, id string) string {
	k, _ := kindFor(kindsOf(e), id)
	return k
}

// picked is what pick took: the id, none when nothing needs a session; the
// ready items it passed over because the person's queue is at the
// adapter's person_queue (T-090, D-164), in order; and, read when the
// limit is set, the rows waiting on a person, the open [tried] criteria of
// the items in flight (each a try row once its item merges), and the limit.
type picked struct {
	target
	// talks are the rows of the discussions whose item was passed over,
	// one per item (T-149, D-272 §5).
	talks []state.State
	// agreed are the agreed changes whose item was passed over until they
	// are merged (T-150).
	agreed                 []state.Pending
	held                   []string
	queue, inFlight, limit int
	// unread are the items with a branch whose pull request lookup failed,
	// in All's order: the engine gives them no next step (BUG-041).
	unread []unread
}

// unread is an item the forge could not be read for, with the engine's note.
type unread struct{ id, note string }

// waits is the line a held item prints once per run.
func (p picked) waits(id string) string {
	rows := "rows wait"
	if p.queue == 1 {
		rows = "row waits"
	}
	line := fmt.Sprintf("%s waits: %d %s on a person", id, p.queue, rows)
	switch {
	case p.inFlight == 1:
		line += " and 1 tried criterion is in flight"
	case p.inFlight > 1:
		line += fmt.Sprintf(" and %d tried criteria are in flight", p.inFlight)
	}
	return fmt.Sprintf("%s, limit %d", line, p.limit)
}

// pick: the first in-flight item whose next step is a session's, then the
// first proposed decision or ready item, in All's order: proposed and judged decisions first
// (D-055 §4). With person_queue set and at least that many rows waiting on
// a person, counting the [tried] criteria of the items in flight, which
// add their rows once merged, a ready item with an AC-n [tried] criterion
// is passed over, since it would add a try row, and the pick goes on
// (T-090, D-164).
// Pacing, not a gate: the engine still reads the item ready.
// Before all of them comes a reply owed on a discussion, which no
// person_queue holds; and an item or decision with an open discussion, a
// question or proposal waiting or a reply still owed, is passed over
// (T-149). When the discussions could not be read, so is each item that
// names an issue, since a question may be open on it; offline, which the
// operator chose, holds none. One whose agreed change is not merged yet is
// passed over too, since a branch claimed now would not hold it (T-150).
func pick(e *state.Engine, skip map[string]bool) (picked, error) {
	all, err := e.All(false)
	if err != nil {
		return picked{}, err
	}
	var p picked
	if p.target = pickReply(e, skip); p.id != "" {
		return p, nil
	}
	hold := map[string]state.State{}
	for _, s := range all {
		if _, ok := hold[s.ID]; !ok && state.IsDiscussion(s) {
			hold[s.ID] = s
		}
	}
	_, unreadErr := e.Discussions()
	if errors.Is(unreadErr, state.ErrOffline) {
		unreadErr = nil
	}
	// passed says whether a discussion keeps the pick off s, which it
	// would take, and notes why.
	noted := map[string]bool{}
	passed := func(s state.State) bool {
		h, held := hold[s.ID]
		blind := unreadErr != nil && e.Items[s.ID].Issue > 0
		agreed, pending := e.AgreedPending(s.ID)
		if (held || blind || pending) && !noted[s.ID] {
			noted[s.ID] = true
			switch {
			case held:
				p.talks = append(p.talks, h)
			case blind:
				p.unread = append(p.unread, unread{s.ID, "its discussion: " + unreadErr.Error()})
			default:
				p.agreed = append(p.agreed, agreed)
			}
		}
		return held || blind || pending
	}
	for _, s := range all {
		if state.IsDiscussion(s) {
			continue
		}
		if s.Branch != "" && strings.HasPrefix(s.Next, "sf-") && !skip[s.ID] && !passed(s) {
			p.id = s.ID
			return p, nil
		}
		if note, ok := state.LookupFailed(s); ok && s.Branch != "" && s.Next == "none" {
			p.unread = append(p.unread, unread{s.ID, note})
		}
	}
	full := false
	if p.limit = e.Adapter.PersonQueue; p.limit > 0 {
		for _, s := range all { // the whole list: personLast moved them to its end
			switch it, ok := e.Items[s.ID]; {
			case state.WaitsOnPerson(s):
				p.queue++
			case s.Branch != "" && ok:
				p.inFlight += len(it.Tried())
			}
		}
		full = p.queue+p.inFlight >= p.limit
	}
	for _, s := range all {
		if (s.State == state.Ready || s.State == state.Proposed && s.Next != "" || s.State == state.Judged && e.MergesSelf()) && !skip[s.ID] && !passed(s) {
			if it, ok := e.Items[s.ID]; full && s.State == state.Ready && ok && len(it.Tried()) > 0 {
				p.held = append(p.held, s.ID)
				continue
			}
			p.id = s.ID
			return p, nil
		}
	}
	return p, nil
}

// Inception runs the project step in the main checkout, with the
// stakeholder brief as its input, and checks the repository has an adapter
// and work items afterwards. The base is origin's default branch
// (refs/remotes/origin/HEAD), or main when origin names none.
func (r *Runner) Inception(input string) error {
	st, err := steps.Get("inception")
	if err != nil {
		return err
	}
	text, err := os.ReadFile(input)
	if err != nil {
		return err
	}
	branch := adapter.DefaultBranch(r.Root)
	base := "origin/" + branch
	body, err := st.Render(steps.Ctx{ID: "", Base: base, Items: "docs/work-items", Runner: true,
		Cmd: func(n string) string { return "`" + n + "`" }, BaseBranch: branch, Input: filepath.Base(input)})
	if err != nil {
		return err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n%s%s\n\n## What good looks like\n\n", st.Skill, brief.TurnEnds, body)
	for _, j := range st.Judgment {
		fmt.Fprintf(&b, "- %s\n", j)
	}
	fmt.Fprintf(&b, "\n## The stakeholder brief (%s)\n\n````markdown\n%s\n````\n", filepath.Base(input), strings.TrimSpace(string(text)))

	a := &adapter.Adapter{Session: adapter.Session{MaxBudgetUSD: 10}}
	a.Defaults()
	start := time.Now()
	r.logf("inception in %s", r.Root)
	sess, runErr := r.claude(a, r.Root, st, b.String(), "", "inception")
	promptBytes := b.Len()
	entry := Entry{Time: start, Item: "-", Step: st.Step, Attempt: 1, Model: st.Model, Effort: st.Effort, Seconds: time.Since(start).Seconds(), BriefBytes: &promptBytes}
	entry.fromStream(sess, runErr)
	if sess != nil {
		entry.Session, entry.Turns, entry.CostUSD = sess.ID, sess.Turns, sess.Cost
		entry.Tokens = sess.tokens()
	}
	if runErr != nil {
		entry.Error, entry.APIStatus = runErr.Error(), apiStatus(runErr)
		r.logf("inception: the session ended: %v", runErr)
	}
	// The session holds no credentials (T-041): the runner pushes what it
	// committed to the base, before the check reads origin.
	r.toolFunc(&entry, "push", func(io.Writer) error {
		_, err := gitOut(r.Root, "push", "-q", "--no-verify", "origin", "HEAD:refs/heads/"+branch)
		return err
	})
	// The check: an adapter on the base, and items the engine can read.
	ok := func() error {
		if _, err := gitOut(r.Root, "fetch", "-q", "origin"); err != nil {
			return err
		}
		ab, err := gitOut(r.Root, "show", "refs/remotes/"+base+":"+adapter.DefaultPath)
		if err != nil {
			return fmt.Errorf("no %s on %s", adapter.DefaultPath, base)
		}
		ad, err := adapter.Parse(ab, adapter.DefaultPath)
		if err != nil {
			return err
		}
		ad.Base = base // the items are checked where the adapter was found
		e, err := state.New(r.Root, ad, nil)
		if err != nil {
			return err
		}
		if len(e.Items) == 0 {
			return fmt.Errorf("no work items on %s", base)
		}
		return nil
	}()
	if ok != nil {
		entry.Outcome, entry.Error = "stuck", strings.TrimSpace(entry.Error+" "+ok.Error())
		r.record(entry)
		return fmt.Errorf("inception did not leave a usable repository: %w", ok)
	}
	entry.Outcome, entry.Reached = "advanced", "incepted"
	r.record(entry)
	r.logf("inception done ($%.2f, %d turns)", entry.CostUSD, entry.Turns)
	return nil
}

// File runs the sf-item project step once, in the main checkout, with text
// as its input and the adapter's session settings, and returns the id it
// filed. It succeeds only when, after a fetch, a fresh engine reads an id it
// did not read before, on the base or on a branch under origin named after
// it: a branch left local, a pushed branch named otherwise or an item file
// that does not parse leaves it stuck. One line in the run log; no retry,
// as inception (D-035).
func (r *Runner) File(text string) (string, error) {
	f, err := r.file(text)
	if err != nil {
		return "", err
	}
	if f.err != nil {
		f.entry.Outcome, f.entry.Error = "stuck", strings.TrimSpace(f.entry.Error+" "+f.err.Error())
		r.record(f.entry)
		return "", fmt.Errorf("filing did not leave a new item: %w", f.err)
	}
	r.recordFiled(f)
	return f.id, nil
}

// filing is what one sf-item session left: the id it filed and the state
// that reads, or why none (err); the session; and its run log entry, not
// yet recorded.
type filing struct {
	id, reached string
	sess        *Session
	entry       Entry
	err         error
}

func (r *Runner) recordFiled(f filing) {
	f.entry.Item, f.entry.Outcome, f.entry.Reached = f.id, "advanced", f.reached
	r.record(f.entry)
	r.logf("%s filed, %s ($%.2f, %d turns)", f.id, f.reached, f.entry.CostUSD, f.entry.Turns)
}

// file runs the filing session and reads what it left. An error returned
// is one before any session, which logs nothing.
func (r *Runner) file(text string) (filing, error) {
	// Fetch first, so ids pushed since the last fetch are known before the
	// session runs and are not mistaken for its filing.
	if _, err := gitOut(r.Root, "fetch", "-q", "origin"); err != nil {
		return filing{}, err
	}
	e, err := r.Engine()
	if err != nil {
		return filing{}, err
	}
	st, prompt, err := brief.Project(e, "item", text)
	if err != nil {
		return filing{}, err
	}
	known := knownIDs(e)
	start := time.Now()
	r.logf("filing in %s", r.Root)
	sess, runErr := r.claude(e.Adapter, r.Root, st, prompt, "", "file")
	promptBytes := len(prompt)
	entry := Entry{Time: start, Item: "-", Step: st.Step, Attempt: 1, Model: st.Model, Effort: st.Effort, Seconds: time.Since(start).Seconds(), BriefBytes: &promptBytes}
	entry.fromStream(sess, runErr)
	if sess != nil {
		entry.Session, entry.Turns, entry.CostUSD = sess.ID, sess.Turns, sess.Cost
		entry.Tokens = sess.tokens()
	}
	if runErr != nil {
		entry.Error, entry.APIStatus = runErr.Error(), apiStatus(runErr)
		r.logf("filing: the session ended: %v", runErr)
	}
	r.pushFiled(&entry, known, false)
	id, reached, err := r.filed(known)
	return filing{id: id, reached: reached, sess: sess, entry: entry, err: err}, nil
}

// knownIDs is every id the engine reads, broken items included, so a
// session's filing is told apart from what was there before it.
func knownIDs(e *state.Engine) map[string]bool {
	known := map[string]bool{}
	for id := range e.Items {
		known[id] = true
	}
	for id := range e.Broken {
		known[id] = true
	}
	return known
}

// pushFiled runs push and open-pr for each new item a session filed, since
// the session holds no credentials (T-041, D-096): after factory file's
// session and after each attempt of an item step's (T-046, D-121). Their
// runs join the entry's tools, a failure its error. A new item counts as
// the session's filing only on the branch sf-item files on, a local
// docs/<ID>-file that no worktree of the clone holds (BUG-020, D-136): a
// branch another worktree still holds, or of any other name, is someone
// else's work, and an id another clone pushed has no such local branch.
// One that does not count is passed over, and read again next time.
func (r *Runner) pushFiled(entry *Entry, known map[string]bool, local bool) {
	e, err := r.Engine()
	if err != nil {
		entry.Error = strings.TrimPrefix(entry.Error+"; push: "+err.Error(), "; ")
		return
	}
	// Without the worktree list no filing is pushed this time; the
	// broken-item report below still runs.
	held, err := heldBranches(r.Root)
	if err != nil {
		entry.Error = strings.TrimPrefix(entry.Error+"; push: "+err.Error(), "; ")
	}
	var news []string
	for id := range e.Items {
		if known[id] || err != nil {
			continue
		}
		if _, name := e.Ref(id); name != filingBranch(id) || held[name] {
			continue
		}
		if _, err := gitOut(r.Root, "rev-parse", "-q", "--verify", "refs/heads/"+filingBranch(id)+"^{commit}"); err != nil {
			continue
		}
		news = append(news, id)
	}
	slices.Sort(news)
	if local {
		// factory file's filed reports a broken filing; an item step's
		// attempt names it in its error, once (D-121 §2).
		var broken []string
		for id := range e.Broken {
			if !known[id] {
				broken = append(broken, id)
			}
		}
		slices.Sort(broken)
		for _, id := range broken {
			known[id] = true
			entry.Error = strings.TrimPrefix(fmt.Sprintf("%s; the new item %s does not parse: %v", entry.Error, id, e.Broken[id]), "; ")
		}
	}
	for _, id := range news {
		runs, err := r.runTools(id, []string{"push", "open-pr"})
		entry.Tools = append(entry.Tools, runs...)
		if err != nil {
			entry.Error = strings.TrimPrefix(entry.Error+"; "+err.Error(), "; ")
		} else if local {
			// Pushed: a later attempt does not push it again; a failed
			// one is tried again after the next attempt.
			known[id] = true
		}
	}
}

// filingBranch is the branch sf-item files id on (D-121 §3).
func filingBranch(id string) string { return "docs/" + id + "-file" }

// heldBranches are the local branches a worktree of dir's clone has
// checked out, the main worktree's and dir's own included. A worktree
// whose directory is gone (prunable) holds nothing.
func heldBranches(dir string) (map[string]bool, error) {
	out, err := gitOut(dir, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	held := map[string]bool{}
	for _, block := range strings.Split(string(out), "\n\n") {
		branch, prunable := "", false
		for _, l := range strings.Split(block, "\n") {
			if b, ok := strings.CutPrefix(l, "branch refs/heads/"); ok {
				branch = b
			}
			if l == "prunable" || strings.HasPrefix(l, "prunable ") {
				prunable = true
			}
		}
		if branch != "" && !prunable {
			held[branch] = true
		}
	}
	return held, nil
}

// toolFunc runs one of the runner's own pushes or forge calls as a tool run
// on entry: its result in entry.Tools, a failure joined into entry.Error
// (D-047 §3, §5). Its output goes to the progress output.
func (r *Runner) toolFunc(entry *Entry, name string, f func(out io.Writer) error) error {
	out := r.Out
	if out == nil {
		out = io.Discard
	}
	start := time.Now()
	err := f(out)
	run := ToolRun{Name: name, Seconds: time.Since(start).Seconds(), Result: "ok"}
	if err != nil {
		err = fmt.Errorf("tool %s: %w", name, err)
		run.Result, run.Error = "failed", err.Error()
		entry.Error = strings.TrimPrefix(entry.Error+"; "+err.Error(), "; ")
		r.logf("tool %s failed: %v", name, err)
	} else {
		r.logf("tool %s ok", name)
	}
	entry.Tools = append(entry.Tools, run)
	return err
}

// errNoNewItem is filed's answer when a filing session left no item at all.
var errNoNewItem = errors.New("no new item")

// filed finds the one item a filing session left that known lacks, on the
// base or on a pushed branch named after it, and the state it reads.
func (r *Runner) filed(known map[string]bool) (id, reached string, err error) {
	if _, err := gitOut(r.Root, "fetch", "-q", "origin"); err != nil {
		return "", "", err
	}
	e, err := r.Engine()
	if err != nil {
		return "", "", err
	}
	var news []string
	for id := range e.Broken {
		if !known[id] {
			return "", "", fmt.Errorf("the new item %s does not parse: %v", id, e.Broken[id])
		}
	}
	for id := range e.Items {
		if !known[id] {
			news = append(news, id)
		}
	}
	slices.Sort(news)
	if len(news) == 0 {
		return "", "", fmt.Errorf("%w on %s or a branch named after one", errNoNewItem, adapter.Short(e.Adapter.Base))
	}
	var why []string
	for _, id := range news {
		if _, ok := e.BaseItems[id]; ok || r.pushedFor(e, id) {
			s, err := e.Of(id)
			if err != nil {
				return "", "", err
			}
			return id, string(s.State), nil
		}
		why = append(why, id+" is on no branch pushed to origin")
	}
	return "", "", fmt.Errorf("%s", strings.Join(why, "; "))
}

// pushedFor: a branch under origin named after id holds <items_dir>/<id>.md.
func (r *Runner) pushedFor(e *state.Engine, id string) bool {
	out, err := gitOut(r.Root, "for-each-ref", "--format=%(refname)", "refs/remotes/origin")
	if err != nil {
		return false
	}
	named := regexp.MustCompile(`(^|/)` + regexp.QuoteMeta(id) + `(-|$)`)
	for _, ref := range strings.Fields(string(out)) {
		short := strings.TrimPrefix(ref, "refs/remotes/origin/")
		if ref == "refs/remotes/origin/HEAD" || !named.MatchString(short) {
			continue
		}
		if len(e.ItemFiles(ref, id)) > 0 {
			return true
		}
	}
	return false
}

// claude runs one headless session and returns what it reported.
func (r *Runner) claude(a *adapter.Adapter, dir string, st steps.Step, prompt, resume, tag string) (*Session, error) {
	return r.claudeWith(a, dir, st, prompt, resume, tag, sessionOpts{})
}

// sessionOpts narrows one session's tools: drop takes every allowed rule
// whose command (toolRe) is in it out of --allowedTools, after
// checkSession and whatever --allow-cmd gave; deny adds --disallowedTools
// rules, which hold under permission_mode auto, where a command absent from
// --allowedTools may still run (T-080). Every caller but factory study's
// passes neither, and its arguments are as they were.
type sessionOpts struct {
	drop, deny []string
	// pushURL is where a locked session's origin pushes, in place of the
	// path that does not exist: a walk's stage's own origin (T-095).
	pushURL string
	// sandbox runs the session under the OS sandbox (T-126, D-217).
	sandbox bool
}

func (r *Runner) claudeWith(a *adapter.Adapter, dir string, st steps.Step, prompt, resume, tag string, o sessionOpts) (*Session, error) {
	bin := r.Claude
	if bin == "" {
		bin = "claude"
	}
	// Every session but adopt's holds no forge credentials (T-041,
	// D-096): the runner's tools push and call the forge.
	locked := tag != "adopt"
	tools, dropped, err := checkSession(a.Session, r.AllowCommands)
	if err != nil {
		return nil, err
	}
	if locked {
		var kept []string
		for _, t := range tools {
			if m := toolRe.FindStringSubmatch(t); m != nil && m[1] == "gh" {
				dropped = append(dropped, t+" (a runner session holds no forge credentials, T-041)")
				continue
			}
			kept = append(kept, t)
		}
		tools = kept
	}
	if len(o.drop) > 0 {
		var kept []string
		for _, t := range tools {
			if m := toolRe.FindStringSubmatch(t); m != nil && slices.Contains(o.drop, m[1]) {
				continue
			}
			kept = append(kept, t)
		}
		tools = kept
	}
	if len(dropped) > 0 {
		r.logf("not passing allowed_tools %s: only scoped rules for %s, or a command given with --allow-cmd", strings.Join(dropped, ", "), strings.Join(SafeCommands, ", "))
	}
	// stream-json keeps every event of the session, its tool calls
	// among them; print mode needs --verbose for it (T-124).
	args := []string{"-p", "--output-format", "stream-json", "--verbose", "--model", st.Model, "--permission-mode", a.Session.PermissionMode}
	if st.Effort != "" {
		args = append(args, "--effort", st.Effort)
	}
	if a.Session.MaxBudgetUSD > 0 {
		args = append(args, "--max-budget-usd", strconv.FormatFloat(a.Session.MaxBudgetUSD, 'f', 2, 64))
	}
	for _, t := range tools {
		if a.Merge != "self" && t == mergeDenied {
			continue // denied below
		}
		args = append(args, "--allowedTools", t) // one rule per argument
	}
	if locked {
		for _, d := range lockedOut {
			args = append(args, "--disallowedTools", d)
		}
	} else if a.Merge != "self" {
		args = append(args, "--disallowedTools", mergeDenied)
	}
	for _, d := range o.deny {
		args = append(args, "--disallowedTools", d)
	}
	if r.PluginDir != "" {
		args = append(args, "--plugin-dir", r.PluginDir)
	}
	args = append(args, sessionSources(dir)...)
	if resume != "" {
		args = append(args, "--resume", resume)
	}
	cmd := environ.Command(r.Environ, bin, args...)
	cmd.Dir = dir
	if locked {
		env, err := r.lockedEnv(o.pushURL)
		if err != nil {
			return nil, err
		}
		cmd.Env = env
	}
	cmd.Env = append(slices.Clip(environ.Of(cmd.Env)), claudeMDEnv)
	if len(r.Env) > 0 {
		cmd.Env = append(environ.Of(cmd.Env), r.Env...)
	}
	// The kept files' name is taken before the session, so a sandboxed
	// session's profile sits beside its transcript (D-217 §7).
	name := fmt.Sprintf("%s-%s-%s.jsonl", time.Now().Format("20060102-150405.000000000"), tag, st.Step)
	logDir, logErr := r.logDir()
	if logErr == nil {
		// The stream holds every tool's output, what files and commands
		// printed among it: readable by the operator alone.
		_ = os.MkdirAll(filepath.Join(logDir, "sessions"), 0o700)
		_ = os.Chmod(filepath.Join(logDir, "sessions"), 0o700) // made 0755 before T-124
	}
	if o.sandbox {
		profile := filepath.Join(logDir, "sessions", strings.TrimSuffix(name, ".jsonl")+".sb")
		if logErr != nil {
			profile = filepath.Join(os.TempDir(), "factory-"+strings.TrimSuffix(name, ".jsonl")+".sb")
			defer os.Remove(profile)
		}
		done, serr := r.sandboxed(a, dir, cmd, profile)
		if serr != nil {
			return nil, serr
		}
		defer done()
	} else {
		held := cmd.Env
		done, terr := sessionTmp(cmd)
		if terr != nil {
			return nil, terr
		}
		defer done()
		withSettingsOf(cmd, held)
	}
	cmd.Stdin = strings.NewReader(prompt)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	ended, err := runSession(cmd, a.Session.Limit())

	// Keep every session's whole stream for the retrospective, and name
	// it on the run log line (T-124).
	transcript := ""
	if logErr == nil {
		if os.WriteFile(filepath.Join(logDir, "sessions", name), stdout.Bytes(), 0o600) == nil {
			transcript = "sessions/" + name
		}
		_ = os.WriteFile(filepath.Join(logDir, "sessions", name+".prompt.md"), []byte(prompt), 0o600)
	}
	modelID := startedOn(stdout.Bytes())
	var s Session
	if jerr := resultJSON(stdout.Bytes(), &s); jerr != nil {
		if ended != nil {
			return nil, kept(withStderr(ended, stderr.String()), transcript, modelID)
		}
		if err == nil {
			err = fmt.Errorf("claude printed no JSON result: %v", jerr)
		}
		return nil, kept(fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String())), transcript, modelID)
	}
	s.Transcript, s.ModelID = transcript, modelID
	if ended != nil {
		// What ended it comes first, ahead of the exit it caused; the
		// session's id, cost and turns are still kept (T-110).
		return &s, withStderr(ended, stderr.String())
	}
	return &s, sessionError(err, &s, stderr.String())
}

// keptError is a session that printed no result, with the stream the
// runner kept of it (T-124) and the model it said it started on (T-146), so
// its run log line still names them. Its text is err's alone.
type keptError struct {
	err        error
	transcript string
	modelID    string
}

func (e *keptError) Error() string { return e.err.Error() }
func (e *keptError) Unwrap() error { return e.err }

// kept wraps err with the transcript and the model's id, when it has either.
func kept(err error, transcript, modelID string) error {
	if transcript == "" && modelID == "" {
		return err
	}
	return &keptError{err: err, transcript: transcript, modelID: modelID}
}

// fromStream sets what the line takes from the session's stream, its kept
// file and the model it started on: from its result, or, for a session that
// printed none, from its error (T-124, T-146).
func (e *Entry) fromStream(sess *Session, err error) {
	var k *keptError
	switch {
	case sess != nil:
		e.Transcript, e.ModelID = sess.Transcript, sess.ModelID
	case errors.As(err, &k):
		e.Transcript, e.ModelID = k.transcript, k.modelID
	}
}

// withStderr adds stderr's last line to what ended a session, so a timed
// out session's log says what it was stuck on (T-110).
func withStderr(ended error, stderr string) error {
	if l := lastLine(stderr); l != "" {
		return fmt.Errorf("%w; stderr: %s", ended, l)
	}
	return ended
}

// sessionWaitDelay is how long Wait waits on the session's output after
// the session exits: a process that left the session's group (setsid) and
// holds the pipe must not hold the runner (T-110).
const sessionWaitDelay = 5 * time.Second

// TimeoutError is a session the runner ended at session.timeout (T-110).
type TimeoutError struct{ Limit time.Duration }

func (e *TimeoutError) Error() string {
	return fmt.Sprintf("the session timed out after %s", e.Limit)
}

// InterruptError is a session the runner ended because it was itself
// interrupted (T-110).
type InterruptError struct{ Signal os.Signal }

func (e *InterruptError) Error() string {
	return fmt.Sprintf("the session was ended: factory received %s", e.Signal)
}

// runSession runs cmd in a process group of its own and ends the group
// (runner.stopGroups: SIGTERM, then SIGKILL) at limit, when limit is not 0,
// or when the runner receives SIGINT, SIGTERM, SIGHUP or SIGQUIT, since the terminal's
// Ctrl-C no longer reaches a session outside its foreground group. ended is
// a *TimeoutError or an *InterruptError when the runner ended the session,
// nil when it ended on its own; err is the session's own exit (T-110).
func runSession(cmd *exec.Cmd, limit time.Duration) (ended, err error) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = sessionWaitDelay
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	defer signal.Stop(sigs)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	var deadline <-chan time.Time
	if limit > 0 {
		t := time.NewTimer(limit)
		defer t.Stop()
		deadline = t.C
	}
	done, stopped := make(chan struct{}), make(chan error, 1)
	go func() {
		var why error
		select {
		case <-done:
		case <-deadline:
			why = &TimeoutError{Limit: limit}
		case s := <-sigs:
			why = &InterruptError{Signal: s}
		}
		if why != nil {
			stopGroups([]int{cmd.Process.Pid})
		}
		stopped <- why
	}()
	err = cmd.Wait()
	close(done)
	ended = <-stopped
	if errors.Is(err, exec.ErrWaitDelay) {
		// It exited 0; only a child it left held the output.
		err = nil
	}
	return ended, err
}

// sessionError is what a session that printed its JSON result ended with:
// nil when it exited 0 and is_error is false. A non-zero exit alone says
// nothing, so the error carries the result's text when is_error is set,
// and stderr's last line; a result with an api_error_status makes it an
// *APIError (BUG-012).
func sessionError(exit error, s *Session, stderr string) error {
	if exit == nil && !s.IsError {
		return nil
	}
	var parts []string
	switch {
	case s.APIErrorStatus != nil:
		parts = append(parts, fmt.Sprintf("the API refused the session: API error %d: %s", *s.APIErrorStatus, firstLine(s.Result)))
	case s.IsError:
		parts = append(parts, fmt.Sprintf("session ended in error (%s): %s", s.Subtype, firstLine(s.Result)))
	case s.Result != "":
		parts = append(parts, "result: "+firstLine(s.Result))
	}
	if l := lastLine(stderr); l != "" {
		parts = append(parts, "stderr: "+l)
	}
	err := exit
	switch {
	case exit == nil:
		err = errors.New(strings.Join(parts, "; "))
	case len(parts) > 0:
		err = fmt.Errorf("%w: %s", exit, strings.Join(parts, "; "))
	}
	if s.APIErrorStatus != nil {
		return &APIError{Status: *s.APIErrorStatus, Err: err}
	}
	return err
}

// toolRe: a Bash rule scoped to one named command, e.g. Bash(go:*), or to
// a subcommand of it, e.g. Bash(gh pr merge:*), checked by its first word
// (T-035): words of letters, digits, dot, underscore and dash, one space
// apart.
var toolRe = regexp.MustCompile(`^Bash\(([A-Za-z0-9._-]+)((?: [A-Za-z0-9._-]+)*)(:\*)?\)$`)

// mergeDenied is the rule passed as --disallowedTools under merge: owner, so
// no session merges whatever else allows gh (T-035, D-071 §5); Claude
// Code's deny wins over any allow.
const mergeDenied = "Bash(gh pr merge:*)"

// lockedOut are the rules every session but adopt's is denied (T-041,
// D-096): no push, no gh, and no git -c that could point a push elsewhere.
// Deny wins over any allow, so they subsume mergeDenied.
var lockedOut = []string{"Bash(git push:*)", "Bash(gh:*)", "Bash(git -c:*)"}

// lockedEnv is the operator's environment, locked (environ.Locked, D-096),
// its empty gh config under the run log's directory, and origin's push URL
// push, or a path there that does not exist when push is empty.
func (r *Runner) lockedEnv(push string) ([]string, error) {
	base, err := r.logDir()
	if err != nil {
		base = os.TempDir()
	}
	return environ.Locked(r.Environ, base, push)
}

// SafeCommands are the commands an adapter may allow by name: build,
// test and version-control tools. A command outside this list is allowed
// only when the operator names it (Runner.AllowCommands, --allow-cmd),
// never by the repository alone.
var SafeCommands = []string{"make", "go", "gofmt", "git", "npm", "cargo", "mvn", "gradle", "ls", "cat", "grep", "mkdir"}

// checkSession refuses session settings that would let the repository
// itself widen what its sessions may do. The adapter is a file any merged
// branch can change, so it may pick a supervised mode and name scoped
// tools, but never bypass the permission check or allow every command.
func checkSession(s adapter.Session, extra []string) (kept, dropped []string, err error) {
	switch s.PermissionMode {
	case "auto", "acceptEdits", "default", "dontAsk", "plan":
	default:
		return nil, nil, fmt.Errorf("session.permission_mode %q is not allowed from the adapter (use auto, acceptEdits, default, dontAsk or plan)", s.PermissionMode)
	}
	// A rule that isn't a scoped rule for a listed command is dropped, not
	// fatal: dropping a rule only ever narrows what the session may do.
	for _, t := range s.AllowedTools {
		m := toolRe.FindStringSubmatch(t)
		if m == nil || (!slices.Contains(SafeCommands, m[1]) && !slices.Contains(extra, m[1])) {
			dropped = append(dropped, t)
			continue
		}
		kept = append(kept, t)
	}
	return kept, dropped, nil
}

// worktree is the item's own worktree, made by tools.Worktree: reused when
// it exists, made on the item's branch when one claims it, else detached
// at the base for the session to claim in (factory claim switches it onto
// the branch).
func (r *Runner) worktree(e *state.Engine, id string) (string, error) {
	if f, err := e.For(id); err == nil {
		e = f // the item's own base (T-140)
	}
	_, branch := e.Ref(id)
	return tools.Worktree(r.Root, e.Adapter, r.Environ, id, branch)
}

func (r *Runner) logDir() (string, error) {
	out, err := gitOut(r.Root, "rev-parse", "--git-common-dir")
	if err != nil {
		return "", err
	}
	d := strings.TrimSpace(string(out))
	if !filepath.IsAbs(d) {
		d = filepath.Join(r.Root, d)
	}
	return filepath.Join(d, "factory"), nil
}

// pruneSessions removes the kept session files (transcripts, results
// written before T-124 and prompts) last changed more than days ago, and
// says how many when it removed any (T-124). 0 or less is
// adapter.DefaultKeepDays. A file it cannot read or remove is left.
func (r *Runner) pruneSessions(days int) {
	if days <= 0 {
		days = adapter.DefaultKeepDays
	}
	dir, err := r.logDir()
	if err != nil {
		return
	}
	dir = filepath.Join(dir, "sessions")
	ents, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	cut := time.Now().Add(-time.Duration(days) * 24 * time.Hour)
	n := 0
	for _, d := range ents {
		if !d.Type().IsRegular() {
			continue
		}
		info, err := d.Info()
		if err != nil || !info.ModTime().Before(cut) {
			continue
		}
		if os.Remove(filepath.Join(dir, d.Name())) == nil {
			n++
		}
	}
	if n > 0 {
		r.logf("pruned %d kept session files older than %d days from %s", n, days, dir)
	}
}

// LogPath is the run log: <git dir>/factory/runs.jsonl.
func (r *Runner) LogPath() (string, error) {
	d, err := r.logDir()
	return filepath.Join(d, "runs.jsonl"), err
}

// recordStuck records a stuck line where the item itself stuck: its
// sessions ran and ended short, or its claim failed. The line carries the
// item's tip, read from a fresh engine after the session and the tools,
// so the next factory run can tell whether anything moved since (BUG-040,
// D-195). A merge step's line carries none: the forge's checks, not the
// branch, move it. Every other stuck line (a refusal, an interrupt, the
// worktree, a session with no id, a failed after tool) goes through
// record, with no tip, and the next run tries the item again.
func (r *Runner) recordStuck(en Entry) {
	if en.Step != "merge" && en.Tip == "" {
		if e, err := r.Engine(); err == nil {
			en.Tip = e.Tip(en.Item)
		}
	}
	r.record(en)
}

func (r *Runner) record(e Entry) {
	p, err := r.LogPath()
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	b, _ := json.Marshal(e)
	f.Write(append(b, '\n'))
}

// gitOut runs git in dir for the runner, with every hook off, as the
// tools' git does (BUG-034, D-204): a worktree add runs post-checkout, and a
// session may have set core.hooksPath for the whole clone.
func gitOut(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-c", "core.hooksPath=/dev/null"}, args...)...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return out, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// checkModels refuses an adapter whose models: names no step, or that,
// with the steps' own models, leaves a judge on a weaker model than the
// step it judges (steps.CheckOrder, D-006 §2, D-040). It runs before any
// worktree or session; a pair it cannot compare is logged as a note.
func (r *Runner) checkModels(a *adapter.Adapter) error {
	all, err := steps.All()
	if err != nil {
		return err
	}
	names := make([]string, len(all))
	for i := range all {
		names[i] = all[i].Step
		all[i].Model, all[i].Effort = a.ModelFor(all[i].Step, all[i].Model, all[i].Effort)
	}
	var unknown []string
	for k := range a.Models {
		if !slices.Contains(names, k) {
			unknown = append(unknown, k)
		}
	}
	if len(unknown) > 0 {
		slices.Sort(unknown)
		return fmt.Errorf("the adapter's models: names no step %s; the steps are %s", strings.Join(unknown, ", "), strings.Join(names, ", "))
	}
	notes, err := steps.CheckOrder(all)
	for _, n := range notes {
		r.logf("%s", n)
	}
	if err != nil {
		return fmt.Errorf("no session started: %w", err)
	}
	return nil
}

// inboxStep is factory run's inbox pass: it reads the open issues and
// files the first one no item names, after waiting for room in the budget
// windows for a filing's median cost. filed says a filing session ran (the
// loop goes round again, waits included); res is its row. A failure to
// read the issues is printed and logged once per run, and the run goes on
// with the items it has (T-034 AC-4, D-069).
func (r *Runner) inboxStep(ctx context.Context, e *state.Engine, skipIssues map[int]bool, noted *bool) (filed bool, res *Result, err error) {
	_, todo, forge, err := r.inboxScan(e)
	if err != nil {
		if !*noted {
			*noted = true
			r.logf("inbox: issues not read (%s)", firstLine(err.Error()))
			r.record(Entry{Time: r.now(), Item: "-", Step: "inbox", Outcome: "stuck", Error: err.Error()})
		}
		return false, nil, nil
	}
	var is *tools.Issue
	for i := range todo {
		if !skipIssues[todo[i].Number] {
			is = &todo[i]
			break
		}
	}
	if is == nil {
		return false, nil, nil
	}
	if b := budgetFor(e.Adapter, r.Environ); b.HourlyUSD > 0 || b.DailyUSD > 0 {
		entries, err := r.readLog()
		if err != nil {
			return false, nil, err
		}
		need, _, _, _ := NewMedians(entries, kindsOf(e)).Of("", "item")
		if at, why := windowOpen(entries, r.now(), need, b); at.After(r.now()) {
			if err := r.wait(ctx, WaitBudget, why, at); err != nil {
				return false, nil, err
			}
			return true, nil, nil // read the windows and the issues again
		}
	}
	line := r.fileIssue(forge, *is)
	r.logf("inbox: %s", line)
	if line.Stuck() {
		skipIssues[is.Number] = true
	}
	item := line.ID
	if item == "" {
		item = "-"
	}
	return true, &Result{Item: item, Step: "sf-item", Advanced: line.Status == "filed" || line.Status == "covered", Attempts: 1, CostUSD: line.cost}, nil
}

// claudeMDEnv has the CLI load CLAUDE.md from an --add-dir directory, as it
// loads the project's: its @imports expanded and a link followed (T-125).
const claudeMDEnv = "CLAUDE_CODE_ADDITIONAL_DIRECTORIES_CLAUDE_MD=1"

// settingsVars are the variables a session's own shell commands get from
// the runner's environment through --settings, so the Bash tool runs them
// where, and as widely, as the operator told the runner (BUG-050, D-240).
var settingsVars = []string{"TMPDIR", "GOTMPDIR", "GOCACHE", "GOMODCACHE", "STATICCHECK_CACHE", "TEST_P", "TEST_PARALLEL"}

// withSettings appends to cmd, whose Env is final, a --settings whose env
// block holds each of settingsVars cmd.Env sets, and nothing when it sets
// none. --settings is a flag, not a setting source: its content is the
// runner's, never the branch's (D-216).
func withSettings(cmd *exec.Cmd) { withSettingsOf(cmd, cmd.Env) }

// withSettingsOf is withSettings for each of settingsVars held sets, with
// cmd.Env's value: an unsandboxed session's own TMPDIR reaches its Bash
// tool through the block only where the runner's environment named one,
// and through its process environment always (BUG-049).
func withSettingsOf(cmd *exec.Cmd, held []string) {
	env := map[string]string{}
	for _, k := range settingsVars {
		if environ.Get(held, k) == "" {
			continue
		}
		if v := environ.Get(cmd.Env, k); v != "" {
			env[k] = v
		}
	}
	if len(env) == 0 {
		return
	}
	b, err := json.Marshal(map[string]any{"env": env})
	if err != nil {
		return
	}
	cmd.Args = append(cmd.Args, "--settings", string(b))
}

// sessionSources are the arguments that keep a session to what the runner
// names (T-125, D-216): no setting source, so neither the operator's user
// settings nor the project's .claude/settings.json, a file the branch can
// change, adds an allow rule, a hook or an MCP server; no MCP server but
// those the runner passes, which is none. Dropping the project source also
// drops the CLAUDE.md the CLI would load, so dir, the session's working
// directory, is named with --add-dir, which with claudeMDEnv loads its
// CLAUDE.md as memory, never its settings: a prompt, not a permission.
func sessionSources(dir string) []string {
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	return []string{"--setting-sources", "", "--strict-mcp-config", "--add-dir", dir}
}
