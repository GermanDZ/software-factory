package runner

import (
	"errors"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/GermanDZ/software-factory/internal/brief"
	"github.com/GermanDZ/software-factory/internal/environ"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/tools"
)

// The wait for a pull request that may merge in a moment, when a run has
// nothing else to do: ten times 30 seconds in a whole run.
const (
	agreedWait     = 30 * time.Second
	agreedWaitsMax = 10
	// agreedSettle is how old an agreed change's commit is before the run
	// merges it: a forge that runs checks reports none in the first seconds,
	// which reads as a repository without any.
	agreedSettle = 15 * time.Second
)

// agreedMerges is what a run knows of the changes agreed in discussions
// and not merged yet (T-150).
type agreedMerges struct {
	said map[string]bool // each line of the merge tool, and each item's waits line, once per run
	// unsettled is why one the last pass left may merge in a moment, ""
	// for none; waits counts the waits for it.
	unsettled string
	until     time.Time // when to look again
	waits     int
}

// mergeAgreed tries, under merge: self, to merge every pending
// docs/discuss-* pull request with the merge tool: no session and no step
// counted. One it leaves holds its item (pick), and is tried again on the
// next pass. An item whose change merged is no longer in skip. A fresh
// engine is returned after a merge.
func (r *Runner) mergeAgreed(e *state.Engine, m *agreedMerges, skip map[string]bool) (*state.Engine, error) {
	m.unsettled = ""
	if !e.MergesSelf() || e.LookupPR == nil { // offline merges nothing
		return e, nil
	}
	merged := false
	for _, p := range e.AllPending() {
		var held *HeldError
		if err := r.heldError(p.ID); errors.As(err, &held) {
			continue
		} else if err != nil {
			return e, err
		}
		if at := committed(r.Root, p.Ref).Add(agreedSettle); at.After(r.now()) && at.Sub(r.now()) <= agreedSettle { // later still is another machine's clock
			m.unsettled, m.until = "the checks of "+p.Branch+" may not have started", at
			continue
		}
		said, unsettled, err := r.mergeOne(e, p.ID)
		if err != nil {
			said = append(said, "merge of "+p.Where()+" failed: "+firstLine(err.Error()))
		}
		for _, l := range said {
			if l = p.ID + ": " + l; !m.said[l] {
				m.said[l] = true
				r.logf("%s", l)
			}
		}
		if unsettled != "" {
			m.unsettled, m.until = unsettled, r.now().Add(agreedWait)
		}
		now, err := r.Engine()
		if err != nil {
			return e, err
		}
		if _, still := now.AgreedPending(p.ID); !still {
			merged = true
			delete(skip, p.ID)
		}
		now.Close()
	}
	if !merged {
		return e, nil
	}
	return r.Engine()
}

// committed is when ref's commit was made; zero when git cannot say.
func committed(root, ref string) time.Time {
	out, err := gitOut(root, "log", "-1", "--format=%ct", "--end-of-options", ref)
	if err != nil {
		return time.Time{}
	}
	s, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
	if err != nil {
		return time.Time{}
	}
	return time.Unix(s, 0)
}

// mergeOne runs the merge tool on id, as factory merge <ID> does, and
// answers the lines it printed and why it may merge in a moment.
func (r *Runner) mergeOne(e *state.Engine, id string) (said []string, unsettled string, err error) {
	reg := tools.New(e.Adapter, environ.Get(r.Environ, "PATH"), nil)
	if r.Tools != nil {
		reg = r.Tools(e.Adapter)
	}
	var out strings.Builder
	w := io.Writer(&lockedWriter{w: &out}) // an override's stdout and stderr are two copies
	err = tools.Run(reg, tools.Env{Engine: e, Stdout: w, Stderr: w, Environ: r.Environ, Step: brief.ToolStep, Busy: r.Busy, Unsettled: &unsettled}, "merge", []string{id})
	for _, l := range strings.Split(out.String(), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			said = append(said, l)
		}
	}
	return said, unsettled, err
}
