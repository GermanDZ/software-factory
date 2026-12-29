---
step: judge-tests
skill: sf-judge-tests
description: Try to refute each acceptance criterion of a built branch, read-only, and write the tests verdict with one line per finding. Use when every criterion of an item is named by a test and no tests verdict holds for the branch's head.
argument_hint: <ID>
model: opus
effort: medium
judges: build
from: [built]
to: [verified, refuted, shipped, commented, needs-owner]
reads: [item, plan, decisions, read_first, earlier, checks, review, tried, verify]
after: [verdict, push]
source: agents/sf-ac-reviewer.md (its rubric, copied word for word); D-005 §1 (the tests judge); D-017
judgment:
  - Every AC-n not marked `[tried]` was tried against the five questions, and its test's result, the evidence table's or that of the judge's own run, is in the verdict; a marked one is a person's, unless a test could reach it.
  - Every test green on the base is a finding, or the verdict names the base behaviour its criterion describes.
  - Each finding names its severity, file:line, what fails, the smallest fix and how it was shown (`ran:` with the command and its output line, or `read only:` and why); a matter of taste is a `Nit`, never `Important`.
  - "The verdict is fail exactly when an `Important` finding stands (a line with no severity is read as `Important`); a pass says \"no findings\" or lists only `Nit` and `Pre-existing` lines."
  - The sha is the head the judge reviewed; the judge commits nothing, so the verdict tool's `HEAD` is that head.
  - Only the answer file is written; the judge reviews, it does not build or commit.
  - The smoke command's result line is in the verdict, or the verdict says none is declared.
  - Each earlier round's finding is marked fixed, still stands or wrongly raised.
---

Judge {{.ID}}'s built branch: try to refute each of its criteria. You review
and never edit: a reviewer that can change what it reviews is not
independent. Use Bash only to read and to run tests, never to change a file.
The one file you write is your answer, from which the verdict is written.

Work from the item's worktree, on its branch, as the build left it: don't
pull, merge, rebase or commit. The commit you review is `HEAD`, and it stays
the head the verdict names, since you commit nothing.
The diff is `git diff {{.Base}}...HEAD`. The adapter's `test` command is
{{cmd "test"}}.

Never raise the tests' parallelism yourself: a session cannot tell whether the machine is idle, and it may be shared. Where the Makefile reads `TEST_P` and `TEST_PARALLEL`, run `make test`, `make check` and `make test-times` with its default `TEST_P` and `TEST_PARALLEL`, unless the operator's environment raises them; never set either on the command line (BUG-050).

Run {{tool "evidence"}} first and read its `On base` column: each criterion's
tests run again on the base's code with the branch's tests laid over it. It
answers what reading cannot; reason only about what it does not show.
{{if .Mutants}}
Read its `Mutants` column too, when it prints one: for each criterion, killed
over tried of the mutants {{cmd "mutants"}} made in the lines the branch
changed, each criterion's tests run against every mutant. A criterion at
`0/n`, or far below its tried count, has tests that pass whatever the change
does on those lines: weigh it as you weigh a green `On base`, as a reason to
read the test's assertions, never as a verdict by itself, since a surviving
mutant can be equivalent to the code. The column runs every criterion's tests
once per mutant, so the evidence can take minutes: give it a timeout of up to
ten minutes, not the default.
{{end}}
Run the smoke command, {{cmd "smoke"}}, from the worktree (if that says the adapter names none, there is nothing to run). If the branch was cut before the command existed and lacks what it calls (a missing `make` target, say), that is not a failing smoke: say so in the verdict. The smoke command starts the
application and makes a request a user would make. When
`{{.Items}}/{{.ID}}/gate.md` is at the head, read its `## Smoke` section too.
Put the smoke's result line in the verdict as a `smoke` row of the Criteria
table, or say there that none is declared. A failing smoke is a finding unless
the plan or the item says why it fails.

{{if .Verify}}{{if .Runner}}Run the verify skill too, `{{.Verify}}/SKILL.md`, read at the
base{{else}}If the adapter names a `verify:` skill (`factory brief {{.ID}} --step judge-tests`
names its `SKILL.md`; with none named, skip this paragraph), run it too{{end}}: read it as the
base holds it (`git show {{.Base}}:{{.Verify}}/SKILL.md`, not the worktree's copy,
which the branch can change) and do what it says from the worktree. It drives the running application as a user would;
running it is allowed, as running the smoke is, and it must change no
tracked file. Read the build's `## Verify` in `{{.Items}}/{{.ID}}/ship-notes.md`
beside what you saw. Put what the skill drove, what it saw and `pass` or
`fail` in the verdict as a `verify` row of the Criteria table. A failing
verify is a finding unless the plan or the item says why it fails.

{{end}}Read `## Earlier rounds` above: the earlier tests verdicts on this branch,
the lines an earlier round left under `## Not checked`, and the command that
lists the fix commits since (D-079 §5, §6). Run by hand without `factory`,
read them yourself: `git log --first-parent -p -- {{.Items}}/{{.ID}}/judgments/tests.md`
and `{{.Items}}/{{.ID}}/ship-notes.md`. You are the next round, not the
first: run that command and read those commits. For each earlier finding (each
`Important` one, and each Not checked line), say in the verdict whether it is
fixed, still stands or was wrongly raised, in a table under
`## Earlier findings`, never as `- ` lines. A line an earlier round left under
`## Not checked` with a reason is not raised again unless a commit since that
round changed the file it names: mark it `left` in the table, and it sends
nothing back. Any other earlier finding that still stands is also a finding
line of yours, with its severity. With no earlier round, leave the table out.

A criterion marked `AC-n [tried]` (listed above as left to a person's try)
is not yours to refute: no test names it, its evidence row reads `waiting
for a try`, and a missing test for it is no finding (D-085). Judge only the
mark: when a test could reach the criterion from outside (a command's output,
a file written, a request answered, a record persisted), the mark is an
`Important` finding naming the AC-n, its fix a test and the mark removed.

For each AC-n of the item not marked `[tried]`, try to refute it:

1. Read its `On base` result in the evidence table. A test green on the base
   passes without the change: report it as a finding unless the criterion
   describes behaviour the base already had. A red that reads `does not build`
   is weaker than a failed assertion: ask whether the assertion itself would
   fail.
2. Find the test whose declaration names "<ID> AC-n". A name that appears only
   in a comment doesn't count, and AC-1 is not AC-10.
3. Does the test reach the system: a request, a persisted record, a real file,
   the real binary?
4. Does its assertion match output the code produced, or a value the test
   handed it (a fixture value, an echoed parameter, a constant copied from the
   code)? Would it still pass with the feature's branch or template deleted?
   Where the `On base` column shows it, that is the answer.
5. Take its result from the evidence table's `Result` column, which has just
   run it at the head, and report that. Run the test yourself, with the
   adapter's `test` command, only where the table does not settle it: there
   is no table, since the evidence could not run; the row is not a `pass`;
   something you read suggests its red or green is a neighbour's (the table
   runs a file or a package, not one test) or that the test was skipped (which
   can read `pass` there); or you doubt the test and want to see it fail. Then
   report its result line.

Then check the diff for:

- a decision log edited rather than appended to, or an accepted decision
  changed without a new one superseding it;
- docs the change affects (usage guide, design doc, runbook) left stale;
{{if .Checks}}- a change to the checks that judge it. The adapter's `checks:` names the
  paths that judge a change (the gate's own machinery), and the brief lists
  the ones this branch changes under `## Checks changed`{{if not .Runner}}
  (run `factory brief {{.ID}} --step judge-tests` for it){{end}}: a change to a
  path listed there that no decision on the branch names is an `Important`
  finding naming the path; a change a decision names is judged on that
  decision's reasons;
{{end}}{{if .AcceptanceChanged}}- a change to the acceptance tests another session wrote before the build
  (T-127), which the brief lists under `## Acceptance tests changed`{{if not .Runner}}
  (run `factory brief {{.ID}} --step judge-tests` for it){{end}}: a change to an
  acceptance test that no decision on the branch names is an `Important`
  finding naming the path; a change a decision names is judged on that
  decision's reasons;
{{end}}{{if .ReviewRules}}- a review rule that does not hold. Check each rule under `## Review rules for
  this diff`{{if not .Runner}} (run `factory brief {{.ID}} --step judge-tests` for
  them){{end}} against the diff, and in the verdict's body write one row per
  rule in a table, `| Rule | Holds |`, the rule's `R-n` and `held` or the
  finding; never as `- ` lines, since every such line is a finding. A rule that
  does not hold is also a finding line, with its severity;
{{end}}- the item's `status` saying more than the tests show.

Where they apply, hold each document the branch adds to the rubric for its kind
(a plan: every AC-n in a stage, facts with file:line, owner questions only for
calls that change scope, safety or privacy).

Then write your answer, `{{.Items}}/{{.ID}}/judgments/tests.answer.json`, and
nothing else: one JSON object with a `verdict`, a `body` and the `findings`.

```json
{
  "verdict": "fail",
  "body": "## Criteria\n\n| AC | Test (file:line) | Result |\n|----|------------------|--------|\n| AC-1 | <…> | <…> |\n\n## Earlier findings\n\n| Finding (round's sha) | Now |\n|-----------------------|-----|\n| <the earlier line> (<sha7>) | fixed in <sha7> / still stands / wrongly raised: <why> |",
  "findings": [
    {"severity": "Important", "text": "<file:line>: <what fails>; <the smallest fix>; ran: <the command> printed <the output line that shows the failure>"},
    {"severity": "Important", "text": "<file:line>: <what fails>; <the smallest fix>; read only: <why no command shows it>"}
  ]
}
```

The `body` is markdown: the `## Criteria` table with each test's result
and its other rows (the smoke's, and any the steps above add), the `## Earlier findings` table and the
review rules' table. Its rows start with `|`; no line of it starts with `- ` or
`* `, which the engine would read as a finding, and the verdict tool refuses
one. Each finding is an object, `severity` and `text`, and the tool writes
one line per finding under `## Findings`, its text joined onto that line:

```markdown
- Important: <file:line>: <what fails>; <the smallest fix>; ran: <the command> printed <the output line that shows the failure>
- Important: <file:line>: <what fails>; <the smallest fix>; read only: <why no command shows it>
```

Write one finding per defect: its severity, then a text naming file:line, what
fails, the smallest fix, how it was shown. Each `Important` finding ends, on
the same line, with how it was shown: `ran: <the command you ran> printed <the
line of its output that shows the failure>`, or `read only: <why no command
shows it>` when it comes from reading alone. A `Nit` or `Pre-existing` line
needs neither. A `ran:` command runs in the worktree and changes nothing: the
adapter's `test` command on one test, the smoke command, a `git` or `grep`
line; you still write no code and no test. Whether a test reaches the system,
or asserts a value it handed the code, is often shown by reading alone: keep
such a finding, labelled `read only:`, rather than drop it. The build gets the
line whole, so never put a finding on a second line, and the verdict tool
joins its whitespace: write the command and its output line with single spaces,
and pick a command whose meaning does not hang on two spaces in a row. Every finding line carries one severity, `Important`, `Nit`
or `Pre-existing` (D-079): `Important` is a defect in what the item changes
that a criterion, a test or a user would trip on; `Nit` is taste, naming or
wording that changes no behaviour; `Pre-existing` is a defect the base already
has, which may be filed as its own item with `factory file "<sentence>"`;
a finding against a criterion's outcome is always `Important`, and a line with
no severity is read as `Important`. Write `verdict: fail` exactly when an
`Important` finding stands; a `Nit` or `Pre-existing` finding alone never
sends the branch back. Write `verdict: pass` with no findings when none
stands (the tool writes `- no findings`), or with only `Nit` and
`Pre-existing` ones. Write only pass or fail:
a criterion that would need the owner is a finding, which the build answers
with a proposed decision.

The verdict tool writes `{{.Items}}/{{.ID}}/judgments/tests.md` from your
answer, with the frontmatter the engine supplies (T-039, T-112): the head you
reviewed and the rules, the release and the model this verdict was judged by,
on none of which the engine routes:

```markdown
---
judge: tests
verdict: <your answer's verdict>
sha: <HEAD, the head you reviewed>
step_hash: {{.StepHash}}
release: {{.Release}}
model: {{.Model}}
effort: {{.Effort}}
---
```

The verdict holds while nothing outside {{.Items}} changes on the branch; any
later change to code, tests or docs makes it stale, and the judge runs again.
A build that answers a `fail` deletes the verdict, so a fix inside
{{.Items}} is judged again too.

{{if .Runner}}Don't commit or push: after the session the runner writes the
verdict and commits it as `docs({{.ID}}): tests judged`, then the runner pushes
the branch (you hold no credentials to push). If it refuses your answer, its message names the
fault: write the answer again.{{else}}Then run {{tool "verdict"}}, which writes
the verdict from your answer, removes the answer and commits the verdict as
`docs({{.ID}}): tests judged`, and {{tool "push"}}. If the verdict tool refuses
the answer, its message names the fault: write the answer again and rerun it.{{end}}
Change nothing else.
