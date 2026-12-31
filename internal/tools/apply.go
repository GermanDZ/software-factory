package tools

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/internal/state"
)

// NewItemFile is where a done item's discussion writes the item that
// follows it, with NEW for its id (T-150).
func NewItemFile(itemsDir, id string) string { return path.Join(itemsDir, id, "new-item.md") }

// replyRefused is an applied reply the session can mend: it is told why,
// and the reply is not posted.
type replyRefused struct{ msg string }

func (r *replyRefused) Error() string { return r.msg }

func refuseReply(format string, a ...any) error { return &replyRefused{fmt.Sprintf(format, a...)} }

// notApplied is an agreed change the owner has to hear about: it becomes
// the reply posted, a question, which keeps the item held.
type notApplied struct {
	why   string
	paths []string
	// newer: a comment no reply has read is why. The reply is then an
	// answer, since nothing is asked and the next one is already owed.
	newer bool
}

func (n *notApplied) Error() string { return "not applied: " + n.why }

// maxNamed bounds the paths a reply names.
const maxNamed = 10

// reply is the comment that says the change was not applied. A path is the
// session's text: it can close no code span and open no factory marker.
func (n *notApplied) reply() string {
	if n.newer {
		return "factory: answer\n\nThe agreed change was not applied yet: " + n.why
	}
	var b strings.Builder
	b.WriteString("factory: question\n\nThe agreed change was not applied: " + n.why + "\n")
	for i, p := range n.paths {
		if i == 0 {
			b.WriteString("\n")
		}
		if i == maxNamed {
			fmt.Fprintf(&b, "- and %d more\n", len(n.paths)-i)
			break
		}
		if strings.ContainsFunc(p, func(r rune) bool { return r < ' ' || r == '`' || r == 0x7f }) {
			p = strings.ReplaceAll(strconv.Quote(p), "`", "'")
		}
		b.WriteString("- `" + strings.ReplaceAll(p, "<!--", "<!") + "`\n")
	}
	b.WriteString("\nNothing was pushed or merged. Should the factory try again? Answer here, with anything it should do differently, and it does; close the issue to drop the change.")
	return b.String()
}

// applying is one agreed change on its way from the session's worktree to
// a commit.
type applying struct {
	env     Env
	e       *state.Engine // read after a fetch
	id, wt  string
	reply   DiscussReply
	issue   state.Issue
	comment state.IssueComment // the newest the reply read
	newer   bool               // a person said more since, and no reply read it
	remote  string
}

// apply commits what an applied reply's session changed in its worktree
// wt, where the id stands now, and answers the comment to post (T-150,
// D-272 §4): the session's with the link, or, for a change it does not
// apply, a question saying why. The session commits nothing itself. A
// *replyRefused is the session's to mend; any other error leaves the reply
// in place, so the next step finishes it with no session. The commit names
// the comment it answers, so a rerun applies nothing twice.
func apply(env Env, wt string, r DiscussReply, d state.Discussion) (string, error) {
	c := applying{env: env, id: env.Vars.ID, wt: wt, reply: r, issue: d.Issue, remote: remoteOf(env.Engine.Adapter.Base)}
	if c.remote == "" {
		return "", fmt.Errorf("base %s names no remote", env.Engine.Adapter.Base)
	}
	i := slices.IndexFunc(d.Issue.Comments, func(m state.IssueComment) bool { return m.ID == r.Read })
	if i < 0 {
		return "", refuseReply("`read` is %d, which is no comment on issue #%d", r.Read, r.Issue)
	}
	c.comment = d.Issue.Comments[i]
	if err := c.busy(); err != nil {
		return "", err
	}
	e, done, err := freshEngine(env)
	if err != nil {
		return "", err
	}
	defer done()
	c.e = e
	for _, m := range d.Issue.Comments {
		c.newer = c.newer || m.ID > r.Read && d.Unread(m.ID)
	}
	link, err := c.run()
	var no *notApplied
	if errors.As(err, &no) {
		fmt.Fprintf(env.Stdout, "discuss: %v\n", no)
		return no.reply(), nil
	}
	if err != nil {
		return "", err
	}
	return r.Body + "\n\n" + link, nil
}

func (c *applying) busy() error {
	if c.env.Busy == nil {
		return nil
	}
	if err := c.env.Busy(c.id); err != nil {
		return fmt.Errorf("the change waits: %w", err)
	}
	return nil
}

func (c *applying) trailer() string {
	return fmt.Sprintf("%s #%d to %d", c.id, c.reply.Issue, c.reply.Read)
}

// agreedBranch is the branch the change goes to the base on.
func (c *applying) agreedBranch() string {
	n := c.reply.Read
	if n == 0 {
		n = int64(c.reply.Issue)
	}
	return state.AgreedBranch(c.id, n)
}

const trailerKey = "Factory-Discussion"

func (c *applying) title() string {
	return fmt.Sprintf("docs(%s): apply the change agreed on issue #%d", c.id, c.reply.Issue)
}

// run is apply once the repository is read: it answers the line that links
// what was done.
func (c *applying) run() (string, error) {
	e, id := c.e, c.id
	s, err := e.Of(id)
	if err != nil {
		return "", err
	}
	if note, failed := state.LookupFailed(s); failed {
		return "", errors.New(note) // claimed or merged: not known
	}
	ref, branch := e.Ref(id)
	claimed := ref != e.Adapter.Base && !e.IsDecision(id)
	base := e.Adapter.Base // where a change to no item's branch goes
	if !claimed {
		branch = c.agreedBranch()
		if ref = e.ReadAt(id); !e.IsDecision(id) {
			base = ref
		}
	}

	sha, err := c.appliedAt()
	if err != nil {
		return "", err
	}
	if sha != "" { // an earlier step committed it, and then the forge failed
		if hasRef(c.env.Root, "refs/remotes/"+c.remote+"/"+c.agreedBranch()) {
			return c.pullRequest(c.agreedBranch(), base)
		}
		return c.commitLink(sha), nil
	}

	if c.newer { // it may take the agreement back: the next reply reads it
		return "", &notApplied{why: "a newer comment came while it was being written, and the next reply reads that one first.", newer: true}
	}

	tip, err := commitOf(c.env.Root, ref)
	if err != nil {
		return "", err
	}
	start, err := git(c.wt, "merge-base", "HEAD", tip)
	if err != nil {
		return "", err
	}
	changed, err := changedPaths(c.wt, strings.TrimSpace(string(start)))
	if err != nil {
		return "", err
	}
	delete(changed, filepath.ToSlash(DiscussFile(e.Adapter.ItemsDir, id)))
	if err := c.inside(changed); err != nil {
		return "", err
	}
	if p, ok := e.AgreedPending(id); ok {
		return "", &notApplied{why: "an earlier change agreed here still waits in " + p.Where() + ". Merge or close that one first."}
	}

	var edits []FileEdit
	switch {
	case e.IsDecision(id):
		edits, err = c.decision(changed)
	case s.State == state.Done:
		edits, err = c.newItem(changed)
	default:
		edits, err = c.item(changed, strings.TrimSpace(string(start)), ref, claimed)
	}
	if err != nil {
		return "", err
	}
	from := tip
	if !claimed {
		if from, err = commitOf(c.env.Root, base); err != nil {
			return "", err
		}
	} else if err := c.checkout(branch, edits); err != nil {
		return "", err
	}
	if err := c.busy(); err != nil { // again: the reads above took a while
		return "", err
	}
	sha, err = CommitOnRef(c.env.Root, from, edits, c.title()+"\n\n"+trailerKey+": "+c.trailer()+"\n")
	if err != nil {
		return "", err
	}
	// Never forced: a branch that moved since it was read refuses it, and
	// the next step reads it again.
	if err := PushSHA(c.env.Root, c.remote, sha, branch); err != nil {
		return "", err
	}
	if !claimed {
		fmt.Fprintf(c.env.Stdout, "discuss: pushed %s\n", branch)
		return c.pullRequest(branch, base)
	}
	fmt.Fprintf(c.env.Stdout, "discuss: committed %s on %s\n", short7(sha), branch)
	if err := c.follow(branch, sha); err != nil {
		fmt.Fprintf(c.env.Stderr, "discuss: this clone's %s is behind the pushed one: %v\n", branch, err)
	}
	return c.commitLink(sha), nil
}

// appliedAt is the commit on the origin that already answers this comment,
// "" for none.
func (c *applying) appliedAt() (string, error) {
	out, err := git(c.env.Root, "log", "--remotes="+c.remote, "--fixed-strings", "--grep="+trailerKey+": "+c.trailer(),
		"--format=%H%x00%(trailers:key="+trailerKey+",valueonly)%x01")
	if err != nil {
		return "", err
	}
	for _, l := range strings.Split(string(out), "\x01") {
		sha, trailers, _ := strings.Cut(strings.TrimSpace(l), "\x00")
		if slices.Contains(strings.Split(trailers, "\n"), c.trailer()) {
			return sha, nil
		}
	}
	return "", nil
}

func (c *applying) pullRequest(branch, base string) (string, error) {
	who := "you merge it"
	if c.e.MergesSelf() {
		who = "the factory merges it once its checks are green"
	}
	where := ""
	if pr, err := c.e.PullRequest(branch); err == nil && pr != nil {
		where = pr.URL
	} else {
		_, into, err := BaseRemote(base)
		if err != nil {
			return "", err
		}
		if where, err = OpenPR(c.env.Root, c.env.Environ, c.e.Adapter.Forge, Shipment{Branch: branch, Base: into, Title: c.title(),
			Body: "The change to " + c.id + " its owner agreed to in " + c.comment.URL + ".\n\nIt touches work items and decisions only; " + who + ". Close it to drop the change.\n"}); err != nil {
			return "", err
		}
	}
	return "Applied in " + where + ": " + who + ".", nil
}

func (c *applying) commitLink(sha string) string {
	link := sha
	if repo, ok := strings.CutSuffix(c.issue.URL, "/issues/"+strconv.Itoa(c.issue.Number)); ok {
		link = repo + "/commit/" + sha
	}
	return "Applied in " + link + "."
}

// commitOf is the commit ref names now.
func commitOf(dir, ref string) (string, error) {
	out, err := git(dir, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
	return strings.TrimSpace(string(out)), err
}

// noFilters are the options that turn off every filter the repository's
// config names, for a git command that reads files a session left: a filter
// is a command, a session may write config and attributes, and git would
// run it with the operator's credentials (as a hook, BUG-034). A file
// nobody touched still reads unchanged, from the index.
func noFilters(dir string) ([]string, error) {
	out, err := git(dir, "config", "--name-only", "-z", "--get-regexp", `^filter\.`)
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) { // 1: there is none
		return nil, err
	}
	var args []string
	for _, key := range strings.Split(string(out), "\x00") {
		i := strings.LastIndex(key, ".")
		if i < 0 {
			continue
		}
		name := key[:i]
		if strings.ContainsAny(name, "=\n") { // -c cannot name it
			return nil, fmt.Errorf("the repository's git config has a filter named %q, which cannot be turned off", name)
		}
		args = append(args, "-c", name+".clean=", "-c", name+".smudge=", "-c", name+".process=", "-c", name+".required=false")
	}
	return args, nil
}

// changedPaths is every path of the worktree wt that is not what commit
// start holds, tracked or not, a commit made there since included, and
// whether what stands there now is a regular file. Ignored files are left
// out.
func changedPaths(wt, start string) (map[string]bool, error) {
	args, err := noFilters(wt)
	if err != nil {
		return nil, err
	}
	tracked, err := git(wt, append(args, "-c", "core.fsmonitor=false", "diff", "--no-ext-diff", "--ignore-submodules=dirty", "--no-renames", "--name-only", "-z", start, "--")...)
	if err != nil {
		return nil, err
	}
	others, err := git(wt, "-c", "core.fsmonitor=false", "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, p := range strings.Split(string(tracked)+string(others), "\x00") {
		if p == "" {
			continue
		}
		fi, err := os.Lstat(filepath.Join(wt, filepath.FromSlash(p)))
		out[p] = err == nil && fi.Mode().IsRegular() && noSymlinkBelow(wt, p) == nil
	}
	return out, nil
}

// inside refuses a change to any path outside the items and the decisions
// directories, or one that puts something else than a file there.
func (c *applying) inside(changed map[string]bool) error {
	dirs := []string{itemsDir(c.e.Adapter)}
	names := "the work items"
	if d := c.e.DecisionsDir(); d != "" {
		dirs, names = append(dirs, d+"/"), names+" and decisions"
	}
	var bad []string
	for p, regular := range changed {
		in := slices.ContainsFunc(dirs, func(d string) bool { return strings.HasPrefix(p, d) })
		_, err := os.Lstat(filepath.Join(c.wt, filepath.FromSlash(p)))
		if !in || !regular && err == nil {
			bad = append(bad, p)
		}
	}
	if len(bad) == 0 {
		return nil
	}
	slices.Sort(bad)
	return &notApplied{why: "the session also changed what a discussion may not, since an agreed change edits files of " + names + " only.", paths: bad}
}

// only refuses a change to any path but want ("" for none).
func only(changed map[string]bool, want, says string) error {
	var bad []string
	for p := range changed {
		if p != want {
			bad = append(bad, p)
		}
	}
	if len(bad) == 0 {
		return nil
	}
	slices.Sort(bad)
	return refuseReply("%s; put back %s", says, strings.Join(bad, ", "))
}

func (c *applying) read(rel string) ([]byte, error) {
	if err := noSymlinkBelow(c.wt, rel); err != nil {
		return nil, refuseReply("%v", err)
	}
	b, err := os.ReadFile(filepath.Join(c.wt, filepath.FromSlash(rel)))
	if err != nil {
		return nil, refuseReply("%s is not there: %v", rel, err)
	}
	return b, nil
}

// decision is the edits for a discussed decision: the owner's new one, and
// the old one superseded.
func (c *applying) decision(changed map[string]bool) ([]FileEdit, error) {
	if err := only(changed, "", "a decision's discussion edits no file: the factory writes the new decision from the reply's `decision`"); err != nil {
		return nil, err
	}
	if c.reply.Decision == "" {
		return nil, refuseReply("the reply applies a change to %s and gives no `decision`, the new one's text", c.id)
	}
	d, old, err := decisionToSupersede(c.e, c.id)
	if err != nil {
		return nil, refuseReply("%v", err)
	}
	add, err := c.settled(c.id)
	return append(add, FileEdit{Path: d.Path, Body: old}), err
}

// settled is the owner's decision the reply gives, as a file; none when it
// gives none. supersedes is the decision it replaces, "" for none.
func (c *applying) settled(supersedes string) ([]FileEdit, error) {
	text := c.reply.Decision
	if text == "" {
		return nil, nil
	}
	if c.e.DecisionsDir() == "" {
		return nil, refuseReply("this repository keeps no decision files, so the reply can give no `decision`: write the call in the item's Notes")
	}
	id, err := NextID(c.e, "D")
	if err != nil {
		return nil, err
	}
	date := c.comment.At.UTC().Format("2006-01-02")
	return []FileEdit{OwnerDecision{ID: id, Title: TitleOf(text), Date: date,
		By:      fmt.Sprintf("%s (owner), %s, on issue #%d: %s", c.comment.Author, date, c.reply.Issue, c.comment.URL),
		Context: fmt.Sprintf("Settled in the discussion of %s on issue #%d.", c.id, c.reply.Issue),
		Text:    text, Supersedes: supersedes}.edit(c.e)}, nil
}

var (
	newIDLine  = regexp.MustCompile(`(?m)^id:[ \t]*["']?NEW["']?[ \t]*\r?$`)
	newHeading = regexp.MustCompile(`(?m)^#[ \t].*$`)
	newWord    = regexp.MustCompile(`\bNEW\b`)
)

// newItem is the edits for a done item: a new item that names it, under
// the next id of its prefix. The done item's own file never changes.
func (c *applying) newItem(changed map[string]bool) ([]FileEdit, error) {
	a := c.e.Adapter
	rel := NewItemFile(path.Clean(a.ItemsDir), c.id)
	if err := only(changed, rel, c.id+" is done, so its change is a new item in "+rel+" and nothing else"); err != nil {
		return nil, err
	}
	if _, ok := changed[rel]; !ok {
		return nil, refuseReply("nothing changed: %s is done, so its change is a new item in %s", c.id, rel)
	}
	b, err := c.read(rel)
	if err != nil {
		return nil, err
	}
	if !regexp.MustCompile(`(^|[^A-Za-z0-9-])` + regexp.QuoteMeta(c.id) + `([^0-9]|$)`).Match(b) {
		return nil, refuseReply("%s does not name %s, the item it follows", rel, c.id)
	}
	text := state.ItemText(b)
	front := b[:len(b)-len(text)]
	if !newIDLine.Match(front) {
		return nil, refuseReply("%s: its frontmatter has no `id: NEW`, which the factory replaces", rel)
	}
	prefix, _, _ := strings.Cut(c.id, "-")
	id, err := NextID(c.e, prefix)
	if err != nil {
		return nil, err
	}
	front = newIDLine.ReplaceAll(front, []byte("id: "+id))
	if loc := newHeading.FindIndex(text); loc != nil {
		head := newWord.ReplaceAll(text[loc[0]:loc[1]], []byte(id))
		text = slices.Concat(text[:loc[0]], head, text[loc[1]:])
	}
	b = slices.Concat(front, text)
	for _, kv := range [][2]string{{"status", "pending"}, {"issue", strconv.Itoa(c.reply.Issue)}} {
		if b, err = withFront(rel, b, kv[0], kv[1]); err != nil {
			return nil, refuseReply("%v", err)
		}
	}
	it, err := items.ParseAs(id, b)
	if err != nil {
		return nil, refuseReply("%s is not a work item: %v", rel, err)
	}
	add, err := c.settled("")
	return append(add, FileEdit{Path: newItemPath(a, id, it.Title), Body: b}), err
}

// item is the edits for an item still to do: its file, the owner's
// decision when the reply gives one, and what the change outdates, the
// plan where nothing is built and the verdicts, with a build owed, where
// something is.
func (c *applying) item(changed map[string]bool, start, ref string, claimed bool) ([]FileEdit, error) {
	e, id := c.e, c.id
	rel := e.ItemPath(start, id)
	if err := only(changed, rel, "the discussion of "+id+" edits "+rel+" and nothing else"); err != nil {
		return nil, err
	}
	if len(changed) == 0 && c.reply.Decision == "" {
		return nil, refuseReply("the reply says a change was applied, and nothing changed: edit %s in this worktree", rel)
	}
	was, _ := e.Show(start, rel)
	now, ok := e.Show(ref, e.ItemPath(ref, id))
	if !ok {
		return nil, fmt.Errorf("%s has no file at %s", id, ref)
	}
	body, err := c.read(rel)
	if err != nil {
		return nil, err
	}
	old, err := items.ParseAs(id, was)
	if err != nil {
		return nil, &notApplied{why: rel + " does not parse as it stands (" + err.Error() + "), so a person mends it first."}
	}
	it, err := items.ParseAs(id, body)
	if err != nil {
		return nil, refuseReply("%s does not parse as the session left it: %v", rel, err)
	}
	if it.Issue != old.Issue {
		return nil, refuseReply("%s changes `issue:` from %d to %d; the discussion would lose its item", rel, old.Issue, it.Issue)
	}
	if it.Status != old.Status && it.Status != "parked" && (old.Status != "parked" || it.Status != "pending") {
		return nil, refuseReply("%s changes `status:` from %s to %s; a discussion only parks an item, or takes it back to pending", rel, old.Status, it.Status)
	}
	if !bytes.Equal(was, now) {
		if !bytes.Equal(state.WithoutStatus(was), state.WithoutStatus(now)) {
			return nil, &notApplied{why: id + " changed while the reply was written, so the agreed text may no longer fit it.", paths: []string{rel}}
		}
		cur, err := items.ParseAs(id, now) // claimed or shipped meanwhile
		if err != nil {
			return nil, err
		}
		if it.Status == old.Status {
			if body, err = withFront(rel, body, "status", cur.Status); err != nil {
				return nil, err
			}
			it.Status = cur.Status
		}
	}
	if err := c.renumbered(ref, old, it); err != nil {
		return nil, err
	}

	outdates := c.reply.Decision != "" || !sameLines(old.Acceptance, it.Acceptance) || !bytes.Equal(state.ItemText(was), state.ItemText(body))
	var more []FileEdit
	remove := func(rel string) {
		if _, ok := e.FileSize(ref, rel); ok {
			more = append(more, FileEdit{Path: rel, Remove: true})
		}
	}
	record := func(rec state.Agreed) {
		more = append(more, FileEdit{Path: e.AgreedPath(id), Body: c.record(ref, rec)})
	}
	switch {
	case !outdates:
	case claimed && e.HasWork(ref, id):
		remove(e.Adapter.ItemsDir + "/" + id + "/judgments/tests.md")
		remove(e.Adapter.ItemsDir + "/" + id + "/judgments/merge.md")
		record(state.Agreed{Build: state.BuildOwed})
		if it.Status == "done" {
			if body, err = withFront(rel, body, "status", "in-progress"); err != nil {
				return nil, err
			}
		}
	default:
		remove(e.PlanPath(id))
		if sha, err := git(e.Root, "rev-parse", "--verify", "--quiet", "--end-of-options", e.Adapter.Base+":"+e.PlanPath(id)); claimed && err == nil {
			record(state.Agreed{Plan: strings.TrimSpace(string(sha))})
		}
	}
	// Last, since it takes an id: nothing above refuses after it.
	add, err := c.settled("")
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(body, now) {
		add = append(add, FileEdit{Path: e.ItemPath(ref, id), Body: body})
	} else if len(add) == 0 {
		return nil, refuseReply("the reply says a change was applied, and %s reads as it did", rel)
	}
	return append(add, more...), nil
}

// renumbered refuses a criterion that is new or changed under a number a
// test already names: that test would count for it, and the item would ship
// with the change unbuilt.
func (c *applying) renumbered(ref string, old, it items.Item) error {
	var acs []string
	for _, l := range it.Acceptance {
		m := items.ACRe.FindStringSubmatch(l)
		if m != nil && !slices.ContainsFunc(old.Acceptance, func(o string) bool { return strings.TrimSpace(o) == strings.TrimSpace(l) }) {
			acs = append(acs, m[1])
		}
	}
	if named := c.e.Named(ref, c.id, acs); len(named) > 0 {
		return refuseReply("a test already names %s of %s, so new words under that number would count as built: put its old line back or remove it, and give the changed criterion a number no test names", strings.Join(named, ", "), c.id)
	}
	return nil
}

func sameLines(a, b []string) bool {
	return slices.EqualFunc(a, b, func(x, y string) bool { return strings.TrimSpace(x) == strings.TrimSpace(y) })
}

// record is agreed.md for this reply: rec, and the session's words. A
// build still owed from an earlier reply keeps its words below, and a
// voided base plan stays voided.
func (c *applying) record(ref string, rec state.Agreed) []byte {
	_, words, _ := strings.Cut(c.reply.Body, "\n")
	text := strings.TrimSpace(words) + "\n\nAgreed in " + c.comment.URL + "\n"
	if old, ok := c.e.Agreed(ref, c.id); ok {
		if rec.Plan == "" {
			rec.Plan = old.Plan
		}
		if rec.Build != "" && strings.EqualFold(strings.TrimSpace(old.Build), state.BuildOwed) {
			text += "\n## Agreed before, and not built yet\n\n" + strings.TrimSpace(old.Body) + "\n"
		}
	}
	front := fmt.Sprintf("---\nissue: %d\ncomment: %d\n", c.reply.Issue, c.reply.Read)
	if rec.Plan != "" {
		front += "plan: \"" + rec.Plan + "\"\n"
	}
	if rec.Build != "" {
		front += "build: " + rec.Build + "\n"
	}
	return []byte(front + "---\n\n" + text)
}

// checkout refuses a commit on branch that this clone's own copy of it
// could not take: one that diverged from the origin's, or an item's
// worktree with uncommitted changes to a path the commit touches.
func (c *applying) checkout(branch string, edits []FileEdit) error {
	root, local, remote := c.env.Root, "refs/heads/"+branch, "refs/remotes/"+c.remote+"/"+branch
	if hasRef(root, local) && hasRef(root, remote) && !ancestor(root, local, remote) && !ancestor(root, remote, local) {
		return &notApplied{why: "the clone the factory runs in has commits on `" + branch + "` that the pushed branch lacks, and the other way round. Someone has to join them first."}
	}
	wt := c.e.Adapter.WorktreePath(root, c.id)
	if !onBranch(wt, branch) {
		return nil
	}
	args := []string{"status", "--porcelain", "--untracked-files=all", "--"}
	var paths []string
	for _, ed := range edits {
		args, paths = append(args, ":(literal)"+ed.Path), append(paths, ed.Path)
	}
	off, err := noFilters(wt)
	if err != nil {
		return err
	}
	out, err := git(wt, append(off, args...)...)
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(out)) > 0 {
		return &notApplied{why: "the item's worktree holds uncommitted changes to one of these files. Commit or discard them first.", paths: paths}
	}
	return nil
}

// follow brings this clone's copy of branch to sha, which is pushed: in
// the item's worktree when it is on it, else the local branch when nothing
// has it checked out. No other checkout is touched.
func (c *applying) follow(branch, sha string) error {
	root, local := c.env.Root, "refs/heads/"+branch
	if wt := c.e.Adapter.WorktreePath(root, c.id); onBranch(wt, branch) {
		_, err := git(wt, "merge", "--quiet", "--ff-only", sha)
		return err
	}
	if !hasRef(root, local) {
		return nil
	}
	list, err := listWorktrees(root)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(list, func(w worktreeEntry) bool { return w.Branch == local }) {
		return errors.New("it is checked out outside the item's worktree, which is left as it is")
	}
	old, err := commitOf(root, local)
	if err != nil {
		return err
	}
	_, err = git(root, "update-ref", local, sha, old)
	return err
}
