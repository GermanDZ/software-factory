package tools

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
)

// discuss is the built-in discuss <ID> (T-149, D-272 §7): a discussion's
// session holds no credentials and writes its one reply to DiscussFile in
// the discussion's own worktree, and the runner posts it here after the
// session, on one of the id's own open issues, once per comment read. With
// factory: applied it first commits what the session edited (apply). A
// reply it refuses is removed, so the session writes it again; one the
// forge refused is kept, so a rerun posts it.
type discuss struct{}

func (discuss) Name() string   { return "discuss" }
func (discuss) Source() Source { return BuiltIn }

func (discuss) Args() Args {
	return Args{Item: true, Usage: "<ID>", Summary: "applies the change a session's reply agreed to, if any, and posts the reply, from discuss.json, on the item's or decision's open GitHub issue"}
}

// DiscussReply is a session's reply: the issue, the newest comment it
// read there, 0 for the body of an issue linked by its title, and the
// comment to post.
type DiscussReply struct {
	Issue int    `json:"issue"`
	Read  int64  `json:"read"`
	Body  string `json:"body"`
	// Decision is the text of the call an applied reply settles, which the
	// factory writes as the owner's (T-150); read with that form only.
	Decision string `json:"decision,omitempty"`
}

// DiscussFile is where the session writes its reply, a decision's too.
func DiscussFile(itemsDir, id string) string { return filepath.Join(itemsDir, id, "discuss.json") }

// maxReply bounds a reply's body in bytes: GitHub refuses a comment over
// 65,536 characters, and the link and the marker follow it.
const maxReply = 64000

var factoryMarker = regexp.MustCompile(`(?i)<!--\s*factory:`)

func (discuss) Run(env Env) error {
	id, a := env.Vars.ID, env.Engine.Adapter
	wt := DiscussPath(env.Root, a, id)
	rel := DiscussFile(a.ItemsDir, id)
	p := filepath.Join(wt, rel)
	// The session wrote this file: read and remove it only as a regular
	// file under the worktree, never through a symlink it planted.
	if err := noSymlinkBelow(wt, filepath.ToSlash(rel)); err != nil {
		return fmt.Errorf("%w; not posted", err)
	}
	fi, err := os.Lstat(p)
	if errors.Is(err, fs.ErrNotExist) {
		_, err := fmt.Fprintln(env.Stdout, "discuss: no reply to post")
		return err
	}
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file; not posted", p)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	if off := a.DiscussionsOff(); off != "" {
		return fmt.Errorf("discussions are off (%s); not posted", off)
	}
	list, err := env.Engine.Discussions()
	if err != nil {
		return fmt.Errorf("discussions not read (%w); not posted", err)
	}
	r, d, err := checkReply(b, id, list)
	if err != nil {
		return errors.Join(fmt.Errorf("%s: %w; not posted", rel, err), os.Remove(p))
	}
	if !d.Unread(r.Read) {
		fmt.Fprintf(env.Stdout, "discuss: comment %d on issue #%d is already answered; nothing posted\n", r.Read, r.Issue)
		return os.Remove(p)
	}
	if state.ReplyForm(r.Body) == "applied" {
		r.Body, err = apply(env, wt, r, d)
		var no *replyRefused
		if errors.As(err, &no) {
			return errors.Join(fmt.Errorf("%s: %w; not posted", rel, no), os.Remove(p))
		}
		if err != nil {
			return fmt.Errorf("applying the change: %w; the reply is kept", err)
		}
	}
	body := r.Body
	if d.Titled && a.InboxOff() != "" && !d.Replied() { // no inbox pass says it (D-289 §6)
		body += "\n\n" + state.AboutLine(id, env.Engine.Title(id))
	}
	body += "\n\n" + state.ReplyMarker(id, r.Read)
	if err := (Issues{newGitHub(env, env.Root)}).Comment(r.Issue, body); err != nil {
		return fmt.Errorf("posting the reply on issue #%d: %w", r.Issue, err)
	}
	fmt.Fprintf(env.Stdout, "discuss: replied on issue #%d (%s)\n", r.Issue, state.ReplyForm(r.Body))
	return os.Remove(p)
}

// checkReply reads a reply and says why it may not be posted: a session
// misled by an issue's text must not reach another issue, forge the
// factory's markers. Whether a change it claims was made is apply's.
func checkReply(b []byte, id string, list []state.Discussion) (DiscussReply, state.Discussion, error) {
	var r DiscussReply
	var d state.Discussion
	if err := json.Unmarshal(b, &r); err != nil {
		return r, d, err
	}
	r.Body, r.Decision = strings.TrimSpace(r.Body), strings.TrimSpace(r.Decision)
	switch form := state.ReplyForm(r.Body); {
	case form == "":
		return r, d, errors.New("the reply's first line is not `factory: answer`, `factory: question`, `factory: proposal` or `factory: applied`")
	case factoryMarker.MatchString(r.Body + "\n" + r.Decision):
		return r, d, errors.New("the reply holds a `<!-- factory:` marker, which only the factory writes")
	case len(r.Body) > maxReply:
		return r, d, fmt.Errorf("the reply is %d bytes, over the %d a comment takes", len(r.Body), maxReply)
	}
	for _, d := range list {
		if d.ID != id || d.Issue.Number != r.Issue {
			continue
		}
		if !d.Persons(r.Read) {
			return r, d, fmt.Errorf("`read` is %d, which is no comment of the owner, a member or a collaborator on issue #%d", r.Read, r.Issue)
		}
		return r, d, nil
	}
	return r, d, fmt.Errorf("issue #%d is not one of %s's open discussions", r.Issue, id)
}

// DiscussPath is the discussion's own worktree, <worktrees>/<ID>-discuss,
// beside the item's, which it never touches: that one may hold a build's
// work, and a decision has none.
func DiscussPath(root string, a *adapter.Adapter, id string) string {
	return a.WorktreePath(root, id+"-discuss")
}

// DiscussWorktree makes DiscussPath's worktree, detached at ref, in place
// of any a step before left there. commands.worktree does not run in it.
func DiscussWorktree(root string, a *adapter.Adapter, id, ref string) (string, error) {
	if !IDRe.MatchString(id) {
		return "", fmt.Errorf("%q is not a work item id (want e.g. T-12)", id)
	}
	root, err := mainWorktree(root)
	if err != nil {
		return "", err
	}
	path := DiscussPath(root, a, id)
	if err := removeDiscuss(root, path); err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	// --force: a path still registered whose directory is gone.
	if _, err := git(root, "worktree", "add", "--force", "--detach", "--", path, ref); err != nil {
		return "", err
	}
	return path, nil
}

// DropDiscussWorktree removes the discussion's worktree after its step,
// unless it holds a reply the forge did not take; HasReply says so.
func DropDiscussWorktree(root string, a *adapter.Adapter, id string) error {
	root, err := mainWorktree(root)
	if err != nil {
		return err
	}
	if HasReply(root, a, id) {
		return nil
	}
	return removeDiscuss(root, DiscussPath(root, a, id))
}

// HasReply says whether the discussion's worktree holds a reply not
// posted, a file the tool would read; root is the main worktree.
func HasReply(root string, a *adapter.Adapter, id string) bool {
	wt, rel := DiscussPath(root, a, id), DiscussFile(a.ItemsDir, id)
	if noSymlinkBelow(wt, filepath.ToSlash(rel)) != nil {
		return false
	}
	fi, err := os.Lstat(filepath.Join(wt, rel))
	return err == nil && fi.Mode().IsRegular()
}

// removeDiscuss removes what stands at path, a worktree or, when git does
// not know it as one, a directory; nothing there is no error.
func removeDiscuss(root, path string) error {
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if _, err := git(root, "worktree", "remove", "--force", "--force", "--", path); err == nil {
		return nil
	}
	return os.RemoveAll(path)
}
