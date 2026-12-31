# Software factory

A delivery process that runs one work item per Claude session, and an engine that says, from what the repository already holds, what each item needs next, briefs the session, runs it, and judges it by the state it leaves behind.

It grew out of the process two repositories already follow (kaze-webapp's `docs/process.md`, and studiolo's, which copied it), and out of what kaze learned retiring two heavier engines. This repository makes the shared part one thing both use, so the copies stop drifting. It develops itself through the same process (D-004).

## Parts

| Part | Where | Status |
|---|---|---|
| The engine, `factory` | `cmd/factory`, `internal/` | `status`, `state`, `next`, `brief` read; `step`, `run`, `inception`, `adopt` start sessions; `log` reports the run log per item: steps, retries, cost, cycle time |
| The step library | `steps/*.md` | `plan`, `build`, `ship`, `inception`, and the judges `judge-questions` and `judge-tests`: the one source for each step's instructions and "what good looks like" |
| The skills | `skills/sf-*` | generated from `steps/` (`make skills`); a test fails on drift |
| The acceptance reviewer, `sf-ac-reviewer` | `agents/` | ported from kaze |
| A repository's adapter | `<repo>/.claude/factory.yml` | this repository's in `.claude/`; kaze's and studiolo's drafted in `examples/` |
| The board across repositories, `factory-bridge` | `cmd/factory-bridge`, `internal/bridge` | optional: shows each repository's `factory dashboard` on one Kaneo board, and takes back to it what the accounts you list do there ([`docs/bridge.md`](docs/bridge.md)) |
| Shipping tools, evidence beyond the builder's tests, outcome reports, the pinned benchmark, what a brief tells a session to read, `sf-item`, model overrides, the spec judge | `docs/work-items/` | the roadmap, in D-019's order: `make roadmap` (D-005, D-006, D-007, D-019) |

## Docs

- [`docs/vision.md`](docs/vision.md): the problem, who it is for, scope, success measures, milestones.
- [`docs/design.md`](docs/design.md): the design and why: the state graph, what the engine will not do, judges, models, the tool harness, lineage. [`docs/landscape.md`](docs/landscape.md): other agentic SDLCs, taken and rejected.
- [`docs/architecture/`](docs/architecture/README.md): the code in 4+1 views: logical, process, development, physical, and the scenarios that tie them to the tests.
- [`docs/process.md`](docs/process.md): how this repository works on itself. [`docs/decisions/`](docs/decisions/): every call, one file each. [`docs/gotchas.md`](docs/gotchas.md): traps.
- [`CLAUDE.md`](CLAUDE.md): where a session starts.

## Try it

```
make build
bin/factory --repo ../studiolo/studiolo --config examples/studiolo.factory.yml status   # what is in flight
bin/factory --repo ../studiolo/studiolo --config examples/studiolo.factory.yml next     # the next item to start
bin/factory --repo ../studiolo/studiolo --config examples/studiolo.factory.yml state T-157
bin/factory --repo ../studiolo/studiolo --config examples/studiolo.factory.yml brief T-157
bin/factory --repo ../studiolo/studiolo --config examples/studiolo.factory.yml step T-157   # one claude -p session, judged by state
bin/factory --repo ../studiolo/studiolo --config examples/studiolo.factory.yml run --max 5 --budget 20
```

`brief <ID>` prints what one session needs for the item's next step (or `--step plan|build|ship`): the step with the repository's commands filled in, the item and its plan as its branch holds them, the items and decisions they cite, the files to read first, and what the engine still finds missing. `step` feeds that to `claude -p` in the item's worktree, re-reads the state afterwards, and resumes the session up to three times naming what is missing; a session the API refused (an `api_error_status` in its result, such as a 429 rate limit or a 403) is not resumed: the step is logged stuck with the API's reason and `step` exits non-zero saying so. `run` stops on such a session and starts none for the next item, since it would meet the same refusal (D-049). `inception <brief.md>` starts a new repository from a stakeholder brief; `adopt <repo>` puts an existing one on the factory with one pull request from `chore/adopt-factory`, and succeeds only when that branch's items read and its gate passes in a fresh worktree (`adopt --brief` prints the session's prompt; `status --base origin/chore/adopt-factory` reads the branch).

`--offline` skips GitHub; `--fetch` fetches first; `--json` for scripts. The read-only commands change nothing in the repository they read; `step` and `run` change it only through the sessions they start.

## Develop

```
make check        # gofmt, go vet, staticcheck, go test ./..., go test -race (runner, state), build
make skills       # regenerate skills/ after editing steps/
make roadmap      # this repository's items, with their derived state
make next-id P=T  # the next free item id (BUG, D likewise)
make dist         # dist/factory_darwin_arm64, dist/factory_linux_amd64 and dist/SHA256SUMS, version from git describe
```

`step`, `run` and `inception` pass the plugin to each session: from `FACTORY_PLUGIN_DIR`, else this checkout when the binary is `bin/factory`, else the copy installed in Claude Code (below). With none, they stop before starting a session and say so (D-014).

## Install

1. Install the plugin in Claude Code; it holds the `sf-*` skills and the reviewer:

   ```
   /plugin marketplace add GermanDZ/software-factory
   /plugin install software-factory@software-factory
   ```

2. Put the `factory` binary on your `PATH`, either from the latest release (darwin/arm64 or linux/amd64):

   ```
   curl -fsSL --create-dirs -o ~/.local/bin/factory https://github.com/GermanDZ/software-factory/releases/latest/download/factory_darwin_arm64   # or factory_linux_amd64
   chmod +x ~/.local/bin/factory
   ```

   or with Go: `go install github.com/GermanDZ/software-factory/cmd/factory@latest`.

3. Check it: `factory version` prints the release (`v0.1.0`), the module version for `go install`, or `dev` for a build with neither.

4. `factory step`, `run` and `inception` find the installed plugin by themselves. To use another copy, such as a checkout of this repository, set `FACTORY_PLUGIN_DIR` to its directory.

Install a release's binary and plugin together: the skills come from the plugin, the briefs from the steps built into the binary, and they match only when both are the same version (D-015).

### Release

The owner bumps `"version"` in `.claude-plugin/plugin.json`, merges, then pushes the tag `v<that version>`. `.github/workflows/release.yml` refuses any other tag, runs `make check` and `make dist`, and attaches the binaries and `SHA256SUMS` to a GitHub release. No session pushes a tag.
