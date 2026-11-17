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
// line, oldest first (D-078 §1, §2). A fail at a subject that is a prefix
// of a round's subject (or the other way round) is a rerun, not a round. Any
// other verdict of that judge (pass, the spec judge's owner) and an owner
// answered restart the count; an owner person committed after the last round
// is returned as person. A deleted file, one that does not parse and a value
// that is none of these are skipped. A git error reads as no rounds.
func (e *Engine) rounds(ref, id, judge string) (rs []Round, person *Verdict) {
	dir := e.Adapter.ItemsDir + "/" + id + "/judgments/"
	jpath, opath := dir+judge+".md", dir+"owner.md"
	out, err := git(e.Root, "log", "--first-parent", "--diff-merges=first-parent", "--reverse", "--format=%H", "--name-only", ref, "--", jpath, opath)
	if err != nil {
		return nil, nil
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
		return nil, nil
	}
	var in bytes.Buffer
	for _, c := range changes {
		in.WriteString(c.commit + ":" + c.path + "\n")
	}
	cmd := exec.Command("git", "-C", e.Root, "cat-file", "--batch")
	cmd.Stdin = &in
	raw, err := cmd.Output()
	if err != nil {
		return nil, nil
	}
	rd := bufio.NewReader(bytes.NewReader(raw))
	for _, c := range changes {
		head, err := rd.ReadString('\n')
		if err != nil {
			return nil, nil
		}
		f := strings.Fields(head)
		if len(f) < 3 {
			continue // missing: the commit deleted the verdict
		}
		n, _ := strconv.Atoi(f[2])
		body := make([]byte, n+1) // the content and its trailing newline
		if _, err := io.ReadFull(rd, body); err != nil {
			return nil, nil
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
			if i := sameSubject(rs, sha); i >= 0 {
				rs[i].Findings = v.Findings()
				continue
			}
			rs = append(rs, Round{Judge: judge, Subject: sha, Commit: c.commit, Findings: v.Findings()})
			person = nil
		case verdict == "pass" || (judge == "spec" && verdict == "owner"):
			rs, person = nil, nil
		}
	}
	return rs, person
}

// sameSubject is the index of the round whose subject sha names too (one a
// prefix of the other), or -1.
func sameSubject(rs []Round, sha string) int {
	for i, r := range rs {
		if strings.HasPrefix(r.Subject, sha) || strings.HasPrefix(sha, r.Subject) {
			return i
		}
	}
	return -1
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
	rs, person := e.rounds(ref, id, judge)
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
	if person != nil && e.Adapter.Runs("owner") {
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
