---
step: merge
skill: sf-merge
description: Merge a judged decision's pull request (docs/D-NNN-judge) under merge self once its checks are green, or say the owner merges it under merge owner. Use when a decision reads judged.
argument_hint: <D-NNN>
model: sonnet
effort: low
from: [judged]
to: [decided]
back: [proposed]
after: [merge]
reads: [read_first]
source: D-054 §6 (merging becomes the factory's); D-071 §1, §6 (the merge step, and a judged branch that no longer merges)
judgment:
  - It merges only the decision's own docs/D-NNN-judge pull request, with a merge commit, never another branch.
  - It merges only when the pull request is open, not a draft, merges cleanly, and every check it carries is green.
  - It changes no file; a conflict, a red check or a changed file outside the decisions directory is reported, not fixed or merged here.
---

{{forgeRule}} Here you read a pull request's state, files and checks to
decide, never its text.

{{if .Runner}}You hold no forge credentials, and the runner merges `docs/{{.ID}}-judge` after this session (`merge`) only when the pull request is open, not a draft, `MERGEABLE`, changes only files under `{{.Decisions}}/` and every check is green{{if ne .MergeBy "self"}}; under `merge: owner` it merges nothing. Don't merge: the owner does{{end}}. Run nothing and change no file; end the session.{{else}}{{if eq .MergeBy "self"}}The owner judge has judged {{.ID}} on `docs/{{.ID}}-judge`, and the
repository lets Claude merge green work (`merge: self`, D-071 §1). Read the
pull request: `gh pr view docs/{{.ID}}-judge --json state,isDraft,mergeable,statusCheckRollup,files`.

It changes only a decision and its verdict file, so it carries
no `factory/gate` and no evidence, and neither is required. Merge it with
`gh pr merge docs/{{.ID}}-judge --merge` when it is open, not a draft,
`mergeable` is `MERGEABLE`, every file it changes is under `{{.Decisions}}/`
(the decision, a superseding one, and their verdicts), and every check in `statusCheckRollup` is green
(none reported is green). Then `git fetch` and `factory state {{.ID}}` reads
`decided`.

If it no longer merges into {{.Base}}, stop: `factory state {{.ID}}` reads
`proposed`, and the owner judge merges the base and judges again. If a check
is red or still running, or Claude Code's permission check refuses the merge,
don't retry it another way: say why and give the pull request's URL.{{else}}Don't merge: the owner does. Under `merge: owner`, give the owner the
pull request's URL: `gh pr view docs/{{.ID}}-judge --json url`.{{end}}{{end}}
