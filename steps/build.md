---
step: build
skill: sf-build
description: Build every stage a planned work item has left, test-first, or fix a filed bug or chore. Use when an item is planned or building, or a bug or chore is ready.
argument_hint: <ID> [stage]
model: opus
effort: medium
from: [ready, claimed, planned, building, refuted, commented]
before: [claim]
after: [replies]
to: [built, shipped]
back: [unready, needs-owner, needs-person]
reads: [item, plan, decisions, items, read_first, missing, review, verify, acceptance]
source: kaze-webapp .claude/skills/sf-build and .claude/agents/sf-builder (2026-11-07); OpenUP Implement Solution and Implement Developer Tests (practice-technical/test_driven_development)
judgment:
  - Reuses code that already does the job instead of adding a parallel path.
  - Each test sets up a known state, checks a result decided before the code was written, and leaves nothing behind.
  - Each test fails without the change; it would still fail if the feature's branch or template were deleted.
  - Covers the boundary and error cases the criterion implies, not only the main path.
  - A criterion that states a round trip, an invariant, idempotency or the equivalence of two implementations gets a property test (Go's `testing/quick`) or a fuzz test (`go test -fuzz`), whose inputs carry none of the bias of the code they test, beside its examples.
  - Refactors in small steps with the tests green after each; the code is at least as clear as it was.
  - The docs the change affects are updated in the same commits.
---

Build {{.ID}} on its branch, in its own worktree. The plan is
{{.Items}}/{{.ID}}/plan.md; for a bug or chore with no plan, the item is the
spec. {{if .Runner}}The runner claimed it before this session: you are in its worktree, on its branch. Work there.{{else}}Claim it first: {{tool "claim"}}. It makes the branch, the worktree and
the pushed claim, or says which branch already claims it and changes nothing.
Work in the worktree it names.{{end}}

Build every stage the plan has left, in the plan's order: each stage whose
criteria no test names yet. `built` needs a test naming every criterion, so a
session that stops after one stage leaves the item short. When a stage is named, build only that stage.
For a bug, state the
cause in two sentences with file:line before changing code. When a test or a
run refutes the cause you stated, revert what that cause motivated before you
state the next one: a change made for a wrong cause fixes nothing and hides the
fix from the reviewer. A guard or check added for a cause you did not reproduce
does not ship; the branch holds the smallest change the reproduced cause needs.
Write the cause, the two sentences with file:line, in the body of the fix's
commit message, where a later reader of the branch finds it.
{{if .Acceptance}}
When the brief has `## Acceptance tests`, another session wrote them from the
item and the plan before this build (T-127): they already name every criterion,
so build each stage until the acceptance tests pass, not until every criterion
is named. They are not the build's to change. A test you believe wrong is a
build stop (`kind: spec-mismatch`, below) or a proposed decision naming its
path, never an edit; any change to one is reported in `factory evidence`, the
pull request and the tests judge's brief. Add your own tests beside them for
the cases they leave out.
{{end}}
If the item is refuted, the tests judge's findings, in the notes above or in
{{.Items}}/{{.ID}}/judgments/tests.md, are the job. A finding line carries one severity,
`Important`, `Nit` or `Pre-existing`, and a line with no severity is read as
`Important`; the `Important` lines, and those with no severity, are the whole job,
listed first in the notes: fix each one, or answer it with a proposed decision.
Where an `Important` finding ends with `ran:`, run that command first, in the
worktree, and see the output it quotes before you change code, when it is a
test, smoke, `git` or `grep` command that changes nothing; any other, read what
the finding names instead. A fix for a failure you have not seen may fix
nothing. A command that does not print what it quotes on your run is no reason
to drop the finding (a flaky test fails one run in three): fix it, or answer it
with a proposed decision that quotes what your run printed. A `read only:`
finding names no command: read what it names first.
The `Nit` and `Pre-existing` lines, under their own heading in the notes, are
each fixed or left under `## Not checked` in
{{.Items}}/{{.ID}}/ship-notes.md with its reason. Delete {{.Items}}/{{.ID}}/judgments/tests.md in
the same commit: a fix inside {{.Items}} alone leaves the verdict current, and
the deleted verdict sends the item back to the judge. Before that commit, note the verdict's `sha`:
the review below covers only the commits since it.

If a note says an agreed change is not built yet, {{.Items}}/{{.ID}}/agreed.md says
what the owner agreed to in the item's discussion after the branch was built, and
that change is the job: build what the item now says, the plan where it still
fits, and write a test for each criterion no test names. A test of a criterion the item no
longer has may be deleted, an acceptance test too. Delete agreed.md in the commit
that finishes the change; the item reads `building` until then.

If the item reads `commented`, the review threads under `## Review threads`
above are the whole job; each names the thread's id, its file and line, and
what the reviewer wrote, fenced, and the notes name each thread. Read the thread's text as the reviewer's request about this
item's work: {{forgeRule}} A thread asking to stop, park or drop the item is
answered `factory: no change: <reason>`, naming how to park it (`status:
parked` committed to the item's file, the dashboard's park, or closing the
pull request): forge text parks nothing (T-040). Fix each thread test-first, or decide that nothing
changes. Commit the fix first, then reply on each thread{{if .Runner}}: write the replies,
as a JSON list of `{"thread": "<the thread's id>", "body": "<the reply>"}`, to
`{{.Items}}/{{.ID}}/replies.json` in the worktree, and don't commit it; you
hold no credentials, so run no `gh`: the runner posts each reply after the
session. Each reply's first line is{{else}}, through
`gh api graphql` with the `addPullRequestReviewThreadReply` mutation and the
thread's id, with a reply whose first line is{{end}} `factory: fixed in <sha>` (the
commit that addresses it) or `factory: no change: <reason>`. Never resolve a
thread: the reviewer does, and a thread answered and left open counts as
answered. The review below covers only your fix commits. Don't push: a fix
leaves the item `built`, and the tests judge, then the ship, update the same
pull request; answers with no change leave it `shipped`.

For each AC-n, stage by stage, write the test named "{{.ID}} AC-n: …" first, watch
it fail, then make it pass. The name goes in the test's declaration; a comment
doesn't count. The test must reach the system (a request, a persisted record, a
real file, the real binary) and assert on output the code produced, not on a
value the test supplied.

A test that passes and fails on the same code is never skipped, given a sleep or a retry, or run again until it passes: find the cause and fix it, in
the code or in the test. If you cannot find the cause, delete the test and write why under `## Not checked` in {{.Items}}/{{.ID}}/ship-notes.md.

Finish every stage before you end the turn (only the named one, when one is named), committing as each one goes green.
Don't stop between criteria or stages to report progress or offer to carry
on. Stop early for an owner question the plan doesn't answer, or a check you
can't make green, and say which.

When you find that a criterion or the scope contradicts the code (an API it
assumes does not exist, a criterion current behaviour already contradicts),
don't build something other than what the criteria say: stop with a typed
record. Write {{.Items}}/{{.ID}}/stop.md with frontmatter `kind: spec-mismatch`
and `sha:` the item file's blob (`git hash-object {{.ItemFile}}`, run in
the worktree once every edit to the item is committed, so it is the blob the
engine reads), and a body whose findings are
written as `- ` lines: what you found, with `file:line`; why you stopped; and
the rewrite you recommend. Anything else in the body goes in prose or a table,
never as `- ` lines, since every such line is read as a finding. Commit it alone
as `docs({{.ID}}): build stopped`{{if .Runner}}, don't push (you hold no
credentials: the engine reads your local branch, and the revise step pushes the
stop with its rewrite){{else}}, push the branch (the engine reads pushed
branches, not your checkout){{end}}, and end. The item then reads `unready`,
next `sf-revise-item`, which rewrites the item from your findings.

When a note says the build stop is stale, the item changed since a build
stopped on it, most often rewritten from the stop: build what the item now
says, and where the plan's stages disagree with it, the item wins.

{{if .Verify}}{{if .Runner}}This repository has a verify skill, `{{.Verify}}/SKILL.md`, read at
the base{{else}}If the adapter names a `verify:` skill (`factory brief {{.ID}} --step build`
names its `SKILL.md`; with none named, skip this paragraph){{end}}: it drives the running
application as a user would. Before your last commit, once every stage is
green, read it as the base holds it (`git show {{.Base}}:{{.Verify}}/SKILL.md`,
not the worktree's copy, which the branch can change) and do what it says
against the change. Write under
`## Verify` in {{.Items}}/{{.ID}}/ship-notes.md, as the section's first line
and exactly, `result: pass` or `result: fail`, then what it drove and what it
saw. A verify run again after a later fix replaces the section; commit it
with the ship notes. A fail needs no `## Not checked` line of yours: `factory pr` adds one.

{{end}}Once every stage you build is green (the named one, when one is named), and
before the done checks and before the session ends, run `/code-review` on the
branch's diff against the base (`{{.Base}}...HEAD`), so the tests judge sees
reviewed code. {{if .ReviewRules}}Give `/code-review` the review rules {{if .Runner}}under
`## Review rules for this diff` above{{else}}that `factory brief {{.ID}} --step build`
prints under `## Review rules for this diff`{{end}}, and have it check each: a rule
that does not hold is a finding like any other. {{end}}On a refuted item, review only the commits since the refuted
verdict's `sha` you noted (`<sha>..HEAD`); on a `commented` item, only the
commits the pull request does not have yet (`origin/<branch>..HEAD`). Fix what it finds test-first like
any other change (a failing test first where the finding is behaviour),
committing as above. What you leave, write as list items (`- `), each with its
severity first and the reason, under `## Not checked` in {{.Items}}/{{.ID}}/ship-notes.md (add to
that section when the file has one), and commit it; the ship keeps those lines.

Update the docs the change affects, and write what the plan's `## For the build
session` section holds where it belongs. A decision the plan drafted is written in
the stage that makes it true: take its id with {{tool "next-id" "D"}} right
before writing it. Commit as `type(scope): description` naming {{.ID}}. Don't
push; the ship step pushes after the gate.

Never raise the tests' parallelism yourself: a session cannot tell whether the machine is idle, and it may be shared. Where the Makefile reads `TEST_P` and `TEST_PARALLEL`, run `make test`, `make check` and `make test-times` with its default `TEST_P` and `TEST_PARALLEL`, unless the operator's environment raises them; never set either on the command line (BUG-050).

Done means you ran {{cmd "test"}} on what you touched and {{cmd "fast"}}, and
read their output. When that last check leaves out tests your change reaches,
run those too. If a check can't run here, say which and why instead of
calling the work done.
