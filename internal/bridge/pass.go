// Package bridge mirrors what factory dashboards know onto a Kaneo board: a
// project per repository, a card per item and per decision waiting on
// someone (T-151, D-272 §9). It imports no package of this module and keeps
// nothing: each pass reads the board and writes only what differs, finding
// a card by the factory's id on it. It deletes nothing.
//
// Where the configuration lists accounts, what they do on the board goes to
// the repository through its dashboard's routes, never otherwise, and what
// came of it goes on the card (T-152): comments and replies in talk.go,
// requests, priorities and parking in act.go. With none listed it asks a
// dashboard for GET /api/state and nothing else.
package bridge

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"syscall"
	"time"
)

// bridge is one configuration being served.
type bridge struct {
	cfg    *config
	kaneo  *kaneo
	stderr io.Writer
	once   bool
	// What follows only saves work or time: a restart loses nothing by it.
	soon bool           // the pass left a discussion to go quiet
	turn map[string]int // by repository, where the turn over old cards is
}

// Run is the command: its arguments, environment and stderr, and its exit
// status. 2 is a bad flag or configuration, found before any request.
func Run(ctx context.Context, args []string, getenv func(string) string, stderr io.Writer) int {
	fs := flag.NewFlagSet("factory-bridge", flag.ContinueOnError)
	fs.SetOutput(stderr)
	file := fs.String("config", "", "the configuration `file` (docs/bridge.md)")
	once := fs.Bool("once", false, "do one pass and exit: 0, or 1 when a repository was not brought up to date")
	if err := fs.Parse(args); errors.Is(err, flag.ErrHelp) {
		return 0
	} else if err != nil {
		return 2
	}
	bad := func(err error) int { fmt.Fprintf(stderr, "factory-bridge: %v\n", err); return 2 }
	if *file == "" || fs.NArg() > 0 {
		return bad(errors.New("usage: factory-bridge --config <file> [--once]"))
	}
	f, err := os.Open(*file)
	if err != nil {
		return bad(err)
	}
	defer f.Close()
	cfg, err := readConfig(f, getenv)
	if err != nil {
		return bad(fmt.Errorf("%s: %w", *file, err))
	}
	// Two at once would each make the card the other is making. The lock
	// goes with the process, however it ends.
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		fmt.Fprintf(stderr, "factory-bridge: another bridge is running with %s: %v\n", *file, err)
		return 1
	}
	b := &bridge{cfg: cfg, kaneo: newKaneo(cfg), stderr: stderr, once: *once, turn: map[string]int{}}
	if !*once {
		b.loop(ctx)
		return 0
	}
	if !b.pass(ctx) {
		return 1
	}
	return 0
}

// loop starts a pass every interval, counted from one's start to the next's,
// until ctx ends. One that takes longer is followed at once by the next, never
// joined by it, unless it failed: then there is a pause first. What a pass could not do, it said, and a later one does.
func (b *bridge) loop(ctx context.Context) {
	for ctx.Err() == nil {
		next := time.Now().Add(b.cfg.Interval)
		b.soon = false
		ok := b.pass(ctx)
		if quiet := time.Now().Add(b.cfg.Quiet); b.soon && quiet.Before(next) {
			next = quiet
		}
		if !ok {
			// A write that got no answer may still be on its way into the
			// board: the next pass must not read before it lands.
			if settled := time.Now().Add(min(b.cfg.Interval, kaneoTimeout)); settled.After(next) {
				next = settled
			}
		}
		if sleep(ctx, time.Until(next)) != nil {
			return
		}
	}
}

// say prints one line, never with Kaneo's key in it.
func (b *bridge) say(format string, args ...any) {
	line := strings.Join(strings.Fields(fmt.Sprintf(format, args...)), " ")
	fmt.Fprintln(b.stderr, "factory-bridge: "+strings.ReplaceAll(line, b.cfg.key, "[key]"))
}

// pass brings each repository's cards up to date, in turn, and says whether
// it did for all of them. A dashboard that does not answer costs its own
// repository; Kaneo not answering ends the pass.
func (b *bridge) pass(ctx context.Context) bool {
	ear, all, err := b.listen(ctx)
	if ctx.Err() != nil {
		return false
	}
	if err != nil {
		b.say("kaneo %s did not answer: %v", b.cfg.Kaneo.URL, err)
		return false
	}
	for _, r := range b.cfg.Repositories {
		dash := newDashboard(r.Dashboard, b.cfg.Timeout)
		defer dash.close()
		a, err := dash.state(ctx)
		if ctx.Err() != nil {
			return false // told to stop: nobody failed to answer
		}
		if err != nil {
			b.say("%s: dashboard %s did not answer: %v; its cards are left as they are", r.Name, r.Dashboard, err)
			all = false
			continue
		}
		for _, n := range a.Notes {
			b.say("%s: its dashboard says: %s", r.Name, n)
		}
		ok, err := b.mirror(ctx, r, a, dash, ear)
		if ctx.Err() != nil {
			return false
		}
		var down *noAnswer
		if errors.As(err, &down) {
			b.say("kaneo %s did not answer: %v", b.cfg.Kaneo.URL, down)
			return false
		}
		if err != nil {
			b.say("%s: not brought up to date: %v", r.Name, err)
		}
		all = all && ok && err == nil
	}
	return all
}

// mirror writes one repository's answer to its project. It is false when
// Kaneo refused a card, which was then named; an error stops the repository.
// With an ear it first hears what people did to each card, and then what
// they wrote.
func (b *bridge) mirror(ctx context.Context, r repository, a *answer, dash *dashboard, h *ear) (bool, error) {
	waits := map[string][]queued{}
	for _, q := range a.Queue {
		waits[q.ID] = append(waits[q.ID], q)
	}
	listed := map[string]card{}
	var ids, unread []string
	for _, it := range a.Items {
		if _, twice := listed[it.ID]; it.ID == "" || twice {
			continue
		}
		c, known := cardOf(it, waits[it.ID], a)
		if !known {
			b.say("%s: %s is %q, a state this bridge does not know; its card goes to %s", r.Name, it.ID, it.State, c.column)
		}
		listed[it.ID] = c
		if it.unread() {
			unread = append(unread, it.ID)
			continue
		}
		ids = append(ids, it.ID)
	}
	p, err := b.kaneo.open(ctx, b.cfg.Kaneo.Workspace, b.cfg.Kaneo.Assignee, r)
	if err != nil {
		return false, err
	}
	if p.archived {
		b.say("%s: its project %s is archived in Kaneo", r.Name, r.Key)
	}
	there, copies := match(p.tasks, listed)
	for _, c := range copies {
		b.say("%s: %s", r.Name, c)
	}
	for _, id := range slices.Sorted(maps.Keys(there)) {
		if _, ok := listed[id]; !ok {
			listed[id], ids = there[id].gone(id, waits[id]), append(ids, id)
		}
	}
	ok := len(unread) == 0
	if !ok {
		b.say("%s: its dashboard could not ask the forge about %s: their cards are left as they are", r.Name, strings.Join(unread, ", "))
	}
	var d *desk
	if h != nil {
		d = &desk{b: b, r: r, p: p, ear: h, dash: dash, talks: map[string]*talk{}}
		if d.threads, err = dash.threads(ctx); err != nil {
			// Nothing is asked of a dashboard that may not know a key: an
			// older one would do it again on every pass.
			b.say("%s: its discussions were not read, so nothing done on the board is taken up: %v", r.Name, err)
			ok = false
		}
	}
	for _, id := range ids {
		if t, found := there[id]; found {
			var later bool
			if later, err = d.act(ctx, t, listed[id]); err == nil && !later {
				err = p.update(ctx, t, listed[id])
			}
		} else {
			err = p.create(ctx, listed[id])
		}
		for _, l := range p.left {
			b.say("%s: %s", r.Name, l)
			ok = false
		}
		p.left = nil
		var no *refusal
		if errors.As(err, &no) {
			b.say("%s: %s's card was not written: %v", r.Name, id, no)
			ok = false
		} else if err != nil {
			return false, err
		}
	}
	if d == nil || d.threads == nil {
		return ok, nil
	}
	for _, step := range []func() error{
		func() error { return d.requests(ctx) },
		func() error { return d.comments(ctx, there, listed) },
		func() error { return d.start(ctx, there) },
	} {
		if err := step(); err != nil {
			return false, err
		}
	}
	return ok && !d.failed, nil
}
