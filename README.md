# Software factory

A delivery process that runs one work item per Claude session, and an engine that says, from what the repository already holds, what each item needs next.

It grew out of the process two repositories already follow (kaze-webapp's `docs/process.md`, and studiolo's, which copied it). Kaze's `/sf-*` skills were its first form. This repository makes the shared part one thing both use, so the copies stop drifting.

## Parts

| Part | Where | Status |
|---|---|---|
| The engine, `factory` | `cmd/factory`, `internal/` | `state`, `status`, `next`, `brief`: read-only |
| The step library: `plan`, `build`, `ship` | `steps/*.md` | the one source for each step's instructions and "what good looks like" |
| The skills: `sf-plan`, `sf-build`, `sf-ship` | `skills/` | generated from `steps/` (`go test ./steps -update`); `sf-item`, `sf-run` next |
| The acceptance reviewer, `sf-ac-reviewer` | `agents/` | ported from kaze |
| A repository's adapter | `<repo>/.claude/factory.yml` (examples in `examples/`) | studiolo and kaze drafted |

The design is [`docs/design.md`](docs/design.md); the calls behind it are in [`docs/decisions/`](docs/decisions/); how it compares with other agentic SDLCs is [`docs/landscape.md`](docs/landscape.md).

## Try it

```
go build -o bin/factory ./cmd/factory
bin/factory --repo ../studiolo/studiolo --config examples/studiolo.factory.yml status   # what is in flight
bin/factory --repo ../studiolo/studiolo --config examples/studiolo.factory.yml next     # the next item to start
bin/factory --repo ../studiolo/studiolo --config examples/studiolo.factory.yml state T-157
bin/factory --repo ../studiolo/studiolo --config examples/studiolo.factory.yml brief "$(bin/factory --repo ../studiolo/studiolo --config examples/studiolo.factory.yml next)"
```

`brief <ID>` prints what one session needs for the item's next step (or `--step plan|build|ship`): the step with the repository's commands filled in, the item and its plan as its branch holds them, the items and decisions they cite, the files to read first, and what the engine still finds missing. It is the input for `claude -p`.

`--offline` skips GitHub; `--fetch` fetches first; `--json` for scripts. It changes nothing in the repository it reads.

## Install the plugin

```
/plugin marketplace add GermanDZ/software-factory
/plugin install software-factory@software-factory
```
