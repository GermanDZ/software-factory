---
step: acceptance
skill: sf-acceptance
description: Write a planned feature's acceptance tests from its item and plan alone, before the build and without seeing it, one test per criterion that fails until the build makes it pass, and record their paths. Use when a planned feature reads next sf-acceptance under the adapter's acceptance_author.
argument_hint: <ID>
model: opus
effort: medium
from: [planned]
to: [planned]
before: [claim]
after: [push]
reads: [item, plan, decisions, read_first]
source: T-127 (D-219, D-220, D-221); the build step's test-first rules (steps/build.md)
judgment:
  - 'Every AC-n of the item has one test named "<ID> AC-n …" in its declaration, written from the item and the plan, never from code the build has not written yet.'
  - Each test reaches the system from outside (the binary, a request, fixtures, exported API that exists today), so it compiles on today's code and fails by its assertion, not by a build error.
  - Each test asserts a result decided from the criterion, covering the boundary and error cases the criterion implies, not only the main path.
  - The record lists every path written, tests and fixtures alike, and nothing the build will write.
  - Nothing outside the tests and the record changes, no code, no doc, no step.
---

Write the acceptance tests for {{.ID}}, before its build, from the item and
its plan alone.

{{if .Runner}}The runner claimed it before this session: you are in its worktree, on its branch. Work there.{{else}}Claim it: {{tool "claim"}}. It names the branch and the worktree; work in the worktree.{{end}}

You never see the build: it has not started, and the session that builds the
item will not change what you write. The tests are the checks that judge it,
out of its reach (T-127). Read the item, the plan, the decisions they cite and
the read list; read the code they name, the existing tests near it and their
fixtures, to learn how a test reaches the system here.

For each AC-n, write one test whose declaration carries "{{.ID}} AC-n: …", the
id and the criterion together (a comment doesn't count). Each test:

- reaches the system from outside: the real binary, a request, a persisted
  record, a real file, a rendered step, or exported API that exists on the base
  today. A test that calls a function or type the build will add does not
  compile, and in Go a test that does not compile fails every test of its
  package and the gate. Reach the new behaviour through what exists (a command,
  a flag, a file the system reads) so the test builds today and fails by its
  assertion;
- asserts a result decided from the criterion before any code exists, never a
  value the test itself supplied;
- covers the boundary and error cases the criterion implies.

Run the tests ({{cmd "test"}}) and watch each one fail by assertion. One that
passes on today's code proves nothing about the build: rewrite it so it fails
until the criterion holds, or, when the criterion already holds today, write
why in the record's body.

Write {{.Items}}/{{.ID}}/acceptance.md:

```markdown
---
tests: [<every path you wrote, test files and their fixtures, repository-relative>]
---

<one line per criterion: which test names it and what it checks>
```

The engine reads `tests:` at the commit that adds this file and keeps those
paths out of the branch's work, so the item stays `planned` until the build's
first commit; a later edit of the record changes nothing it reads. Change
nothing else: no code, no doc, no step, no other item's file.

Commit the tests and the record together as `test({{.ID}}): acceptance tests`{{if .Runner}}; the runner pushes the branch after the session (you hold no credentials to push).{{else}} and push.{{end}} Don't build: the next session does.
