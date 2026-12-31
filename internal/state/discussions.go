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
	At                       time.Time // when it was opened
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
	// Titled says the issue's title links it (T-154, D-289). Its body, when
	// not blank, is then the first of Issue.Comments, with the id 0.
	Titled bool
	// Newest is the newest person's comment, 0 with none but the body;
	// Answered the newest one a marked reply says it read, -1 with no such
	// reply, since a reply to the body alone read comment 0.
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

// Replied says whether a marked reply under the discussion's own id is on
// the issue: a title changed to another id keeps the earlier one's.
func (d Discussion) Replied() bool {
	return slices.ContainsFunc(d.Issue.Comments, func(c IssueComment) bool {
		return ReplyForm(c.Body) != "" && strings.Contains(c.Body, "<!-- factory:reply "+d.ID+" to ")
	})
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

// AboutLine says which item or decision an issue linked by its title is
// about: the inbox's comment holds it, or with no inbox the first reply. An
// id whose file does not parse has no title.
func AboutLine(id, title string) string {
	title = NoMarkers(strings.Join(strings.Fields(title), " "))
	if title == "" {
		return "This issue is about " + id + "."
	}
	return "This issue is about " + id + ": " + title
}

// AboutComment is the inbox's comment on an issue its title links to id
// (T-154, D-289 §6). Its marker links nothing: a title that stops naming the
// id lets the issue go.
func AboutComment(id, title string) string {
	return "<!-- factory:about " + id + " -->\n" + AboutLine(id, title) + "\n\nWhat is written here is answered as said of " + id + ". To make it about another item or decision, change the id its title starts with."
}

// AboutID is the id an AboutComment names, whatever title it gives, and ""
// for a comment that is not one whole, as one a person added words to.
func AboutID(body string) string {
	m := aboutRe.FindStringSubmatch(strings.TrimSpace(body))
	if m == nil || m[1] != m[2] || m[1] != m[3] {
		return ""
	}
	return m[1]
}

// NoMarkers is text with every HTML comment in it opened as text, so that
// no marker written in it is the factory's.
func NoMarkers(text string) string { return strings.ReplaceAll(text, "<!--", "&lt;!--") }

// ReplyMarker ends a posted reply: the last comment its session read, 0 for
// the body of an issue linked by its title.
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
	aboutRe       = regexp.MustCompile(`^<!-- factory:about ([A-Z]+-[0-9]+) -->\s*This issue is about ([A-Z]+-[0-9]+)(?:\.|: [^\r\n]*)\s*What is written here is answered as said of ([A-Z]+-[0-9]+)\. To make it about another item or decision, change the id its title starts with\.$`)
	titleLinkRe   = regexp.MustCompile(`^([A-Za-z]+-[0-9]+):`)
	replyFormRe   = regexp.MustCompile(`(?i)^factory: (answer|question|proposal|applied)\b`)
)

// ownComment: a marker and the factory's own sentence, or the marker
// alone. With any other text it is a person's comment.
func ownComment(body string) bool {
	return ownCommentRe.MatchString(strings.TrimSpace(body)) || AboutID(body) != ""
}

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

// LinkedBy is what links an issue to its item or decision.
type LinkedBy int

const (
	ByNothing LinkedBy = iota
	ByItem             // an item's issue: names it
	ByBody             // a factory:covered marker in its body
	ByTitle            // its title starts with the id and a colon (T-154)
	ByComment          // a factory:covered marker in a comment
)

// Linker answers the one id an issue is linked to, and by what: the lowest
// item not done whose issue: names it, else the lowest done one, else the
// first marker in its body (T-152), else, with discussions on, its title
// (T-154, D-289), else the first marker in a comment. A marker or a title
// counts only when the engine knows its id, and the texts it is given are
// trusted people's. The inbox asks it too, so that no issue is both
// discussed and filed.
func (e *Engine) Linker() func(Issue) (string, LinkedBy) {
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
	covered := func(text string) string {
		for _, m := range CoveredRe.FindAllStringSubmatch(text, -1) {
			if e.Known(m[1]) == nil {
				return m[1]
			}
		}
		return ""
	}
	titles := e.Adapter.DiscussionsOff() == ""
	return func(is Issue) (string, LinkedBy) {
		if id := named[is.Number]; id != "" {
			return id, ByItem
		}
		if id := covered(is.Body); id != "" {
			return id, ByBody
		}
		if m := titleLinkRe.FindStringSubmatch(strings.TrimSpace(is.Title)); titles && m != nil {
			if id := strings.ToUpper(m[1]); e.Known(id) == nil {
				return id, ByTitle
			}
		}
		for _, c := range is.Comments {
			if id := covered(c.Body); id != "" {
				return id, ByComment
			}
		}
		return "", ByNothing
	}
}

// Linked are the issues linked to an id, each to one (Linker), and where
// each stands, whatever the adapter's discussions: says, but that a title
// links only with them on. The body of an issue its title links is the
// first thing said on it, comment 0, unless it is blank (D-289 §5).
func (e *Engine) Linked(issues []Issue) []Discussion {
	link := e.Linker()
	var out []Discussion
	for _, is := range issues {
		id, by := link(is)
		if by == ByNothing {
			continue
		}
		if by == ByTitle && strings.TrimSpace(is.Body) != "" {
			is.Comments = slices.Concat([]IssueComment{{Author: is.Author, Body: is.Body, URL: is.URL, At: is.At}}, is.Comments)
		}
		d := discussionOf(id, is)
		d.Titled = by == ByTitle
		out = append(out, d)
	}
	slices.SortStableFunc(out, func(a, b Discussion) int { return a.Issue.Number - b.Issue.Number })
	return out
}

// discussionOf reads where is stands. A person's comment is read when a
// reply's marker names it or a later one, wherever the reply stands on the
// page, or when a reply with no marker (written by hand) comes after it:
// a comment made while the session ran is above no marker, and still owed.
func discussionOf(id string, is Issue) Discussion {
	d := Discussion{ID: id, State: Settled, Answered: -1, unread: map[int64]bool{}}
	d.Issue = is
	d.Issue.Comments = nil
	form, byHand, spoke := "", -1, false
	for _, c := range is.Comments {
		if ownComment(c.Body) {
			continue
		}
		d.Issue.Comments = append(d.Issue.Comments, c)
		f := ReplyForm(c.Body)
		if f == "" {
			spoke, d.Newest = true, max(d.Newest, c.ID)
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
	case spoke && (form == "question" || form == "proposal"):
		d.State = Asked
	}
	return d
}

// Title is the title of an item or a decision, "" when its file does not
// parse.
func (e *Engine) Title(id string) string {
	if d, ok := e.Decisions[id]; ok {
		return d.Title
	}
	return e.Items[id].Title
}

// Row is the discussion as a row beside its item's or decision's own.
func (e *Engine) Row(d Discussion) State {
	s := State{ID: d.ID, State: d.State, Next: nextStep[d.State], Issue: d.Issue.Number, Comment: d.Newest, Discussion: &d,
		Title: e.Title(d.ID)}
	if !e.IsDecision(d.ID) {
		s.Priority = e.Items[d.ID].Priority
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
      nodes { number title body createdAt url author { login } authorAssociation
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
					Number      int       `json:"number"`
					Title       string    `json:"title"`
					Body        string    `json:"body"`
					CreatedAt   time.Time `json:"createdAt"`
					URL         string    `json:"url"`
					Author      *ghLogin  `json:"author"`
					Association string    `json:"authorAssociation"`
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
					is.Title, is.Body, is.Author, is.At = n.Title, n.Body, n.Author.name(), n.CreatedAt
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
