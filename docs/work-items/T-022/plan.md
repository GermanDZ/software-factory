# T-022 plan: A pull request shows the gate that ran locally as a factory/gate commit status, backed by a signed record anyone can check against the branch

**The code differs from the item in one place, said first.** The item's scope reads `signed` "with `git log -1 --format=%G?`". With SSH signing, `%G?` prints `N` (no signature) for a commit that *is* signed whenever `gpg.ssh.allowedSignersFile` is not configured, which is exactly the setup AC-3 describes (`gpg.format ssh`, `user.signingkey`, `commit.gpgsign true`, nothing else). Checked on this machine with git 2.56.0: a signed commit gave `error: gpg.ssh.allowedSignersFile needs to be configured … N`, the same commit with `-c gpg.ssh.allowedSignersFile=<file>` gave `G`, an unsigned one `N`. So `signed` is read from the commit object instead (a `gpgsig` header in `git cat-file commit HEAD`): whether the commit carries a signature, not whether this machine trusts it. Verifying it is the reader's job, with their own allowed signers (AC-3's `git verify-commit`). Draft point 6 below.

## Owner questions

None. The owner made the one call that changes scope (local gate of record, registered on GitHub, D-022 §1). Committing the full output, not only the tail, widens D-021 §2's accepted exposure (a gate that prints a secret now puts all of it on the branch); this is a private repository whose gate is `make check`, so it is a default written below, not a question.

## Answers taken

- The local gate is the CI of record; `check.yml` runs only on `workflow_dispatch` (owner, 2026-11-10; D-022 §1).
- `factory pr` posts `factory/gate` on the sha it pushes, from a current gate record; output only, never read by `Engine.Of`, never required (D-022 §2, D-001, D-004).
- Notarized means the tree, the host, the log's sha256 and a signed commit on the branch (D-022 §3); what it does not prove goes in Not checked (D-022 §4).
- "Current" is `state.Engine.OnlyItemsChangedSince(rec.SHA, head)` plus `tool: gate` and the adapter's own command, exactly as `pr` already decides draft-ness (D-021 §4).
- The tools never configure signing and never refuse an unsigned commit (D-001; item scope).
- Not taken: a self-hosted runner, Rekor, check runs (D-022, "Not taken").

## Facts

- `gate.Run` builds the record at `internal/tools/gate.go:83` (`GateRecord{Tool, Command, SHA, Result}`) and commits one file with `commitFile` at `internal/tools/gate.go:95-98`. `GateRecord` has five fields, `internal/tools/gate.go:32-38`.
- The command's output is tee'd into a `lockedBuffer` at `internal/tools/gate.go:77-82`; only `gateFile` (`internal/tools/gate.go:108-129`) reads it, keeping the last 30 lines. The full output is therefore already in memory: `gate.log` is `buf.String()` as written.
- The empty-output fix (3711755) is `internal/tools/gate.go:113-116`; no test feeds `gateFile` an empty output (`grep -n gateFile` finds only `gate.go`; `cmd/factory/ship_test.go` gates always print 40 lines, `ship_test.go:19`, or `true`, `ship_test.go:360`).
- `commitFile` (`internal/tools/git.go:102-134`) writes and commits one path with `git commit --quiet -m msg -- rel` (`git.go:130`), so it honours `commit.gpgsign` and `user.signingkey` from the operator's config; its symlink check walks one `rel` (`git.go:106-115`). gate.md and gate.log in one commit need it to take several paths.
- The record's commit is checked to touch only gate.md: `cmd/factory/ship_test.go:108-110`. That assertion changes with AC-2.
- `pr` takes `head` from `collectEvidence` (`internal/tools/pr.go:45-49`), decides `gateOK` with `gateSection` (`pr.go:56`, `pr.go:113-143`: current is `OnlyItemsChangedSince(rec.SHA, head)` at `pr.go:129`, ours at `pr.go:138`), pushes `HEAD` at `pr.go:95` and calls `forge.Publish(s)` at `pr.go:98`. With `github`, `Prepare` is a no-op (`internal/tools/forge.go:66`), so the pushed sha is `head`.
- `gateSection` returns only text and a bool; the three "not current" reasons (no record `pr.go:117`, unparseable `pr.go:122`, stale `pr.go:131`, not ours `pr.go:140`) are only in prose. The status needs them as a state and a short reason.
- `tools.Forge` is `Prepare`/`Publish` over a `Shipment{Branch, Base, Title, Body, Draft}` (`internal/tools/forge.go:15-27`); `github.gh` runs `gh` from the absolute `PATH` entries in the worktree (`forge.go:114-129`). The development view names `tools.Forge` and `forgeFor` as the forge's write-side extension point (`docs/architecture/development-view.md:163`, `logical-view.md:204`).
- `OnlyItemsChangedSince` is `internal/state/state.go:565-576`: hex sha only, then `git diff --name-only <sha> <ref> -- . ':(exclude)<items_dir>'` empty. gate.log under `<items_dir>/<ID>/` keeps a record current, like gate.md.
- The tests' fake `gh` (`cmd/factory/ship_test.go:342-353`) logs every call and answers only `pr list` and `pr create`; anything else prints nothing and exits 0.
- The tests isolate no git config: `claimRepo` sets only `user.email`/`user.name` locally (`cmd/factory/claim_test.go:30-33`), and nothing sets `GIT_CONFIG_GLOBAL` or `HOME` for git (`grep GIT_CONFIG cmd/factory internal/tools` finds nothing). Once the owner sets `commit.gpgsign true` globally (D-022's consequence), every test commit signs with the owner's key, and the "unsigned" case would read `yes`.
- `%G?` vs the commit object: checked by hand on git 2.56.0 (see the top of this plan).
- `.github/workflows/check.yml:2-5` triggers on `push` to `main` and `pull_request`. `release.yml` also runs on Actions (`docs/architecture/physical-view.md:54`) and is not in the item's scope.
- process.md §5 (`docs/process.md:46`) describes gate, evidence and pr with no status; §9 (`docs/process.md:67`) says "`make check`, and CI on every push and pull request".
- Docs naming CI as running on pull requests: `docs/architecture/physical-view.md:3,24,35,53`, `docs/architecture/development-view.md:24,135`. The gate and pr rows: `development-view.md:92,94`, `scenarios.md:397-410`, the tools test list `development-view.md:123`, `gh`'s row `physical-view.md:49`.
- pr's Not checked always adds "CI on the forge: not read by the factory" (`pr.go:80`); with a posted status it is still true (pr writes the status, reads none) and stays.

## Stages

### Stage 1: the record is checkable from the branch (AC-2, AC-3)

Changes:
- `internal/tools/git.go`: `commitFile` becomes `commitFiles(dir string, files []File, msg string)` (each path symlink-checked, written, added; one `git commit -- <paths…>`; reports whether it committed); `commitFile` stays as the one-file wrapper for `noForge` and `done`. Add `signedCommit(dir, rev)`: true when `git cat-file commit <rev>` has a header line starting `gpgsig` (`gpgsig` or `gpgsig-sha256`) before the first blank line.
- `internal/tools/gate.go`: `GateRecord` gains `Tree` (`git rev-parse <sha>^{tree}`), `Host` (`uname -srm`, trimmed; `unknown` when it fails), `Log` (`gate.log`, its name beside gate.md), `LogSHA256` (hex of the bytes written) and `Signed` (`yes|no`). The YAML keys: `tree`, `host`, `log`, `log_sha256`, `signed`. gate.md and gate.log are committed together as before (`chore(<ID>): gate <result> at <sha7>`). `signed` is predicted from `git config --bool commit.gpgsign`, then the commit is read with `signedCommit`; when they differ, gate.md is rewritten with the real value and committed with `git commit --amend --no-edit -- gate.md`, which signs the same way the first did, so the record ends right with one signature in the usual case. gate.md's body names gate.log and its digest above the tail.
- `cmd/factory/ship_test.go`: the AC-1 test of T-013 expects the commit to touch gate.md and gate.log (`ship_test.go:108`).
- Docs in the same commit: `development-view.md:92` and `:123`, `scenarios.md:397` (scenario 17, its fields and the new tests), `logical-view.md` where the gate record is described if it lists fields, D-022's new points 5 to 7, gotchas below.

Tests (`cmd/factory/ship_test.go`, `TestGate`, the real binary against `shipRepo`'s temp repository):
- `T-022 AC-2: factory gate commits gate.log beside gate.md with the full output, and gate.md records its sha256, the tree and the host`: lines 1 to 40 all in `gate.log` at the branch; `sha256(git show <branch>:…/gate.log)` equals `log_sha256`; `tree` equals `git rev-parse <sha>^{tree}`; `host` equals `uname -srm` run by the test; the commit touches exactly the two files.
- `a gate that prints nothing records an empty log and no lines` (covers 3711755): gate `true`; gate.log empty, `log_sha256` is sha256 of empty, gate.md says `The last 0 lines`.
- `T-022 AC-3: with SSH signing configured, the gate record's commit passes git verify-commit and gate.md says signed: yes`: the test makes a key with `ssh-keygen -t ed25519 -N ''` in `t.TempDir()`, sets `gpg.format ssh`, `user.signingkey`, `commit.gpgsign true` in the clone's local config (the worktree shares it), runs `factory gate`, then `git -c gpg.ssh.allowedSignersFile=<file> verify-commit <branch>` exits 0 and gate.md has `signed: yes`. Skipped with a reason when `ssh-keygen` is not on `PATH`.
- `T-022 AC-3: without signing, gate.md says signed: no and the gate still runs and records`: `commit.gpgsign false` set locally (so the owner's global config cannot change the answer), exit 0, record committed, `signed: no`, `git cat-file commit` has no `gpgsig`.

Leaves alone: pr, the status, check.yml, process.md. `pr`'s Gate section keeps showing the tail (it reads after the first fence, `pr.go:133`; keep the fence after the new line about gate.log).

### Stage 2: pr posts factory/gate (AC-1)

Changes:
- `internal/tools/pr.go`: `gateSection` also returns a `GateStatus{State, Description}`: `success` for a current pass, `failure` for a current fail (current and ours, result `fail`), else `pending` with the reason (`no gate record: run factory gate <ID>`, `gate record does not parse`, `stale: the branch changed since <sha7>`, `not a record of <command>`). Description for success and failure: `<command> <passed|failed (exit N)> at <sha7>`. Every description is cut to 140 bytes on a rune boundary (GitHub's limit). `Shipment` gains `SHA` (the pushed head) and `Gate GateStatus` and `GatePath` (`<items_dir>/<ID>/gate.md`).
- `internal/tools/forge.go`: `github.Publish`, after the pull request is created or edited, posts `gh api --method POST repos/{owner}/{repo}/statuses/<sha> -f state=… -f context=factory/gate -f description=… -f target_url=<repo url>/blob/<sha>/<gate path>`, the repository URL from `gh repo view --json url --jq .url` (gh fills `{owner}/{repo}` only in the endpoint, from the worktree's remote). When there is no gate record the target_url is left out. A failed post is an error after the pull request is in place: `pr` exits 1 naming it, the PR stays. `noForge` posts nothing; the interface keeps its two methods.
- `cmd/factory/ship_test.go`: `shipFakeGH` answers `repo view` with `https://forge.test/o/r` and logs `api` calls (their `-f` fields are in `$*`).
- Docs: `development-view.md:94`, `scenarios.md:399` and the test list, `physical-view.md:49` (`gh api` for statuses, `repo` scope), D-022 points 8 and 9.

Tests (`TestPR`, real binary, fake `gh` first on `PATH`):
- `T-022 AC-1: factory pr posts factory/gate on the pushed sha: success for a current pass, failure for a current fail, pending saying why when none or stale; run again on a new head it posts for that head`: one subtest table over `shipPRRepo` variants: green record → `state=success`, `context=factory/gate`, `statuses/<HEAD>` where HEAD equals origin's branch, description holds `true` (the fixture's command) and the gate's sha7, `target_url=https://forge.test/o/r/blob/<HEAD>/docs/work-items/T-1/gate.md`; a gate `false` → `failure`; gate.md removed in a commit → `pending` with `no gate record`; a code commit after the gate → `pending` with `stale`; then a new commit under items_dir only and pr again → a second `api` call on the new HEAD, still `success`.
- `forge none posts no status`: the existing forge-none subtest asserts no `gh` ran (PATH without gh already proves it; add the assertion on the log being absent).
- `a refused status post exits 1 with the pull request in place`: fake gh exits 1 on `api`; pr exits 1, `pr create` is in the log, stderr names `factory/gate`.

Leaves alone: Engine.Of and every state (the status is never read), check.yml, process.md.

### Stage 3: factory/gate is the check a pull request carries (AC-4)

Changes:
- `.github/workflows/check.yml`: `on: workflow_dispatch` only, a comment saying why (D-022 §1).
- `docs/process.md` §5: after `factory pr`, it posts `factory/gate` on the pushed sha from `factory gate`'s record; the owner reads it before merging. §9's row becomes "Format, vet, tests, build | `make check`, run by `factory gate` in the item's worktree; `factory/gate`, posted by `factory pr` from that record, is the check a pull request carries". Add a row "The gate record's log and signature | `gate.md`'s `log_sha256` and `signed`, checked by whoever reads the branch".
- `docs/architecture/physical-view.md:3,24,35,53` and `development-view.md:24,135`: CI is the local gate; check.yml on dispatch only.
- `tools/process/process_test.go`: `T-022 AC-4: check.yml runs only on workflow_dispatch, and process.md §5 and §9 name factory/gate posted by factory pr from factory gate's record`: parses check.yml's `on:` with yaml.v3 (a map with the single key `workflow_dispatch`, or the string), cuts process.md into `## 5.` and `## 9.` sections and finds `factory/gate`, `factory pr` and `factory gate` in each.

Leaves alone: `release.yml` (see For the build session).

## Decisions to record

Extend D-022 (still proposed) with these points, stage by stage as D-021 was:

5. **The log and the record's new fields** (agent's choice, stage 1). `gate` commits the full output, stdout and stderr interleaved as the command wrote them, as `<items_dir>/<ID>/gate.log` beside `gate.md`, in the same commit. `gate.md`'s frontmatter adds `tree` (`git rev-parse <sha>^{tree}`), `host` (`uname -srm`, or `unknown`), `log` (`gate.log`), `log_sha256` (hex sha256 of gate.log's bytes) and `signed`. The full log is committed unredacted, as the tail already was (D-021 §2): a gate that prints a secret puts all of it on the branch. `uname -srm` names the kernel and machine, not the host name.
6. **signed means the commit carries a signature** (agent's choice, stage 1; differs from T-022's scope wording). `signed: yes` when the record's commit has a `gpgsig` header, read from `git cat-file commit`, not `%G?`: with SSH signing, `%G?` reads `N` for a signed commit unless `gpg.ssh.allowedSignersFile` is set, and whether the operator's own machine trusts the key says nothing to a reader. Verifying is the reader's, with their allowed signers or GitHub's Verified mark. The value is predicted from `commit.gpgsign` and, when the commit says otherwise, gate.md is corrected with `git commit --amend` of that commit alone.
7. **A signing failure is git's error** (agent's choice, stage 1). When signing is configured and fails (no agent, a passphrase in a headless session), the record's commit fails and `gate` exits 1 with git's message after the command ran; nothing is recorded, as for any other commit failure. The tool never falls back to an unsigned commit.
8. **The status** (agent's choice, stage 2). `github.Publish` posts it after the pull request is created or edited, with `gh api` on `repos/{owner}/{repo}/statuses/<pushed sha>`, `target_url` from `gh repo view --json url` plus `/blob/<sha>/<items_dir>/<ID>/gate.md` (none when there is no record), and a description of at most 140 bytes. `failure` needs a current record of the adapter's command with `result: fail`; every other non-pass is `pending` with its reason. A refused post exits 1 after the pull request is in place. `forge: none` posts nothing. `Forge` keeps `Prepare` and `Publish`; the status travels in `Shipment`.
9. **Not checked keeps "CI on the forge: not read by the factory"** (agent's choice, stage 2): `pr` writes a status and still reads none.

## Verification

- Stage 1: `go test -count=1 ./cmd/factory -run 'TestGate|TestShipRecordsRefuseSymlinks'`; `make check`. By hand in this worktree: `bin/factory gate T-022`, then `shasum -a 256 docs/work-items/T-022/gate.log` against `log_sha256`, `git rev-parse $(grep '^sha:' docs/work-items/T-022/gate.md | cut -d' ' -f2)^{tree}` against `tree`, `signed: no` (no signing configured here yet). With signing set up: `git -c gpg.ssh.allowedSignersFile=<file> verify-commit HEAD`, and GitHub shows the record commit Verified after the push.
- Stage 2: `go test -count=1 ./cmd/factory -run TestPR`; `make check`. By hand: `bin/factory pr T-022`, then `gh api repos/{owner}/{repo}/commits/$(git rev-parse HEAD)/statuses --jq '.[0] | [.context,.state,.description,.target_url]'` shows `factory/gate`, `success`, `make check passed at <sha7>`, a link that opens gate.md; the pull request shows the status beside the head commit.
- Stage 3: `go test -count=1 ./tools/process`; `make check`; after merge, the next pull request shows no `check` run and only `factory/gate`.
- Every stage: `make check` passes, `factory state T-022` reads building, then built once all four criteria are named.

## For the build session

- **The owner's global git config reaches the tests.** Nothing isolates it (`claimRepo`, `clone`); once `commit.gpgsign true` is set globally, every test commit signs with the owner's key (slow, or failing in a headless session whose agent is locked), and an "unsigned" assertion breaks. Set `commit.gpgsign false` in the clone's local config for the unsigned case; consider `GIT_CONFIG_GLOBAL=<empty temp file>` in `cmd/factory`'s `TestMain` and say so in gotchas.md either way.
- **`%G?` is not "signed" for SSH** without `gpg.ssh.allowedSignersFile` (see the top). Goes in gotchas.md under the gate entry.
- **zsh globs `%G?`**: in a shell by hand, quote `'--format=%G?'` or zsh says "no matches found".
- **A gate record commit can now fail after the gate ran** (signing). Say it in the gotchas gate entry: the output was printed, nothing recorded; fix signing and run again.
- **gate.log sits under items_dir**: `OnlyItemsChangedSince` and `hasWork` ignore it, which is what keeps the record current. `tools/process/conformance_test.go` only parses `<ID>.md` files; check it does not choke on a non-markdown file in an item's directory before relying on it.
- **A `.gitattributes` with `eol=` or a filter on `*.log` would make the committed bytes differ from what was hashed.** This repository has none; hash the bytes written, and the AC-2 test hashes `git show` output, so a filter would show up as a failure, not silently.
- **GitHub caps a status description at 140 characters** and answers 422 above it; cut it.
- **`gh api` fills `{owner}/{repo}` only in the endpoint**, from the git remote of the directory it runs in; `-f` values are not expanded, hence `gh repo view` for the URL.
- **The fake gh answers anything it does not know with nothing and exit 0**; a new `gh` call in pr needs its answer added there or the test passes on an empty URL.
- **`release.yml` runs on Actions too**, so a `v*` tag will hit the same billing lock. Not in this item; the ship notes should say so under Not checked, and a later item can make releases local (`make dist` plus `gh release create`).
- **Stale docs to fix in the stage that makes them stale**: `physical-view.md:3,24,35,53` and `development-view.md:24,135` ("CI on pushes and pull requests", stage 3); `process.md:46,67` (stage 3); `development-view.md:92,94,123`, `scenarios.md:397-410`, `physical-view.md:49` (stages 1 and 2); gotchas' `factory gate` entry (stage 1: gate.log, signed, a signing failure) and `factory pr` entry (stage 2: the status and the fake gh).
