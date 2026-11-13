# T-027 plan: A pull request lists the decisions its branch adds or changes, the proposed ones apart, so the owner reads them at the merge

## Owner questions

None.

## Answers taken

- The pull request lists decisions, the proposed ones apart: D-029 §6. It informs the merge and blocks nothing: D-001, D-005 §4.
- The body must not change from one `factory pr` run to the next unless the branch's own change does, or `shipped.md` is committed again on every run: D-024 §2.
- `pr` never refuses and drafts only for the gate, the smoke, the tests judge or a criterion (D-021 §4, D-024 §1). A proposed decision is not one of them (AC-3; the item's scope rules out drafting for it).
- The diff is `base...head` (merge-base), `A` and `M` only, and the one-file form of `decisions` is not read: the item's two drafted decisions, recorded below as one decision.
- Where the section goes in the body, its wording, how the title and status are read, and file order are the agent's choice, recorded below. None reaches a case in D-005 §3, so no question goes to the owner.

## Facts

- The body is assembled in one line: template, ship-notes, then `## Evidence`, `## Gate`, `## Smoke`, `## Tests judge`, `## Not checked` (`internal/tools/pr.go:62-93`). The new section is one more string spliced into that concatenation.
- Draft is computed only from the gate, the smoke, the tests verdict and the evidence rows (`internal/tools/pr.go:101`). Nothing the new section reads should feed it.
- `pr` already works around body churn: the evidence is labelled with the last commit outside `items_dir` (`internal/tools/pr.go:53-58`), and the tests section names the head by code (`internal/tools/pr.go:349-350`, D-024 §2).
- `pr` runs git in the item's worktree through `git(wt, ...)` (`internal/tools/pr.go:56`, `:64`). The worktree shares the repository, so `env.Engine.Adapter.Base` (a full ref, `refs/remotes/origin/main`, per gotchas "The adapter is read from origin's default branch first") resolves there. `unjudged` already uses `e.Adapter.Base` as a git argument in the worktree (`internal/tools/pr.go:300`).
- `Engine.hasWork` reads `git diff --no-renames --name-status -z <Base>...<ref>` and recognises a decision file as a path under `strings.Trim(Decisions, "/") + "/"` (`internal/state/state.go:1108-1121`). It is unexported; the new code repeats the same diff, restricted by pathspec to the decisions directory, in `internal/tools`. `--no-renames` makes a renamed decision a `D` plus an `A`, so the new name is listed and the old is not.
- `Adapter.Decisions` is "a directory of <ID>.md files, or one .md file with a `## D-NNN` heading per decision" (`internal/adapter/adapter.go:41-43`). Its default is empty (`internal/adapter/adapter_test.go:35`). The one-file form is told apart by the `.md` suffix elsewhere (`internal/tools/new.go:100`, `internal/tools/nextid.go:58`, `internal/brief/brief.go:564`).
- Every one of the 43 decisions in `docs/decisions/` has its status on a line `**status**: accepted` or `**status**: proposed` (checked with grep: 28 accepted, 15 proposed), and its first line is `# D-NNN — <the call>` (e.g. `docs/decisions/D-044.md:1`, `:5`). The decision template is `internal/tools/templates/decision.md`.
- With `forge: none`, `noForge.Prepare` commits the body as `<items_dir>/<ID>/shipped.md` only when it changed (`internal/tools/forge.go:39`, `:48-52`). So the same body text covers AC-1's `shipped.md` half with no forge change.
- The pr tests live in `cmd/factory/ship_test.go` `TestPR` (`:914`). The fixture `shipPRRepoGate` (`:820-839`) claims T-1 from `claimRepo` (`cmd/factory/claim_test.go:23-45`, whose adapter has no `decisions` line), commits the work, a tests verdict and a passing gate, in that order. The fake gh copies the `--body-file` to `$GH_BODY` (`cmd/factory/ship_test.go:800-815`). The forge-none case is at `:1449`.
- This repository has no pull request template (`.github/` holds only `workflows`), so no existing `## Decisions` heading collides.
- Where the docs describe the body: scenario 17 step 3 (`docs/architecture/scenarios.md:441`) and its test list (`:462-475`), the `factory pr` row of the development view (`docs/architecture/development-view.md:103`), the planned-scenarios row for T-027 (`docs/architecture/scenarios.md:682`), and the ship step's sentence listing what the body carries (`steps/ship.md:78-79`).

## Stages

### Stage 1: the Decisions section in `factory pr`'s body (AC-1, AC-2, AC-3)

One stage: the three criteria are one function and its call. It fits one session and merges on its own.

**Changes.**

- `internal/tools/pr.go`: a `decisionsSection(env Env, wt, head string) string`:
  - With `Adapter.Decisions` empty: `The repository declares no decisions (the adapter has no decisions).`
  - With it ending in `.md`: `Decisions are one file, <path>: the one-file form is not read.`
  - Otherwise, with `dir := strings.Trim(Decisions, "/")`: run `git diff --no-renames --name-status -z <Base>...<head> -- <dir>/` in `wt` and keep the `A` and `M` entries. For each, `git show <head>:<path>`, then:
    - the title is the first line with a leading `# ` cut;
    - the status is the value of the first line matching `(?im)^\*\*status\*\*:\s*(.*)$`, or `no status line`;
    - a status whose lowercased value starts with `proposed` is proposed.
  - None kept: `No decision changed: the branch adds or changes no file under <dir>/.`
  - Otherwise up to two lists, each sorted by path, each line `` - `<path>`: <title> (<status>) ``, passed through `cell` like other text the body copies:
    - `Proposed, waiting for the owner:` first;
    - then `Added or changed, not proposed:`.
  - A failing diff (no merge-base, say) gives `The decisions could not be read: <error>.` and does not refuse.
  - Splice `"## Decisions\n\n" + text` into the body before `## Evidence` (`pr.go:93`). `Draft` stays as it is.
- `cmd/factory/ship_test.go`, in `TestPR`, three `t.Run`s whose names start `T-027 AC-1:`, `T-027 AC-2:`, `T-027 AC-3:`.
  - They need decision files committed before the gate runs, or the gate goes stale and the body is a draft for that reason. Give `shipPRRepoGate` a sibling, or an extra-files argument, that writes files with the work commit. Changing a decision needs it on `main` before the claim: commit and push it in `w` before `factory claim`. A small helper beside `claimRepo` does that.
- `docs/decisions/D-046.md` (or the id `bin/factory next-id D` gives then): the decision below.
- Docs in the same commit (D-008): scenario 17 step 3 and its test list, the `factory pr` row in the development view, the T-027 planned-scenarios row removed, `steps/ship.md:78-79` naming the decisions among what the body carries (then `go test ./steps -update` / `make skills`), and the trap below in `docs/gotchas.md`.

**How the tests reach the system.** Through the built binary, as every `TestPR` case does (`shipRun(t, w, env, "--offline", "pr", "T-1")`). Each case reads the body the fake gh received (`$GH_BODY`) or `shipped.md` on the pushed branch (`claimGit(w, "show", branch+":docs/work-items/T-1/shipped.md")`), and the gh log for `--draft`.

- **AC-1.** The adapter has `decisions: docs/decisions`. `main` holds `D-001.md` (accepted). The branch modifies `D-001.md`, adds `D-002.md` (accepted), deletes a third, `D-003.md`, which `main` also held, and adds a non-decision file elsewhere. The body's `## Decisions` names `docs/decisions/D-001.md` and `D-002.md`, each with its title line and `(accepted)`, and not `D-003.md`. Then the same with `forge: none`: `shipped.md` holds the same section. A second `pr` run adds no commit (the existing check at `:1474`, repeated).
- **AC-2.** (a) `decisions: docs/decisions` and no decision file touched: the section says no decision changed. (b) No `decisions` in the adapter: it says the repository declares no decisions. (c) `decisions: docs/decisions.md`: it says the one-file form is not read. (c) proves the recorded default, not a criterion.
- **AC-3.** The branch adds `D-002.md` with `**status**: proposed` and `D-003.md` accepted. The proposed one is under `Proposed, waiting for the owner:`, the accepted one under the other list. With the gate, the verdict and the row green, the gh log has `pr create` without `--draft`, and `pr` prints `(ready)`.

**Deliberately left alone.** `Engine.hasWork` and anything in `internal/state` (no route reads the section; it is not exported to share). The forge code. The one-file form of `decisions`. Drafting for a proposed decision. Plan-drafted decisions not yet written as files. `cmd/factory/review_threads_test.go` and the state's `CoversHead` (the Tests judge section is untouched).

## Decisions to record

### D-046 — A pull request's Decisions section lists the decision files the branch adds or changes against the merge-base, the proposed ones first; deletions and the one-file form are not listed

**status**: proposed. Origin: T-027, under D-029 §6. Every point is the agent's choice.

**Context**: D-029 §6 has the pull request list the decisions its branch adds or changes, the proposed ones apart, so the owner reads them at the merge. The body must stay the same from one `factory pr` run to the next (D-024 §2).

**Decision**:

1. **The diff.** `factory pr` reads `git diff --no-renames --name-status <base>...<head>` under the adapter's `decisions` directory: the merge-base, as `Engine.hasWork` does. A branch behind the base does not list the base's newer decisions, and the body does not change when the base moves.
2. **What is listed.** Only `A` and `M` entries, by path. A deletion is not listed, since decisions are append-only (D-005 §4). A rename is listed under its new name.
3. **What each line says.** For each file, its path, its first line with `# ` cut, and its `**status**:` value read at the head, or `no status line`. A status starting with `proposed` is listed first, under "Proposed, waiting for the owner". The rest come after, each list sorted by path.
4. **Where, and what it changes.** `## Decisions` comes before `## Evidence`, since it is what the owner's attention is owed first (D-029). It never makes the pull request a draft and never refuses (D-001, D-021 §4).
5. **The other forms.** With no `decisions` in the adapter, the section says the repository declares none. With the one-file form (`.md`), it says the form is not read; listing its headings is a later item. A diff git cannot make (no merge-base) is said in the section, and `pr` goes on.

**Consequences**: The owner sees every proposed decision of a branch in the pull request. A decision the plan drafted but the build has not written is not a file and is not listed. A decision changed on the branch and then reverted to the base's text is not listed (no `M` against the merge-base). A status line written another way (e.g. `Status:` without the bold) reads as `no status line`, which the owner sees.

**Supersedes**: nothing.

## Verification

- `go test -count=1 -run 'TestPR' ./cmd/factory` fails before the change on the three `T-027 AC-n` runs, for the missing section. It passes after.
- `make check` (lint, tests including `tools/process/architecture_test.go`, which checks the quoted test names in scenario 17, and `TestSkillsInSync` after `steps/ship.md` changes).
- `bin/factory evidence T-027` shows AC-1 to AC-3 pass.
- Manual, on this repository's own pull request for T-027: its body has `## Decisions` naming `docs/decisions/D-046.md` under "Proposed, waiting for the owner", and the pull request opens ready when the gate and the verdict are green.

## For the build session

- **Write the decision before the gate.** The decision file, the docs and the tests all go in before `factory gate`. A decision added after the gate makes the gate record stale (it is outside `items_dir`), and the pull request opens as a draft for that reason, not for the decision. The same holds in the tests: commit the decision fixtures before `factory gate`.
- **A tests fixture needs a decision on `main` to test `M` and the unlisted `D`.** `claimRepo` writes only items. Commit and push the base's decision files in `w` before `factory claim`, or the branch can only add them.
- **Do not reuse `hasWork`'s `A`-only skip.** That rule says that adding a decision is not build work. This section lists `A` and `M`, from the same diff shape, with a pathspec instead of the exclude.
- **Run git with the full base ref** (`env.Engine.Adapter.Base`), never `adapter.Short(...)`: a tag named like the short ref would shadow it (gotchas "The adapter is read from origin's default branch first").
- **Keep the body deterministic.** Use no commit shas, no dates and no map iteration order in the section: sort the paths. Otherwise `shipped.md` is committed again on each run (D-024 §2), and `TestPR`'s forge-none "run again it adds no commit" check would catch it only if it ran with decisions; make the AC-1 forge-none case repeat that check.
- **Gotcha to add** (under "The engine reads git, not your checkout", next to the D-024 entries): the Decisions section lists decision files against the merge-base. A decision the branch deletes, or one it changed and reverted, is not listed, and a status line not written `**status**:` reads as `no status line`.
- **Stale doc to fix:** `docs/architecture/scenarios.md:682` (the T-027 planned row) goes once the section is in scenario 17.

## Read first

- `docs/architecture/scenarios.md#17-the-ship-steps-known-parts-run-as-tools`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
- `docs/gotchas.md#writing-tests`
- `docs/decisions/D-024.md`
- `docs/decisions/D-029.md`
