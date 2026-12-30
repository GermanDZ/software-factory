# The board: Kaneo and `factory-bridge`

`factory-bridge` shows the items of every repository on the factory on one [Kaneo](https://github.com/usekaneo/kaneo) board: a project per repository, a card per item and per decision waiting on someone. It reads each repository's `factory dashboard` and writes only to Kaneo. Nothing done on the board reaches a repository: a card dragged to another column goes back on the next pass (D-272 §10).

The factory does not need it. It is for an operator with several repositories who wants one queue (T-151, D-278, D-279).

## What runs, and where

One machine that is always on, and is not the one `factory run` runs on:

- a clone of each repository;
- a `factory dashboard` per clone, each on a port of its own;
- Kaneo, with its database;
- one `factory-bridge`.

A dashboard listens on `127.0.0.1` and answers no other `Host`, because its page can also write (D-065 §1). So the bridge must share its network namespace: the same host, or, in containers, one namespace for the dashboards and the bridge (`network_mode: "service:<name>"` in a compose file, or one pod). Two containers with an address each do not work.

The bridge starts none of these. Let a service manager start and restart them.

## The clones

1. Clone each repository, for example under `/srv/factory/<name>`.
2. Give `git` and `gh` on this machine a token that can read and not write: for a fine-grained GitHub token, Contents, Issues and Pull requests set to read-only, on these repositories alone. The dashboard's buttons then fail here, which is meant: steer from the machine you steer from today.
3. Never run `factory run` or `factory step` in these clones. The next copy of the run log would overwrite their lines.

### The run log

States, next steps and waits come from git and the forge, so they are right on any machine. Costs come from the run log, `<git common dir>/factory/runs.jsonl`, which stays in the clone `factory run` uses. Without it every card's cost says `not known`.

Copy it one way, from the factory's clone to this one, as often as you want costs to move. Write it under a temporary name and rename it, so that a dashboard never reads half a file:

```sh
set -e
cd /srv/factory/software-factory
to="$(git rev-parse --git-common-dir)/factory"
mkdir -p "$to"
scp -q factory-host:/path/to/software-factory/.git/factory/runs.jsonl "$to/runs.jsonl.new"
mv "$to/runs.jsonl.new" "$to/runs.jsonl"
```

## Kaneo

The bridge was written from the source of Kaneo 2.53.0 (commit `100a37d`). It was not run against a real one before T-151 merged.

1. Start Kaneo from its own `compose.yml`, with two changes. Pin the image to a version, since that file says `latest`. Publish its port on `127.0.0.1`, or on the address you reach the machine by, since it publishes on every address.
2. Create an account and a workspace. Note the workspace's id.
3. Create an API key, and put it alone in a file only the bridge's user can read.
4. Leave Kaneo's GitHub integration off for these projects. It makes issues from cards and moves cards itself (D-272).
5. Keep the projects private. A card's text can hold what a judge wrote about a private repository.

The bridge makes the projects, their columns and their fields. Choose project keys that no project in the workspace has, archived ones included: the bridge takes the project with the key as its own.

## The bridge

Build it in a checkout of this repository, or install it with Go:

```sh
go build -o bin/factory-bridge ./cmd/factory-bridge
go install github.com/GermanDZ/software-factory/cmd/factory-bridge@<version>
```

Its configuration, for example `/etc/factory-bridge/bridge.yml`:

```yaml
kaneo:
  url: http://127.0.0.1:5173      # the bridge asks <url>/api
  workspace: <workspace id>
  key_file: /etc/factory-bridge/kaneo.key
  requests_per_minute: 80         # default; Kaneo's own limit is 100 for a key
interval: 5m                      # default, from one pass's start to the next's
timeout: 2m                       # default, for one dashboard's answer
repositories:
  - {name: software-factory, key: SF, dashboard: "http://127.0.0.1:7733"}
  - {name: kaze-webapp, key: KAZE, dashboard: "http://127.0.0.1:7734"}
```

`FACTORY_BRIDGE_KANEO_KEY`, when set, is used in place of `key_file`. A key written in the configuration is refused. The file is read once, at the start: restart the bridge after changing it.

Try one pass first:

```sh
factory-bridge --config /etc/factory-bridge/bridge.yml --once
```

It exits 0 when every repository is up to date, 1 when one is not, and 2 for a bad flag or configuration. The first pass makes one request per card, so a repository with 200 items takes about three minutes. Then leave `--once` out, and it goes on until it is stopped.

Only one bridge may write to a project. A second one started with the same configuration file on the same machine is refused; one on another machine, or with a copy of the file, is not. An editor that saves by replacing the file makes such a copy: stop the bridge before you change the file or try it with `--once`.

### As systemd units

`/etc/systemd/system/factory-dashboard@.service`, one instance per repository, with `PORT=7733` in `/etc/factory-bridge/software-factory.env`:

```ini
[Unit]
Description=factory dashboard for %i
After=network-online.target
Wants=network-online.target

[Service]
User=factory-board
EnvironmentFile=/etc/factory-bridge/%i.env
ExecStart=/usr/local/bin/factory --repo /srv/factory/%i dashboard --port ${PORT}
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

`/etc/systemd/system/factory-bridge.service`:

```ini
[Unit]
Description=factory-bridge
After=network-online.target
Wants=network-online.target

[Service]
User=factory-board
ExecStart=/usr/local/bin/factory-bridge --config /etc/factory-bridge/bridge.yml
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

```sh
systemctl enable --now factory-dashboard@software-factory factory-dashboard@kaze-webapp factory-bridge
```

The services' user needs `git` and `gh` on its `PATH`, logged in with the read-only token.

## Reading the board

| Column | Holds |
|---|---|
| Requests | `filing`, `unready` |
| Ready | `ready` |
| Blocked | `blocked` |
| In progress | an item a session works on, or is to work on next |
| In review | `built`, `verified`, `shipped`, `commented`, `conflicted`, and a decision for the owner judge |
| Needs you | whatever waits on a person: a `needs-person` row, a criterion to try, a question or proposal on its issue (T-149), a pull request the owner merges |
| Parked | `parked` |
| Done | `done`, a decision no longer waiting, and an item no longer listed |

Each card carries the exact state, the next step, the cost and, where the engine dates it, the day the wait began. Its description has the branch, the pull request and what is asked of you.

You may reorder the columns, add your own, and make cards of your own. The bridge leaves a card with no `Factory id` alone. Do not duplicate one of its cards: the copy has the same id, so the bridge leaves it as it is and names it on every pass.

What the board does not show:

- the decisions of a repository whose adapter does not run the owner judge, since `factory status` lists none there;
- sessions running now, since they are read from the processes of the machine `factory run` is on;
- anything newer than the last pass;
- that a repository stopped answering. Its cards stay as they were, and the bridge's log says so.

## When something does not answer

The bridge prints to stderr (`journalctl -u factory-bridge`), and each line names the repository or Kaneo:

- `<name>: dashboard <url> did not answer: …; its cards are left as they are`: the pass goes on with the next repository.
- `kaneo <url> did not answer: …`: the pass ends. A 401 here is a wrong or expired key.
- `<name>: <ID>'s card was not written: …`: Kaneo refused that card alone.
- `<name>: its dashboard could not ask the forge about <ID>, …`: those cards stay as they are, since their pull requests are not known, and the others are written. Look at `gh auth status` on this machine.
- `<name>: its dashboard says: …`: the dashboard answered with a note, a failed fetch for one, so its cards may be behind.

Each later pass reads the board again and writes what is still missing.
