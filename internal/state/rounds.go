package state

import (
	"fmt"
	"slices"
	"strings"

	"github.com/GermanDZ/software-factory/internal/items"
)

// Round is one failed round of a judge's fix loop (T-055): a fail verdict
// committed for a subject (the item file's blob for the spec judge, the
// reviewed commit for the tests judge) no earlier round of the loop named.
// Earlier (T-054) returns it for a pass too, with Verdict set, and Commit the
// latest version at the subject rather than the first; see Earlier.
type Round struct {
	Judge    string   `json:"judge"`
	Subject  string   `json:"subject"`           // the verdict's sha: what it judged
	Commit   string   `json:"commit"`            // the commit that first wrote the fail at that subject
	Findings []string `json:"findings"`          // the latest fail's findings at that subject
	Verdict  string   `json:"verdict,omitempty"` // set by Earlier only: pass or fail
}

// version is one change to a verdict file on a ref's first-parent line:
// the commit, the path, and the verdict it holds; deleted when the commit
// removed the file, unparsed when its frontmatter does not parse.
type version struct {
	commit, path      string
	v                 Verdict
	raw               []byte // the file as the commit holds it, for a reader that parses more than a Verdict
	merge             bool   // the commit has more than one parent
	deleted, unparsed bool
}

// verdictHistory reads every change to paths on the first-parent line of
// revs (a ref, and for Earlier "--not" and the base), oldest first, with one
// git log and one git cat-file --batch. A git error is returned.
func (e *Engine) verdictHistory(revs []string, paths ...string) ([]version, error) {
	args := append([]string{"-c", "core.quotePath=false", "log", "--first-parent", "--diff-merges=first-parent", "--reverse", "--format=%H %P", "--name-only"}, revs...)
	args = append(append(args, "--"), paths...)
	out, err := git(e.Root, args...)
	if err != nil {
		return nil, err
	}
	var vs []version
	var commit string
	var merge bool
	for _, l := range strings.Split(string(out), "\n") {
		l = strings.TrimSpace(l)
		f := strings.Fields(l)
		switch {
		case l == "":
		case slices.Contains(paths, l):
			vs = append(vs, version{commit: commit, path: l, merge: merge})
		case shaRe.MatchString(f[0]):
			commit, merge = f[0], len(f) > 2
		}
	}
	if len(vs) == 0 {
		return nil, nil
	}
	for i, c := range vs {
		obj, ok, err := e.cat.Read(c.commit + ":" + c.path)
		if err != nil {
			return nil, err
		}
		if !ok {
			vs[i].deleted = true // the commit deleted the verdict
			continue
		}
		vs[i].raw = obj.Body
		b, err := items.Frontmatter(obj.Body, &vs[i].v)
		if err != nil {
			vs[i].unparsed = true
			continue
		}
		vs[i].v.Body = string(b)
	}
	return vs, nil
}

// rounds reads the failed rounds of judge's loop on id from the history of
// its verdict file and of the item's owner verdict, on ref's first-parent
// line, oldest first (D-078 §1, §2). A fail at the last round's subject
// (one sha a prefix of the other, or for the tests judge a commit whose code
// outside items_dir is the same) is a rerun, not a round; a fail back at an
// earlier round's subject is a new round. Any
// other verdict of that judge (pass, the spec judge's owner) and an owner
// answered restart the count; an owner person committed after the last round
// is returned as person. A deleted file, one that does not parse and a value
// that is none of these are skipped. A git error is returned, for a note.
func (e *Engine) rounds(ref, id, judge string) (rs []Round, person *Verdict, err error) {
	dir := e.Adapter.ItemsDir + "/" + id + "/judgments/"
	jpath, opath := dir+judge+".md", dir+"owner.md"
	vs, err := e.verdictHistory([]string{ref}, jpath, opath)
	if err != nil {
		return nil, nil, err
	}
	for _, c := range vs {
		if c.deleted || c.unparsed {
			continue
		}
		v := c.v
		verdict := strings.ToLower(strings.TrimSpace(v.Verdict))
		sha := strings.ToLower(strings.TrimSpace(v.SHA))
		switch {
		case c.path == opath && verdict == "answered":
			rs, person = nil, nil
		case c.path == opath && verdict == "person":
			if len(rs) > 0 {
				p := v
				person = &p
			}
		case c.path == opath:
		case verdict == "fail" && shaRe.MatchString(sha):
			if len(rs) > 0 && e.sameSubject(judge, rs[len(rs)-1].Subject, sha) {
				rs[len(rs)-1].Findings = v.Findings()
				continue
			}
			rs = append(rs, Round{Judge: judge, Subject: sha, Commit: c.commit, Findings: v.Findings()})
			person = nil
		case verdict == "pass" || (judge == "spec" && verdict == "owner"):
			rs, person = nil, nil
		}
	}
	return rs, person, nil
}

// Earlier reads every round of judge on id from its verdict file's history
// on ref's first-parent line since the base, oldest first (T-054, D-079 §5),
// so an earlier stage of the item merged to the base is not a round of this
// branch: each version that parses, says pass or fail and pins a valid sha,
// a pass kept, Verdict set, its findings without the "no findings" line. A
// version with the last round's verdict at its subject (sameSubject)
// replaces it, as a rerun; Commit is then the later version's, the one that
// holds its findings (unlike rounds, which keeps the first). A pass after a
// fail at the same subject is a round of its own, so the fail's findings
// stay. A deleted file and anything else is skipped. A git error is
// returned, for the brief to show.
func (e *Engine) Earlier(ref, id, judge string) ([]Round, error) {
	vs, err := e.verdictHistory([]string{ref, "--not", e.Adapter.Base}, e.Adapter.ItemsDir+"/"+id+"/judgments/"+judge+".md")
	if err != nil {
		return nil, err
	}
	var rs []Round
	for _, c := range vs {
		if c.deleted || c.unparsed {
			continue
		}
		verdict := strings.ToLower(strings.TrimSpace(c.v.Verdict))
		sha := strings.ToLower(strings.TrimSpace(c.v.SHA))
		if (verdict != "pass" && verdict != "fail") || !shaRe.MatchString(sha) {
			continue
		}
		r := Round{Judge: judge, Subject: sha, Commit: c.commit, Verdict: verdict, Findings: c.v.Standing()}
		if last := len(rs) - 1; last >= 0 && rs[last].Verdict == verdict && e.sameSubject(judge, rs[last].Subject, sha) {
			rs[len(rs)-1] = r
			continue
		}
		rs = append(rs, r)
	}
	return rs, nil
}

// sameSubject: a fail at sha judged what the last round's fail at last
// judged. One sha a prefix of the other; for the tests judge also a commit
// whose tree outside items_dir and the bookkeeping paths is last's, the
// first test that keeps a tests verdict current (WorkUnchangedSince, T-042),
// so a re-judge of unchanged code after a plan note or a bookkeeping commit
// is not a new round.
func (e *Engine) sameSubject(judge, last, sha string) bool {
	if strings.HasPrefix(last, sha) || strings.HasPrefix(sha, last) {
		return true
	}
	return judge == "tests" && e.IsCommit(sha) && e.IsCommit(last) && e.WorkUnchangedSince(last, sha)
}

// roundsRoute is where a judge's current fail goes once its loop has run
// judge_rounds rounds (T-055): needs-owner, with a note naming each round
// and the last round's findings already in the notes, or needs-person when
// the owner judge passed it to a person after the last round. ok is false
// under the limit, or with judge_rounds 0, and the caller routes the fail
// as before.
func (e *Engine) roundsRoute(s *State, ref, id, judge string) (Name, bool) {
	limit := e.Adapter.Rounds()
	if limit <= 0 {
		return "", false
	}
	rs, person, err := e.rounds(ref, id, judge)
	if err != nil {
		s.Notes = append(s.Notes, "the "+judge+" judge's rounds could not be read, so they are not counted: "+err.Error())
		return "", false
	}
	return e.loopRoute(s, ref, id, limit, rs, person, func(decides string) string {
		var at []string
		for _, r := range rs {
			at = append(at, short7(r.Subject)+" ("+short7(r.Commit)+")")
		}
		return fmt.Sprintf("the %s judge failed it in %d rounds, at %s: %s", judge, len(rs), strings.Join(at, ", "), decides)
	})
}

// loopRoute is the part of a fix loop's route that the judges' rounds and
// the build's stops share (T-055, T-076): under limit rounds nothing; at it,
// State.Rounds, the note note writes, and needs-owner, or needs-person when
// the owner judge passed it to a person after the last round.
func (e *Engine) loopRoute(s *State, ref, id string, limit int, rs []Round, person *Verdict, note func(decides string) string) (Name, bool) {
	if len(rs) < limit {
		return "", false
	}
	s.Rounds = rs
	decides := "the owner judge decides"
	if !e.Adapter.Runs("owner") {
		decides = "the owner decides"
	}
	s.Notes = append(s.Notes, note(decides))
	// A person verdict after the last round holds only while owner.md still
	// says person: a person who deletes or edits it puts the item back.
	if cur, ok := e.Verdict(ref, id, "owner"); person != nil && ok && e.Adapter.Runs("owner") && strings.EqualFold(strings.TrimSpace(cur.Verdict), "person") {
		person = &cur
		s.asked(cur)
		s.WaitingSince = e.lastWrite(ref, e.Adapter.ItemsDir+"/"+id+"/judgments/owner.md")
		s.Notes = append(s.Notes, "the owner judge passed it to a person; its findings:")
		s.Notes = append(s.Notes, findingNotes(person.Findings(), e.Adapter.ItemsDir+"/"+id+"/judgments/owner.md")...)
		return NeedsPerson, true
	}
	return NeedsOwner, true
}

func short7(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}
