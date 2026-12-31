package state

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/GermanDZ/software-factory/internal/environ"
	"github.com/GermanDZ/software-factory/internal/items"
)

// The states of a discussion's row (T-149, D-272): beside its item's or
// decision's own row, as a try row is, never returned by Engine.Of.
const (
	ReplyOwed Name = "reply-owed" // a trusted person's comment no reply has read
	Asked     Name = "asked"      // the last reply is a question or a proposal, and nothing is unread
	Settled   Name = "settled"    // nothing is owed on either side; never listed
)

// Issue is an issue as a discussion reads it: only what the owner, a
// member or a collaborator wrote. Title and Body are empty when its author
// is none of them. The engine's own listing holds open ones only.
type Issue struct {
	Number                   int
	Title, Body, URL, Author string
	Closed                   bool
	Comments                 []IssueComment // oldest first
}

// IssueComment is one trusted comment on an issue.
type IssueComment struct {
	ID                int64
	Author, Body, URL string
	At                time.Time
}

// Discussion is an issue linked to one item or decision, and where it
// stands (T-149).
type Discussion struct {
	ID    string // the item or decision
	Issue Issue  // its comments less the factory's own markers
	State Name   // reply-owed, asked or settled
	// Newest is the newest person's comment, 0 with none; Answered the
	// newest one a marked reply says it read.
	Newest, Answered int64
	since            time.Time // the last reply's
	unread           map[int64]bool
}

// Unread says whether comment id is a person's that no reply has read.
func (d Discussion) Unread(id int64) bool { return d.unread[id] }

// Persons says whether comment id is a trusted person's on the issue.
func (d Discussion) Persons(id int64) bool {
	return slices.ContainsFunc(d.Issue.Comments, func(c IssueComment) bool { return c.ID == id && ReplyForm(c.Body) == "" })
}

// IsDiscussion says whether a row is a discussion's, beside the item's or
// the decision's own: anything keyed by id meets both.
func IsDiscussion(s State) bool {
	return s.State == ReplyOwed || s.State == Asked || s.State == Settled
}

// The comments the factory itself posts on an issue. Each is a hidden
// marker and a sentence, written here beside ownComment, which must
// recognise every one: a sentence it does not know reads as a person's
// comment and owes a paid reply on each issue.

// CoveredMarker links an issue to the item or decision id.
func CoveredMarker(id string) string { return "<!-- factory:covered " + id + " -->" }

// FiledComment is the inbox's comment on an issue whose new item does not
// name it.
func FiledComment(id string) string { return CoveredMarker(id) + "\nFiled as " + id + "." }

// CoveredComment is the inbox's comment on an issue an item already covers.
func CoveredComment(id string) string {
	return CoveredMarker(id) + "\nThe factory already has this request as " + id + "; it files no new item for it."
}

// ShippedMarker marks the one comment factory pr keeps on an item's issue.
func ShippedMarker(id string) string { return "<!-- factory:shipped " + id + " -->" }

// ShippedComment names the item's pull request on its issue.
func ShippedComment(id, where string) string {
	return ShippedMarker(id) + "\nShipped in " + where + "."
}

// ReplyMarker ends a posted reply: the last comment its session read.
func ReplyMarker(id string, read int64) string {
	return fmt.Sprintf("<!-- factory:reply %s to %d -->", id, read)
}

// BoardMarker ends what the dashboard writes for a person on a board
// (T-152): key is the comment or the card the words come from, looked for
// before they are written again.
func BoardMarker(key string) string { return "<!-- factory:board " + key + " -->" }

// BoardKey is the key text's last board marker names, "" with none.
func BoardKey(text string) string {
	if ms := boardMarkerRe.FindAllStringSubmatch(text, -1); ms != nil {
		return ms[len(ms)-1][1]
	}
	return ""
}

// CoveredRe finds the item or decision a covered marker names.
var CoveredRe = regexp.MustCompile(`<!-- factory:covered ([A-Z]+-[0-9]+) -->`)

var (
	boardMarkerRe = regexp.MustCompile(`<!-- factory:board ([A-Za-z0-9_-]+) -->`)
	replyMarkerRe = regexp.MustCompile(`<!-- factory:reply [A-Z]+-[0-9]+ to ([0-9]+) -->`)
	ownCommentRe  = regexp.MustCompile(`^<!-- factory:(?:covered|shipped) [A-Z]+-[0-9]+ -->(?:\s*(?:Filed as [A-Z]+-[0-9]+\.|The factory already has this request as [A-Z]+-[0-9]+; it files no new item for it\.|Shipped in \S+\.))?$`)
	replyFormRe   = regexp.MustCompile(`(?i)^factory: (answer|question|proposal|applied)\b`)
)

// ownComment: a marker and the factory's own sentence, or the marker
// alone. With any other text it is a person's comment.
func ownComment(body string) bool { return ownCommentRe.MatchString(strings.TrimSpace(body)) }

// ReplyForm is the form a comment's first non-blank line opens with, lower
// case: answer, question, proposal or applied (D-272 §2); "" for a
// person's comment. The form tells a reply, not the author (D-043 §2).
func ReplyForm(body string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(body), "\n")
	if m := replyFormRe.FindStringSubmatch(line); m != nil {
		return strings.ToLower(m[1])
	}
	return ""
}

// ErrOffline is why discussions are not read with --offline.
var ErrOffline = errors.New("offline")

// discussions is the engine's one listing, its error included.
type discussions struct {
	list []Discussion
	err  error
}

// Discussions are the open issues linked to an item or a decision, lowest
// number first, from one listing per engine (a sub-engine asks its parent).
// None, and no error, when the adapter has them off; ErrOffline when it
// has them on and nothing may ask the forge. Engine.Of never calls it.
func (e *Engine) Discussions() ([]Discussion, error) {
	if e.parent != nil {
		return e.parent.Discussions()
	}
	if e.Adapter.DiscussionsOff() != "" {
		return nil, nil
	}
	if e.LookupDiscussions == nil {
		return nil, ErrOffline
	}
	if e.disc == nil {
		issues, err := e.LookupDiscussions()
		e.disc = &discussions{err: err}
		if err == nil {
			e.disc.list = e.Linked(issues)
		}
	}
	return e.disc.list, e.disc.err
}

// Linked are the issues linked to an id, each to one, and where each
// stands, whatever the adapter's discussions: says. The id is the lowest
// item not done whose issue: names it, else the lowest done one, else the
// first trusted factory:covered marker, in the issue's body or a comment
// (T-152), naming an item or a decision the engine knows.
func (e *Engine) Linked(issues []Issue) []Discussion {
	list := slices.Collect(maps.Values(e.Items))
	items.Sort(list, []string{"id"})
	named := map[int]string{}
	for _, done := range []bool{false, true} {
		for _, it := range list {
			if _, ok := named[it.Issue]; !ok && it.Issue > 0 && (it.Status == "done") == done {
				named[it.Issue] = it.ID
			}
		}
	}
	var out []Discussion
	for _, is := range issues {
		id := named[is.Number]
		covers := func(text string) {
			if m := CoveredRe.FindStringSubmatch(text); id == "" && m != nil && e.Known(m[1]) == nil {
				id = m[1]
			}
		}
		covers(is.Body)
		for _, c := range is.Comments {
			covers(c.Body)
		}
		if id != "" {
			out = append(out, discussionOf(id, is))
		}
	}
	slices.SortStableFunc(out, func(a, b Discussion) int { return a.Issue.Number - b.Issue.Number })
	return out
}

// discussionOf reads where is stands. A person's comment is read when a
// reply's marker names it or a later one, wherever the reply stands on the
// page, or when a reply with no marker (written by hand) comes after it:
// a comment made while the session ran is above no marker, and still owed.
func discussionOf(id string, is Issue) Discussion {
	d := Discussion{ID: id, State: Settled, unread: map[int64]bool{}}
	d.Issue = is
	d.Issue.Comments = nil
	form, byHand := "", -1
	for _, c := range is.Comments {
		if ownComment(c.Body) {
			continue
		}
		d.Issue.Comments = append(d.Issue.Comments, c)
		f := ReplyForm(c.Body)
		if f == "" {
			d.Newest = max(d.Newest, c.ID)
			continue
		}
		form, d.since = f, c.At
		// The marker the tool wrote is the last one in the body.
		if ms := replyMarkerRe.FindAllStringSubmatch(c.Body, -1); ms != nil {
			n, _ := strconv.ParseInt(ms[len(ms)-1][1], 10, 64)
			d.Answered = max(d.Answered, n)
		} else {
			byHand = len(d.Issue.Comments) - 1
		}
	}
	for i, c := range d.Issue.Comments {
		if ReplyForm(c.Body) == "" && c.ID > d.Answered && i > byHand {
			d.unread[c.ID] = true
		}
	}
	switch {
	case len(d.unread) > 0:
		d.State = ReplyOwed
	case d.Newest > 0 && (form == "question" || form == "proposal"):
		d.State = Asked
	}
	return d
}

// Row is the discussion as a row beside its item's or decision's own.
func (e *Engine) Row(d Discussion) State {
	s := State{ID: d.ID, State: d.State, Next: nextStep[d.State], Issue: d.Issue.Number, Comment: d.Newest, Discussion: &d}
	if dec, ok := e.Decisions[d.ID]; ok {
		s.Title = dec.Title
	} else {
		s.Title, s.Priority = e.Items[d.ID].Title, e.Items[d.ID].Priority
	}
	if d.State == Asked && !d.since.IsZero() {
		at := d.since
		s.WaitingSince = &at
	}
	return s
}

// discussionRows are the rows in state n, lowest issue first; none when
// the discussions were not read, which Discussions' caller says.
func (e *Engine) discussionRows(n Name) []State {
	list, _ := e.Discussions()
	var out []State
	for _, d := range list {
		if d.State == n {
			out = append(out, e.Row(d))
		}
	}
	return out
}

// Reply is the row of id that owes a reply on issue n, or for n 0 the
// first that does; nil when none does.
func (e *Engine) Reply(id string, n int) (*State, error) {
	if _, err := e.Discussions(); err != nil {
		return nil, err
	}
	for _, s := range e.discussionRows(ReplyOwed) {
		if s.ID == id && (n == 0 || s.Issue == n) {
			return &s, nil
		}
	}
	return nil, nil
}

// discussionsQuery lists the issues in some states, 100 a page, each with
// its last 100 comments: every discussion in one gh call.
const discussionsQuery = `query($owner: String!, $name: String!, $endCursor: String) {
  repository(owner: $owner, name: $name) {
    issues(first: 100, after: $endCursor, %s) {
      pageInfo { hasNextPage endCursor }
      nodes { number title body url author { login } authorAssociation
        comments(last: 100) { totalCount nodes { databaseId author { login } authorAssociation body createdAt url } } }
    }
  }
}`

type ghLogin struct {
	Login string `json:"login"`
}

// name is the login, or ghost for a deleted account.
func (l *ghLogin) name() string {
	if l == nil || l.Login == "" {
		return "ghost"
	}
	return l.Login
}

type issuesPage struct {
	Data struct {
		Repository struct {
			Issues struct {
				Nodes []struct {
					Number      int      `json:"number"`
					Title       string   `json:"title"`
					Body        string   `json:"body"`
					URL         string   `json:"url"`
					Author      *ghLogin `json:"author"`
					Association string   `json:"authorAssociation"`
					Comments    struct {
						TotalCount int `json:"totalCount"`
						Nodes      []struct {
							ID          int64     `json:"databaseId"`
							Author      *ghLogin  `json:"author"`
							Association string    `json:"authorAssociation"`
							Body        string    `json:"body"`
							CreatedAt   time.Time `json:"createdAt"`
							URL         string    `json:"url"`
						} `json:"nodes"`
					} `json:"comments"`
				} `json:"nodes"`
			} `json:"issues"`
		} `json:"repository"`
	} `json:"data"`
}

type restComment struct {
	ID          int64     `json:"id"`
	User        *ghLogin  `json:"user"`
	Association string    `json:"author_association"`
	Body        string    `json:"body"`
	CreatedAt   time.Time `json:"created_at"`
	URL         string    `json:"html_url"`
}

// GitHubDiscussions lists the open issues with their trusted comments, run
// from root with env as its environment (nil: the process's). Text by
// anyone outside trustedAuthors is dropped here, before anything reads it
// (D-043 §6). An issue with more comments than the listing holds is read
// whole, one call each, so a stranger's flood hides neither an old marker
// nor the owner's words.
func GitHubDiscussions(root string, env []string) func() ([]Issue, error) {
	return gitHubIssues(root, env, "states: OPEN", false)
}

// GitHubClosed lists, as GitHubDiscussions does, the closed issues updated
// since a time (T-152).
func GitHubClosed(root string, env []string, since time.Time) ([]Issue, error) {
	which := fmt.Sprintf("states: CLOSED, filterBy: {since: %q}", since.UTC().Format(time.RFC3339))
	return gitHubIssues(root, env, which, true)()
}

func gitHubIssues(root string, env []string, which string, closed bool) func() ([]Issue, error) {
	gh := func(args ...string) (*json.Decoder, error) {
		cmd := environ.Command(env, "gh", args...)
		cmd.Dir = root
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("gh api: %w: %s", err, strings.TrimSpace(stderr.String()))
		}
		return json.NewDecoder(bytes.NewReader(out)), nil
	}
	return func() ([]Issue, error) {
		dec, err := gh("api", "graphql", "--paginate", "-F", "owner={owner}", "-F", "name={repo}", "-f", "query="+fmt.Sprintf(discussionsQuery, which))
		if err != nil {
			return nil, err
		}
		var out []Issue
		for {
			var p issuesPage
			if err := dec.Decode(&p); err == io.EOF {
				return out, nil
			} else if err != nil {
				return nil, fmt.Errorf("the issues listing: %w", err)
			}
			for _, n := range p.Data.Repository.Issues.Nodes {
				is := Issue{Number: n.Number, URL: n.URL, Closed: closed}
				if slices.Contains(trustedAuthors, n.Association) {
					is.Title, is.Body, is.Author = n.Title, n.Body, n.Author.name()
				}
				add := func(id int64, assoc string, c IssueComment) {
					if c.ID = id; c.ID == 0 { // a databaseId GraphQL could not give
						_, frag, _ := strings.Cut(c.URL, "#issuecomment-")
						c.ID, _ = strconv.ParseInt(frag, 10, 64)
					}
					if slices.Contains(trustedAuthors, assoc) {
						is.Comments = append(is.Comments, c)
					}
				}
				if n.Comments.TotalCount > len(n.Comments.Nodes) {
					pages, err := gh("api", "--paginate", fmt.Sprintf("repos/{owner}/{repo}/issues/%d/comments?per_page=100", n.Number))
					if err != nil {
						return nil, err
					}
					for {
						var cs []restComment
						if err := pages.Decode(&cs); err == io.EOF {
							break
						} else if err != nil {
							return nil, fmt.Errorf("the comments of issue #%d: %w", n.Number, err)
						}
						for _, c := range cs {
							add(c.ID, c.Association, IssueComment{Author: c.User.name(), Body: c.Body, URL: c.URL, At: c.CreatedAt})
						}
					}
				} else {
					for _, c := range n.Comments.Nodes {
						add(c.ID, c.Association, IssueComment{Author: c.Author.name(), Body: c.Body, URL: c.URL, At: c.CreatedAt})
					}
				}
				out = append(out, is)
			}
		}
	}
}
