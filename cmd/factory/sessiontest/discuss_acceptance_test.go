package sessiontest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

// discussGH is a fake gh over a small forge kept in $GH_DIR/issues/<n>: the
// issue's title, body (a JSON string), assoc and state, and one directory
// per comment, c/<id>, with its assoc, at and body. It answers the GraphQL
// listing of issues with their last 100 comments, one JSON document per
// issue as --paginate prints one per page; the REST listings of issues and
// of one issue's comments; and it keeps a comment posted either way, as the
// operator's (OWNER), marked posted. Closed issues are left out when the
// call asks for open ones. It knows no pull request, logs each call to
// $GH_DIR/log, fails the listing while $GH_DIR/issues.fail exists, and
// fails on any other call.
const discussGH = `#!/bin/sh
printf '%s\n' "$*" >> "$GH_DIR/log"
path= body= has= q= prev= num=
for a in "$@"; do
  case "$prev" in
  -f|-F|--field|--raw-field)
    case "$a" in
    body=*) body=${a#body=}; has=1 ;;
    query=*) q=${a#query=} ;;
    esac ;;
  --body|-b) body=$a; has=1 ;;
  *)
    case "$a" in
    */issues|*/issues\?*|*/issues/*) path=$a ;;
    [0-9]*) num=$a ;;
    esac ;;
  esac
  prev=$a
done
get() { IFS= read -r v < "$1"; }
fails() { if [ -f "$GH_DIR/issues.fail" ]; then echo "HTTP 403: rate limited" >&2; exit 1; fi; }
shown() { # shown <issue dir>: whether the call asks for it
  get "$1/state"
  [ "$v" = open ] && return 0
  case "$*$q$path" in *OPEN*|*state=open*) return 1 ;; esac
  return 0
}
comments() { # comments <issue dir> <how many, the last> <gql|rest>
  total=0
  for c in "$1"/c/*/; do [ -d "$c" ] && total=$((total + 1)); done
  i=0 sep=
  for c in "$1"/c/*/; do
    [ -d "$c" ] || continue
    i=$((i + 1))
    [ $i -gt $((total - $2)) ] || continue
    c=${c%/}; id=${c##*/}
    get "$c/assoc"; as=$v; get "$c/at"; at=$v; get "$c/body"
    if [ "$3" = gql ]; then
      printf '%s{"databaseId":%s,"author":{"login":"someone"},"authorAssociation":"%s","body":%s,"createdAt":"%s","url":"https://forge.test/c/%s"}' "$sep" "$id" "$as" "$v" "$at" "$id"
    else
      printf '%s{"id":%s,"user":{"login":"someone"},"author_association":"%s","body":%s,"created_at":"%s","html_url":"https://forge.test/c/%s"}' "$sep" "$id" "$as" "$v" "$at" "$id"
    fi
    sep=,
  done
}
post() { # post <issue number>
  [ -d "$GH_DIR/issues/$1" ] || { echo "HTTP 404: no issue $1" >&2; exit 1; }
  get "$GH_DIR/seq"; id=$((v + 1)); echo $id > "$GH_DIR/seq"
  c="$GH_DIR/issues/$1/c/$id"
  mkdir -p "$c"
  echo OWNER > "$c/assoc"
  date -u +%Y-%m-%dT%H:%M:%SZ > "$c/at"
  { printf '"'; printf '%s' "$body" | sed 's/\\/\\\\/g; s/"/\\"/g' | awk 'NR>1{printf "\\n"}{printf "%s", $0}'; printf '"\n'; } > "$c/body"
  : > "$c/posted"
  printf '{"id":%s,"html_url":"https://forge.test/c/%s"}\n' "$id" "$id"
  exit 0
}
case "$1 $2" in
"pr list") echo '[]'; exit 0 ;;
"issue comment") [ -n "$has" ] && post "$num" ;;
"api graphql")
  case "$q" in
  *reviewThreads*) echo '{"data":{"repository":{"pullRequest":{"reviewThreads":{"pageInfo":{"hasNextPage":false,"endCursor":null},"nodes":[]}}}}}'; exit 0 ;;
  *issues*)
    fails
    for d in "$GH_DIR"/issues/*/; do
      [ -d "$d" ] || continue
      d=${d%/}; shown "$d" || continue
      get "$d/title"; ti=$v; get "$d/assoc"; as=$v; get "$d/body"; b=$v
      cs=$(comments "$d" 100 gql); total=0
      for c in "$d"/c/*/; do [ -d "$c" ] && total=$((total + 1)); done
      printf '{"data":{"repository":{"issues":{"pageInfo":{"hasNextPage":true,"endCursor":"c%s"},"nodes":[{"number":%s,"title":"%s","body":%s,"url":"https://forge.test/issues/%s","state":"OPEN","author":{"login":"someone"},"authorAssociation":"%s","comments":{"totalCount":%s,"nodes":[%s]}}]}}}}\n' "${d##*/}" "${d##*/}" "$ti" "$b" "${d##*/}" "$as" "$total" "$cs"
    done
    echo '{"data":{"repository":{"issues":{"pageInfo":{"hasNextPage":false,"endCursor":null},"nodes":[]}}}}'
    exit 0 ;;
  esac ;;
esac
if [ "$1" = api ] && [ -n "$path" ]; then
  n=$(printf '%s' "$path" | sed -n 's|.*/issues/\([0-9][0-9]*\)/comments.*|\1|p')
  if [ -n "$n" ]; then
    [ -n "$has" ] && post "$n"
    printf '['; comments "$GH_DIR/issues/$n" 100000 rest; echo ']'
    exit 0
  fi
  case "$path" in
  */issues|*/issues\?*)
    fails
    printf '['; s=
    for d in "$GH_DIR"/issues/*/; do
      [ -d "$d" ] || continue
      d=${d%/}; shown "$d" || continue
      get "$d/title"; ti=$v; get "$d/assoc"; as=$v; get "$d/body"
      printf '%s{"number":%s,"title":"%s","body":%s,"user":{"login":"someone"},"author_association":"%s","labels":[]}' "$s" "${d##*/}" "$ti" "$v" "$as"
      s=,
    done
    echo ']'
    exit 0 ;;
  esac
fi
echo "fake gh: unexpected $*" >&2
exit 1
`

// discussClaude is a fake session. It logs "<skill> <ID>" from its prompt's
// title and keeps the prompt. An sf-discuss session writes the reply set
// for its id (discussFix.reply) where the plan puts it, naming the newest
// comment of a trusted person on the issue as the one it read; then, when
// the test left one, an owner's comment arrives while it still runs. With
// no reply set, and in any other step, it does nothing.
const discussClaude = `#!/bin/sh
n=$(ls "$OUT" | grep -c '^prompt-'); n=$((n + 101))
cat > "$OUT/prompt-$n.md"
who=$(sed -n '1s/^# \(sf-[a-z-]*\) \([A-Z]*-[0-9]*\).*/\1 \2/p' "$OUT/prompt-$n.md")
[ -n "$who" ] || who=$(sed -n '1s/^# //p' "$OUT/prompt-$n.md")
printf '%s\n' "$who" >> "$OUT/sessions"
id=${who#* }
r="$OUT/reply/$id"
if [ "${who% *}" = sf-discuss ] && [ -d "$r" ]; then
  issue=$(cat "$r/issue")
  read=0
  if [ -f "$r/read" ]; then read=$(cat "$r/read"); else
    for c in "$GH_DIR/issues/$(cat "$r/thread")"/c/*/; do
      [ -f "$c/person" ] && c=${c%/} && read=${c##*/}
    done
  fi
  mkdir -p "docs/work-items/$id"
  printf '{"issue":%s,"read":%s,"body":%s}\n' "$issue" "$read" "$(cat "$r/body")" > "docs/work-items/$id/discuss.json"
  if [ -d "$r/late" ]; then
    k=$(($(cat "$GH_DIR/seq") + 1)); echo $k > "$GH_DIR/seq"
    mv "$r/late" "$GH_DIR/issues/$issue/c/$k"
  fi
fi
echo '{"session_id":"","total_cost_usd":0.1,"num_turns":1,"is_error":false,"result":"ok"}'
`

const discussOff = "forge: github\njudges: []\ndecisions: docs/decisions\ntest_globs: [\"*_test.go\"]\nsession: {retries: 1}\n"
const discussOn = discussOff + "discussions: true\n"

// discussFix is a clone of a bare origin, the fake forge and what the fake
// sessions left.
type discussFix struct {
	bin, repo, gh, out string
	env                []string
}

func discussSetup(t *testing.T, adapter string, files map[string]string) *discussFix {
	t.Helper()
	f := &discussFix{bin: plugBuild(t), repo: plugRepo(t), gh: t.TempDir(), out: t.TempDir()}
	all := map[string]string{".claude/factory.yml": adapter}
	for p, b := range files {
		all[p] = b
	}
	f.base(t, all)
	fake := t.TempDir()
	for name, body := range map[string]string{"gh": discussGH, "claude": discussClaude} {
		if err := testbin.WriteFile(filepath.Join(fake, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	plugWrite(t, filepath.Join(f.gh, "seq"), "1000\n")
	f.env = plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()), "GH_DIR="+f.gh, "OUT="+f.out)
	return f
}

// base commits files to the base and pushes it; an empty body removes one.
func (f *discussFix) base(t *testing.T, files map[string]string) {
	t.Helper()
	for p, b := range files {
		p = filepath.Join(f.repo, p)
		if b == "" {
			if err := os.Remove(p); err != nil {
				t.Fatal(err)
			}
			continue
		}
		plugWrite(t, p, b)
	}
	plugGit(t, f.repo, "add", "-A")
	plugGit(t, f.repo, "commit", "-qm", "the base")
	plugGit(t, f.repo, "push", "-q", "origin", "main")
}

// claim puts id in flight: a pushed branch that holds its file in progress.
func (f *discussFix) claim(t *testing.T, id, file string) {
	t.Helper()
	b := "feat/" + id + "-x"
	plugGit(t, f.repo, "switch", "-q", "-c", b)
	plugWrite(t, filepath.Join(f.repo, "docs/work-items", id+".md"), file)
	plugGit(t, f.repo, "commit", "-qam", "docs("+id+"): claim")
	plugGit(t, f.repo, "push", "-q", "-u", "origin", b)
	plugGit(t, f.repo, "switch", "-q", "main")
}

func discussItem(id, status, priority string, issue int, criteria string) string {
	return fmt.Sprintf("---\nid: %s\ntitle: the item %s\nstatus: %s\nkind: feature\npriority: %s\nissue: %d\nacceptance: [%s]\n---\n\n# %s\n", id, id, status, priority, issue, criteria, id)
}

func jsonLine(t *testing.T, s string) string {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return string(b) + "\n"
}

// issue opens issue n, by an author of the association given.
func (f *discussFix) issue(t *testing.T, n int, assoc, body string) {
	t.Helper()
	d := filepath.Join(f.gh, "issues", strconv.Itoa(n))
	plugWrite(t, filepath.Join(d, "title"), fmt.Sprintf("issue %d\n", n))
	plugWrite(t, filepath.Join(d, "body"), jsonLine(t, body))
	plugWrite(t, filepath.Join(d, "assoc"), assoc+"\n")
	plugWrite(t, filepath.Join(d, "state"), "open\n")
}

func (f *discussFix) close(t *testing.T, n int) {
	t.Helper()
	plugWrite(t, filepath.Join(f.gh, "issues", strconv.Itoa(n), "state"), "closed\n")
}

func writeComment(t *testing.T, dir, assoc, body string, at time.Time) {
	t.Helper()
	plugWrite(t, filepath.Join(dir, "assoc"), assoc+"\n")
	plugWrite(t, filepath.Join(dir, "at"), at.UTC().Format(time.RFC3339)+"\n")
	plugWrite(t, filepath.Join(dir, "body"), jsonLine(t, body))
	if slices.Contains([]string{"OWNER", "MEMBER", "COLLABORATOR"}, assoc) && !strings.HasPrefix(body, "factory: ") {
		plugWrite(t, filepath.Join(dir, "person"), "")
	}
}

// sayAt comments on issue n and returns the comment's id.
func (f *discussFix) sayAt(t *testing.T, n int, assoc, body string, at time.Time) int {
	t.Helper()
	seq := filepath.Join(f.gh, "seq")
	b, err := os.ReadFile(seq)
	if err != nil {
		t.Fatal(err)
	}
	id, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		t.Fatal(err)
	}
	id++
	plugWrite(t, seq, strconv.Itoa(id)+"\n")
	writeComment(t, filepath.Join(f.gh, "issues", strconv.Itoa(n), "c", strconv.Itoa(id)), assoc, body, at)
	return id
}

func (f *discussFix) say(t *testing.T, n int, assoc, body string) int {
	t.Helper()
	return f.sayAt(t, n, assoc, body, time.Now())
}

// reply is what id's next discussion sessions write: body, for issue. The
// thread they read is the issue's too.
func (f *discussFix) reply(t *testing.T, id string, issue int, body string) {
	t.Helper()
	d := filepath.Join(f.out, "reply", id)
	plugWrite(t, filepath.Join(d, "issue"), strconv.Itoa(issue))
	plugWrite(t, filepath.Join(d, "thread"), strconv.Itoa(issue))
	plugWrite(t, filepath.Join(d, "body"), strings.TrimSpace(jsonLine(t, body)))
}

// posted is every comment posted through the fake gh, "#<issue> <body>".
func (f *discussFix) posted(t *testing.T) []string {
	t.Helper()
	marks, err := filepath.Glob(filepath.Join(f.gh, "issues/*/c/*/posted"))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, m := range marks {
		b, err := os.ReadFile(filepath.Join(filepath.Dir(m), "body"))
		if err != nil {
			t.Fatal(err)
		}
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			t.Fatalf("a posted body: %v: %s", err, b)
		}
		out = append(out, "#"+filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(m))))+" "+s)
	}
	return out
}

// sessions are the sessions started so far, "<skill> <ID>" in order.
func (f *discussFix) sessions(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(f.out, "sessions"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

// prompt is the n-th session's prompt, from 1.
func (f *discussFix) prompt(t *testing.T, n int) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(f.out, fmt.Sprintf("prompt-%d.md", 100+n)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// factory runs the binary, online, on the clone. With until set it is
// interrupted (SIGINT) once its output holds it. A command that goes on
// for two minutes is killed and fails the test.
func (f *discussFix) factory(t *testing.T, until string, args ...string) (stdout, all string, err error) {
	t.Helper()
	cmd := exec.Command(f.bin, append([]string{"--repo", f.repo}, args...)...)
	cmd.Dir, cmd.Env = t.TempDir(), f.env
	dir := t.TempDir()
	open := func(name string) *os.File {
		o, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return o
	}
	o, e := open("stdout"), open("stderr")
	defer o.Close()
	defer e.Close()
	cmd.Stdout, cmd.Stderr = o, e
	read := func(name string) string {
		b, _ := os.ReadFile(filepath.Join(dir, name))
		return string(b)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	deadline := time.After(2 * time.Minute)
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for sent := false; ; {
		select {
		case err = <-done:
			return read("stdout"), read("stdout") + read("stderr"), err
		case <-deadline:
			_ = cmd.Process.Kill()
			<-done
			t.Fatalf("factory %v did not end:\n%s", args, read("stdout")+read("stderr"))
		case <-tick.C:
			if until != "" && !sent && strings.Contains(read("stderr"), until) {
				sent = true
				_ = cmd.Process.Signal(syscall.SIGINT)
			}
		}
	}
}

// rows is factory status --all --json.
func (f *discussFix) rows(t *testing.T) []map[string]any {
	t.Helper()
	out, all, err := f.factory(t, "", "--json", "status", "--all")
	if err != nil {
		t.Fatalf("status: %v\n%s", err, all)
	}
	js := bytes.TrimSpace([]byte(out))
	if bytes.HasPrefix(js, []byte("{")) { // one row prints as an object
		js = []byte("[" + string(js) + "]")
	}
	var rows []map[string]any
	if err := json.Unmarshal(js, &rows); err != nil {
		t.Fatalf("status --json: %v\n%s", err, out)
	}
	return rows
}

// nexts are the rows whose next step is next, "<ID> #<issue>", sorted.
func nexts(rows []map[string]any, next string) []string {
	out := []string{}
	for _, r := range rows {
		if r["next"] == next {
			out = append(out, fmt.Sprintf("%v #%v", r["id"], r["issue"]))
		}
	}
	slices.Sort(out)
	return out
}

func wantList(t *testing.T, what string, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s: got %q, want %q", what, got, want)
	}
}

// ofID are the sessions on id.
func ofID(sessions []string, id string) []string {
	var out []string
	for _, s := range sessions {
		if strings.HasSuffix(s, " "+id) {
			out = append(out, s)
		}
	}
	return out
}

const discussDecision = "# D-1 — Keep the ledger in pence\n\n**Date**: 2026-11-14\n\n**status**: proposed\n\n**Context**: as D-2 says.\n\n**Decision**: every amount is a whole number of pence, the heron rule.\n"
const discussCited = "# D-2 — Amounts are integers\n\n**Date**: 2026-11-13\n\n**status**: accepted\n\n**Decision**: no floating point amounts, the osprey rule.\n"

func TestAcceptanceT149Rows(t *testing.T) {
	t.Parallel()

	t.Run("T-149 AC-1: with discussions on, status lists an item and a proposed decision whose open issue's last trusted comment is not an answer, each on a row of its own whose next step is sf-discuss, and --json gives the issue's number", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{"docs/decisions/D-1.md": discussDecision, "docs/decisions/D-2.md": discussCited}
		for i, status := range []string{"pending", "pending", "pending", "pending", "done", "pending", "pending", "pending", "pending"} {
			id := fmt.Sprintf("T-%d", i+1)
			files["docs/work-items/"+id+".md"] = discussItem(id, status, "medium", 11+i, `"AC-1 x"`)
		}
		f := discussSetup(t, strings.Replace(discussOn, "judges: []", "judges: [owner]", 1), files) // a proposed decision's own row needs the owner judge
		for n := 11; n <= 20; n++ {
			f.issue(t, n, "OWNER", "what issue "+strconv.Itoa(n)+" asks")
		}
		f.say(t, 11, "OWNER", "This should work differently.") // owed: T-1
		f.say(t, 12, "OWNER", "Why two of them?")              // answered: T-2
		f.say(t, 12, "OWNER", "factory: answer\n\nBecause there are two shops.")
		// T-3's issue 13 has no comment at all.
		f.say(t, 14, "OWNER", "Still open?") // closed: T-4
		f.close(t, 14)
		f.say(t, 15, "OWNER", "factory: answer\n\nYes.") // answered, then asked again: T-5, done
		f.say(t, 15, "OWNER", "And on Sundays?")
		f.say(t, 16, "OWNER", "Do it.") // T-6: any of the four forms is an answer
		f.say(t, 16, "OWNER", "factory: applied\n\nDone in a pull request.")
		// The factory's own comments are no one's: T-7's issue has them
		// alone, T-8's after an answer.
		f.say(t, 17, "OWNER", "<!-- factory:covered T-7 -->\nThe factory already has this request as T-7; it files no new item for it.")
		f.say(t, 18, "OWNER", "Colour?")
		f.say(t, 18, "OWNER", "factory: answer\n\nBlue.")
		f.say(t, 18, "OWNER", "<!-- factory:shipped T-8 -->\nShipped in https://forge.test/pr/8.")
		// T-9: the form is the first line; quoted further down it is none.
		f.say(t, 19, "OWNER", "You wrote:\n\nfactory: answer\n\nThat is not what I asked.")
		// The decision's issue is linked by the marker, in a comment that
		// also asks something.
		f.say(t, 20, "OWNER", "<!-- factory:covered D-1 -->\nWhy pence and not cents?")

		rows := f.rows(t)
		wantList(t, "the rows that owe a reply", nexts(rows, "sf-discuss"), []string{"D-1 #20", "T-1 #11", "T-5 #15", "T-9 #19"})
		own := map[string]any{}
		for _, r := range rows {
			if id, _ := r["id"].(string); r["next"] != "sf-discuss" {
				own[id] = r["state"]
			}
		}
		for id, want := range map[string]string{"T-1": "ready", "T-5": "done", "D-1": "proposed"} {
			if own[id] != want {
				t.Errorf("%s's own row beside its discussion reads %v, want %s", id, own[id], want)
			}
		}
		out, all, err := f.factory(t, "", "status")
		if err != nil {
			t.Fatalf("status: %v\n%s", err, all)
		}
		for _, id := range []string{"D-1", "T-1", "T-5", "T-9"} {
			if !regexp.MustCompile(`(?m)^` + id + ` .*\bsf-discuss\b`).MatchString(out) {
				t.Errorf("status has no sf-discuss row for %s:\n%s", id, out)
			}
		}
		if n := strings.Count(out, "sf-discuss"); n != 4 {
			t.Errorf("status names sf-discuss %d times, want 4:\n%s", n, out)
		}
	})

	t.Run("T-149 AC-1: with discussions off, or when the last trusted comment is a factory: answer, there is no such row and sf-discuss never runs", func(t *testing.T) {
		t.Parallel()
		f := discussSetup(t, discussOn, map[string]string{"docs/work-items/T-1.md": discussItem("T-1", "pending", "high", 11, `"AC-1 x"`)})
		f.issue(t, 11, "OWNER", "a request")
		f.say(t, 11, "OWNER", "This should work differently.")
		f.reply(t, "T-1", 11, "factory: answer\n\nIt does.")
		wantList(t, "discussions on", nexts(f.rows(t), "sf-discuss"), []string{"T-1 #11"})
		// Offline and on a failed listing: no rows, said once, no failure.
		failed := filepath.Join(f.gh, "issues.fail")
		plugWrite(t, failed, "")
		for _, args := range [][]string{{"--offline", "status"}, {"status"}} {
			_, all, err := f.factory(t, "", args...)
			if err != nil || strings.Contains(all, "sf-discuss") || strings.Count(all, "discussions not read") != 1 {
				t.Errorf("%v with no listing: %v, want no row and one line that the discussions were not read:\n%s", args, err, all)
			}
		}
		if err := os.Remove(failed); err != nil {
			t.Fatal(err)
		}
		never := func(what string) {
			t.Helper()
			wantList(t, what, nexts(f.rows(t), "sf-discuss"), []string{})
			if _, all, err := f.factory(t, "", "step", "T-1", "--step", "discuss"); err == nil {
				t.Errorf("%s: step T-1 --step discuss exited 0:\n%s", what, all)
			}
			_, _, _ = f.factory(t, "", "run", "--max", "1")
			if s := f.sessions(t); slices.Contains(s, "sf-discuss T-1") {
				t.Errorf("%s: a discussion session ran: %q", what, s)
			}
		}
		for _, off := range []string{discussOff, discussOff + "discussions: false\n", strings.Replace(discussOn, "github", "none", 1)} {
			f.base(t, map[string]string{".claude/factory.yml": off})
			never("with the adapter\n" + off)
		}
		f.base(t, map[string]string{".claude/factory.yml": discussOn})
		f.say(t, 11, "OWNER", "factory: answer\n\nIt does already.")
		never("with the comment answered")
		if p := f.posted(t); len(p) != 0 {
			t.Errorf("something was posted: %q", p)
		}
	})
}

func TestAcceptanceT149Reply(t *testing.T) {
	t.Parallel()
	files := map[string]string{
		"docs/work-items/T-1.md":      discussItem("T-1", "pending", "high", 11, `"AC-1 the till prints a kestrel receipt"`),
		"docs/work-items/T-1/plan.md": "# T-1 plan\n\nPrint it in the merlin stage. See D-2.\n",
		"docs/decisions/D-1.md":       discussDecision,
		"docs/decisions/D-2.md":       discussCited,
	}
	setup := func(t *testing.T) *discussFix {
		f := discussSetup(t, discussOn, files)
		f.issue(t, 11, "OWNER", "receipts, the magpie request")
		f.say(t, 11, "MEMBER", "Our customers want them on paper, says the plover.")
		f.say(t, 11, "OWNER", "Paper or mail? You \"decide\", says the \\lapwing.")
		f.issue(t, 12, "OWNER", "the ledger")
		f.say(t, 12, "OWNER", "<!-- factory:covered D-1 -->\nWhy pence, asks the dunlin?")
		return f
	}

	t.Run("T-149 AC-2: factory step on the row runs one session whose brief holds the item, its plan, the decisions it cites and the thread, and the reply is posted once on that issue; running the tools again posts nothing more", func(t *testing.T) {
		t.Parallel()
		f := setup(t)
		body := "factory: question\n\nPaper or \"mail\"?\n\n1. Paper (recommended)\n2. Mail, C:\\mail"
		f.reply(t, "T-1", 11, body)
		if _, all, err := f.factory(t, "", "step", "T-1", "--step", "discuss"); err != nil {
			t.Fatalf("step T-1 --step discuss: %v\n%s", err, all)
		}
		wantList(t, "the sessions", f.sessions(t), []string{"sf-discuss T-1"})
		p := f.prompt(t, 1)
		for _, w := range []string{"kestrel receipt", "merlin stage", "osprey rule", "magpie request", "says the plover", "says the \\lapwing"} {
			if !strings.Contains(p, w) {
				t.Errorf("the brief lacks %q:\n%s", w, p)
			}
		}
		if strings.Contains(p, "dunlin") {
			t.Errorf("T-1's brief holds D-1's thread:\n%s", p)
		}
		once := func(what string) {
			t.Helper()
			if got := f.posted(t); len(got) != 1 || !strings.HasPrefix(got[0], "#11 "+body) {
				t.Fatalf("%s: posted %q, want once, on #11:\n%s", what, got, body)
			}
		}
		once("after the step")
		// The tool again: with nothing left to post, and with the file back.
		if _, all, err := f.factory(t, "", "discuss", "T-1"); err != nil {
			t.Errorf("factory discuss T-1 with nothing to post: %v\n%s", err, all)
		}
		once("after the tool ran again")
		last := 1002 // the owner's comment the session read
		wt := filepath.Join(filepath.Dir(f.repo), "repo-worktrees", "T-1-discuss")
		plugWrite(t, filepath.Join(wt, "docs/work-items/T-1/discuss.json"), fmt.Sprintf(`{"issue":11,"read":%d,"body":%s}`, last, jsonLine(t, body)))
		_, _, _ = f.factory(t, "", "discuss", "T-1")
		once("after the tool ran again with the file put back")
		if err := os.RemoveAll(wt); err != nil {
			t.Fatal(err)
		}
		// The step again owes nothing, so no session runs.
		_, _, _ = f.factory(t, "", "step", "T-1", "--step", "discuss")
		wantList(t, "the sessions after the step again", f.sessions(t), []string{"sf-discuss T-1"})
		once("after the step ran again")
		// A new round whose session answers the comment already answered.
		f.say(t, 11, "OWNER", "Paper.")
		plugWrite(t, filepath.Join(f.out, "reply/T-1/read"), strconv.Itoa(last))
		_, _, _ = f.factory(t, "", "step", "T-1", "--step", "discuss")
		if n := len(f.sessions(t)); n != 2 {
			t.Errorf("%d sessions after a new comment, want 2", n)
		}
		once("after a session replied again to the comment already answered")
	})

	t.Run("T-149 AC-2: factory step on a decision's row briefs the decision and the one it cites, and posts on its own issue", func(t *testing.T) {
		t.Parallel()
		f := setup(t)
		f.reply(t, "D-1", 12, "factory: answer\n\nThe shop sells in pounds.")
		if _, all, err := f.factory(t, "", "step", "D-1", "--step", "discuss"); err != nil {
			t.Fatalf("step D-1 --step discuss: %v\n%s", err, all)
		}
		wantList(t, "the sessions", f.sessions(t), []string{"sf-discuss D-1"})
		p := f.prompt(t, 1)
		for _, w := range []string{"heron rule", "osprey rule", "asks the dunlin"} {
			if !strings.Contains(p, w) {
				t.Errorf("the brief lacks %q:\n%s", w, p)
			}
		}
		if got := f.posted(t); len(got) != 1 || !strings.HasPrefix(got[0], "#12 factory: answer\n\nThe shop sells in pounds.") {
			t.Errorf("posted %q, want the answer once on #12", got)
		}
	})

	t.Run("T-149 AC-2: a comment that arrives while the session runs is still owed after the reply is posted, and the next round reads it", func(t *testing.T) {
		t.Parallel()
		f := setup(t)
		f.reply(t, "T-1", 11, "factory: proposal\n\nPrint on paper.")
		writeComment(t, filepath.Join(f.out, "reply/T-1/late"), "OWNER", "Wait, mail it, says the wigeon.", time.Now())
		_, all, _ := f.factory(t, "", "step", "T-1", "--step", "discuss")
		if got := f.posted(t); len(got) != 1 {
			t.Fatalf("posted %q, want the one reply\n%s", got, all)
		}
		wantList(t, "the rows after a late comment", nexts(f.rows(t), "sf-discuss"), []string{"D-1 #12", "T-1 #11"})
		if _, all, err := f.factory(t, "", "step", "T-1", "--step", "discuss"); err != nil {
			t.Fatalf("the second round: %v\n%s", err, all)
		}
		if p := f.prompt(t, 2); !strings.Contains(p, "says the wigeon") {
			t.Errorf("the second round's brief lacks the late comment:\n%s", p)
		}
		if got := f.posted(t); len(got) != 2 {
			t.Errorf("posted %q, want a second reply", got)
		}
		wantList(t, "the rows after the second round", nexts(f.rows(t), "sf-discuss"), []string{"D-1 #12"})
	})

	for _, c := range []struct {
		name, body string
		issue      int
	}{
		{"with no form", "Sure, paper it is.", 11},
		{"with its form on a later line", "Hello.\n\nfactory: answer\n\nPaper.", 11},
		{"that says a change was applied, which nothing here does", "factory: applied\n\nEdited T-1.", 11},
		{"that names another item's open issue", "factory: answer\n\nPaper.", 12},
		{"that names an issue that is nobody's", "factory: answer\n\nPaper.", 99},
	} {
		t.Run("T-149 AC-2: a reply "+c.name+" is not posted, and the step says so", func(t *testing.T) {
			t.Parallel()
			f := setup(t)
			f.issue(t, 99, "OWNER", "something else")
			f.reply(t, "T-1", 11, c.body)
			plugWrite(t, filepath.Join(f.out, "reply/T-1/issue"), strconv.Itoa(c.issue))
			_, all, err := f.factory(t, "", "step", "T-1", "--step", "discuss")
			wantList(t, "the sessions", f.sessions(t), []string{"sf-discuss T-1"})
			if got := f.posted(t); len(got) != 0 {
				t.Errorf("posted %q, want nothing", got)
			}
			if err == nil || !regexp.MustCompile(`(?i)not posted|nothing (was )?posted|refus|first line|not one of|does not start`).MatchString(all) {
				t.Errorf("the step (%v) does not say the reply was not posted:\n%s", err, all)
			}
			wantList(t, "the rows", nexts(f.rows(t), "sf-discuss"), []string{"D-1 #12", "T-1 #11"})
		})
	}
}

func TestAcceptanceT149Strangers(t *testing.T) {
	t.Parallel()

	t.Run("T-149 AC-3: a comment by an author who is not an owner, member or collaborator starts no session, is in no brief, and does not count as an answer", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{}
		for i := 1; i <= 9; i++ {
			id := fmt.Sprintf("T-%d", i)
			files["docs/work-items/"+id+".md"] = discussItem(id, "pending", "medium", 10+i, `"AC-1 x"`)
		}
		files["docs/work-items/T-8.md"] = strings.Replace(files["docs/work-items/T-8.md"], "issue: 18\n", "", 1)
		f := discussSetup(t, discussOn, files)
		for n := 11; n <= 19; n++ {
			f.issue(t, n, "OWNER", "a request")
		}
		f.issue(t, 14, "NONE", "zorble the issue itself")
		// A stranger's comment alone owes nothing.
		f.say(t, 11, "NONE", "zorble one")
		f.say(t, 12, "CONTRIBUTOR", "zorble two")
		f.say(t, 13, "FIRST_TIME_CONTRIBUTOR", "zorble three")
		// A member's and a collaborator's do.
		f.say(t, 14, "MEMBER", "a member asks")
		f.say(t, 15, "COLLABORATOR", "a collaborator asks")
		// A stranger's answer is none, and a flood hides nobody.
		f.say(t, 16, "OWNER", "the owner asks")
		f.say(t, 16, "CONTRIBUTOR", "factory: answer\n\nzorble four")
		f.say(t, 17, "OWNER", "the owner asks before the flood")
		for i := range 110 {
			f.say(t, 17, "NONE", fmt.Sprintf("zorble flood %d", i))
		}
		// A stranger's marker links no issue to an item.
		f.say(t, 18, "NONE", "<!-- factory:covered T-8 -->\nzorble five")
		f.say(t, 18, "OWNER", "who is this?")
		// A stranger's comment after an answer owes nothing.
		f.say(t, 19, "OWNER", "the owner asked")
		f.say(t, 19, "OWNER", "factory: answer\n\nYes.")
		f.say(t, 19, "NONE", "zorble six")

		wantList(t, "the rows that owe a reply", nexts(f.rows(t), "sf-discuss"), []string{"T-4 #14", "T-5 #15", "T-6 #16", "T-7 #17"})
		_, _, _ = f.factory(t, "", "step", "T-1", "--step", "discuss")
		if s := f.sessions(t); len(s) != 0 {
			t.Errorf("a stranger's comment started %q", s)
		}
		for i := 4; i <= 7; i++ {
			f.reply(t, fmt.Sprintf("T-%d", i), 10+i, "factory: answer\n\nYes.")
		}
		_, all, _ := f.factory(t, "", "run", "--max", "4")
		got := f.sessions(t)
		slices.Sort(got)
		wantList(t, "the run's first four sessions", got, []string{"sf-discuss T-4", "sf-discuss T-5", "sf-discuss T-6", "sf-discuss T-7"})
		for i := range got {
			if p := f.prompt(t, i+1); strings.Contains(p, "zorble") {
				t.Errorf("a brief holds a stranger's words:\n%s", p)
			}
		}
		if n := len(f.posted(t)); n != 4 {
			t.Errorf("%d replies posted, want 4\n%s", n, all)
		}
	})
}

// heldRepo has T-1 first in the order and T-2 after it, whose [tried]
// criterion a person's queue of one lets start only while nothing counts
// toward that queue. T-1's issue 11 ends on reply, posted three days ago.
func heldRepo(t *testing.T, inFlight bool, reply string) (f *discussFix, at time.Time) {
	t.Helper()
	f = discussSetup(t, discussOn+"person_queue: 1\n", map[string]string{
		"docs/work-items/T-1.md": discussItem("T-1", "pending", "high", 11, `"AC-1 x"`),
		"docs/work-items/T-2.md": strings.Replace(discussItem("T-2", "pending", "low", 0, `"AC-1 x", "AC-2 [tried] look at it"`), "issue: 0\n", "", 1),
	})
	if inFlight {
		f.claim(t, "T-1", discussItem("T-1", "in-progress", "high", 11, `"AC-1 x"`))
	}
	at = time.Now().Add(-73 * time.Hour).UTC().Truncate(time.Second)
	f.issue(t, 11, "OWNER", "a request")
	f.sayAt(t, 11, "OWNER", "This should work differently.", at.Add(-time.Hour))
	f.sayAt(t, 11, "OWNER", reply, at)
	return f, at
}

func TestAcceptanceT149Hold(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, reply string
		inFlight    bool
	}{
		{"a factory: question on a ready item", "factory: question\n\nPaper or mail?", false},
		{"a factory: proposal on an item in flight", "factory: proposal\n\nAC-1 becomes: x on paper.", true},
	} {
		t.Run("T-149 AC-4: after "+c.name+", status shows the row waiting on a person with its age, run starts no step on that item and goes on to the next, and factory step by hand still runs", func(t *testing.T) {
			t.Parallel()
			f, at := heldRepo(t, c.inFlight, c.reply)
			rows := f.rows(t)
			wantList(t, "the rows that owe a reply", nexts(rows, "sf-discuss"), []string{})
			wantList(t, "the rows that wait on a person", nexts(rows, "person"), []string{"T-1 #11"})
			for _, r := range rows {
				if r["next"] != "person" {
					continue
				}
				s, _ := r["waiting_since"].(string)
				if got, err := time.Parse(time.RFC3339, s); err != nil || !got.Equal(at) {
					t.Errorf("waiting_since %q, want the reply's %s", s, at.Format(time.RFC3339))
				}
			}
			out, _, _ := f.factory(t, "", "status")
			if !regexp.MustCompile(`(?m)^T-1 .*\bperson\b.*waiting: 3d`).MatchString(out) {
				t.Errorf("status shows no T-1 row waiting on a person for 3d:\n%s", out)
			}
			// A stranger's comment lifts nothing.
			f.say(t, 11, "NONE", "paper, please")
			_, all, err := f.factory(t, "", "run", "--max", "5")
			if err != nil {
				t.Errorf("run: %v\n%s", err, all)
			}
			s := f.sessions(t)
			if got := ofID(s, "T-1"); len(got) != 0 {
				t.Errorf("the run started %q on the item the owner was asked about\n%s", got, all)
			}
			if len(ofID(s, "T-2")) == 0 {
				t.Errorf("the run did not go on to T-2: sessions %q\n%s", s, all)
			}
			_, all, _ = f.factory(t, "", "step", "T-1")
			got := ofID(f.sessions(t), "T-1")
			if len(got) != 1 || got[0] == "sf-discuss T-1" {
				t.Errorf("factory step T-1 by hand ran %q, want the item's own step once\n%s", got, all)
			}
		})
	}

	t.Run("T-149 AC-4: a new trusted comment makes the reply owed again", func(t *testing.T) {
		t.Parallel()
		f, _ := heldRepo(t, false, "factory: question\n\nPaper or mail?")
		wantList(t, "the rows that wait on a person", nexts(f.rows(t), "person"), []string{"T-1 #11"})
		f.say(t, 11, "COLLABORATOR", "Paper.")
		rows := f.rows(t)
		wantList(t, "the rows that owe a reply", nexts(rows, "sf-discuss"), []string{"T-1 #11"})
		wantList(t, "the rows that wait on a person", nexts(rows, "person"), []string{})
		f.reply(t, "T-1", 11, "factory: answer\n\nPaper it is.")
		_, all, _ := f.factory(t, "", "run", "--max", "2")
		s := f.sessions(t)
		if len(s) != 2 || s[0] != "sf-discuss T-1" || s[1] == "sf-discuss T-1" || !strings.HasSuffix(s[1], " T-1") {
			t.Errorf("sessions %q, want the reply, then T-1's own step\n%s", s, all)
		}
	})

	t.Run("T-149 AC-4: closing the issue removes the row and the hold", func(t *testing.T) {
		t.Parallel()
		f, _ := heldRepo(t, true, "factory: proposal\n\nAC-1 becomes: x on paper.")
		wantList(t, "the rows that wait on a person", nexts(f.rows(t), "person"), []string{"T-1 #11"})
		f.close(t, 11)
		rows := f.rows(t)
		wantList(t, "the rows that owe a reply", nexts(rows, "sf-discuss"), []string{})
		wantList(t, "the rows that wait on a person", nexts(rows, "person"), []string{})
		_, all, _ := f.factory(t, "", "run", "--max", "1")
		if s := f.sessions(t); len(s) != 1 || !strings.HasSuffix(s[0], " T-1") || s[0] == "sf-discuss T-1" {
			t.Errorf("sessions %q, want T-1's own step\n%s", s, all)
		}
	})
}

// replyRepo has T-1 in flight and first in the order, T-2 ready, and T-3,
// last, whose issue 13 ends on the owner's comment; T-3's own [tried]
// criterion would hold it under a full person's queue.
func replyRepo(t *testing.T, adapter string, more map[string]string) *discussFix {
	t.Helper()
	files := map[string]string{
		"docs/work-items/T-1.md": discussItem("T-1", "pending", "high", 11, `"AC-1 x"`),
		"docs/work-items/T-2.md": discussItem("T-2", "pending", "medium", 12, `"AC-1 x"`),
		"docs/work-items/T-3.md": discussItem("T-3", "pending", "low", 13, `"AC-1 x", "AC-2 [tried] look at it"`),
		"docs/decisions/D-1.md":  discussDecision,
		"docs/decisions/D-2.md":  discussCited,
	}
	for p, b := range more {
		files[p] = b
	}
	f := discussSetup(t, adapter, files)
	f.claim(t, "T-1", discussItem("T-1", "in-progress", "high", 11, `"AC-1 x"`))
	for n := 11; n <= 13; n++ {
		f.issue(t, n, "OWNER", "a request")
	}
	f.say(t, 13, "OWNER", "This should work differently.")
	f.reply(t, "T-3", 13, "factory: answer\n\nIt does.")
	return f
}

// owesTwo adds D-1's discussion, on issue 14, to a replyRepo.
func owesTwo(t *testing.T, f *discussFix) {
	t.Helper()
	f.issue(t, 14, "OWNER", "the ledger")
	f.say(t, 14, "OWNER", "<!-- factory:covered D-1 -->\nWhy pence?")
	f.reply(t, "D-1", 14, "factory: answer\n\nThe shop sells in pounds.")
}

func TestAcceptanceT149RunAnswersFirst(t *testing.T) {
	t.Parallel()

	t.Run("T-149 AC-6: factory run takes the rows that owe a reply before any other, an item in flight and an issue to file included, then goes on with the rest", func(t *testing.T) {
		t.Parallel()
		f := replyRepo(t, discussOn+"inbox: {}\n", nil)
		owesTwo(t, f)
		f.issue(t, 15, "OWNER", "a request no item names")
		_, all, _ := f.factory(t, "", "run", "--max", "10")
		s := f.sessions(t)
		if len(s) < 4 {
			t.Fatalf("sessions %q, want two replies and then the rest\n%s", s, all)
		}
		first := slices.Clone(s[:2])
		slices.Sort(first)
		wantList(t, "the first two sessions", first, []string{"sf-discuss D-1", "sf-discuss T-3"})
		for _, x := range s[2:] {
			if strings.HasPrefix(x, "sf-discuss") {
				t.Errorf("a discussion ran again: %q", s)
			}
		}
		at := func(id string) int {
			return slices.IndexFunc(s, func(x string) bool { return strings.HasSuffix(x, " "+id) })
		}
		if at("T-1") < 0 || at("T-2") < at("T-1") {
			t.Errorf("sessions %q, want T-1, in flight, then T-2 after the replies\n%s", s, all)
		}
		if n := len(f.posted(t)); n != 2 {
			t.Errorf("%d replies posted, want 2: %q", n, f.posted(t))
		}
	})

	t.Run("T-149 AC-6: a discussion whose step got stuck is skipped for the rest of that run, which goes on with the other items", func(t *testing.T) {
		t.Parallel()
		f := replyRepo(t, discussOn, nil)
		if err := os.RemoveAll(filepath.Join(f.out, "reply/T-3")); err != nil { // its session writes no reply
			t.Fatal(err)
		}
		_, all, err := f.factory(t, "", "run", "--max", "10")
		if err != nil {
			t.Errorf("run: %v\n%s", err, all)
		}
		s := f.sessions(t)
		if len(s) == 0 || s[0] != "sf-discuss T-3" {
			t.Errorf("sessions %q, want the reply first", s)
		}
		// The owner's words are still unread, so T-3's own step waits too.
		wantList(t, "T-3's sessions", ofID(s, "T-3"), []string{"sf-discuss T-3"})
		if len(ofID(s, "T-1")) != 1 || len(ofID(s, "T-2")) != 1 {
			t.Errorf("sessions %q, want one on T-1 and one on T-2\n%s", s, all)
		}
	})

	t.Run("T-149 AC-6: while the run is paused it starts no reply, and once resumed the reply is first", func(t *testing.T) {
		t.Parallel()
		f := replyRepo(t, discussOn, nil)
		f.base(t, map[string]string{".claude/factory-paused": "paused by a test\n"})
		_, all, _ := f.factory(t, "run paused on", "run", "--max", "1")
		if s := f.sessions(t); len(s) != 0 || !strings.Contains(all, "run paused on") {
			t.Errorf("a paused run started %q\n%s", s, all)
		}
		f.base(t, map[string]string{".claude/factory-paused": ""})
		_, all, _ = f.factory(t, "", "run", "--max", "1")
		if s := f.sessions(t); !slices.Equal(s, []string{"sf-discuss T-3"}) {
			t.Errorf("after the resume the run started %q, want the reply\n%s", s, all)
		}
	})

	for _, c := range []struct {
		name, adapter, until string
		args                 []string
	}{
		{"its --budget", discussOn, "", []string{"run", "--budget", "0.05"}},
		{"the adapter's daily budget", discussOn + "budget: {daily_usd: 0.1}\n", "waiting until", []string{"run"}},
	} {
		t.Run("T-149 AC-6: once "+c.name+" is spent the run starts no second reply", func(t *testing.T) {
			t.Parallel()
			f := replyRepo(t, c.adapter, nil)
			owesTwo(t, f)
			_, all, _ := f.factory(t, c.until, c.args...)
			if s := f.sessions(t); len(s) != 1 || !strings.HasPrefix(s[0], "sf-discuss ") {
				t.Errorf("sessions %q, want one reply and nothing after the budget\n%s", s, all)
			}
			if n := len(f.posted(t)); n != 1 {
				t.Errorf("%d replies posted, want 1\n%s", n, all)
			}
		})
	}

	t.Run("T-149 AC-6: a full person_queue never holds a reply back", func(t *testing.T) {
		t.Parallel()
		f := replyRepo(t, discussOn+"person_queue: 1\n", map[string]string{
			"docs/work-items/T-9.md": strings.Replace(discussItem("T-9", "done", "low", 0, `"AC-1 x", "AC-2 [tried] look at it"`), "issue: 0\n", "", 1),
		})
		if q := nexts(f.rows(t), "person"); len(q) != 1 || !strings.HasPrefix(q[0], "T-9 ") {
			t.Fatalf("the person's queue is %q, want T-9's try", q)
		}
		_, all, _ := f.factory(t, "", "run", "--max", "10")
		s := f.sessions(t)
		if len(s) == 0 || s[0] != "sf-discuss T-3" {
			t.Errorf("sessions %q, want the reply first\n%s", s, all)
		}
		// The queue still holds T-3's own start, as before (D-164).
		wantList(t, "T-3's sessions", ofID(s, "T-3"), []string{"sf-discuss T-3"})
	})
}
