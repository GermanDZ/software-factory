package state

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"

	"github.com/GermanDZ/software-factory/internal/items"
)

// Round is one failed round of a judge's fix loop (T-055): a fail verdict
// committed for a subject (the item file's blob for the spec judge, the
// reviewed commit for the tests judge) no earlier round of the loop named.
type Round struct {
	Judge    string   `json:"judge"`
	Subject  string   `json:"subject"`  // the verdict's sha: what it judged
	Commit   string   `json:"commit"`   // the commit that first wrote the fail at that subject
	Findings []string `json:"findings"` // the latest fail's findings at that subject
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
	out, err := git(e.Root, "-c", "core.quotePath=false", "log", "--first-parent", "--diff-merges=first-parent", "--reverse", "--format=%H", "--name-only", ref, "--", jpath, opath)
	if err != nil {
		return nil, nil, err
	}
	type change struct{ commit, path string }
	var changes []change
	var commit string
	for _, l := range strings.Split(string(out), "\n") {
		l = strings.TrimSpace(l)
		switch {
		case l == "":
		case l == jpath || l == opath:
			changes = append(changes, change{commit, l})
		case shaRe.MatchString(l):
			commit = l
		}
	}
	if len(changes) == 0 {
		return nil, nil, nil
	}
	var in bytes.Buffer
	for _, c := range changes {
		in.WriteString(c.commit + ":" + c.path + "\n")
	}
	cmd := exec.Command("git", "-C", e.Root, "cat-file", "--batch")
	cmd.Stdin = &in
	raw, err := cmd.Output()
	if err != nil {
		return nil, nil, fmt.Errorf("git cat-file --batch: %w", err)
	}
	rd := bufio.NewReader(bytes.NewReader(raw))
	for _, c := range changes {
		head, err := rd.ReadString('\n')
		if err != nil {
			return nil, nil, fmt.Errorf("git cat-file --batch: %w", err)
		}
		f := strings.Fields(head)
		if len(f) > 0 && f[len(f)-1] == "missing" {
			continue // the commit deleted the verdict
		}
		n, err := strconv.Atoi(f[len(f)-1])
		if len(f) != 3 || err != nil {
			return nil, nil, fmt.Errorf("git cat-file --batch: unexpected header %q", strings.TrimSpace(head))
		}
		body := make([]byte, n+1) // the content and its trailing newline
		if _, err := io.ReadFull(rd, body); err != nil {
			return nil, nil, fmt.Errorf("git cat-file --batch: %w", err)
		}
		var v Verdict
		b, err := items.Frontmatter(body[:n], &v)
		if err != nil {
			continue
		}
		v.Body = string(b)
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

// sameSubject: a fail at sha judged what the last round's fail at last
// judged. One sha a prefix of the other; for the tests judge also a commit
// whose tree outside items_dir is last's, the rule that keeps a tests
// verdict current (OnlyItemsChangedSince), so a re-judge of unchanged code
// after a plan note is not a new round.
func (e *Engine) sameSubject(judge, last, sha string) bool {
	if strings.HasPrefix(last, sha) || strings.HasPrefix(sha, last) {
		return true
	}
	return judge == "tests" && e.IsCommit(sha) && e.OnlyItemsChangedSince(last, sha)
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
	if len(rs) < limit {
		return "", false
	}
	s.Rounds = rs
	var at []string
	for _, r := range rs {
		at = append(at, short7(r.Subject)+" ("+short7(r.Commit)+")")
	}
	decides := "the owner judge decides"
	if !e.Adapter.Runs("owner") {
		decides = "the owner decides"
	}
	s.Notes = append(s.Notes, fmt.Sprintf("the %s judge failed it in %d rounds, at %s: %s", judge, len(rs), strings.Join(at, ", "), decides))
	// A person verdict after the last round holds only while owner.md still
	// says person: a person who deletes or edits it puts the item back.
	if cur, ok := e.Verdict(ref, id, "owner"); person != nil && ok && e.Adapter.Runs("owner") && strings.EqualFold(strings.TrimSpace(cur.Verdict), "person") {
		person = &cur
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
