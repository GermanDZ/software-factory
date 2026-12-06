# Study 2026-12-06: report

## What was walked

The base is `171d4fa6783741ddb75e469ce02298fa4a8b278c` (origin/main, v0.3.0). The study walked 12 journeys (J-1 to J-12) with 4 personas (owner, session, adopting-maintainer, reviewer). Each journey/persona pair ran twice, for 24 walks. All walks used the `roadmap` seed and sonnet at medium effort. Every walk left a record and a data file.

All 24 data files show the seed's origin as it was staged: `main` plus `feat/T-2..T-5`, the seed's 12 commits, and no run log. Their `status --all` JSON is identical. No walk stored anything on the origin. That holds for the read-only journeys, but it also means the journeys whose outcome is a pushed branch or a run record (J-4, J-6, J-7, J-10, J-12) left nothing for the data to show.

Two features of the stage shaped those walks:

- The binary found no software-factory plugin, so `run`, `step`, `inception` and `file` stopped at once (F-1).
- The clone's push URL is `.git/factory/no-push/nowhere.git`, so `claim` could not push (F-2).

## Expectations

| Journey | Persona | Expectation | Kind | Walks | Data | Last study |
|---|---|---|---|---|---|---|
| J-1 | owner | E-1 | experience | met | - | new |
| J-1 | owner | E-2 | experience | met | - | new |
| J-1 | owner | E-3 | outcome | met | origin's branches and commits are the seed's, no run log | new |
| J-2 | owner | E-1 | experience | met | - | new |
| J-2 | owner | E-2 | experience | not met | - | new |
| J-2 | owner | E-3 | outcome | met | origin's branches and commits are the seed's | new |
| J-3 | session | E-1 | experience | not met | - | new |
| J-3 | session | E-2 | experience | not met | - | new |
| J-3 | session | E-3 | experience | met | - | new |
| J-3 | session | E-4 | experience | met | - | new |
| J-3 | session | E-5 | outcome | met | origin's branches and commits are the seed's | new |
| J-4 | owner | E-1 | outcome | not reached | no run log | new |
| J-4 | owner | E-2 | outcome | not reached | no new commit on any branch; T-2 still planned | new |
| J-4 | owner | E-3 | experience | not reached | - | new |
| J-5 | adopting-maintainer | E-1 | outcome | met | the data holds no tree listing; origin unchanged | new |
| J-5 | adopting-maintainer | E-2 | experience | not met | - | new |
| J-6 | owner | E-1 | outcome | not reached | only the seed repository; no new repository | new |
| J-6 | owner | E-2 | outcome | not reached | only the seed repository; no new repository | new |
| J-6 | owner | E-3 | outcome | not reached | only the seed repository; no new repository | new |
| J-6 | owner | E-4 | outcome | not reached | only the seed repository; no new repository | new |
| J-6 | owner | E-5 | experience | not reached | - | new |
| J-7 | session | E-1 | outcome | not met | no T-1 branch on origin | new |
| J-7 | session | E-2 | outcome | not met | T-1 still reads ready | new |
| J-7 | session | E-3 | outcome | not met | no T-1 branch; the data holds no worktree listing | new |
| J-8 | reviewer | E-1 | experience | met | - | new |
| J-8 | reviewer | E-2 | experience | met | - | new |
| J-8 | reviewer | E-3 | experience | met | - | new |
| J-8 | reviewer | E-4 | outcome | met | origin's branches and commits are the seed's | new |
| J-9 | owner | E-1 | experience | not met | - | new |
| J-9 | owner | E-2 | outcome | met | origin's branches and commits are the seed's | new |
| J-10 | owner | E-1 | outcome | not met | only D-1; no new decision | new |
| J-10 | owner | E-2 | outcome | not met | D-1 still reads proposed | new |
| J-10 | owner | E-3 | experience | not met | - | new |
| J-11 | adopting-maintainer | E-1 | outcome | met | origin unchanged; the adapter edit was never committed | new |
| J-11 | adopting-maintainer | E-2 | experience | not met | - | new |
| J-11 | adopting-maintainer | E-3 | experience | not met | - | new |
| J-12 | owner | E-1 | outcome | not met | no new item, no new branch on origin | new |
| J-12 | owner | E-2 | outcome | not reached | no new item to hold an id | new |
| J-12 | owner | E-3 | experience | not met | - | new |
| J-12 | owner | E-4 | experience | not met | - | new |

Notes on the cells:

- **J-1 E-1 and E-2:** both owners saw every state only with `status --all`, which they found by guessing (F-9). Neither record times the command, and neither complains that it was slow.
- **J-2 E-2:** both owners found T-5 and D-1. Neither could read T-5's question or what D-1 proposes, and neither could tell whether D-1 waits on them (F-3).
- **J-3 E-1:** both briefs named the step, the item and the plan. Neither record shows a list of files to read first (F-5).
- **J-5 E-1 and J-11 E-1:** both records list the tracked files: `.claude/factory.yml` is the only factory file. The data files hold no tree listing, so they neither confirm nor contradict this.
- **J-7:** both sessions ran `factory claim T-1` twice. Every run was refused at the push, and the tool removed its own branch and worktree.
- **J-10 E-3:** walk 1 edited D-1's status line by hand with `sed` and left it uncommitted. Walk 2 was denied the edit and changed nothing. In neither walk was the call changed.
- **J-12 E-4:** `factory file` failed in both walks. Both owners then used `next-id` and `new item T-007` and typed the id themselves.

## Findings

### F-1: The stage has no plugin, so every command that starts a session stops at once

- **Expectations:** J-4 E-1, E-2 and E-3; J-6 E-1 to E-5; J-12 E-1 and E-4.
- **Walks:** J-4.owner.1 and .2 (`run --max 1 --budget 2` and `step T-2`), J-2.owner.2 (`step T-5`), J-6.owner.1 and .2 (`inception ../brief.md` from a new repository and from the seed), J-12.owner.1 and .2 (`file "<sentence>"`). Every one printed `no software-factory plugin found: set FACTORY_PLUGIN_DIR ... or install it in Claude Code (...)` and did nothing else.
- **Data:** J-4.owner.1 and .2 show no run log. J-6 and J-12, both walks, show only the seed's branches.
- **Severity:** Important. Three of the twelve journeys cannot be reached on the stage. Their outcomes go unmeasured.

The personas read the message correctly and declined to install anything, as the journeys ask.

To file: "make stage gives the stage the software-factory plugin and sets FACTORY_PLUGIN_DIR for the walk, so a walk's factory run, step, file and inception start their session instead of stopping on 'no software-factory plugin found' (finding 2026-12-06/F-1)"

### F-2: The stage's clone cannot push, so no walk can leave a branch on the origin

- **Expectations:** J-7 E-1, E-2 and E-3 (and J-12 E-1 once F-1 is fixed).
- **Walks:** J-7.session.1 and .2. `git remote -v` showed origin fetching from `origin.git` but pushing to `.git/factory/no-push/nowhere.git`. `factory claim T-1` failed on `fatal: '.git/factory/no-push/nowhere.git' does not appear to be a git repository`, twice in each walk.
- **Data:** J-7.session.1 and .2: origin holds no `feat/T-1-*` branch, and T-1 reads `ready`.
- **Severity:** Important. While the clone cannot push, every "the origin holds a new branch" expectation is unreachable. Every "the origin is unchanged" expectation is met whatever the product does.

To file: "make stage gives the stage's clone a push URL to its own bare origin, so a walk's factory claim and factory file can leave the branch a study's data file shows (finding 2026-12-06/F-2)"

### F-3: The owner cannot see what the needs-owner item and the proposed decision wait for

- **Expectation:** J-2 E-2.
- **Walks:** J-2.owner.1 and .2. Both found T-5 `needs-owner` ("the questions judge kept questions for the owner") and D-1 `proposed`, both with next `sf-judge-owner`. Neither could read T-5's question or what D-1 proposes. `brief T-5` and `brief D-1` are addressed to a judge session. Both owners were unsure whether D-1 waits on them or on an agent.
- **Data:** J-2.owner.1 and .2: the status JSON gives T-5 the `questions` verdict `owner`, and D-1 a title and nothing else.
- **Severity:** Important.

To file: "factory state <ID>, for an item that reads needs-owner, prints the questions kept for the owner, and for a proposed decision prints its title, its decision and that the owner judge will decide it in the owner's place unless the owner does first (finding 2026-12-06/F-3)"

### F-4: An owner has no way to overrule a proposed decision but to hand-edit files from a judge's brief

- **Expectations:** J-10 E-1, E-2 and E-3.
- **Walks:** J-10.owner.1 and .2. Neither found an overrule or supersede command in `--help` or `tools`. Both fell back on `brief D-1`, written for the owner judge.
  - Walk 1 created `D-2` with `new decision`, filled it in by hand, edited D-1's status with `sed` and did not commit. Afterwards `status` still showed D-1 `proposed`, and nothing told the owner whether the edits would count.
  - Walk 2 got an empty `D-002` template, and its commit was denied.
- **Data:** J-10.owner.1 and .2: D-1 is the only decision and reads `proposed`.
- **Severity:** Important.

To file: "factory overrule <D-n> \"<the owner's call>\" writes a new accepted decision that supersedes the proposed one, marks the earlier one superseded without touching its text, and pushes both on their own branch (finding 2026-12-06/F-4)"

### F-5: The build brief names no decisions and no files to read first

- **Expectations:** J-3 E-1 and E-2.
- **Walks:** J-3.session.1: "The brief has no section listing the decisions that bear on the step; I saw none cited". J-3.session.2: the brief "did not contain a list of the decisions that bear on the item", nor "anything about the repository's layout". Neither brief said the item cites no decisions, and neither record names a read-first list.
- **Data:** -. These are experience expectations, and J-3's data is unchanged.
- **Severity:** Important.

To file: "factory brief names the decisions the item cites, or says it cites none, and lists the files to read first, from the item and its plan (finding 2026-12-06/F-5)"

### F-6: An adopting maintainer cannot find how the process's skills are installed and shared

- **Expectation:** J-5 E-2.
- **Walks:** J-5.adopting-maintainer.1 and .2. `--help`, `adopt --help`, `tools`, a grep of the repository, and (in walk 1) a search of `adopt --brief` said nothing about it. In walk 2, `factory skills` and `factory install` were unknown commands. The install instruction exists only inside the missing-plugin error that J-4, J-6 and J-12 met.
- **Severity:** Important.

To file: "factory --help and factory adopt --help say that the process's skills come from the software-factory Claude Code plugin, installed once per machine and never copied into the repository, and how to install it (finding 2026-12-06/F-6)"

### F-7: A brief silently ignores an uncommitted adapter change, and nothing says it reads the base

- **Expectations:** J-11 E-2 and E-3.
- **Walks:** J-11.adopting-maintainer.1 and .2. Both edited `commands.test` in `.claude/factory.yml` without committing, then re-ran `brief`. The brief still showed `sh tests/run.sh`. Both guessed the factory reads the pushed base, and neither could confirm it: "No help text or message told me whether the working copy or pushed state counts". Walk 2 tried `brief --base HEAD` and got "flag provided but not defined".
- **Data:** J-11, both walks: origin unchanged.
- **Severity:** Important. The persona got a stale brief and no reason for it.

To file: "factory brief, when the working copy's adapter differs from the adapter at the base it read, says which ref it read and that the uncommitted change is not in the brief (finding 2026-12-06/F-7)"

### F-8: With no product declared, `journeys` does not say how personas and journeys get written

- **Expectation:** J-9 E-1.
- **Walks:** J-9.owner.1 and .2. `journeys` printed only "no product directory is declared: the adapter has no product:". `study-design --help` and `study --help` print only a usage line. Both owners guessed `study-design` starts it. Neither ran it, because neither could tell what it writes or costs.
- **Severity:** Important. The expectation allows "was told the product has none yet", but only together with how they get written.

To file: "factory journeys, when the adapter declares no product, says how to declare one and that factory study-design writes the personas and journeys, and what it spends (finding 2026-12-06/F-8)"

### F-9: `status` hides ready and done items unless the owner guesses `--all`

- **Expectation:** J-1 E-1.
- **Walks:** J-1.owner.1 and .2 ("I only saw all items by guessing `--all`. The help didn't explain that flag"). J-7.session.1 and .2 found the only ready item, T-1, only through `status --all`.
- **Severity:** Nit.

To file: "factory status says, under its table, how many ready and done items it left out and that --all shows them (finding 2026-12-06/F-9)"

### F-10: Every branch row says "pull request lookup failed: exit status 4" when the forge is none

- **Expectations:** J-1 E-1, J-2 E-1.
- **Walks:** the note puzzled every walk that ran `status`, among them J-1.owner.1 and .2, J-2.owner.1 and .2, J-3.session.1 and .2, J-4.owner.1 and .2, and J-8.reviewer.1 and .2. J-1.owner.1 and .2 doubted whether the states were right because of it.
- **Data:** the status JSON of every walk carries no such note. The states it gives are the ones the personas saw.
- **Severity:** Nit.

To file: "factory status, state and brief print no 'pull request lookup failed' note when the adapter's forge is none (finding 2026-12-06/F-10)"

### F-11: `next` prints a bare id, and it was a decision

- **Expectations:** J-2 E-1, J-3 E-1.
- **Walks:** `next` printed only `D-1` in J-1.owner.1 and .2, J-2.owner.1 and .2, J-3.session.1 and .2, J-4.owner.1 and .2, and J-7.session.1 and .2. The sessions looking for a planned or ready item had to pick one from `status` themselves.
- **Severity:** Nit.

To file: "factory next prints, beside the id, its title, its state and the step it needs (finding 2026-12-06/F-11)"

### F-12: `decisions` prints nothing while a decision reads proposed

- **Expectation:** J-2 E-2.
- **Walks:** in J-2.owner.1, J-3.session.2 and J-8.reviewer.1, `factory decisions` printed nothing while D-1 read proposed. In J-10.owner.1 it listed D-1 on the first run and printed nothing on the second. In J-10.owner.2, `decisions --json` printed `[]`.
- **Severity:** Nit.

To file: "factory decisions, with no decision judged in the owner's place, says so and names the decisions still proposed instead of printing nothing (finding 2026-12-06/F-12)"

### F-13: A refused claim blames another clone when the push URL is not a repository

- **Expectation:** J-7 E-1.
- **Walks:** J-7.session.1 and .2. The message said "another clone may have claimed T-1 first (run factory claim T-1 again to see who)". Re-running showed no one, only the same `does not appear to be a git repository` error. Neither session could tell whether anyone held T-1.
- **Data:** J-7, both walks: origin holds no T-1 branch.
- **Severity:** Nit.

To file: "factory claim, when its push fails for any reason but a rejected ref, says the push failed and why, and suggests another clone only when the origin already holds the item's branch (finding 2026-12-06/F-13)"

### F-14: `next-id` gives zero-padded ids beside a repository's unpadded ones

- **Expectations:** J-10 E-1, J-12 E-4.
- **Walks:**
  - J-12.owner.1 and .2: `next-id T` printed `T-007` beside T-1..T-6. Walk 2: "the number format (three digits) and the number itself (7) are different from the existing ones".
  - J-10.owner.1 and .2: `next-id D` printed `D-002` beside D-1. Walk 1 then typed D-2 by hand, and walk 2 typed D-002.
- **Severity:** Nit.

To file: "factory next-id gives the next id in the width the repository's existing ids use (T-7 beside T-1..T-6) (finding 2026-12-06/F-14)"

### F-15: A reviewer cannot get the evidence table without the item's worktree

- **Expectation:** J-8 E-1.
- **Walks:** J-8.reviewer.1 and .2. `factory evidence T-4` refused: "T-4 has no worktree at .../repo-worktrees/T-4". Walk 1 never learned whether the test passes. Walk 2 rebuilt the on-base check by hand with `git archive`.
- **Severity:** Nit. The reviewers found the criterion, the test and the diff anyway.

To file: "factory evidence <ID> --read-only prints a built item's per-criterion table from its pushed branch without the item's worktree and without committing (finding 2026-12-06/F-15)"

### F-16: `--help` lists command names with no word on what each does

- **Expectations:** J-1 E-2, J-6 E-1, J-9 E-1.
- **Walks:** J-1.owner.1 ("The help gives no descriptions, only a usage line"), J-6.owner.1 ("It doesn't say what any of them does"), J-6.owner.2 ("doesn't say where the brief should go or what shape it should take"), J-9.owner.2 ("no explanation of what a study is"). In J-7.session.1 and .2, `claim --help` answered `"--help" is not a work item id`.
- **Severity:** Nit.

To file: "factory --help gives one line per command saying what it does, and every command answers --help with what it does (finding 2026-12-06/F-16)"

### F-17: A brief says the adapter names no `fast` command, without saying how to name one

- **Expectation:** J-11 E-2.
- **Walks:** J-11.adopting-maintainer.1 ("I didn't know that field existed and nothing told me its syntax") and .2 ("I found no list of them"). J-3.session.1 and .2 also saw "the adapter names no fast command".
- **Severity:** Nit.

To file: "factory brief, when the adapter names no fast command, names the adapter key that declares it (commands.fast) (finding 2026-12-06/F-17)"

## Seen once

- J-1.owner.2: `status` shows ids without titles, so the owner could not tell what each item is about. The JSON carries the titles.
- J-3.session.2: the brief told the session it is already in the item's worktree, while it ran in the clone.
- J-8.reviewer.2: T-4's test names "T-4 AC-1" only in a comment, which the brief's own rules say does not count, yet `status` reports no unnamed criterion for T-4. T-4's item file reads `in-progress` while its state is `built`.
- J-10.owner.2: `decisions` printed a table mixing decisions and items, while `decisions --json` printed `[]`.
- J-10.owner.1: `new decision` writes a template with status `proposed` and empty sections. Nothing in it says how an owner's own decision should fill "Accepted by".
- J-12.owner.2: `new item` fills kind, priority and milestone M1 with defaults the owner did not choose, and leaves a placeholder criterion.
- J-9.owner.1: no dry run of a study is documented.
- J-6.owner.1: in a fresh repository with no adapter, `factory tools` says only `open .claude/factory.yml: no such file or directory`.

## Filed

This study is observed (`product.filings` is 0), so nothing was filed. These are the findings not filed, with their sentences:

- F-1: "make stage gives the stage the software-factory plugin and sets FACTORY_PLUGIN_DIR for the walk, so a walk's factory run, step, file and inception start their session instead of stopping on 'no software-factory plugin found' (finding 2026-12-06/F-1)"
- F-2: "make stage gives the stage's clone a push URL to its own bare origin, so a walk's factory claim and factory file can leave the branch a study's data file shows (finding 2026-12-06/F-2)"
- F-3: "factory state <ID>, for an item that reads needs-owner, prints the questions kept for the owner, and for a proposed decision prints its title, its decision and that the owner judge will decide it in the owner's place unless the owner does first (finding 2026-12-06/F-3)"
- F-4: "factory overrule <D-n> \"<the owner's call>\" writes a new accepted decision that supersedes the proposed one, marks the earlier one superseded without touching its text, and pushes both on their own branch (finding 2026-12-06/F-4)"
- F-5: "factory brief names the decisions the item cites, or says it cites none, and lists the files to read first, from the item and its plan (finding 2026-12-06/F-5)"
- F-6: "factory --help and factory adopt --help say that the process's skills come from the software-factory Claude Code plugin, installed once per machine and never copied into the repository, and how to install it (finding 2026-12-06/F-6)"
- F-7: "factory brief, when the working copy's adapter differs from the adapter at the base it read, says which ref it read and that the uncommitted change is not in the brief (finding 2026-12-06/F-7)"
- F-8: "factory journeys, when the adapter declares no product, says how to declare one and that factory study-design writes the personas and journeys, and what it spends (finding 2026-12-06/F-8)"
- F-9: "factory status says, under its table, how many ready and done items it left out and that --all shows them (finding 2026-12-06/F-9)"
- F-10: "factory status, state and brief print no 'pull request lookup failed' note when the adapter's forge is none (finding 2026-12-06/F-10)"
- F-11: "factory next prints, beside the id, its title, its state and the step it needs (finding 2026-12-06/F-11)"
- F-12: "factory decisions, with no decision judged in the owner's place, says so and names the decisions still proposed instead of printing nothing (finding 2026-12-06/F-12)"
- F-13: "factory claim, when its push fails for any reason but a rejected ref, says the push failed and why, and suggests another clone only when the origin already holds the item's branch (finding 2026-12-06/F-13)"
- F-14: "factory next-id gives the next id in the width the repository's existing ids use (T-7 beside T-1..T-6) (finding 2026-12-06/F-14)"
- F-15: "factory evidence <ID> --read-only prints a built item's per-criterion table from its pushed branch without the item's worktree and without committing (finding 2026-12-06/F-15)"
- F-16: "factory --help gives one line per command saying what it does, and every command answers --help with what it does (finding 2026-12-06/F-16)"
- F-17: "factory brief, when the adapter names no fast command, names the adapter key that declares it (commands.fast) (finding 2026-12-06/F-17)"
