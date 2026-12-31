# T-154 plan: An issue whose title starts with an item's id is a discussion of that item, and what it opens with is answered, with no hidden marker to type

The item's claims hold against the code at `b1fc7995`. One thing to know: this repository's adapter has `inbox: {}` and no `discussions: true`, so here a title keeps linking nothing until the owner turns discussions on. This item does not turn them on.

## Owner questions

None.

## Answers taken

- The title, the colon, any case, the order of links, who is trusted, the unknown id, the marker that stays, the one comment: D-289, accepted by the owner. It also covers two points no criterion names: the id counts in any case (§1), and with the inbox off the reply says what the issue is about (§6).
- A reply's marker names the newest comment it read (D-275 §5); a comment the factory wrote is recognised by its whole text (D-275 §4); a reply is told by its form, not its author (D-043 §2).
- Turning discussions on is the adapter's (D-272 §8). An agreed change on a done item is a new item (D-272 §4).
- The spec judge's remarks beside its verdict are each settled in the contract below or in draft A (agent's choice).

## Facts

- `Engine.Linked` decides a discussion's id: an item's `issue:`, then a marker in the body, then one in a comment, each only when `Known` (`internal/state/discussions.go:178-207`). It runs whatever `discussions:` says, for the dashboard (`internal/dashboard/discuss.go:70`) and the bridge's relay (`internal/tools/relay.go:113`), so the title rule needs the `DiscussionsOff` check inside it.
- The inbox decides apart: `names` (`internal/runner/inbox.go:94`), then `skipIssue` (`:98`), the body's marker (`:102`), then the comments' (`:111`). It takes a marker with an id nobody knows as covered, which `Linked` does not. Its names come from the base and pushed branches (`issueNames`, `:123`), `Linked`'s from `e.Items`.
- `inboxScan` serves both `factory inbox` (`inbox.go:61`) and `factory run`, which drops its lines (`internal/runner/runner.go:2454`). `factory run` reaches the inbox only when no reply is owed, so there the reply comes before AC-3's comment.
- A state issue's `Title` and `Body` are empty when its author is not trusted (`discussions.go:398-400`). `tools.Issue` keeps them and its association (`internal/tools/issues.go:16`); `tools.Trusted` (`:118`) and `state.trustedAuthors` (`internal/state/state.go:2597`) are the same three.
- `discussionOf` reads comments only (`discussions.go:213`). A comment is unread when `c.ID > d.Answered` (`:238`), and `Answered` is 0 with no reply, so id 0 can never be unread as it stands. `Asked` needs `Newest > 0` (`:245`).
- A reply is taken as made when `Answered` grows (`internal/runner/runner.go:651`, `internal/runner/discuss.go:158`). From -1 to 0 is growth, so both hold unchanged if `Answered` is -1 with no marked reply.
- `replyMarkerRe` reads `to 0`, and any id (`discussions.go:120`), so a body answered under one id stays answered under the next.
- `factory discuss` refuses a `read` that is no person's comment (`internal/tools/discuss.go:134`) or is read already (`:90`); `apply` looks the comment up by id and takes its author, date and address for the decision (`internal/tools/apply.go:97`, `:102`).
- `AgreedBranch(id, comment)` is `docs/discuss-<ID>-<n>` (`internal/state/agreed.go:15`; called at `apply.go:161`, `:172`, `:173`). Comment ids are unique in a repository; 0 is not, so two issues about one id would share a branch. The commit's trailer already names the issue (`apply.go:137`).
- The issues query asks for no `createdAt` on the issue (`discussions.go:299`). A decision settled from a body would be dated year 1, and the dashboard's `owed_at` (`internal/dashboard/discuss.go:77`) would be too.
- The brief prints the issue's body in its head, always (`internal/brief/discussion.go:89`), then the comments, dropping the oldest over 60,000 bytes (`:100`); it fills `read` from `Newest` (`:120`).
- `CommentOnce` edits the first trusted comment holding its marker (`issues.go:125`). For a title changed from A to B and back to A it would find A's old comment and say nothing.
- `ownCommentRe` knows only the covered and shipped sentences (`discussions.go:121`).
- A stuck reply's tip is `comment:<newest>` (`discuss.go`, `commentTip`), read only for a row that owes one: `comment:0` is a good tip. `State.Comment` is `omitempty` (`state.go:127`), so `status --json` leaves it out for a body.
- The bridge copies only replies to a card (`internal/bridge/talk.go`, `converse`), and `thread.newest` is 0 for a body alone (`internal/bridge/factory.go:163`). It settles a request's card when the issue is opened and waits for no item (`internal/bridge/act.go:212`). It needs no change.
- The dashboard's issue for a card has `<ID>: <title>` and the marker in its body (`relay.go`, `Relay` and `issueTitle`), so the body's marker must win over the title (AC-5).

Invariants kept: the engine stores nothing and `Engine.Of` asks for no discussion; the reply is judged by a fresh engine; a stranger's words reach nothing. Extension point: none is added; this widens what links an issue and what counts as said. No package, state, step or field is new.

## Stages

One stage. A title that links without its body being answered would leave an issue neither filed nor answered, so the parts do not merge apart.

### Stage 1: the title links, the body is owed, the inbox says so (AC-1, AC-2, AC-3, AC-4, AC-5)

**The contract** (agent's choice where D-289 is silent). The acceptance tests are written from it.

*The link.* With discussions on, and an author who is trusted, a title matching `^([A-Za-z]+-[0-9]+):` after trimming, its id upper-cased, links when `Engine.Known` knows it. No space before the colon; nothing need follow it. The order is: an item's `issue:`, the first known marker in the body, the title, the first known marker in a comment.

*The body.* On an issue linked by its title, a body that is not blank counts as comment `0`: the issue's author, address and creation time, first in the thread. All the rules of a comment hold for it.

- It is read once a reply's marker names 0 or more, whatever id that marker has, or once a reply by hand follows. So one answer is enough across a change of title.
- A question or a proposal in reply to it alone reads `asked`.
- Linked in any other way, the body counts for nothing, as today.

*What `factory inbox` prints* for an issue linked by its title: `#<n> <ID> discussed`. No session starts and it does not count toward `--max`. The adapter's `inbox.label` and `inbox.authors` do not hold it back: they say what is filed, and this is not. If its comments cannot be read, or the new one posted, it is `#<n> <ID> stuck: <why>`, and the next pass tries again.

*The comment* the pass leaves on it, when the newest such comment there does not already name this id:

```
<!-- factory:about T-153 -->
This issue is about T-153: <the item's or the decision's title>

What is written here is answered as said of T-153. To make it about another item or decision, change the id its title starts with.
```

The marker is new and links nothing. A `factory:covered` one would keep the issue on that id after the title drops it, against AC-4. A title changed from A to B and back to A is said three times, each once.

*With the inbox off*, the first reply marked with that id ends, before its marker, with the line `This issue is about T-153: <title>`. The tool adds it, not the session.

**What to change**

- `internal/state/discussions.go`:
  - `Engine.Linker()` answers a `func(Issue) (id string, by LinkedBy)`, with the map of `issue:` names built once. `Linked` and the inbox both call it.
  - `Issue.At`, with `createdAt` in the query beside the issue's title.
  - `Discussion.Titled`. `Answered` starts at -1. `Asked` asks whether a person spoke, not `Newest > 0`; correct the fields' doc comments.
  - `AboutComment(id, title)`, `AboutLine(id, title)`, and `AboutID(body)`, which answers the id only when the whole comment is the factory's. `ownCommentRe` learns the sentence. The title goes in as one line with `<!--` escaped, as `tools.typed` does.
- `internal/runner/inbox.go`: after `names`, an issue the linker says is linked by its title is `discussed`, before `skipIssue`. Blank the title and the body of an untrusted author when making the `state.Issue`. The rest of the flow, a marker with an unknown id included, stays as it is.
- `internal/runner/runner.go`, `inboxStep`: print a title's `stuck` line once per run (`skipIssues` can remember it, since such an issue is never in `todo`).
- `internal/tools/issues.go`: a plain `Comment(n, body)` that posts; `CommentOnce` uses it.
- `internal/tools/discuss.go`: the line with the inbox off.
- `internal/tools/apply.go`: for `read` 0 the branch is `docs/discuss-<ID>-<issue number>`, made in one place for the three callers.
- `internal/brief/discussion.go`: keep the body in the head, marked unread when it is, say it is comment 0, and skip id 0 in the loop. It is then never printed twice nor dropped for length.
- `steps/discuss.md`, one sentence: the issue's own text may be among what is unread. Then `go test ./steps -update`.
- Docs: listed under `## For the build session`.

**Left alone**: the bridge, the dashboard's code, `coveredRe` and the filing session, this repository's adapter, labels, the body of an issue linked another way.

**How the tests reach it.** The built binary on a clone, with the fake forge and fake sessions of `cmd/factory/sessiontest` (`discussSetup`), in `cmd/factory/sessiontest/title_acceptance_test.go`. The adapter is `discussOn` plus `inbox: {}`.

| Criterion | Test |
|---|---|
| AC-1 | `factory inbox` on `T-1: …`, `d-1: …` and one by each trusted association prints `discussed`, starts no session and opens no filing branch; `factory status --json` has a `reply-owed` row for each id |
| AC-2 | `factory step <ID> --step discuss` on an issue with a body and no comment posts one reply ending `to 0`; the row is gone; a later comment brings it back. A question to the body reads `asked`. A blank body has no row until a comment. After a change of title the answered body is not owed again |
| AC-3 | two passes leave one comment with the id and title; after a change of title the next two leave one more; back to the first id, one more. With a body blank or answered, no row is owed by them |
| AC-4 | an unknown id, the id in mid-title, no colon, and discussions off each start one filing session. A stranger's `T-1: …` has no row, no comment and no session |
| AC-5 | an issue an item's `issue:` names, and one with a marker in its body, both titled with another id: the row a comment makes is the old id's, the body owes nothing, and a pass posts nothing |

Beside them:

- `internal/state/discussions_test.go`: the link's order as a table; the states with a body; the about comment as nobody's, and as a person's with words after it.
- `internal/brief/discussion_test.go`: the body once, marked unread, in a thread over the bound.
- `cmd/factory/sessiontest/apply_test.go`: an instruction in the body alone is applied on `docs/discuss-<ID>-<issue>`, with a decision dated by the issue.
- `cmd/factory/sessiontest/discuss_test.go`: the line with the inbox off, once.

## Decisions to record

Draft A, `proposed`, under the next free id (D-292 when this was written):

> # D-NNN — An issue's body is comment 0 of its discussion, and the comment that says what it is about links nothing
>
> **Context**: D-289 leaves open how the engine tells that a body was read, what the inbox's comment is, and what the inbox's own filters do to an issue linked by its title.
>
> **Decision** (agent's choice, each point):
>
> 1. The body of an issue linked by its title is comment 0, by the issue's author at its creation. A reply that read nothing newer is marked `to 0`. A marker of any id counts, so a body is answered once even when the title changes.
> 2. The inbox's comment has a marker of its own, `factory:about <ID>`, which links nothing: the title alone does. A title that no longer starts with a known id makes the issue a request, and the inbox files it.
> 3. The pass says it again when the newest such comment names another id, also on a return to an earlier one.
> 4. `inbox.label` and `inbox.authors` say what is filed. They do not hold back a discussion, nor this comment.
> 5. A change agreed on a body goes to `docs/discuss-<ID>-<issue number>`, since 0 is not unique in a repository.
> 6. With the inbox off, the tool that posts the reply adds what the issue is about to the first one for that id. The session is not asked to.
>
> **Not taken, and why**: `factory:covered` for the comment, which would keep an id the title dropped; `CommentOnce`, which would stay silent on a return to an earlier id; a flag for the body beside the comments, which every reader of a thread would have to learn.
>
> **Consequences**: `status --json` has no `comment` for a reply owed to a body alone. An open issue already titled `<ID>: …`, linked until now by a comment's marker or by nothing, owes a paid reply to its body after the update, unless a marked reply is there. A body edited after its reply is not seen, as with a comment.
>
> **Supersedes**: nothing; it fills in D-289 and extends D-275 §5.

## Verification

- `make test-fast FAST_PKGS="./cmd/factory/sessiontest"`, then `make lint test-fast`.
- `go test ./internal/state ./internal/runner ./internal/tools ./internal/brief ./internal/dashboard ./tools/process ./steps`
- `go test ./cmd/factory-bridge/...`: T-152's tests must pass unchanged but for the fake's new `createdAt`, since the board's issues have an id in their title and a marker in their body.
- By hand, once the owner turns discussions on in some repository: open `T-153: who parked it?` with a question in its body, run `factory status`, then `factory run`, and look at the issue. This is a check on real GitHub, not a criterion.

## For the build session

Traps:

- `Answered` at 0 for no reply makes a body never owed, silently. `runner.go:651` and `discuss.go:158` need it to grow.
- The fakes' GraphQL issues have no `createdAt` (`discussGH`, `cmd/factory-bridge/steer_fixture_acceptance_test.go`, `internal/state/discussions_test.go`). It decodes to the zero time and nothing fails, so add it where a test reads a date.
- `discussFix.issue` titles every issue `issue <n>`: a test here writes the `title` file itself. `discussClaude` writes `read` 0 when no person commented, which is what a body needs.
- `inboxScan` runs on every pass of `factory run`. The comment must come from what is on the issue, never from a memory of the process.
- `TestDiscussionStates` checks each sentence the factory writes against `ownCommentRe`: add the new one, with a title holding a period and one holding `<!--`.

Docs to bring up to date in the same commit:

- `docs/process.md` §4, "Discussing an item or a decision on its issue": lead with opening an issue titled `T-153: …` or `D-288: …`; the marker is no longer "the only way for a decision". Say its body is answered, that the inbox confirms the id, and that turning discussions on owes a reply to such bodies too. `n` in `docs/discuss-<ID>-<n>` may be the issue's number.
- `docs/architecture/scenarios/T-149.md` (trigger, steps 1 and 4, tests) and `T-034.md` (step 3: `discussed`).
- `docs/architecture/logical-view.md`, the `reply-owed` row; `process-view.md`, Filing; `physical-view.md`, "An issue's text is a stranger's words", which still says a marker counts only in a comment (stale since T-152). A view's section holds at most 12,000 bytes.
- `docs/gotchas.md`, Reading the forge, the entry on a comment recognised by its whole text: add that a body is comment 0 and `Answered` starts at -1. That section has the 12,000-byte limit too.
- The doc comments of `Inbox`, `InboxLine`, `Linked` and `AgreedBranch`.

## Read first

- `docs/decisions/D-289.md`
- `docs/architecture/scenarios/T-149.md`
- `docs/architecture/scenarios/T-034.md`
- `docs/gotchas.md#reading-the-forge`
- `docs/gotchas.md#testing-a-session-or-the-runner`
