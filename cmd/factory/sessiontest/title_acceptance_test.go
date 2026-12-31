package sessiontest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// titleOn has discussions and the inbox on.
const titleOn = discussOn + "inbox: {}\n"

// titleOdd is the title of T-3, a done item: it holds a period and what
// opens a comment in HTML, which the factory's own sentence must survive.
const titleOdd = "Stop the clock. Then <!-- hide --> it"

// titleFiling has the fake session file an item for an issue, as a real
// sf-item session does: T-1<n> for issue <n>, naming it, on a filing branch.
const titleFiling = `n=$(sed -n 's/.*GitHub issue #\([0-9][0-9]*\)\..*/\1/p' "$OUT/prompt-$n.md" | head -1)
if [ -n "$n" ]; then
  git fetch -q origin
  git worktree add -q --no-track -b "docs/T-1$n-file" "$OUT/wt" origin/main
  printf -- '---\nid: T-1%s\ntitle: filed for %s\nstatus: pending\nkind: feature\npriority: low\nissue: %s\nacceptance: ["AC-1 x"]\n---\n' "$n" "$n" "$n" > "$OUT/wt/docs/work-items/T-1$n.md"
  git -C "$OUT/wt" add -A
  git -C "$OUT/wt" -c user.name=t -c user.email=t@example.com -c commit.gpgsign=false commit -qm "docs(T-1$n): file work item"
  git worktree remove "$OUT/wt"
fi
`

// titleRepo has the items T-1 and T-2, T-3 done, and the decisions D-1 and
// D-2; no item names an issue.
func titleRepo(t *testing.T, adapter string) *discussFix {
	t.Helper()
	item := func(id, status string) string {
		return strings.Replace(discussItem(id, status, "medium", 0, `"AC-1 x"`), "issue: 0\n", "", 1)
	}
	f := discussSetup(t, adapter, map[string]string{
		"docs/work-items/T-1.md": item("T-1", "pending"),
		"docs/work-items/T-2.md": item("T-2", "pending"),
		"docs/work-items/T-3.md": strings.Replace(item("T-3", "done"), "title: the item T-3", `title: "`+titleOdd+`"`, 1),
		"docs/decisions/D-1.md":  discussDecision,
		"docs/decisions/D-2.md":  discussCited,
	})
	const last = `echo '{"session_id":""`
	f.fake(t, "claude", discussClaude, last, titleFiling+last)
	const list = `"pr list") echo '[]'; exit 0 ;;`
	f.fake(t, "gh", discussGH, list, list+"\n\"pr create\") echo https://forge.test/pull/1; exit 0 ;;")
	return f
}

// title gives issue n a title.
func (f *discussFix) title(t *testing.T, n int, title string) {
	t.Helper()
	plugWrite(t, filepath.Join(f.gh, "issues", strconv.Itoa(n), "title"), title+"\n")
}

// titled opens issue n with a title and a body.
func (f *discussFix) titled(t *testing.T, n int, assoc, title, body string) {
	t.Helper()
	f.issue(t, n, assoc, body)
	f.title(t, n, title)
}

// wantInbox runs one inbox pass, which must succeed and print want.
func (f *discussFix) wantInbox(t *testing.T, what string, want []string, args ...string) {
	t.Helper()
	out, all, err := f.factory(t, "", append([]string{"inbox"}, args...)...)
	if err != nil {
		t.Errorf("%s: inbox: %v\n%s", what, err, all)
	}
	wantList(t, what+": inbox printed", strings.Split(strings.TrimSpace(out), "\n"), want)
}

// owed are the rows that owe a reply, "<ID> #<issue>", sorted.
func (f *discussFix) owed(t *testing.T) []string {
	t.Helper()
	return nexts(f.rows(t), "sf-discuss")
}

// notes are what the factory posted on issue n beside its replies.
func (f *discussFix) notes(t *testing.T, n int) []string {
	t.Helper()
	var out []string
	for _, p := range f.posted(t) {
		if b, ok := strings.CutPrefix(p, fmt.Sprintf("#%d ", n)); ok && !strings.HasPrefix(b, "factory: ") {
			out = append(out, b)
		}
	}
	return out
}

// wantNotes checks that issue n was told, in order, that it is about each
// of ids, and nothing else.
func (f *discussFix) wantNotes(t *testing.T, what string, n int, ids ...string) {
	t.Helper()
	titles := map[string]string{"T-1": "the item T-1", "T-2": "the item T-2", "T-3": "Stop the clock. Then", "D-1": "Keep the ledger in pence"}
	got := f.notes(t, n)
	if len(got) != len(ids) {
		t.Errorf("%s: %d comments on #%d saying what it is about, want %d: %q", what, len(got), n, len(ids), got)
		return
	}
	for i, id := range ids {
		if want := "This issue is about " + id + ": " + titles[id]; !strings.Contains(got[i], want) {
			t.Errorf("%s: comment %d on #%d lacks %q:\n%s", what, i+1, n, want, got[i])
		}
		for other, title := range titles {
			if other != id && strings.Contains(got[i], title) {
				t.Errorf("%s: comment %d on #%d names %s too:\n%s", what, i+1, n, other, got[i])
			}
		}
	}
}

func (f *discussFix) discuss(t *testing.T, id string) {
	t.Helper()
	if _, all, err := f.factory(t, "", "step", id, "--step", "discuss"); err != nil {
		t.Fatalf("step %s --step discuss: %v\n%s", id, err, all)
	}
}

func TestAcceptanceT154TitleLinks(t *testing.T) {
	t.Parallel()

	t.Run("T-154 AC-1: an open issue by the owner, a member or a collaborator whose title starts with a known id and a colon is a discussion of that id, in any case, and the inbox files nothing and starts no session", func(t *testing.T) {
		t.Parallel()
		f := titleRepo(t, titleOn)
		f.titled(t, 21, "OWNER", "T-1: who parked it?", "I did not.")
		f.titled(t, 22, "MEMBER", "d-1: why pence?", "Pounds are simpler.")
		f.titled(t, 23, "COLLABORATOR", "T-3: it is back", "The clock runs again.")
		f.titled(t, 24, "OWNER", "T-2:", "Do we need it?")
		// The title comes before a marker in a comment (D-289 §3).
		f.titled(t, 25, "OWNER", "D-1:is it still so?", "Asking.")
		f.say(t, 25, "OWNER", "<!-- factory:covered T-2 -->")
		f.titled(t, 26, "OWNER", "T-1: closed since", "Never mind.")
		f.close(t, 26)
		owed := []string{"D-1 #22", "D-1 #25", "T-1 #21", "T-2 #24", "T-3 #23"}
		wantList(t, "the discussions", f.owed(t), owed)
		lines := []string{"#21 T-1 discussed", "#22 D-1 discussed", "#23 T-3 discussed", "#24 T-2 discussed", "#25 D-1 discussed"}
		f.wantInbox(t, "the first pass", lines)
		f.wantInbox(t, "the second pass", lines)
		wantList(t, "the sessions", f.sessions(t), nil)
		wantList(t, "the discussions after the inbox", f.owed(t), owed)
	})

	t.Run("T-154 AC-1: the inbox's label and authors, which say what is filed, do not hold a discussion back", func(t *testing.T) {
		t.Parallel()
		f := titleRepo(t, discussOn+"inbox: {label: factory, authors: [OWNER]}\n")
		f.titled(t, 21, "MEMBER", "T-1: who parked it?", "I did not.")
		wantList(t, "the discussions", f.owed(t), []string{"T-1 #21"})
		f.wantInbox(t, "the pass", []string{"#21 T-1 discussed"})
		wantList(t, "the sessions", f.sessions(t), nil)
	})

	t.Run("T-154 AC-1: factory run starts no filing session for such an issue and goes on to the items", func(t *testing.T) {
		t.Parallel()
		f := titleRepo(t, titleOn)
		f.titled(t, 21, "OWNER", "T-1: who parked it?", "")
		_, all, _ := f.factory(t, "", "run", "--max", "1")
		s := f.sessions(t)
		if len(s) != 1 || len(ofID(s, "T-1"))+len(ofID(s, "T-2")) != 1 {
			t.Errorf("sessions %q, want one, on an item\n%s", s, all)
		}
		f.wantNotes(t, "after the run", 21, "T-1")
	})
}

func TestAcceptanceT154Body(t *testing.T) {
	t.Parallel()

	t.Run("T-154 AC-2: the body of an issue linked by its title is owed one reply with no comment on it, and a later comment is owed its own", func(t *testing.T) {
		t.Parallel()
		f := titleRepo(t, titleOn)
		f.titled(t, 21, "OWNER", "T-1: who parked it?", "Was it the heron?")
		// A stranger's comment neither answers the body nor is owed.
		f.say(t, 21, "NONE", "It was the stork.")
		wantList(t, "the rows with a body alone", f.owed(t), []string{"T-1 #21"})
		f.reply(t, "T-1", 21, "factory: answer\n\nIt was not.")
		f.discuss(t, "T-1")
		wantList(t, "the sessions", f.sessions(t), []string{"sf-discuss T-1"})
		if p := f.prompt(t, 1); strings.Count(p, "Was it the heron?") != 1 || strings.Contains(p, "stork") {
			t.Errorf("the brief does not hold the body once, and no stranger's words:\n%s", p)
		}
		if got := f.posted(t); len(got) != 1 || !strings.HasPrefix(got[0], "#21 factory: answer\n\nIt was not.") || !strings.HasSuffix(got[0], "<!-- factory:reply T-1 to 0 -->") {
			t.Fatalf("posted %q, want the answer once on #21, to 0", got)
		}
		wantList(t, "the rows once the body is answered", f.owed(t), []string{})
		// Owed nothing, the step starts no session.
		_, _, _ = f.factory(t, "", "step", "T-1", "--step", "discuss")
		wantList(t, "the sessions after the step again", f.sessions(t), []string{"sf-discuss T-1"})

		f.say(t, 21, "MEMBER", "Then who, the plover?")
		wantList(t, "the rows after a comment", f.owed(t), []string{"T-1 #21"})
		f.reply(t, "T-1", 21, "factory: answer\n\nThe owner did.")
		f.discuss(t, "T-1")
		if got := f.posted(t); len(got) != 2 {
			t.Errorf("posted %q, want a second reply", got)
		}
		wantList(t, "the rows once the comment is answered", f.owed(t), []string{})

		// Answered under one id, it is not owed under the next.
		f.title(t, 21, "T-2: who parked it?")
		wantList(t, "the rows after a change of title", f.owed(t), []string{})
	})

	t.Run("T-154 AC-2: a body and a comment not answered yet are read by one reply", func(t *testing.T) {
		t.Parallel()
		f := titleRepo(t, titleOn)
		f.titled(t, 22, "OWNER", "D-1: why pence?", "Pounds, says the heron.")
		f.say(t, 22, "OWNER", "Or euros, says the plover.")
		wantList(t, "the rows", f.owed(t), []string{"D-1 #22"})
		f.reply(t, "D-1", 22, "factory: answer\n\nNo rounding.")
		f.discuss(t, "D-1")
		p := f.prompt(t, 1)
		for _, w := range []string{"says the heron", "says the plover"} {
			if !strings.Contains(p, w) {
				t.Errorf("the brief lacks %q:\n%s", w, p)
			}
		}
		wantList(t, "the rows after the reply", f.owed(t), []string{})
	})

	t.Run("T-154 AC-2: a question in reply to a body alone waits on the person, until they comment", func(t *testing.T) {
		t.Parallel()
		f := titleRepo(t, titleOn)
		f.titled(t, 21, "OWNER", "T-1: park it?", "I am not sure.")
		f.reply(t, "T-1", 21, "factory: question\n\nPark it or not?")
		f.discuss(t, "T-1")
		rows := f.rows(t)
		wantList(t, "the rows that owe a reply", nexts(rows, "sf-discuss"), []string{})
		if got := nexts(rows, "person"); !slices.Contains(got, "T-1 #21") {
			t.Errorf("the rows that wait on a person: %q, want T-1 #21 among them", got)
		}
		f.say(t, 21, "OWNER", "Park it.")
		wantList(t, "the rows after the answer", f.owed(t), []string{"T-1 #21"})
	})

	t.Run("T-154 AC-2: an issue with an empty or a blank body owes nothing until someone comments", func(t *testing.T) {
		t.Parallel()
		f := titleRepo(t, titleOn)
		f.titled(t, 21, "OWNER", "T-1: who parked it?", "")
		f.titled(t, 22, "OWNER", "T-2: who parked it?", " \r\n\t\n")
		wantList(t, "the rows with no body", f.owed(t), []string{})
		f.say(t, 21, "OWNER", "Was it the heron?")
		wantList(t, "the rows after a comment on #21", f.owed(t), []string{"T-1 #21"})
		f.say(t, 22, "OWNER", "And this one?")
		wantList(t, "the rows after a comment on each", f.owed(t), []string{"T-1 #21", "T-2 #22"})
	})
}

func TestAcceptanceT154SaysWhatItIsAbout(t *testing.T) {
	t.Parallel()

	t.Run("T-154 AC-3: the next pass comments once which item or decision the issue is about, by id and title, and once more after each change of title to another known id", func(t *testing.T) {
		t.Parallel()
		f := titleRepo(t, titleOn)
		// With no body, a row could come only from the factory's comments.
		f.titled(t, 21, "OWNER", "T-1: who parked it?", "")
		pass := func(what string, ids ...string) {
			t.Helper()
			for _, nth := range []string{"the next pass", "the pass after"} {
				f.wantInbox(t, what+", "+nth, []string{"#21 " + ids[len(ids)-1] + " discussed"})
				f.wantNotes(t, what+", "+nth, 21, ids...)
			}
			wantList(t, what+": the rows that owe a reply", f.owed(t), []string{})
		}
		pass("opened on T-1", "T-1")
		f.title(t, 21, "T-1: who really parked it?")
		pass("reworded, still T-1", "T-1")
		f.title(t, 21, "D-1: who decided it?")
		pass("changed to D-1", "T-1", "D-1")
		f.title(t, 21, "T-3: it is back")
		pass("changed to T-3", "T-1", "D-1", "T-3")
		f.title(t, 21, "T-1: who parked it?")
		pass("back to T-1", "T-1", "D-1", "T-3", "T-1")
		wantList(t, "the sessions", f.sessions(t), nil)
		// A person's comment is owed under the id the title has now.
		f.say(t, 21, "OWNER", "Was it the heron?")
		wantList(t, "the rows after a comment", f.owed(t), []string{"T-1 #21"})
		f.title(t, 21, "T-2: who parked it?")
		wantList(t, "the rows after one more change", f.owed(t), []string{"T-2 #21"})
	})

	t.Run("T-154 AC-3: the comment brings back no reply on an answered body, and one that quotes it with words of its own is a person's", func(t *testing.T) {
		t.Parallel()
		f := titleRepo(t, titleOn)
		f.titled(t, 21, "OWNER", "T-1: who parked it?", "Was it the heron?")
		f.reply(t, "T-1", 21, "factory: answer\n\nIt was not.")
		f.discuss(t, "T-1")
		f.wantInbox(t, "the pass", []string{"#21 T-1 discussed"})
		f.wantNotes(t, "the pass", 21, "T-1")
		wantList(t, "the rows after the pass", f.owed(t), []string{})
		notes := f.notes(t, 21)
		if len(notes) == 0 {
			t.Fatal("no comment to quote")
		}
		f.say(t, 21, "OWNER", notes[0]+"\n\nNo, I meant the other one.")
		wantList(t, "the rows after a person quoted it", f.owed(t), []string{"T-1 #21"})
	})

	t.Run("T-154 AC-3: a comment the forge refused is posted by the next pass, once", func(t *testing.T) {
		t.Parallel()
		f := titleRepo(t, titleOn)
		f.failPosts(t)
		f.titled(t, 21, "OWNER", "T-1: who parked it?", "")
		out, all, _ := f.factory(t, "", "inbox")
		if !strings.HasPrefix(out, "#21 T-1 stuck: ") {
			t.Errorf("inbox printed %q, want #21 T-1 stuck and why\n%s", out, all)
		}
		f.wantNotes(t, "the refused pass", 21)
		if err := os.Remove(filepath.Join(f.gh, "post.fail")); err != nil {
			t.Fatal(err)
		}
		f.wantInbox(t, "the next pass", []string{"#21 T-1 discussed"})
		f.wantInbox(t, "the pass after", []string{"#21 T-1 discussed"})
		f.wantNotes(t, "the passes after", 21, "T-1")
		wantList(t, "the sessions", f.sessions(t), nil)
	})
}

func TestAcceptanceT154StillFiled(t *testing.T) {
	t.Parallel()

	t.Run("T-154 AC-4: with an issue linked by its title beside them, one whose title names an unknown id, or has the id not first or with no colon, is filed as a new item, and a stranger's is linked to nothing", func(t *testing.T) {
		t.Parallel()
		f := titleRepo(t, titleOn)
		f.titled(t, 40, "OWNER", "T-1: who parked it?", "Was it the heron?")
		f.titled(t, 41, "OWNER", "T-99: who parked it?", "a request")
		f.titled(t, 42, "OWNER", "D-99: why pence?", "a request")
		f.titled(t, 43, "MEMBER", "Exports fail since T-1: badly", "a request")
		f.titled(t, 44, "OWNER", "T-2 who parked it?", "a request")
		f.titled(t, 45, "NONE", "T-2: who parked it?", "a stranger's words")
		f.titled(t, 46, "CONTRIBUTOR", "D-1: why pence?", "a stranger's words")
		f.say(t, 46, "OWNER", "Good question.")
		wantList(t, "the discussions", f.owed(t), []string{"T-1 #40"})
		// Four may be filed: the discussion does not count as one.
		out, all, err := f.factory(t, "", "inbox", "--max", "4")
		if err != nil {
			t.Errorf("inbox: %v\n%s", err, all)
		}
		lines := strings.Split(strings.TrimSpace(out), "\n")
		want := []string{"#40 T-1 discussed", "#41 T-141 filed", "#42 T-142 filed", "#43 T-143 filed", "#44 T-144 filed", "#45 skipped: ", "#46 skipped: "}
		if !slices.EqualFunc(lines, want, strings.HasPrefix) {
			t.Errorf("inbox printed %q, want lines that start %q\n%s", lines, want, all)
		}
		if n := len(f.sessions(t)); n != 4 {
			t.Errorf("%d sessions, want one for each of the four requests: %q", n, f.sessions(t))
		}
		f.wantNotes(t, "the linked one", 40, "T-1")
		if got := f.posted(t); len(got) != 1 {
			t.Errorf("posted %q, want the one comment on #40", got)
		}
		wantList(t, "the discussions after the inbox", f.owed(t), []string{"T-1 #40"})
	})

	for name, off := range map[string]string{"absent": "", "false": "discussions: false\n"} {
		t.Run("T-154 AC-4: an issue that is a discussion while discussions are on is filed as a new item once they are off, the key "+name, func(t *testing.T) {
			t.Parallel()
			f := titleRepo(t, titleOn)
			f.titled(t, 51, "OWNER", "T-1: who parked it?", "Was it the heron?")
			f.wantInbox(t, "with discussions on", []string{"#51 T-1 discussed"})
			wantList(t, "the sessions with discussions on", f.sessions(t), nil)
			f.base(t, map[string]string{".claude/factory.yml": discussOff + "inbox: {}\n" + off})
			f.wantInbox(t, "with discussions off", []string{"#51 T-151 filed"})
			if n := len(f.sessions(t)); n != 1 {
				t.Errorf("%d sessions, want the filing", n)
			}
			wantList(t, "the discussions", f.owed(t), []string{})
		})
	}

	t.Run("T-154 AC-4: an issue whose title stops naming a known id is filed as a new item, though the factory said what it was about", func(t *testing.T) {
		t.Parallel()
		f := titleRepo(t, titleOn)
		f.titled(t, 61, "OWNER", "T-1: who parked it?", "Was it the heron?")
		f.titled(t, 62, "OWNER", "T-2: who parked it?", "Was it the plover?")
		f.wantInbox(t, "linked", []string{"#61 T-1 discussed", "#62 T-2 discussed"})
		f.title(t, 61, "Say who parked an item")
		f.title(t, 62, "T-99: who parked it?")
		f.wantInbox(t, "no longer linked", []string{"#61 T-161 filed", "#62 T-162 filed"})
	})
}

func TestAcceptanceT154OtherLinksStay(t *testing.T) {
	t.Parallel()

	t.Run("T-154 AC-5: beside an issue linked by its title, one an item's issue: names or whose body has a marker keeps its id whatever its title says, owes nothing for its body and gets no comment", func(t *testing.T) {
		t.Parallel()
		f := titleRepo(t, titleOn)
		f.base(t, map[string]string{"docs/work-items/T-1.md": discussItem("T-1", "pending", "medium", 31, `"AC-1 x"`)})
		// As the dashboard opens one for a card (Relay).
		card := func(id string) string {
			return "The discussion of " + id + ", opened for a comment on its card.\n\n<!-- factory:covered " + id + " -->"
		}
		f.titled(t, 31, "OWNER", "T-2: a request", "Make it so.")
		f.titled(t, 32, "OWNER", "D-1: Keep the ledger in pence", card("D-1"))
		f.titled(t, 33, "OWNER", "D-1: not what its body says", card("T-2"))
		f.titled(t, 34, "OWNER", "D-1: why pence?", "Pounds are simpler.")
		wantList(t, "the rows for the bodies", f.owed(t), []string{"D-1 #34"})
		for _, nth := range []string{"the first pass", "the second pass"} {
			f.wantInbox(t, nth, []string{"#31 T-1 named", "#32 D-1 covered", "#33 T-2 covered", "#34 D-1 discussed"})
			f.wantNotes(t, nth, 34, "D-1")
			if got := f.posted(t); len(got) != 1 {
				t.Errorf("%s: posted %q, want the one comment on #34", nth, got)
			}
		}
		wantList(t, "the sessions", f.sessions(t), nil)
		wantList(t, "the rows after the inbox", f.owed(t), []string{"D-1 #34"})
		// A comment is owed under the id each has kept.
		for n := 31; n <= 33; n++ {
			f.sayAt(t, n, "OWNER", "From the board:\n\nwhy?", time.Now())
		}
		wantList(t, "the rows after a comment on each", f.owed(t), []string{"D-1 #32", "D-1 #34", "T-1 #31", "T-2 #33"})
		f.reply(t, "T-2", 33, "factory: answer\n\nBecause.")
		f.discuss(t, "T-2")
		wantList(t, "the rows after a reply on #33", f.owed(t), []string{"D-1 #32", "D-1 #34", "T-1 #31"})
	})
}
