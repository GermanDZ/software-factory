package sessiontest

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

// applyForge is what T-150 adds to discussGH: pull requests, kept in
// $GH_DIR/prs/<n> (head, base, title, body as JSON strings, state, and oid
// once merged) over the bare origin $ORIGIN, whose branches give each
// one's head and files. pr merge really merges there, and refuses another
// head than the one named. $GH_DIR/checks is every pull request's
// statusCheckRollup, none when missing. The factory/gate status of every
// commit is success, so only the factory itself can hold a merge back.
const applyForge = `
og() { git --git-dir="$ORIGIN" -c user.name=forge -c user.email=forge@example.com "$@"; }
jstr() { printf '"'; sed 's/\\/\\\\/g; s/"/\\"/g' | awk 'NR>1{printf "\\n"}{gsub(/\t/,"\\t"); printf "%s", $0}'; printf '"\n'; }
prhead() { if [ -f "$1/oid" ]; then cat "$1/oid"; else og rev-parse "refs/heads/$(cat "$1/head")"; fi; }
prjson() { # prjson <dir>
  oid=$(prhead "$1"); base=$(cat "$1/base"); fs=; m=CONFLICTING
  for x in $(og diff --name-only "$base...$oid"); do fs="$fs${fs:+,}{\"path\":\"$x\"}"; done
  og merge-tree --write-tree "$base" "$oid" >/dev/null 2>&1 && m=MERGEABLE
  ck='[]'; [ -f "$GH_DIR/checks" ] && ck=$(cat "$GH_DIR/checks")
  printf '{"number":%s,"url":"https://forge.test/pr/%s","state":"%s","isDraft":false,"headRefName":"%s","baseRefName":"%s","headRefOid":"%s","mergeable":"%s","title":%s,"body":' "${1##*/}" "${1##*/}" "$(cat "$1/state")" "$(cat "$1/head")" "$base" "$oid" "$m" "$(cat "$1/title")"
  tr -d '\n' < "$1/body"
  printf ',"files":[%s],"statusCheckRollup":%s}' "$fs" "$ck"
}
prfind() { # prfind <number or branch>: its directory
  [ -d "$GH_DIR/prs/$1" ] && { echo "$GH_DIR/prs/$1"; return; }
  hit=
  for d in "$GH_DIR"/prs/*/; do [ -d "$d" ] && [ "$(cat "$d/head")" = "$1" ] && hit=${d%/}; done
  [ -n "$hit" ] || { echo "no pull requests found for $1" >&2; exit 1; }
  echo "$hit"
}
if [ "$1" = pr ]; then
  verb=$2; which=$3; head= base= title= text= state=open match= prev=
  for a in "$@"; do
    case "$prev" in
    --head) head=$a ;; --base) base=$a ;; --title) title=$a ;; --state) state=$a ;;
    --body-file) text=$(cat "$a") ;; --body) text=$a ;; --match-head-commit) match=$a ;;
    esac
    prev=$a
  done
  case "$verb" in
  list)
    printf '['; s=
    for d in "$GH_DIR"/prs/*/; do
      [ -d "$d" ] || continue
      d=${d%/}
      [ -z "$head" ] || [ "$(cat "$d/head")" = "$head" ] || continue
      st=$(cat "$d/state")
      case "$state" in all) ;; open) [ "$st" = OPEN ] || continue ;; closed) [ "$st" != OPEN ] || continue ;; merged) [ "$st" = MERGED ] || continue ;; esac
      printf '%s' "$s"; prjson "$d"; s=,
    done
    echo ']'; exit 0 ;;
  create)
    og rev-parse --verify --quiet "refs/heads/$head" >/dev/null || { echo "no such head $head" >&2; exit 1; }
    n=100
    for d in "$GH_DIR"/prs/*/; do
      [ -d "$d" ] || continue
      n=$((n + 1))
      [ "$(cat "$d/head")" = "$head" ] && [ "$(cat "$d/state")" = OPEN ] && { echo "a pull request for $head already exists" >&2; exit 1; }
    done
    d="$GH_DIR/prs/$n"; mkdir -p "$d"
    echo "$head" > "$d/head"; echo "$base" > "$d/base"; echo OPEN > "$d/state"
    printf '%s\n' "$title" | jstr > "$d/title"; printf '%s\n' "$text" | jstr > "$d/body"
    echo "https://forge.test/pr/$n"; exit 0 ;;
  view) d=$(prfind "$which") || exit 1; prjson "$d"; echo; exit 0 ;;
  edit) d=$(prfind "$which") || exit 1; [ -n "$text" ] && printf '%s\n' "$text" | jstr > "$d/body"; exit 0 ;;
  ready) exit 0 ;;
  merge)
    d=$(prfind "$which") || exit 1
    oid=$(prhead "$d"); b=$(cat "$d/base")
    [ "$(cat "$d/state")" = OPEN ] || { echo "not open" >&2; exit 1; }
    [ -z "$match" ] || [ "$match" = "$oid" ] || { echo "head commit does not match" >&2; exit 1; }
    tree=$(og merge-tree --write-tree "$b" "$oid") || { echo "not mergeable" >&2; exit 1; }
    c=$(og commit-tree "$tree" -p "refs/heads/$b" -p "$oid" -m "Merge pull request #${d##*/}") || exit 1
    og update-ref "refs/heads/$b" "$c" || exit 1
    echo "$oid" > "$d/oid"; echo MERGED > "$d/state"; exit 0 ;;
  esac
  echo "fake gh: unexpected $*" >&2; exit 1
fi
case "$1 $*" in
"api "*/commits/*/status*) echo '{"state":"success","statuses":[{"context":"factory/gate","state":"success"}]}'; exit 0 ;;
esac
`

// applyEdits is what T-150 adds to discussClaude's sf-discuss session: the
// files of $OUT/tree/<id> copied over its worktree and the script
// $OUT/edits/<id> run there, before the reply file is written.
const applyEdits = `  if [ -d "$OUT/tree/$id" ]; then cp -RP "$OUT/tree/$id/." .; fi
  if [ -f "$OUT/edits/$id" ]; then . "$OUT/edits/$id"; fi
  mkdir -p "docs/work-items/$id"
`

const applyOn = "forge: github\nmerge: self\ndecisions: docs/decisions\ntest_globs: [\"*_test.go\"]\nsession: {retries: 1}\ndiscussions: true\n"

// theOwner is the login of every OWNER comment on applyFix's forge.
const theOwner = "olive-owner"

type applyFix struct {
	*discussFix
	origin string
}

func applySetup(t *testing.T, adapter string, files map[string]string) *applyFix {
	t.Helper()
	all := map[string]string{"main.go": "package main\n"}
	for p, b := range files {
		all[p] = b
	}
	f := &applyFix{discussFix: discussSetup(t, adapter, all)}
	f.origin = filepath.Join(filepath.Dir(f.repo), "o.git")
	swap := func(s, old, new string) string {
		if !strings.Contains(s, old) {
			t.Fatalf("the fake lacks %q", old)
		}
		return strings.ReplaceAll(s, old, new)
	}
	gh := swap(discussGH, "case \"$1 $2\" in\n\"pr list\") echo '[]'; exit 0 ;;\n", applyForge+"case \"$1 $2\" in\n")
	gh = swap(gh, `get "$c/assoc"; as=$v;`, `get "$c/assoc"; as=$v; who=someone; [ "$as" = OWNER ] && who=`+theOwner+`;`)
	gh = swap(gh, `"author":{"login":"someone"},"authorAssociation":"%s","body":%s,"createdAt"`, `"author":{"login":"'"$who"'"},"authorAssociation":"%s","body":%s,"createdAt"`)
	gh = swap(gh, `"user":{"login":"someone"},"author_association":"%s","body":%s,"created_at"`, `"user":{"login":"'"$who"'"},"author_association":"%s","body":%s,"created_at"`)
	claude := swap(discussClaude, "  mkdir -p \"docs/work-items/$id\"\n", applyEdits)
	claude = swap(claude, `"body":%s}\n' "$issue" "$read" "$(cat "$r/body")"`, `"body":%s%s}\n' "$issue" "$read" "$(cat "$r/body")" "$(cat "$r/decision" 2>/dev/null)"`)
	dir := t.TempDir()
	for name, body := range map[string]string{"gh": gh, "claude": claude} {
		if err := testbin.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for i, kv := range f.env {
		if p, ok := strings.CutPrefix(kv, "PATH="); ok {
			f.env[i] = "PATH=" + dir + string(os.PathListSeparator) + p
		}
	}
	f.env = append(f.env, "ORIGIN="+f.origin)
	return f
}

// applies has id's next discussion sessions edit files and then reply
// factory: applied on issue; script, when not empty, runs after the edits,
// and decision, when not empty, is the reply's decision.
func (f *applyFix) applies(t *testing.T, id string, issue int, files map[string]string, script, decision string) {
	t.Helper()
	for p, b := range files {
		plugWrite(t, filepath.Join(f.out, "tree", id, p), b)
	}
	if script != "" {
		plugWrite(t, filepath.Join(f.out, "edits", id), script)
	}
	f.reply(t, id, issue, applied)
	if decision != "" {
		plugWrite(t, filepath.Join(f.out, "reply", id, "decision"), `,"decision":`+strings.TrimSpace(jsonLine(t, decision)))
	}
}

const applied = "factory: applied\n\nReceipts now go on paper."

// git runs git on the bare origin and returns its output.
func (f *applyFix) git(t *testing.T, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"--git-dir", f.origin}, args...)...).Output()
	if err != nil {
		t.Fatalf("git %v on the origin: %v", args, err)
	}
	return string(out)
}

// refs are the origin's refs with their commits.
func (f *applyFix) refs(t *testing.T) string {
	t.Helper()
	return f.git(t, "for-each-ref", "--format=%(refname) %(objectname)")
}

func (f *applyFix) tip(t *testing.T, branch string) string {
	t.Helper()
	return strings.TrimSpace(f.git(t, "rev-parse", "refs/heads/"+branch))
}

// changed is what ref changed since old, "<status> <path>", sorted.
func (f *applyFix) changed(t *testing.T, old, ref string) []string {
	t.Helper()
	out := strings.TrimSpace(f.git(t, "diff", "--no-renames", "--name-status", old, ref))
	if out == "" {
		return nil
	}
	l := strings.Split(strings.ReplaceAll(out, "\t", " "), "\n")
	slices.Sort(l)
	return l
}

func sameLines(a, b string) bool {
	x, y := strings.Fields(a), strings.Fields(b)
	slices.Sort(x)
	slices.Sort(y)
	return slices.Equal(x, y)
}

type forgePR struct{ n, head, base, state, url string }

// prs are the forge's pull requests.
func (f *applyFix) prs(t *testing.T) []forgePR {
	t.Helper()
	dirs, err := filepath.Glob(filepath.Join(f.gh, "prs/*"))
	if err != nil {
		t.Fatal(err)
	}
	var out []forgePR
	for _, d := range dirs {
		read := func(name string) string {
			b, err := os.ReadFile(filepath.Join(d, name))
			if err != nil {
				t.Fatal(err)
			}
			return strings.TrimSpace(string(b))
		}
		n := filepath.Base(d)
		out = append(out, forgePR{n, read("head"), read("base"), read("state"), "https://forge.test/pr/" + n})
	}
	return out
}

// onePR is the forge's one pull request.
func (f *applyFix) onePR(t *testing.T, all string) forgePR {
	t.Helper()
	l := f.prs(t)
	if len(l) != 1 {
		t.Fatalf("pull requests %v, want one\n%s", l, all)
	}
	return l[0]
}

// branch pushes files as one commit on branch, made from the base when it
// is new, and returns the commit.
func (f *applyFix) branch(t *testing.T, branch string, files map[string]string) string {
	t.Helper()
	if exec.Command("git", "-C", f.repo, "rev-parse", "--verify", "--quiet", "refs/heads/"+branch).Run() == nil {
		plugGit(t, f.repo, "switch", "-q", branch)
	} else {
		plugGit(t, f.repo, "switch", "-q", "-c", branch)
	}
	for p, b := range files {
		if b == "" {
			plugGit(t, f.repo, "rm", "-q", "--ignore-unmatch", p)
			continue
		}
		plugWrite(t, filepath.Join(f.repo, p), b)
	}
	plugGit(t, f.repo, "add", "-A")
	plugGit(t, f.repo, "commit", "-qm", "work on "+branch)
	plugGit(t, f.repo, "push", "-q", "-u", "origin", branch)
	plugGit(t, f.repo, "switch", "-q", "main")
	return f.tip(t, branch)
}

// open opens a pull request for branch, numbered 100.
func (f *applyFix) open(t *testing.T, branch, body string) {
	t.Helper()
	d := filepath.Join(f.gh, "prs/100")
	for name, b := range map[string]string{"head": branch + "\n", "base": "main\n", "state": "OPEN\n", "title": jsonLine(t, "T-1"), "body": jsonLine(t, body)} {
		plugWrite(t, filepath.Join(d, name), b)
	}
}

func (f *applyFix) checks(t *testing.T, status, conclusion string) {
	t.Helper()
	plugWrite(t, filepath.Join(f.gh, "checks"), fmt.Sprintf(`[{"status":%q,"conclusion":%q}]`, status, conclusion))
}

// own is id's own row, "<state> <next>"; "" when it has none.
func (f *applyFix) own(t *testing.T, id string) string {
	t.Helper()
	for _, r := range f.rows(t) {
		if s, _ := r["state"].(string); r["id"] == id && s != "reply-owed" && s != "asked" {
			next, _ := r["next"].(string)
			return strings.TrimSpace(s + " " + next)
		}
	}
	return ""
}

func (f *applyFix) wantOwn(t *testing.T, what, id, want string) {
	t.Helper()
	if got := f.own(t, id); got != want {
		t.Fatalf("%s: %s reads %q, want %q", what, id, got, want)
	}
}

// discuss runs id's reply by hand.
func (f *applyFix) discuss(t *testing.T, id string) (string, error) {
	t.Helper()
	_, all, err := f.factory(t, "", "step", id, "--step", "discuss")
	return all, err
}

// wantApplied is the one comment posted: the session's words, on issue,
// with the link.
func (f *applyFix) wantApplied(t *testing.T, issue int, link, all string) {
	t.Helper()
	got := f.posted(t)
	if len(got) != 1 || !strings.HasPrefix(got[0], fmt.Sprintf("#%d %s", issue, applied)) || !strings.Contains(got[0], link) {
		t.Errorf("posted %q, want once on #%d the applied reply with %s\n%s", got, issue, link, all)
	}
}

// wantUntouched says the origin holds what it did and no pull request came.
func (f *applyFix) wantUntouched(t *testing.T, before, all string) {
	t.Helper()
	if now := f.refs(t); now != before {
		t.Errorf("the origin's refs changed from\n%sto\n%s\n%s", before, now, all)
	}
	if l := f.prs(t); len(l) != 0 {
		t.Errorf("pull requests %v, want none\n%s", l, all)
	}
}

const itemPath = "docs/work-items/T-1.md"

func paperItem(status string) string {
	return discussItem("T-1", status, "high", 11, `"AC-1 the till mails a receipt"`)
}

// onPaper is an item file with the agreed change to its criterion.
func onPaper(file string) string {
	return strings.Replace(file, "AC-1 the till mails a receipt", "AC-1 the till prints a kestrel receipt", 1)
}

func noIssue(file string) string {
	return regexp.MustCompile(`issue: \d+\n`).ReplaceAllString(file, "")
}

// agreed is a repository with T-1, whose issue 11 ends on the owner's
// agreement to a proposal, and T-2, pending with no issue.
func agreed(t *testing.T, adapter, status string, files map[string]string) *applyFix {
	t.Helper()
	all := map[string]string{itemPath: paperItem(status), "docs/work-items/T-2.md": noIssue(discussItem("T-2", "pending", "low", 0, `"AC-1 x"`))}
	for p, b := range files {
		all[p] = b
	}
	f := applySetup(t, adapter, all)
	f.issue(t, 11, "OWNER", "receipts")
	f.say(t, 11, "OWNER", "Customers want them on paper.")
	f.say(t, 11, "OWNER", "factory: proposal\n\nAC-1 becomes: the till prints a kestrel receipt.")
	f.say(t, 11, "OWNER", "Yes, go ahead.")
	return f
}

func TestAcceptanceT150Unclaimed(t *testing.T) {
	t.Parallel()
	const noJudge = applyOn + "judges: []\n"

	for _, agreement := range []bool{true, false} {
		name := "a discussion that ends in agreement"
		if !agreement {
			name = "a clear instruction with nothing left to ask"
		}
		t.Run("T-150 AC-1: on an item no branch claims, "+name+" leaves one pull request that edits that item and one factory: applied comment linking it, and running again adds neither", func(t *testing.T) {
			t.Parallel()
			f := agreed(t, noJudge, "pending", nil)
			if !agreement {
				f.close(t, 11)
				f.issue(t, 12, "OWNER", "receipts")
				f.say(t, 12, "OWNER", "<!-- factory:covered T-1 -->\nMake AC-1: the till prints a kestrel receipt.")
			}
			issue := 11
			if !agreement {
				issue = 12
			}
			want := onPaper(paperItem("pending"))
			f.applies(t, "T-1", issue, map[string]string{itemPath: want}, "", "")
			before, main := f.refs(t), f.tip(t, "main")
			all, err := f.discuss(t, "T-1")
			if err != nil {
				t.Errorf("the step: %v\n%s", err, all)
			}
			wantList(t, "the sessions", f.sessions(t), []string{"sf-discuss T-1"})
			pr := f.onePR(t, all)
			if pr.state != "OPEN" || pr.base != "main" {
				t.Errorf("the pull request is %+v, want it open against main", pr)
			}
			wantList(t, "what the pull request changes", f.changed(t, main, pr.head), []string{"M " + itemPath})
			if got := f.git(t, "show", pr.head+":"+itemPath); got != want {
				t.Errorf("the item on the pull request:\n%s\nwant:\n%s", got, want)
			}
			f.wantApplied(t, issue, pr.url, all)
			f.wantOwn(t, "with the pull request open", "T-1", "ready sf-plan") // its branch claims nothing
			if rows := f.rows(t); len(nexts(rows, "sf-discuss"))+len(nexts(rows, "person")) != 0 {
				t.Errorf("the discussion is still open: %v", rows)
			}
			after := f.refs(t)
			if want := before + "refs/heads/" + pr.head + " " + f.tip(t, pr.head) + "\n"; !sameLines(after, want) {
				t.Errorf("the origin's refs:\n%s\nwant the pull request's branch and no other change to:\n%s", after, before)
			}
			_, _ = f.discuss(t, "T-1")
			_, _, _ = f.factory(t, "", "discuss", "T-1")
			if f.refs(t) != after || len(f.prs(t)) != 1 || len(f.posted(t)) != 1 {
				t.Errorf("again: refs\n%s\npull requests %v, comments %q; want nothing more", f.refs(t), f.prs(t), f.posted(t))
			}
		})
	}

	t.Run("T-150 AC-1: under merge: self factory run merges the pull request once its checks are green, not while one is red or running, and starts the item's own step only after, on the agreed text", func(t *testing.T) {
		t.Parallel()
		f := agreed(t, noJudge, "pending", nil)
		want := onPaper(paperItem("pending"))
		f.applies(t, "T-1", 11, map[string]string{itemPath: want}, "", "")
		main := f.tip(t, "main")
		unmerged := func(what, all string) {
			t.Helper()
			if pr := f.onePR(t, all); pr.state != "OPEN" || f.tip(t, "main") != main {
				t.Fatalf("%s: the pull request is %+v, want it open and main where it was\n%s", what, pr, all)
			}
			wantList(t, what+": T-1's sessions", ofID(f.sessions(t), "T-1"), []string{"sf-discuss T-1"})
		}
		f.checks(t, "COMPLETED", "FAILURE")
		_, all, _ := f.factory(t, "", "run", "--max", "3")
		unmerged("with a red check", all)
		f.checks(t, "IN_PROGRESS", "")
		_, all, _ = f.factory(t, "", "merge", "T-1")
		unmerged("with a running check", all)
		f.checks(t, "COMPLETED", "SUCCESS")
		_, all, _ = f.factory(t, "", "run", "--max", "3")
		if pr := f.onePR(t, all); pr.state != "MERGED" {
			t.Fatalf("with green checks the pull request is %+v, want it merged\n%s", pr, all)
		}
		if got := f.git(t, "show", "main:"+itemPath); got != want {
			t.Errorf("the item on main:\n%s\nwant:\n%s", got, want)
		}
		s := f.sessions(t)
		wantList(t, "T-1's sessions after the merge", ofID(s, "T-1"), []string{"sf-discuss T-1", "sf-plan T-1"})
		if i := slices.Index(s, "sf-plan T-1"); i >= 0 && !strings.Contains(f.prompt(t, i+1), "kestrel receipt") {
			t.Errorf("the plan's brief lacks the agreed criterion:\n%s", f.prompt(t, i+1))
		}
	})

	t.Run("T-150 AC-1: under merge: owner the pull request stays open for the owner, whatever its checks", func(t *testing.T) {
		t.Parallel()
		f := agreed(t, strings.Replace(noJudge, "merge: self", "merge: owner", 1), "pending", nil)
		f.applies(t, "T-1", 11, map[string]string{itemPath: onPaper(paperItem("pending"))}, "", "")
		f.checks(t, "COMPLETED", "SUCCESS")
		main := f.tip(t, "main")
		_, all, _ := f.factory(t, "", "run", "--max", "3")
		_, more, _ := f.factory(t, "", "merge", "T-1")
		pr := f.onePR(t, all)
		if pr.state != "OPEN" || f.tip(t, "main") != main {
			t.Errorf("the pull request is %+v, want it open and main where it was\n%s%s", pr, all, more)
		}
		f.wantApplied(t, 11, pr.url, all)
	})

	t.Run("T-150 AC-1: a session that also writes a verdict or another item applies nothing: the pull request edits that item only", func(t *testing.T) {
		t.Parallel()
		for _, extra := range []string{"docs/work-items/T-1/judgments/tests.md", "docs/work-items/T-2.md", "docs/decisions/D-9.md"} {
			f := agreed(t, noJudge, "pending", nil)
			f.applies(t, "T-1", 11, map[string]string{itemPath: onPaper(paperItem("pending"))}, "", "")
			plugWrite(t, filepath.Join(f.out, "tree/T-1", extra), "---\njudge: tests\nverdict: pass\n---\n")
			before := f.refs(t)
			all, _ := f.discuss(t, "T-1")
			f.wantUntouched(t, before, all)
			for _, p := range f.posted(t) {
				if strings.HasPrefix(p, "#11 factory: applied") {
					t.Errorf("with %s written too, posted %q", extra, p)
				}
			}
			// The same change without the extra file is applied.
			if err := os.Remove(filepath.Join(f.out, "tree/T-1", extra)); err != nil {
				t.Fatal(err)
			}
			f.say(t, 11, "OWNER", "Go ahead.")
			all, _ = f.discuss(t, "T-1")
			f.onePR(t, all)
		}
	})
}

// inFlight is agreed with T-1 claimed by feat/T-1-x, which holds files.
func inFlight(t *testing.T, adapter string, base, files map[string]string) *applyFix {
	t.Helper()
	f := agreed(t, adapter, "pending", base)
	all := map[string]string{itemPath: paperItem("in-progress")}
	for p, b := range files {
		all[p] = b
	}
	f.branch(t, "feat/T-1-x", all)
	return f
}

const planPath = "docs/work-items/T-1/plan.md"
const onePlan = "# T-1 plan\n\nMail it in the merlin stage.\n"

// built is an item in flight whose work names its criterion in a test and
// holds a passing tests verdict; with a pull request open that names the
// head when open is true, the item then done on its branch, as a ship
// leaves it.
func built(t *testing.T, open bool) *applyFix {
	t.Helper()
	status, want := "in-progress", "verified sf-ship"
	if open {
		status, want = "done", "shipped sf-ship"
	}
	f := inFlight(t, applyOn+"judges: [tests]\n", nil, map[string]string{
		itemPath: paperItem(status), planPath: onePlan, "main.go": "package main\n\n// mails\n",
		"main_test.go": "package main\n\n// T-1 AC-1: the till mails a receipt\n",
	})
	sha := f.tip(t, "feat/T-1-x")
	f.branch(t, "feat/T-1-x", map[string]string{"docs/work-items/T-1/judgments/tests.md": "---\njudge: tests\nverdict: pass\nsha: " + sha + "\n---\n\nIt holds.\n"})
	if open {
		f.open(t, "feat/T-1-x", "## Tests judge\n\nThe tests judge at "+sha[:7]+": pass. It covers the pushed head (its code at "+sha[:7]+").\n")
	}
	f.wantOwn(t, "before the change", "T-1", want)
	return f
}

// pushedEdit checks that the agreed edit is one commit on top of old, the
// tip feat/T-1-x had, that nothing else of the origin moved, and that the
// one comment links it.
func (f *applyFix) pushedEdit(t *testing.T, old, main, all string) {
	t.Helper()
	tip := f.tip(t, "feat/T-1-x")
	if tip == old {
		t.Fatalf("feat/T-1-x has no new commit\n%s", all)
	}
	if parent := strings.TrimSpace(f.git(t, "rev-parse", tip+"^")); parent != old {
		t.Errorf("the branch's tip is not one commit on the old one: its parent is %s, want %s", parent, old)
	}
	if !slices.Contains(f.changed(t, old, tip), "M "+itemPath) {
		t.Errorf("the commit changes %q, want the item", f.changed(t, old, tip))
	}
	for _, c := range f.changed(t, old, tip) {
		if !strings.HasPrefix(c[2:], "docs/work-items/T-1") && !strings.HasPrefix(c[2:], "docs/decisions/") {
			t.Errorf("the commit changes %s", c)
		}
	}
	if f.tip(t, "main") != main {
		t.Error("main moved")
	}
	if heads := f.git(t, "for-each-ref", "--format=%(refname:short)", "refs/heads"); heads != "feat/T-1-x\nmain\n" {
		t.Errorf("the origin's branches are\n%s\nwant feat/T-1-x and main", heads)
	}
	f.wantApplied(t, 11, tip, all)
}

func TestAcceptanceT150Claimed(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		name, judges string
		base, branch map[string]string
		next         string
	}{
		{"its plan on its branch", "[]", nil, map[string]string{planPath: onePlan}, "sf-plan"},
		{"its plan on the base only", "[]", map[string]string{planPath: onePlan}, nil, "sf-plan"},
		{"a plan on both", "[]", map[string]string{planPath: onePlan}, map[string]string{planPath: onePlan + "\nMore.\n"}, "sf-plan"},
		// Where a spec judge runs the changed item is judged first, then
		// planned (the plan's call 5).
		{"its plan on its branch, under a spec judge", "[spec]", nil, map[string]string{planPath: onePlan}, "sf-judge-spec"},
	} {
		t.Run("T-150 AC-2: on a claimed item with "+c.name+" and no work, the agreed edit is a commit on its pushed branch, and it reads next "+c.next, func(t *testing.T) {
			t.Parallel()
			f := inFlight(t, applyOn+"judges: "+c.judges+"\n", c.base, c.branch)
			f.wantOwn(t, "before the change", "T-1", "planned sf-build")
			want := onPaper(paperItem("in-progress"))
			f.applies(t, "T-1", 11, map[string]string{itemPath: want}, "", "")
			old, main := f.tip(t, "feat/T-1-x"), f.tip(t, "main")
			all, err := f.discuss(t, "T-1")
			if err != nil {
				t.Errorf("the step: %v\n%s", err, all)
			}
			f.pushedEdit(t, old, main, all)
			if got := f.git(t, "show", "feat/T-1-x:"+itemPath); got != want {
				t.Errorf("the item on its branch:\n%s\nwant:\n%s", got, want)
			}
			if l := f.prs(t); len(l) != 0 {
				t.Errorf("pull requests %v, want none", l)
			}
			f.wantOwn(t, "after the change", "T-1", "claimed "+c.next)
			local, err := exec.Command("git", "-C", f.repo, "rev-parse", "refs/heads/feat/T-1-x").Output()
			if err != nil || strings.TrimSpace(string(local)) != f.tip(t, "feat/T-1-x") {
				t.Errorf("the clone's own feat/T-1-x is at %s (%v), behind the pushed one: the next session would not see the change", local, err)
			}
			if c.judges != "[]" {
				return
			}
			// A new plan is one in force.
			f.branch(t, "feat/T-1-x", map[string]string{planPath: "# T-1 plan\n\nPrint it.\n"})
			f.wantOwn(t, "with a new plan", "T-1", "planned sf-build")
		})
	}

	for _, open := range []bool{false, true} {
		pr := "no pull request"
		if open {
			pr = "a pull request open that names its head"
		}
		for _, c := range []struct{ name, old, new string }{
			{"changed criterion", "AC-1 the till mails a receipt", "AC-2 the till prints a kestrel receipt"},
			{"change to its text alone", "\n# T-1\n", "\n# T-1\n\n## Scope\n\nOn paper, the kestrel way.\n"},
		} {
			t.Run("T-150 AC-2: a claimed item with work, a passing verdict and "+pr+" reads next sf-build after a "+c.name+", and does not ship on the verdict it had", func(t *testing.T) {
				t.Parallel()
				f := built(t, open)
				tip := f.tip(t, "feat/T-1-x")
				file := f.git(t, "show", "feat/T-1-x:"+itemPath)
				f.applies(t, "T-1", 11, map[string]string{itemPath: strings.Replace(file, c.old, c.new, 1)}, "", "")
				main := f.tip(t, "main")
				all, err := f.discuss(t, "T-1")
				if err != nil {
					t.Errorf("the step: %v\n%s", err, all)
				}
				f.pushedEdit(t, tip, main, all)
				item := f.git(t, "show", "feat/T-1-x:"+itemPath)
				if !strings.Contains(item, "kestrel") || !strings.Contains(item, "\nstatus: in-progress\n") {
					t.Errorf("the item on its branch lacks the change or is not in progress:\n%s", item)
				}
				f.wantOwn(t, "after the change", "T-1", "building sf-build")
				_, all, _ = f.factory(t, "", "merge", "T-1")
				if f.tip(t, "main") != main {
					t.Fatalf("factory merge merged it on the old verdict\n%s", all)
				}
				_, all, _ = f.factory(t, "", "run", "--max", "1")
				wantList(t, "T-1's sessions", ofID(f.sessions(t), "T-1"), []string{"sf-discuss T-1", "sf-build T-1"})
				if f.tip(t, "main") != main {
					t.Errorf("factory run merged it\n%s", all)
				}
				// Built again, it is judged again: the old pass is gone.
				f.sync(t, "feat/T-1-x")
				f.branch(t, "feat/T-1-x", map[string]string{
					"docs/work-items/T-1/agreed.md": "", "main.go": "package main\n\n// prints\n",
					"main_test.go": "package main\n\n// T-1 AC-1: it mails\n// T-1 AC-2: it prints\n",
				})
				f.wantOwn(t, "after a build that answers the change", "T-1", "built sf-judge-tests")
			})
		}
	}

	t.Run("T-150 AC-2: a criterion a test already names is not reworded under its number, which would ship it unbuilt", func(t *testing.T) {
		t.Parallel()
		f := built(t, false)
		before := f.refs(t)
		file := f.git(t, "show", "feat/T-1-x:"+itemPath)
		f.applies(t, "T-1", 11, map[string]string{itemPath: onPaper(file)}, "", "")
		all, err := f.discuss(t, "T-1")
		f.wantUntouched(t, before, all)
		if got := f.posted(t); len(got) != 0 || err == nil || !strings.Contains(all, "AC-1") {
			t.Errorf("the step (%v) posted %q, want a refusal that names AC-1\n%s", err, got, all)
		}
		// The same words under a new number are applied.
		if err := os.RemoveAll(filepath.Join(f.out, "reply/T-1")); err != nil {
			t.Fatal(err)
		}
		f.applies(t, "T-1", 11, map[string]string{itemPath: strings.Replace(onPaper(file), "AC-1", "AC-2", 1)}, "", "")
		if all, err = f.discuss(t, "T-1"); err != nil || f.refs(t) == before {
			t.Errorf("under AC-2 (%v) nothing was pushed\n%s", err, all)
		}
	})

	t.Run("T-150 AC-2: an agreed priority sends neither a planned item back to its plan nor a verified one back to its build", func(t *testing.T) {
		t.Parallel()
		for want, f := range map[string]*applyFix{
			"planned sf-build": inFlight(t, applyOn+"judges: []\n", nil, map[string]string{planPath: onePlan}),
			"verified sf-ship": built(t, false),
		} {
			f.wantOwn(t, "before the change", "T-1", want)
			file := strings.Replace(paperItem("in-progress"), "priority: high", "priority: low", 1)
			f.applies(t, "T-1", 11, map[string]string{itemPath: file}, "", "")
			old, main := f.tip(t, "feat/T-1-x"), f.tip(t, "main")
			all, _ := f.discuss(t, "T-1")
			f.pushedEdit(t, old, main, all)
			f.wantOwn(t, "after the change", "T-1", want)
		}
	})

	t.Run("T-150 AC-2: while a session runs on the item nothing is committed, by the step, the run or factory discuss, and the change is applied once it ended", func(t *testing.T) {
		t.Parallel()
		f := inFlight(t, applyOn+"judges: []\n", nil, map[string]string{planPath: onePlan})
		edit := onPaper(paperItem("in-progress"))
		f.applies(t, "T-1", 11, map[string]string{itemPath: edit}, "", "")
		runs := filepath.Join(f.repo, ".git/factory/runs.jsonl")
		line, err := json.Marshal(map[string]any{"time": time.Now(), "item": "T-1", "step": "build", "attempt": 1, "outcome": "started", "pid": os.Getpid()})
		if err != nil {
			t.Fatal(err)
		}
		plugWrite(t, runs, string(line)+"\n")
		before, old, main := f.refs(t), f.tip(t, "feat/T-1-x"), f.tip(t, "main")
		all, _ := f.discuss(t, "T-1")
		f.wantUntouched(t, before, "the step\n"+all)
		// The tool typed by hand on a reply a session left.
		wt := filepath.Join(filepath.Dir(f.repo), "repo-worktrees", "T-1-discuss")
		plugGit(t, f.repo, "worktree", "add", "-q", "--detach", wt, "origin/feat/T-1-x")
		plugWrite(t, filepath.Join(wt, itemPath), edit)
		plugWrite(t, filepath.Join(wt, "docs/work-items/T-1/discuss.json"), fmt.Sprintf(`{"issue":11,"read":1003,"body":%s}`, strings.TrimSpace(jsonLine(t, applied))))
		_, all, _ = f.factory(t, "", "discuss", "T-1")
		f.wantUntouched(t, before, "factory discuss\n"+all)
		wantList(t, "T-1's sessions beside the live one", ofID(f.sessions(t), "T-1"), nil)
		if got := f.posted(t); len(got) != 0 {
			t.Errorf("posted %q while the session ran", got)
		}
		if err := os.Remove(runs); err != nil {
			t.Fatal(err)
		}
		all, err = f.discuss(t, "T-1")
		if err != nil {
			t.Errorf("the step after the session ended: %v\n%s", err, all)
		}
		f.pushedEdit(t, old, main, all)
	})

	t.Run("T-150 AC-2: a shipped item is not merged while the owner's comment is unanswered or a proposal waits on them, so a change being agreed cannot miss it", func(t *testing.T) {
		t.Parallel()
		f := inFlight(t, applyOn+"judges: []\n", nil, map[string]string{
			itemPath: paperItem("done"), "main.go": "package main\n\n// mails\n", "main_test.go": "package main\n\n// T-1 AC-1: the till mails a receipt\n",
		})
		f.open(t, "feat/T-1-x", "It mails.")
		main := f.tip(t, "main")
		merge := func() string {
			t.Helper()
			_, all, _ := f.factory(t, "", "merge", "T-1")
			return all
		}
		if all := merge(); f.tip(t, "main") != main {
			t.Errorf("merged with a reply owed\n%s", all)
		}
		f.say(t, 11, "OWNER", "factory: proposal\n\nAC-1 becomes: on paper.")
		if all := merge(); f.tip(t, "main") != main {
			t.Errorf("merged with a proposal open\n%s", all)
		}
		f.say(t, 11, "OWNER", "Leave it.")
		f.say(t, 11, "OWNER", "factory: answer\n\nIt stays as it is.")
		if all := merge(); f.tip(t, "main") == main {
			t.Errorf("not merged once the discussion is settled\n%s", all)
		}
	})
}

// sync brings the clone's own branch to the pushed one, wherever it is
// checked out.
func (f *applyFix) sync(t *testing.T, branch string) {
	t.Helper()
	wt := filepath.Join(filepath.Dir(f.repo), "repo-worktrees", "T-1")
	if _, err := os.Stat(wt); err == nil {
		plugGit(t, f.repo, "worktree", "remove", "--force", wt)
	}
	plugGit(t, f.repo, "fetch", "-q", "origin")
	plugGit(t, f.repo, "branch", "-f", branch, "origin/"+branch)
}

const newItemPath = "docs/work-items/T-1/new-item.md"

func newItem(body string) string {
	return "---\nid: NEW\ntitle: receipts on paper\nstatus: pending\nkind: feature\npriority: medium\nacceptance: [\"AC-1 the till prints a kestrel receipt\"]\n---\n\n# NEW: receipts on paper\n\n" + body + "\n"
}

func TestAcceptanceT150Done(t *testing.T) {
	t.Parallel()
	const noJudge = applyOn + "judges: []\n"

	t.Run("T-150 AC-3: on a done item the agreed change is filed as a new item that names the discussed one, and the done item's file is unchanged", func(t *testing.T) {
		t.Parallel()
		f := agreed(t, noJudge, "done", nil)
		f.wantOwn(t, "before", "T-1", "done")
		f.applies(t, "T-1", 11, map[string]string{newItemPath: newItem("T-1 mails them; the owner wants paper.")}, "", "")
		main, blob := f.tip(t, "main"), f.git(t, "rev-parse", "main:"+itemPath)
		all, err := f.discuss(t, "T-1")
		if err != nil {
			t.Errorf("the step: %v\n%s", err, all)
		}
		pr := f.onePR(t, all)
		// T-1 and T-2 are taken.
		wantList(t, "what the pull request changes", f.changed(t, main, pr.head), []string{"A docs/work-items/T-3.md"})
		file := f.git(t, "show", pr.head+":docs/work-items/T-3.md")
		for _, w := range []string{"\nid: T-3\n", "\nstatus: pending\n", "\nissue: 11\n", "\n# T-3: receipts on paper\n", "T-1 mails them", "kestrel receipt"} {
			if !strings.Contains(file, w) {
				t.Errorf("the new item lacks %q:\n%s", w, file)
			}
		}
		f.wantApplied(t, 11, pr.url, all)
		if _, all, err = f.factory(t, "", "merge", "T-1"); err != nil || f.onePR(t, all).state != "MERGED" {
			t.Fatalf("factory merge T-1 (%v) did not merge it\n%s", err, all)
		}
		if now := f.git(t, "rev-parse", "main:"+itemPath); now != blob {
			t.Error("the done item's file changed")
		}
		f.wantOwn(t, "after the merge", "T-3", "ready sf-plan")
		f.wantOwn(t, "after the merge", "T-1", "done")
	})

	for _, c := range []struct {
		name  string
		files map[string]string
	}{
		{"an edit of the done item itself", map[string]string{itemPath: onPaper(paperItem("done"))}},
		{"a new item beside an edit of the done one", map[string]string{itemPath: onPaper(paperItem("done")), newItemPath: newItem("After T-1.")}},
		{"a new item that does not name the done one", map[string]string{newItemPath: newItem("The owner wants paper.")}},
	} {
		t.Run("T-150 AC-3: on a done item "+c.name+" is not applied", func(t *testing.T) {
			t.Parallel()
			f := agreed(t, noJudge, "done", nil)
			f.applies(t, "T-1", 11, c.files, "", "")
			before := f.refs(t)
			all, _ := f.discuss(t, "T-1")
			f.wantUntouched(t, before, all)
			for _, p := range f.posted(t) {
				if strings.HasPrefix(p, "#11 factory: applied") {
					t.Errorf("posted %q", p)
				}
			}
			// A new item that names it, alone, is filed.
			if err := os.RemoveAll(filepath.Join(f.out, "tree")); err != nil {
				t.Fatal(err)
			}
			f.say(t, 11, "OWNER", "Go ahead.")
			f.applies(t, "T-1", 11, map[string]string{newItemPath: newItem("After T-1.")}, "", "")
			all, _ = f.discuss(t, "T-1")
			f.onePR(t, all)
		})
	}
}

const theCall = "Receipts are printed, the jackdaw call.\n\nCustomers lose the mails."

// wantOwners checks that text is an accepted decision of theCall by the
// owner, on the day of comment id, linking it.
func wantOwners(t *testing.T, text string, comment int, supersedes string) {
	t.Helper()
	if !regexp.MustCompile(`(?m)^\*\*status\*\*: accepted$`).MatchString(text) || !strings.Contains(text, "the jackdaw call") || !strings.Contains(text, "Customers lose the mails.") {
		t.Errorf("not an accepted decision with the call and its reasons:\n%s", text)
	}
	by := regexp.MustCompile(`(?m)^\*\*Accepted by\*\*: .*$`).FindString(text)
	for _, w := range []string{theOwner, "(owner)", "2026-11-20", "https://forge.test/c/" + strconv.Itoa(comment)} {
		if !strings.Contains(by, w) {
			t.Errorf("%q does not name %q", by, w)
		}
	}
	if got := regexp.MustCompile(`(?m)^\*\*Supersedes\*\*:.*\bD-\d+`).FindString(text); supersedes != "" && !strings.HasSuffix(got, supersedes) || supersedes == "" && got != "" {
		t.Errorf("it supersedes %q, want %q", got, supersedes)
	}
}

func TestAcceptanceT150Decision(t *testing.T) {
	t.Parallel()
	const ownerJudge = applyOn + "judges: [owner]\n"
	then := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	decisions := map[string]string{"docs/decisions/D-1.md": discussDecision, "docs/decisions/D-2.md": discussCited}

	for _, id := range []string{"D-1", "D-2"} {
		status := map[string]string{"D-1": "proposed", "D-2": "accepted"}[id]
		t.Run("T-150 AC-4: on a decision that reads "+status+" a new accepted decision names the owner, the date and the thread and supersedes it, and neither is a row once merged", func(t *testing.T) {
			t.Parallel()
			f := applySetup(t, ownerJudge, decisions)
			f.issue(t, 12, "OWNER", "the ledger")
			said := f.sayAt(t, 12, "OWNER", "<!-- factory:covered "+id+" -->\nNo: receipts are printed.", then)
			f.applies(t, id, 12, nil, "", theCall)
			main := f.tip(t, "main")
			all, err := f.discuss(t, id)
			if err != nil {
				t.Errorf("the step: %v\n%s", err, all)
			}
			pr := f.onePR(t, all)
			wantList(t, "what the pull request changes", f.changed(t, main, pr.head), []string{"A docs/decisions/D-3.md", "M docs/decisions/" + id + ".md"})
			wantOwners(t, f.git(t, "show", pr.head+":docs/decisions/D-3.md"), said, id)
			want := strings.Replace(decisions["docs/decisions/"+id+".md"], "**status**: "+status, "**status**: superseded", 1)
			if got := f.git(t, "show", pr.head+":docs/decisions/"+id+".md"); got != want {
				t.Errorf("the old decision reads:\n%s\nwant:\n%s", got, want)
			}
			f.wantApplied(t, 12, pr.url, all)
			if _, all, err = f.factory(t, "", "merge", id); err != nil || f.onePR(t, all).state != "MERGED" {
				t.Fatalf("factory merge %s (%v) did not merge it\n%s", id, err, all)
			}
			for _, d := range []string{id, "D-3"} {
				f.wantOwn(t, "after the merge", d, "")
			}
		})
	}

	t.Run("T-150 AC-4: on a decision an applied reply that gives no new one is not posted, and nothing is pushed", func(t *testing.T) {
		t.Parallel()
		f := applySetup(t, ownerJudge, decisions)
		f.issue(t, 12, "OWNER", "the ledger")
		f.say(t, 12, "OWNER", "<!-- factory:covered D-1 -->\nNo: receipts are printed.")
		f.applies(t, "D-1", 12, nil, "", "")
		before := f.refs(t)
		all, err := f.discuss(t, "D-1")
		f.wantUntouched(t, before, all)
		if got := f.posted(t); err == nil || len(got) != 0 {
			t.Errorf("the step (%v) posted %q, want a refusal\n%s", err, got, all)
		}
		f.applies(t, "D-1", 12, nil, "", theCall)
		all, _ = f.discuss(t, "D-1")
		f.onePR(t, all)
	})

	for _, claimed := range []bool{false, true} {
		where := "an item no branch claims"
		if claimed {
			where = "a claimed item"
		}
		t.Run("T-150 AC-4: where the discussion of "+where+" settles a call, the owner's accepted decision is in the item's own commit, supersedes nothing and owes no judge", func(t *testing.T) {
			t.Parallel()
			var f *applyFix
			branch, status := "", "pending"
			base := map[string]string{"docs/decisions/D-1.md": strings.Replace(discussDecision, "proposed", "accepted", 1), "docs/decisions/D-2.md": discussCited}
			if claimed {
				branch, status = "feat/T-1-x", "in-progress"
				f = inFlight(t, ownerJudge, base, map[string]string{planPath: onePlan})
			} else {
				f = agreed(t, ownerJudge, status, base)
			}
			said := f.sayAt(t, 11, "OWNER", "And write it down.", then)
			f.applies(t, "T-1", 11, map[string]string{itemPath: onPaper(paperItem(status))}, "", theCall)
			old := f.tip(t, "main")
			if claimed {
				old = f.tip(t, branch)
			}
			all, err := f.discuss(t, "T-1")
			if err != nil {
				t.Errorf("the step: %v\n%s", err, all)
			}
			link := ""
			if !claimed {
				pr := f.onePR(t, all)
				branch, link = pr.head, pr.url
			} else {
				link = f.tip(t, branch)
			}
			if n := strings.TrimSpace(f.git(t, "rev-list", "--count", old+".."+branch)); n != "1" {
				t.Fatalf("%s commits on %s, want one\n%s", n, branch, all)
			}
			got := f.changed(t, old, branch)
			if !slices.Contains(got, "A docs/decisions/D-3.md") || !slices.Contains(got, "M "+itemPath) || slices.ContainsFunc(got, func(c string) bool { return strings.HasSuffix(c, "/D-1.md") || strings.HasSuffix(c, "/D-2.md") }) {
				t.Errorf("the commit changes %q, want the item and D-3, and no other decision", got)
			}
			wantOwners(t, f.git(t, "show", branch+":docs/decisions/D-3.md"), said, "")
			f.wantApplied(t, 11, link, all)
			if !claimed {
				if _, all, err = f.factory(t, "", "merge", "T-1"); err != nil || f.onePR(t, all).state != "MERGED" {
					t.Fatalf("factory merge T-1 (%v) did not merge it\n%s", err, all)
				}
				f.wantOwn(t, "after the merge", "T-1", "ready sf-plan")
			} else {
				f.wantOwn(t, "after the change", "T-1", "claimed sf-plan")
			}
			f.wantOwn(t, "the owner's decision", "D-3", "")
		})
	}
}

func TestAcceptanceT150Outside(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, path, script string
		claimed            bool
	}{
		{"a tracked file", ".claude/factory.yml", "echo '# more' >> .claude/factory.yml\n", false},
		{"an untracked file", "tools/new.sh", "mkdir -p tools; echo true > tools/new.sh\n", false},
		{"a file the session committed", "main.go", "echo '// x' >> main.go; git add -A; git commit -qm 'the change'\n", false},
		{"a deleted file", "main.go", "rm main.go\n", false},
		{"a link", "till-link", "ln -s docs/work-items/T-1.md till-link\n", false},
		{"a directory whose name only starts as theirs", "docs/work-items-old/T-1.md", "mkdir -p docs/work-items-old; echo x > docs/work-items-old/T-1.md\n", false},
		{"a tracked file, on a claimed item", "main.go", "echo '// x' >> main.go\n", true},
	} {
		t.Run("T-150 AC-5: when the session's edits also touch "+c.name+" outside the items and decisions directories, nothing is pushed or merged, and the comment says the change was not applied and why", func(t *testing.T) {
			t.Parallel()
			const adapter = applyOn + "judges: []\n"
			// T-2 parked: the run after has nothing of its own to push.
			rest := map[string]string{"docs/work-items/T-2.md": noIssue(discussItem("T-2", "parked", "low", 0, `"AC-1 x"`))}
			var f *applyFix
			status := "pending"
			if c.claimed {
				status = "in-progress"
				f = inFlight(t, adapter, rest, nil)
			} else {
				f = agreed(t, adapter, status, rest)
			}
			f.applies(t, "T-1", 11, map[string]string{itemPath: onPaper(paperItem(status))}, c.script, "")
			before := f.refs(t)
			all, _ := f.discuss(t, "T-1")
			f.wantUntouched(t, before, all)
			got := f.posted(t)
			if len(got) != 1 || !strings.HasPrefix(got[0], "#11 ") || !strings.Contains(strings.ToLower(got[0]), "not applied") || !strings.Contains(got[0], c.path) {
				t.Fatalf("posted %q, want one comment on #11 that says the change was not applied and names %s\n%s", got, c.path, all)
			}
			if strings.HasPrefix(got[0], "#11 factory: applied") {
				t.Errorf("the comment reads as applied: %q", got[0])
			}
			// Nor does a run after it push, merge or go on without what the
			// owner agreed to.
			_, all, _ = f.factory(t, "", "run", "--max", "2")
			f.wantUntouched(t, before, all)
			wantList(t, "the sessions", f.sessions(t), []string{"sf-discuss T-1"})
		})
	}
}
