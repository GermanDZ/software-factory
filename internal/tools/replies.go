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

	"github.com/GermanDZ/software-factory/internal/state"
)

// replies is the built-in replies <ID> (T-041, D-F): a build session that
// holds no credentials writes its answers to a commented item's review
// threads to <items_dir>/<ID>/replies.json in the item's worktree, and the
// runner posts each through the forge after the session. No file is
// nothing to post, and no failure.
type replies struct{}

func (replies) Name() string   { return "replies" }
func (replies) Source() Source { return BuiltIn }

func (replies) Args() Args {
	return Args{Item: true, Usage: "<ID>", Summary: "posts the answers a session wrote to replies.json on the item's review threads"}
}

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
	// Post only to the item's own review threads: a session misled by
	// forge text must not reach another pull request's (T-041).
	own, err := ownThreads(env.Engine, id)
	if err != nil {
		return fmt.Errorf("%s: %w; nothing posted", p, err)
	}
	var post []Reply
	seen := map[string]bool{}
	for _, r := range rs {
		last, ok := own[r.Thread]
		if !ok {
			return fmt.Errorf("%s: thread %s is not one of %s's open review threads; nothing posted", p, r.Thread, id)
		}
		// A thread whose last comment is already an answer, as the engine
		// reads one (state.Answer), or one this file answers twice, gets
		// nothing more: a rerun or a committed file posts nothing twice.
		if state.Answer(last) || seen[r.Thread] {
			fmt.Fprintf(env.Stdout, "replies: %s already answered\n", r.Thread)
			continue
		}
		seen[r.Thread] = true
		post = append(post, r)
	}
	skipped := len(post) < len(rs)
	rs = post
	g := newGitHub(env, wt)
	_, tracked := git(wt, "ls-files", "--error-unmatch", "--", p)
	for i, r := range rs {
		if _, err := g.gh("api", "graphql", "-f", "query="+replyMutation, "-f", "thread="+r.Thread, "-f", "body="+r.Body); err != nil {
			if tracked != nil && (i > 0 || skipped) { // keep only what is left, so a rerun posts nothing twice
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

// ownThreads are the item's pull request's unresolved review threads, by
// id, each with its last comment's body: read through the engine's own
// lookups, never from the session's file.
func ownThreads(e *state.Engine, id string) (map[string]string, error) {
	_, branch := e.Ref(id)
	if branch == "" {
		return nil, fmt.Errorf("no branch claims %s", id)
	}
	if e.LookupPR == nil || e.LookupThreads == nil {
		return nil, errors.New("the item's review threads are not read (offline)")
	}
	pr, err := e.PullRequest(branch)
	if err != nil {
		return nil, fmt.Errorf("the pull request of %s: %w", branch, err)
	}
	if pr == nil || pr.State != "OPEN" {
		return nil, fmt.Errorf("%s has no open pull request", branch)
	}
	ts, err := e.LookupThreads(pr.Number)
	if err != nil {
		return nil, fmt.Errorf("the review threads of #%d: %w", pr.Number, err)
	}
	own := map[string]string{}
	for _, t := range ts {
		last := ""
		if n := len(t.Comments); n > 0 {
			last = t.Comments[n-1].Body
		}
		own[t.ID] = last
	}
	return own, nil
}
