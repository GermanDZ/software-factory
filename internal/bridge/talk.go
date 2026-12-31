package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

// ear is whom the bridge hears, for one pass.
type ear struct {
	me       string          // its own account, whose comments are its memory
	accounts []string        // whose words and actions count
	named    map[string]bool // the cards whose comments the workspace's feed names
}

func (e *ear) hears(user string) bool { return slices.Contains(e.accounts, user) }

// listen is the pass's ear: nil when nobody is listed, so that the board
// only shows. It is nil and not ok when the bridge's own account is listed,
// since the bridge would then answer itself.
func (b *bridge) listen(ctx context.Context) (h *ear, ok bool, err error) {
	if len(b.cfg.Kaneo.Accounts) == 0 {
		return nil, true, nil
	}
	h = &ear{accounts: b.cfg.Kaneo.Accounts, named: map[string]bool{}}
	if h.me, err = b.kaneo.me(ctx); err != nil {
		return nil, false, err
	}
	if h.hears(h.me) {
		b.say("kaneo.accounts lists %s, the account of the bridge's own key: the board only shows until the key is another account's", h.me)
		return nil, false, nil
	}
	feed, err := list[kEvent](ctx, b.kaneo, "/activity/workspace/"+url.PathEscape(b.cfg.Kaneo.Workspace))
	if err != nil {
		return nil, false, err
	}
	for _, e := range feed {
		if e.Type == "comment" {
			h.named[e.TaskID] = true
		}
	}
	return h, true, nil
}

// desk is where one repository's people are heard, for one pass.
type desk struct {
	b       *bridge
	r       repository
	p       *project
	ear     *ear
	dash    *dashboard
	threads *threads         // nil when the dashboard did not give them
	talks   map[string]*talk // by card, those read
	fresh   map[int]bool     // the issues this pass relayed to
	failed  bool             // something was left for a later pass, and said
}

// talk is a card's comments: the people's, and what the bridge's own say
// was settled, by "<word> <id>".
type talk struct {
	people  []kComment
	settled map[string]bool
}

// The words of a marker: what the ids after it name, and what became of
// them.
const (
	markRelayed   = "relayed"       // Kaneo comments, now on GitHub
	markNot       = "not-relayed"   // Kaneo comments
	markReply     = "reply"         // a GitHub comment, now on the card
	markAct       = "act"           // a Kaneo event
	markStuck     = "stuck"         // the GitHub comment no session managed to answer
	markAsked     = "requested"     // the card itself
	markNotAsked  = "not-requested" // the card itself
	maxWords      = 9000            // of the 10,000 characters Kaneo takes
	idsPerComment = 30
)

// markRe is the last line of a comment the bridge wrote.
var markRe = regexp.MustCompile(`<!-- factory-bridge: ([a-z-]+)((?: [A-Za-z0-9_-]+)+) -->\s*$`)

// talk reads a card's comments, once a pass.
func (d *desk) talk(ctx context.Context, taskID string) (*talk, error) {
	if t := d.talks[taskID]; t != nil {
		return t, nil
	}
	all, err := list[kComment](ctx, d.b.kaneo, "/comment/"+url.PathEscape(taskID))
	if err != nil {
		return nil, err
	}
	t := &talk{settled: map[string]bool{}}
	for _, c := range all {
		if c.UserID != d.ear.me {
			t.people = append(t.people, c)
		} else if m := markRe.FindStringSubmatch(c.Content); m != nil {
			t.settle(m[1], strings.Fields(m[2]))
		}
	}
	d.talks[taskID] = t
	return t, nil
}

func (t *talk) settle(word string, ids []string) {
	for _, id := range ids {
		t.settled[word+" "+id] = true
	}
}

// tell writes the bridge's comment on a card: the text, and the marker that
// keeps the ids from being taken up again. Nothing else remembers them.
func (d *desk) tell(ctx context.Context, taskID, text, word string, ids ...string) error {
	t, err := d.talk(ctx, taskID)
	if err != nil {
		return err
	}
	said := text + "\n\n<!-- factory-bridge: " + word + " " + strings.Join(ids, " ") + " -->"
	if err := d.b.kaneo.do(ctx, http.MethodPost, "/comment/"+url.PathEscape(taskID), map[string]string{"content": said}, nil); err != nil {
		return err
	}
	t.settle(word, ids)
	return nil
}

// cut is text at most most characters long, counted as Kaneo does.
func cut(text string, most int) string {
	n := 0
	for i, r := range text {
		if n += utf16.RuneLen(r); n > most {
			return strings.TrimSpace(text[:i]) + "…"
		}
	}
	return text
}

// sentence is why something was not done, as the end of a sentence.
func sentence(why string) string {
	return strings.TrimRight(cut(strings.Join(strings.Fields(why), " "), 1000), ". ") + "."
}

// at is a time as Kaneo writes it, zero when it is not one.
func at(s string) time.Time { t, _ := time.Parse(time.RFC3339, s); return t }

// passedBy takes an error of one card: Kaneo refusing it, or a dashboard
// that could not now, is said and left for a later pass; any other is
// returned and ends the repository.
func (d *desk) passedBy(what string, err error) error {
	var no *refusal
	var cannot *refused
	if errors.As(err, &no) || errors.As(err, &cannot) {
		d.b.say("%s: %s: %v", d.r.Name, what, err)
		d.failed = true
		return nil
	}
	return err
}

// oldCards is how many done cards with nothing to show for it have their
// comments read in a pass, in turn: one request each, of Kaneo's 100 a
// minute.
const oldCards = 20

// comments takes each card's new comments to GitHub and its issues' replies
// to the card.
func (d *desk) comments(ctx context.Context, there map[string]task, listed map[string]card) error {
	byID := map[string][]thread{}
	for _, t := range d.threads.Threads {
		byID[t.ID] = append(byID[t.ID], t)
	}
	var read, rest []string
	for id, t := range there {
		if t.Status != d.p.slugs[done] || listed[id].column != done || len(byID[id]) > 0 || d.ear.named[t.ID] || d.b.once {
			read = append(read, id)
		} else {
			rest = append(rest, id)
		}
	}
	slices.Sort(rest)
	if n := len(rest); n > 0 {
		from := d.b.turn[d.r.Name] % n
		for i := range min(oldCards, n) {
			read = append(read, rest[(from+i)%n])
		}
		d.b.turn[d.r.Name] = (from + oldCards) % n
	}
	slices.Sort(read)
	for _, id := range read {
		if err := d.passedBy(id+"'s comments", d.converse(ctx, id, there[id].ID, byID[id])); err != nil {
			return err
		}
	}
	return nil
}

func (d *desk) converse(ctx context.Context, id, taskID string, ts []thread) error {
	t, err := d.talk(ctx, taskID)
	if err != nil {
		return err
	}
	if err := d.relay(ctx, id, taskID, t); err != nil {
		return err
	}
	for _, th := range ts {
		for _, c := range th.Comments {
			gid := strconv.FormatInt(c.ID, 10)
			// The day holds for what comes back too: it opens the board to
			// a discussion, it does not copy an old one.
			if c.Form == "" || d.r.from.IsZero() || c.At.Before(d.r.from) || t.settled[markReply+" "+gid] {
				continue
			}
			body := strings.TrimSpace(factoryMark.ReplaceAllString(c.Body, ""))
			if err := d.tell(ctx, taskID, cut(body, maxWords)+"\n\n"+c.URL, markReply, gid); err != nil {
				return err
			}
		}
	}
	return nil
}

var factoryMark = regexp.MustCompile(`<!-- factory:[^>]*-->`)

// unheard is why a word by user, written at a time, is not taken anywhere;
// empty when it is.
func (d *desk) unheard(user string, when time.Time) string {
	switch {
	case user == "":
		return "no account is named as its author"
	case !d.ear.hears(user):
		return "the account " + user + " is not listed in the bridge's configuration"
	case d.r.from.IsZero():
		return "what is written about this repository is not relayed"
	case when.Before(d.r.from):
		return "it was made before " + d.r.RelayFrom + ", the day relaying begins"
	}
	return ""
}

// relay takes the comments nothing has become of yet to the dashboard, all
// of a card's in one request, so that two never open two issues, and says
// on the card what became of each.
func (d *desk) relay(ctx context.Context, id, taskID string, t *talk) error {
	type words struct {
		Key  string    `json:"key"`
		At   time.Time `json:"at"`
		Text string    `json:"text"`
	}
	var send []words
	var ids, whys []string // the refusals, in the order met
	not := map[string][]string{}
	refuse := func(why, id string) {
		if not[why] == nil {
			whys = append(whys, why)
		}
		not[why] = append(not[why], id)
	}
	for _, c := range t.people {
		if t.settled[markRelayed+" "+c.ID] || t.settled[markNot+" "+c.ID] {
			continue
		}
		when := at(c.At)
		if why := d.unheard(c.UserID, when); why != "" {
			refuse(why, c.ID)
		} else if strings.TrimSpace(c.Content) == "" {
			refuse("it holds no text", c.ID)
		} else {
			send, ids = append(send, words{c.ID, when, c.Content}), append(ids, c.ID)
		}
	}
	if len(send) > 0 {
		body, err := json.Marshal(map[string]any{"comments": send})
		if err != nil {
			return err
		}
		var on struct {
			Issue int    `json:"issue"`
			URL   string `json:"url"`
			Off   string `json:"off"`
		}
		_, err = d.dash.ask(ctx, http.MethodPost, "/discussions/"+url.PathEscape(id)+"/comments", "application/json", string(body), &on)
		var no *refused
		switch {
		case errors.As(err, &no) && no.final():
			for _, id := range ids {
				refuse("its dashboard says: "+no.why, id)
			}
		case err != nil:
			return err
		default:
			if d.fresh == nil {
				d.fresh = map[int]bool{}
			}
			d.fresh[on.Issue] = true
			if err := d.tellAll(ctx, taskID, "Relayed to "+on.URL+". "+d.next(on.Off), markRelayed, ids); err != nil {
				return err
			}
		}
	}
	for _, why := range whys {
		if err := d.tellAll(ctx, taskID, "Not relayed: "+sentence(why), markNot, not[why]); err != nil {
			return err
		}
	}
	return nil
}

func (d *desk) tellAll(ctx context.Context, taskID, text, word string, ids []string) error {
	for some := range slices.Chunk(ids, idsPerComment) {
		if err := d.tell(ctx, taskID, text, word, some...); err != nil {
			return err
		}
	}
	return nil
}

// next is who answers a relayed comment, and when.
func (d *desk) next(off string) string {
	switch {
	case off != "":
		return "No session answers: " + sentence(off)
	case !d.r.Start:
		return "It waits for the next `factory run`."
	case d.b.cfg.Quiet == time.Minute:
		return "A session answers after a quiet minute."
	}
	return "A session answers after " + d.b.cfg.Quiet.String() + " of quiet."
}

// start asks the dashboard for one reply, on the lowest issue that owes one
// and has gone quiet. The dashboard says whether it may start now. One that
// got stuck is said on its card, and the next is asked for.
func (d *desk) start(ctx context.Context, there map[string]task) error {
	if !d.r.Start || d.threads.Off != "" {
		return nil
	}
	if len(d.fresh) > 0 {
		d.b.soon = true
	}
	owed := slices.DeleteFunc(slices.Clone(d.threads.Threads), func(t thread) bool {
		return t.State != "reply-owed" || t.OwedAt == nil || d.fresh[t.Issue]
	})
	slices.SortFunc(owed, func(a, b thread) int { return a.Issue - b.Issue })
	asked := false
	for _, t := range owed {
		if time.Since(*t.OwedAt) < d.b.cfg.Quiet {
			d.b.soon = true
			continue
		}
		if asked {
			continue
		}
		card, onBoard := there[t.ID]
		newest := strconv.FormatInt(t.newest(), 10)
		if onBoard {
			said, err := d.talk(ctx, card.ID)
			if err != nil {
				return d.passedBy(t.ID+"'s comments", err)
			}
			if said.settled[markStuck+" "+newest] {
				continue // until somebody writes
			}
		}
		_, _, err := d.dash.post(ctx, "/discussions/"+url.PathEscape(t.ID)+"/reply", url.Values{"issue": {strconv.Itoa(t.Issue)}})
		var no *refused
		switch {
		case err == nil:
			asked = true
		case !errors.As(err, &no) || !no.final() || no.reason == "":
			return d.passedBy(fmt.Sprintf("%s's reply on issue #%d was not started", t.ID, t.Issue), err)
		case no.reason == "stuck":
			if onBoard {
				if err := d.passedBy(t.ID+"'s card", d.tell(ctx, card.ID, "The session that should answer got stuck; write again to try once more.", markStuck, newest)); err != nil {
					return err
				}
			}
		case no.reason == "not-owed": // answered meanwhile
		default:
			d.b.say("%s: %s's reply on issue #%d waits: %s", d.r.Name, t.ID, t.Issue, no.why)
			asked = true
		}
	}
	return nil
}
