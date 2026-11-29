package tools

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
)

// Issue is one open issue as the inbox needs it (T-034).
type Issue struct {
	Number      int
	Title, Body string
	Author      string // the login
	Association string // GitHub's author_association: OWNER, MEMBER, …
	Labels      []string
}

// Comment is one comment on an issue.
type Comment struct {
	ID          int64
	Body        string
	Association string
}

// Issues is the github forge's issue side, run through gh in dir with the
// operator's PATH (its absolute entries), as pr's pull requests are.
type Issues struct{ g github }

// NewIssues reads and comments the issues of the repository checked out
// at dir.
func NewIssues(dir string, env []string) Issues {
	return Issues{newGitHub(Env{Environ: env}, dir)}
}

type ghIssue struct {
	Number      int                     `json:"number"`
	Title       string                  `json:"title"`
	Body        string                  `json:"body"`
	User        struct{ Login string }  `json:"user"`
	Association string                  `json:"author_association"`
	Labels      []struct{ Name string } `json:"labels"`
	PullRequest json.RawMessage         `json:"pull_request"`
}

type ghComment struct {
	ID          int64  `json:"id"`
	Body        string `json:"body"`
	Association string `json:"author_association"`
}

// pages decodes gh api --paginate's output, one JSON array per page
// written one after another, into out's element type.
func pages[T any](b []byte) ([]T, error) {
	var all []T
	dec := json.NewDecoder(bytes.NewReader(b))
	for {
		var page []T
		if err := dec.Decode(&page); err == io.EOF {
			return all, nil
		} else if err != nil {
			return nil, err
		}
		all = append(all, page...)
	}
}

// Open lists the repository's open issues, oldest first. GitHub's issues
// endpoint lists pull requests too; entries with a pull_request key are
// dropped.
func (i Issues) Open() ([]Issue, error) {
	out, err := i.g.gh("api", "--paginate", "repos/{owner}/{repo}/issues?state=open&per_page=100&sort=created&direction=asc")
	if err != nil {
		return nil, err
	}
	raw, err := pages[ghIssue](out)
	if err != nil {
		return nil, fmt.Errorf("gh api issues: %w", err)
	}
	var list []Issue
	for _, r := range raw {
		if len(r.PullRequest) > 0 && string(r.PullRequest) != "null" {
			continue
		}
		is := Issue{Number: r.Number, Title: r.Title, Body: r.Body, Author: r.User.Login, Association: r.Association}
		for _, l := range r.Labels {
			is.Labels = append(is.Labels, l.Name)
		}
		list = append(list, is)
	}
	slices.SortFunc(list, func(a, b Issue) int { return a.Number - b.Number })
	return list, nil
}

// Comments lists issue n's comments.
func (i Issues) Comments(n int) ([]Comment, error) {
	out, err := i.g.gh("api", "--paginate", "repos/{owner}/{repo}/issues/"+strconv.Itoa(n)+"/comments?per_page=100")
	if err != nil {
		return nil, err
	}
	raw, err := pages[ghComment](out)
	if err != nil {
		return nil, fmt.Errorf("gh api comments: %w", err)
	}
	list := make([]Comment, 0, len(raw))
	for _, r := range raw {
		list = append(list, Comment(r))
	}
	return list, nil
}

// shippedMarker is the hidden marker of the one comment pr keeps on an
// item's issue.
func shippedMarker(id string) string { return "<!-- factory:shipped " + id + " -->" }

// Trusted says whether a comment's or issue's author association is one
// whose markers count: the owner, a member or a collaborator.
func Trusted(association string) bool {
	return slices.Contains([]string{"OWNER", "MEMBER", "COLLABORATOR"}, association)
}

// CommentOnce keeps one comment carrying marker on issue n: it edits the
// first trusted comment that holds marker when its body differs, and
// creates the comment when none holds it (D-054 §3, T-034).
func (i Issues) CommentOnce(n int, marker, body string) error {
	cs, err := i.Comments(n)
	if err != nil {
		return err
	}
	for _, c := range cs {
		if Trusted(c.Association) && strings.Contains(c.Body, marker) {
			if c.Body == body {
				return nil
			}
			_, err := i.g.gh("api", "-X", "PATCH", "repos/{owner}/{repo}/issues/comments/"+strconv.FormatInt(c.ID, 10), "-f", "body="+body)
			return err
		}
	}
	_, err = i.g.gh("api", "-X", "POST", "repos/{owner}/{repo}/issues/"+strconv.Itoa(n)+"/comments", "-f", "body="+body)
	return err
}

// OpenIssue opens an issue on the repository checked out at dir with gh,
// labelled label when one is given, and returns its URL: the dashboard's
// new request when the inbox is on (T-034, D-070).
func OpenIssue(dir string, env []string, title, body, label string) (string, error) {
	f, err := os.CreateTemp("", "factory-issue-*.md")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString(body); err != nil {
		f.Close()
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	args := []string{"issue", "create", "--title", title, "--body-file", f.Name()}
	if label != "" {
		args = append(args, "--label", label)
	}
	out, err := newGitHub(Env{Environ: env}, dir).gh(args...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
