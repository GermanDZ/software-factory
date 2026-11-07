# Software factory

A delivery process that runs one work item per Claude session, and an engine that says, from what the repository already holds, what each item needs next.

It grew out of the process two repositories already follow (kaze-webapp's `docs/process.md`, and studiolo's, which copied it). Kaze's `/sf-*` skills were its first form. This repository makes the shared part one thing both use, so the copies stop drifting.

## Parts

| Part | Where | Status |
|---|---|---|
| The engine, `factory` | `cmd/factory`, `internal/` | `state`, `status`, `next`: read-only |
| The skills: `sf-item`, `sf-plan`, `sf-build`, `sf-ship`, `sf-run` | `skills/` | next: ported from kaze |
| The acceptance reviewer | `agents/` | next: ported from kaze |
| A repository's adapter | `<repo>/.claude/factory.yml` (examples in `examples/`) | studiolo and kaze drafted |

The design is [`docs/design.md`](docs/design.md); the calls behind it are in [`docs/decisions/`](docs/decisions/).

## Try it

```
go build -o bin/factory ./cmd/factory
bin/factory --repo ../studiolo/studiolo --config examples/studiolo.factory.yml status   # what is in flight
bin/factory --repo ../studiolo/studiolo --config examples/studiolo.factory.yml next     # the next item to start
bin/factory --repo ../studiolo/studiolo --config examples/studiolo.factory.yml state T-157
```

`--offline` skips GitHub; `--fetch` fetches first; `--json` for scripts. It changes nothing in the repository it reads.

## Install the plugin

```
/plugin marketplace add GermanDZ/software-factory
/plugin install software-factory@software-factory
```
