package state

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/GermanDZ/software-factory/internal/items"
)

// SpecMismatch is the one kind of build stop that routes (T-070, D-116 §2):
// a build found that the item's criteria or scope do not match the code.
const SpecMismatch = "spec-mismatch"

// Stop is a build session's typed stop record, <items_dir>/<ID>/stop.md on
// the item's branch: frontmatter kind and sha (the item file's blob, as the
// spec verdict pins it, D-036 §3), the findings as the body's "- " lines.
// A build writes it; the engine only reads it (D-001).
type Stop struct {
	Kind string `yaml:"kind"`
	SHA  string `yaml:"sha"`
	Body string `yaml:"-"`
	// Note says why a stop that does not parse counts as none.
	Note string `yaml:"-"`
}

// Findings are the body's "- " and "* " lines, as a verdict's.
func (st Stop) Findings() []string { return Verdict{Body: st.Body}.Findings() }

// Stop reads id's build stop at ref. A missing file is false; so is one
// that does not parse, with Note saying why: it never fails the engine.
func (e *Engine) Stop(ref, id string) (Stop, bool) {
	path := e.stopPath(id)
	b, ok := e.Show(ref, path)
	if !ok {
		return Stop{}, false
	}
	var st Stop
	body, err := items.Frontmatter(b, &st)
	if err != nil {
		return Stop{Note: path + " does not parse, so the build stop counts as none: " + err.Error()}, false
	}
	st.Body = string(body)
	return st, true
}

func (e *Engine) stopPath(id string) string {
	return e.Adapter.ItemsDir + "/" + id + "/stop.md"
}

// stopped says whether a current spec-mismatch build stop routes id, read at
// ref (its branch): its sha is a prefix of the item file's blob there. Then
// the stop's findings are notes (findingNotes) and the item reads unready,
// next sf-revise-item. A stop of another kind, with a bad or stale sha, or
// that does not parse counts as none, with a note (T-070, D-116).
func (e *Engine) stopped(s *State, ref, id string) bool {
	st, ok := e.Stop(ref, id)
	if !ok {
		if st.Note != "" {
			s.Notes = append(s.Notes, st.Note)
		}
		return false
	}
	kind := strings.ToLower(strings.TrimSpace(st.Kind))
	sha := strings.ToLower(strings.TrimSpace(st.SHA))
	switch {
	case kind != SpecMismatch:
		s.Notes = append(s.Notes, "the build stop's kind "+strconv.Quote(st.Kind)+" is not "+SpecMismatch+": it counts as none")
		return false
	case !shaRe.MatchString(sha):
		s.Notes = append(s.Notes, "the build stop's sha "+strconv.Quote(st.SHA)+" is not 7 to 64 hex digits: it counts as none")
		return false
	case !e.current(sha, ref, e.Adapter.ItemsDir+"/"+id+".md"):
		s.Notes = append(s.Notes, "the build stop is stale: the item changed since the build stopped")
		return false
	}
	path := e.stopPath(id)
	s.Notes = append(s.Notes, "the build stopped: the item's criteria do not match the code; its findings:")
	f := st.Findings()
	if len(f) == 0 {
		f = []string{"in " + path}
	}
	s.Notes = append(s.Notes, findingNotes(f, path)...)
	return true
}

// stopRounds reads the build's stops on id from the history of its stop.md
// and of the item's owner verdict, on ref's first-parent line since the
// base, oldest first (T-076, D-138). A stop is a spec-mismatch version whose
// sha was current at its own commit; a version at the last stop's item sha
// is a rerun that replaces its findings; a merge commit's version (of either
// file), a deleted
// file, another kind, a bad or stale sha, or one that does not parse is
// skipped. A stop repeats the last when the item's acceptance list at its
// commit is the last stop's, each line trimmed, in order; any other list, or
// an item that does not parse, starts the count again at that stop. An owner
// answered restarts the count; an owner person committed after the last
// stop is returned as person, as in rounds. Each Round is the build's: its
// Subject the item sha the stop pinned, its Commit the stop's commit.
func (e *Engine) stopRounds(ref, id string) (rs []Round, person *Verdict, err error) {
	spath := e.stopPath(id)
	opath := e.Adapter.ItemsDir + "/" + id + "/judgments/owner.md"
	ipath := e.Adapter.ItemsDir + "/" + id + ".md"
	vs, err := e.verdictHistory([]string{ref, "--not", e.Adapter.Base}, spath, opath)
	if err != nil {
		return nil, nil, err
	}
	var last []string // the acceptance list at the last stop; nil when it did not parse
	for _, c := range vs {
		if c.deleted || c.merge {
			continue // a build commits its stop and the owner judge its verdict; a merge only brings one in
		}
		if c.path == opath {
			if c.unparsed {
				continue
			}
			switch strings.ToLower(strings.TrimSpace(c.v.Verdict)) {
			case "answered":
				rs, person, last = nil, nil, nil
			case "person":
				if len(rs) > 0 {
					p := c.v
					person = &p
				}
			}
			continue
		}
		var st Stop
		body, ferr := items.Frontmatter(c.raw, &st)
		if ferr != nil {
			continue
		}
		st.Body = string(body)
		sha := strings.ToLower(strings.TrimSpace(st.SHA))
		if strings.ToLower(strings.TrimSpace(st.Kind)) != SpecMismatch || !e.current(sha, c.commit, ipath) {
			continue
		}
		if n := len(rs); n > 0 && (strings.HasPrefix(rs[n-1].Subject, sha) || strings.HasPrefix(sha, rs[n-1].Subject)) {
			rs[n-1].Findings = st.Findings()
			continue
		}
		acs := e.acceptanceAt(c.commit, ipath)
		r := Round{Judge: "build", Subject: sha, Commit: c.commit, Findings: st.Findings()}
		if len(rs) > 0 && last != nil && acs != nil && slices.Equal(acs, last) {
			rs = append(rs, r)
		} else {
			rs = []Round{r}
		}
		last, person = acs, nil
	}
	return rs, person, nil
}

// acceptanceAt is the item's acceptance list at commit, each line trimmed,
// or nil when the file is missing or does not parse.
func (e *Engine) acceptanceAt(commit, path string) []string {
	b, ok := e.Show(commit, path)
	if !ok {
		return nil
	}
	it, err := items.Parse(b)
	if err != nil {
		return nil
	}
	acs := make([]string, 0, len(it.Acceptance))
	for _, a := range it.Acceptance {
		acs = append(acs, strings.TrimSpace(a))
	}
	return acs
}

// stopRoute is where a current build stop goes once the build has stopped
// judge_rounds times in a row on unchanged criteria (T-076, D-138):
// needs-owner, or needs-person after an owner person, with a note naming
// each stop's item sha and commit. ok is false under the limit, or with
// judge_rounds 0, and the stop routes unready as before.
func (e *Engine) stopRoute(s *State, ref, id string) (Name, bool) {
	limit := e.Adapter.Rounds()
	if limit <= 0 {
		return "", false
	}
	rs, person, err := e.stopRounds(ref, id)
	if err != nil {
		s.Notes = append(s.Notes, "the build's stops could not be read, so they are not counted: "+err.Error())
		return "", false
	}
	return e.loopRoute(s, ref, id, limit, rs, person, func(decides string) string {
		var at []string
		for _, r := range rs {
			at = append(at, short7(r.Subject)+" (stop "+short7(r.Commit)+")")
		}
		return fmt.Sprintf("the build stopped on it %d times with its criteria unchanged, at %s: %s", len(rs), strings.Join(at, ", "), decides)
	})
}
