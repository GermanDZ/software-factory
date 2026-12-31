package tools

import (
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/GermanDZ/software-factory/internal/state"
)

// What the dashboard does on GitHub for a person who wrote on a board
// (T-152). Each write carries the key of the comment, card or change it
// comes from, and that key is looked for on GitHub before writing, so any
// of them can be asked twice. The caller runs them one at a time.

// BoardKeyRe is what a key may be: it goes into a marker and a branch's name.
var BoardKeyRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// ErrNoIssues is a forge that has no issues to relay to.
var ErrNoIssues = errors.New("the repository's forge has no issues")

// BoardComment is one comment made on a board.
type BoardComment struct {
	Key  string    `json:"key"`
	At   time.Time `json:"at"`
	Text string    `json:"text"`
}

// RelayedComment is where one of them is on GitHub.
type RelayedComment struct {
	Key string `json:"key"`
	URL string `json:"url"`
}

// Relayed is the issue Relay put the comments on.
type Relayed struct {
	Issue    int              `json:"issue"`
	URL      string           `json:"url"`
	Opened   bool             `json:"opened"`
	Comments []RelayedComment `json:"comments"`
}

// BoardIssues are the issues open, and those closed and updated since a
// time, with their trusted comments.
func BoardIssues(e *state.Engine, env []string, since time.Time) ([]state.Issue, error) {
	if e.Adapter.Forge == "none" {
		return nil, ErrNoIssues
	}
	open, err := state.GitHubDiscussions(e.Root, env)()
	if err != nil {
		return nil, err
	}
	closed, err := state.GitHubClosed(e.Root, env, since)
	if err != nil {
		return nil, err
	}
	// One closed between the two listings is in both.
	open = slices.DeleteFunc(open, func(o state.Issue) bool {
		return slices.ContainsFunc(closed, func(c state.Issue) bool { return c.Number == o.Number })
	})
	return append(open, closed...), nil
}

// typed is a person's text as it goes to GitHub: a marker written in it is
// text there, never the factory's.
func typed(text string) string { return strings.ReplaceAll(text, "<!--", "&lt;!--") }

// Relay puts a card's comments, in their order, on id's open issue: the one
// that waits on a person, else the lowest. With none it opens one whose
// body holds the covered marker, so that no inbox pass ever sees it
// without. A comment already on an issue is not written again.
func Relay(e *state.Engine, env []string, id string, cs []BoardComment) (*Relayed, error) {
	oldest := cs[0].At
	for _, c := range cs {
		if c.At.Before(oldest) {
			oldest = c.At
		}
	}
	issues, err := BoardIssues(e, env, oldest.Add(-24*time.Hour)) // the board's clock is another's
	if err != nil {
		return nil, err
	}
	type place struct {
		issue state.Issue
		url   string
	}
	there := map[string]place{}
	for _, is := range issues {
		for _, c := range is.Comments {
			if k := state.BoardKey(c.Body); k != "" && state.ReplyForm(c.Body) == "" {
				there[k] = place{is, c.URL}
			}
		}
	}
	r := &Relayed{}
	missing := false
	for _, c := range cs {
		if p, ok := there[c.Key]; ok {
			r.Issue, r.URL = p.issue.Number, p.issue.URL
		} else {
			missing = true
		}
	}
	if missing {
		r.Issue, r.URL = 0, ""
		waits := false
		for _, d := range e.Linked(issues) {
			if d.ID == id && !d.Issue.Closed && (r.Issue == 0 || !waits && d.State == state.Asked) {
				r.Issue, r.URL, waits = d.Issue.Number, d.Issue.URL, d.State == state.Asked
			}
		}
	}
	if r.Issue == 0 {
		if r.URL, err = OpenIssue(e.Root, env, issueTitle(e, id), "The discussion of "+id+", opened for a comment on its card.\n\n"+state.CoveredMarker(id), ""); err != nil {
			return nil, err
		}
		if r.Issue, err = strconv.Atoi(r.URL[strings.LastIndex(r.URL, "/")+1:]); err != nil {
			return nil, fmt.Errorf("gh issue create gave no issue's address: %q", r.URL)
		}
		r.Opened = true
	}
	g := newGitHub(Env{Environ: env}, e.Root)
	for _, c := range cs {
		at := there[c.Key].url
		if _, ok := there[c.Key]; !ok {
			// The first line keeps the text from opening like a reply.
			body := "From the board:\n\n" + typed(c.Text) + "\n\n" + state.BoardMarker(c.Key)
			out, err := g.gh("api", "-X", "POST", fmt.Sprintf("repos/{owner}/{repo}/issues/%d/comments", r.Issue), "-f", "body="+body)
			if err != nil {
				return nil, err
			}
			var made struct {
				URL string `json:"html_url"`
			}
			json.Unmarshal(out, &made) // it is there, its address known or not
			at = made.URL
			there[c.Key] = place{url: at}
		}
		r.Comments = append(r.Comments, RelayedComment{c.Key, at})
	}
	return r, nil
}

// issueTitle is "<ID>: <title>".
func issueTitle(e *state.Engine, id string) string {
	title := e.Items[id].Title
	if d, ok := e.Decisions[id]; ok {
		title = d.Title
	}
	if title == "" {
		return id
	}
	return id + ": " + title
}

// BoardRequest opens the issue of a request made on a board, for the inbox
// to file, or answers the one already opened for the key.
func BoardRequest(e *state.Engine, env []string, key, text string, since time.Time) (string, error) {
	issues, err := BoardIssues(e, env, since)
	if err != nil {
		return "", err
	}
	for _, is := range issues {
		if state.BoardKey(is.Body) == key {
			return is.URL, nil
		}
	}
	return OpenIssue(e.Root, env, TitleOf(text), typed(text)+"\n\n"+state.BoardMarker(key), e.Adapter.Inbox.Label)
}

// Pushed says whether the base's remote had branch when it was last fetched.
func Pushed(e *state.Engine, branch string) bool {
	remote := remoteOf(e.Adapter.Base)
	return remote != "" && exec.Command("git", "-C", e.Root, "show-ref", "--verify", "--quiet", "refs/remotes/"+remote+"/"+branch).Run() == nil
}

// SteeredTo is the pull request of a branch, open or not; under forge none
// the branch itself, once pushed; empty when there is none.
func SteeredTo(e *state.Engine, env []string, branch string) (string, error) {
	if e.Adapter.Forge == "none" {
		if Pushed(e, branch) {
			return branch, nil
		}
		return "", nil
	}
	out, err := newGitHub(Env{Environ: env}, e.Root).gh("pr", "list", "--head", branch, "--state", "all", "--json", "number,url,isDraft", "--limit", "1")
	if err != nil {
		return "", err
	}
	var prs []ghPR
	if err := json.Unmarshal(out, &prs); err != nil {
		return "", fmt.Errorf("gh pr list: %w", err)
	}
	if len(prs) == 0 {
		return "", nil
	}
	return prs[0].URL, nil
}
