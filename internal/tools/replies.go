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
)

// replies is the built-in replies <ID> (T-041, D-F): a build session that
// holds no credentials writes its answers to a commented item's review
// threads to <items_dir>/<ID>/replies.json in the item's worktree, and the
// runner posts each through the forge after the session. No file is
// nothing to post, and no failure.
type replies struct{}

func (replies) Name() string   { return "replies" }
func (replies) Source() Source { return BuiltIn }

// Reply is one answer: the thread's id and the body, whose first line is
// `factory: fixed in <sha>` or `factory: no change: <reason>`.
type Reply struct {
	Thread string `json:"thread"`
	Body   string `json:"body"`
}

// RepliesFile is where the build session writes its replies, under the
// item's directory: it is under items_dir, so committed or not it is no
// work (D-028).
func RepliesFile(itemsDir, id string) string { return filepath.Join(itemsDir, id, "replies.json") }

var threadID = regexp.MustCompile(`^[A-Za-z0-9_=-]+$`)

const replyMutation = `mutation($thread:ID!,$body:String!){addPullRequestReviewThreadReply(input:{pullRequestReviewThreadId:$thread,body:$body}){comment{id}}}`

func (replies) Run(env Env) error {
	id := env.Vars.ID
	wt := env.Engine.Adapter.WorktreePath(env.Root, id)
	rel := RepliesFile(env.Engine.Adapter.ItemsDir, id)
	p := filepath.Join(wt, rel)
	// The session wrote this file: read and rewrite it only as a regular
	// file under the worktree, never through a symlink it planted.
	if fi, err := os.Lstat(p); err == nil && !fi.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file; nothing posted", p)
	}
	if err := noSymlinkBelow(wt, filepath.ToSlash(rel)); err != nil {
		return err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		_, err := fmt.Fprintln(env.Stdout, "replies: none")
		return err
	}
	if err != nil {
		return err
	}
	var rs []Reply
	if err := json.Unmarshal(b, &rs); err != nil {
		return fmt.Errorf("%s: %w", p, err)
	}
	for _, r := range rs {
		if !threadID.MatchString(r.Thread) {
			return fmt.Errorf("%s: thread id %q is not one GitHub gives", p, r.Thread)
		}
		if !strings.HasPrefix(r.Body, "factory: fixed in ") && !strings.HasPrefix(r.Body, "factory: no change: ") {
			return fmt.Errorf("%s: the reply to %s does not start with `factory: fixed in` or `factory: no change:`", p, r.Thread)
		}
	}
	switch f := env.Engine.Adapter.Forge; f {
	case "none":
		_, err := fmt.Fprintf(env.Stdout, "replies: forge none; %d not posted\n", len(rs))
		return err
	case "github", "":
	default:
		return fmt.Errorf("forge %q is neither github nor none", f)
	}
	g := newGitHub(env, wt)
	_, tracked := git(wt, "ls-files", "--error-unmatch", "--", p)
	for i, r := range rs {
		if _, err := g.gh("api", "graphql", "-f", "query="+replyMutation, "-f", "thread="+r.Thread, "-f", "body="+r.Body); err != nil {
			if tracked != nil && i > 0 { // keep only what is left, so a rerun posts nothing twice
				if left, jerr := json.Marshal(rs[i:]); jerr == nil {
					_ = os.WriteFile(p, left, 0o644)
				}
			}
			return fmt.Errorf("reply to %s (%d of %d posted): %w", r.Thread, i, len(rs), err)
		}
		fmt.Fprintf(env.Stdout, "replies: %s answered\n", r.Thread)
	}
	// Posted: a file git does not track goes, so a rerun posts nothing twice.
	if tracked != nil {
		return os.Remove(p)
	}
	return nil
}
