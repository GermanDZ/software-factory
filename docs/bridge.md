# The board: Kaneo and `factory-bridge`

`factory-bridge` shows the items of every repository on the factory on one [Kaneo](https://github.com/usekaneo/kaneo) board: a project per repository, a card per item and per decision waiting on someone. It reads each repository's `factory dashboard` and writes to Kaneo.

By default the board only shows, and nothing done on it reaches a repository. Where you [list accounts](#steering-from-the-board), their comments, requests, priorities and parking go to the repository through its dashboard, and the factory's replies come back to the card (T-152, D-283 to D-285). The board never sets a state: a card dragged to another column goes back on the next pass (D-272 §10).

The factory does not need it. It is for an operator with several repositories who wants one queue (T-151, D-278, D-279): Kaneo's My tasks page, where you name [whom to assign](#what-waits-on-you) (T-153, D-288).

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
2. Give `git` and `gh` on this machine a token that can read and not write: for a fine-grained GitHub token, Contents, Issues and Pull requests set to read-only, on these repositories alone. The dashboard's buttons then fail here, which is meant: steer from the machine you steer from today. To steer from the board the token must write ([below](#steering-from-the-board)).
3. Never run `factory run` or `factory step` in a clone that receives a copied run log. The next copy would overwrite their lines.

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

The bridge is written for the release Kaneo 2.53.0 (tag `v2.53.0`), and was run against it for T-153, with an old board and a new one. The version in `package.json` on Kaneo's `main` is the last release's, so pin a release and not a commit (D-290).

1. Start Kaneo from its own `compose.yml`, with two changes. Pin the image to a version, since that file says `latest`. Publish its port on `127.0.0.1`, or on the address you reach the machine by, since it publishes on every address.
2. Create an account and a workspace. Note the workspace's id. To steer from the board, give the bridge an account of its own in that workspace, one no person uses: what that account writes on a card is the bridge's memory. Give the account whose key the bridge uses the role **Admin**: Kaneo refuses a Member the columns and the assignments.
3. Create an API key, on the bridge's own account if it has one, and put it alone in a file only the bridge's user can read.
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
  assignee: <Kaneo user id>       # who is assigned what waits on a person; absent: nobody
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

It exits 0 when every repository is up to date, 1 when one is not, and 2 for a bad flag or configuration. The first pass makes one request per card, and one more for each it assigns or labels, so a repository with 200 items takes about three minutes. Then leave `--once` out, and it goes on until it is stopped.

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

The services' user needs `git` and `gh` on its `PATH`, logged in with the clones' token.

## Adding a repository to a running board

Here `kaze-webapp`, with the key `KAZE`, on port 7734:

1. Give the clones' token this repository too, and clone it under `/srv/factory/kaze-webapp`. Copy its [run log](#the-run-log) if you want its costs.
2. Put `PORT=7734`, a port no other dashboard has, in `/etc/factory-bridge/kaze-webapp.env`. Start its dashboard, `systemctl enable --now factory-dashboard@kaze-webapp`, and see it answer: `curl http://127.0.0.1:7734/api/state`.
3. Stop the bridge: `systemctl stop factory-bridge`. It reads its configuration only at the start.
4. Add the repository under `repositories`. The name, the key and the port must each differ from the others', and the key from that of every project in the workspace:

   ```yaml
     - {name: kaze-webapp, key: KAZE, dashboard: "http://127.0.0.1:7734"}
   ```

5. Try one pass with `--once`, as the bridge's user. It makes the project and its cards, which takes as long as [a first pass](#the-bridge) does, and brings the other repositories up to date as always.
6. Start the bridge: `systemctl start factory-bridge`. Keep the new project private, and Kaneo's GitHub integration off for it.

`kaneo.assignee` holds for every repository, so My tasks now lists what waits in both. Where you list `accounts`, a priority changed or an item parked on the board counts for the new repository at once; comments and requests do so only with a `relay_from` of its own, and replies started by the bridge with its own `start` ([below](#steering-from-the-board)).

## Steering from the board

Do these in order.

1. **Update `factory` on every machine that files issues for these repositories**, the one `factory run` runs on first. An older one does not read the marker in the body of an issue the bridge opens, and its inbox would file it as a new item.
2. Give the bridge an account of its own in Kaneo (above). If the key's own account is listed, the bridge says so and only shows the board.
3. Give the clones' token write access to Contents, Issues and Pull requests. It must be that of an owner, a member or a collaborator, since only their comments count (D-043 §6). What the board asks for is then done in that person's name.
4. Add the keys below, and restart the bridge.

```yaml
kaneo:
  # …
  accounts: [<Kaneo user id>]     # whose comments and actions count; none: the board only shows
quiet: 1m                         # default; how long a discussion, or a new request, is left before it is taken up
repositories:
  - name: software-factory
    key: SF
    dashboard: "http://127.0.0.1:7733"
    relay_from: 2026-12-31        # what is written from this UTC day on is relayed; absent: nothing is
    start: false                  # default; true lets the bridge start paid sessions here
```

[What waits on you](#what-waits-on-you) says how to find a user id.

**What is relayed can be read by whoever reads the repository's issues**, which for a public repository is everyone. It is set per repository, and from a day on, so that turning it on publishes no old note. The Kaneo account's name is not written.

| On the board | What happens |
|---|---|
| Comment on an item's or a decision's card | It is copied to the open GitHub issue of that id, or to one opened for it. The card says where, and who answers |
| Make a card in To Do, or move your own there | After `quiet` it becomes a request, as from the dashboard's page. The card's State says `requested` or `not requested`, and a comment has the link or the reason. The item gets a card of its own; yours is yours to delete |
| Change a card's priority | A pull request that changes it; `urgent` is `critical`. The card goes back to the old value until that merges |
| Move an item's card to Backlog | A pull request that parks the item. The card goes back until that merges. A blocked item's card is in Backlog already, so the board cannot park it |
| Make a card of your own in Backlog | Nothing: it is a note, and no word of it leaves the board. Move it to To Do to ask |
| Anything else | The next pass puts it back |

The factory's replies, those that open with `factory: answer`, `question`, `proposal` or `applied`, are copied to the card with their link. What you write on GitHub yourself is not. Edits and deletions of a comment already relayed are not followed. Overruling, pausing, unparking and tries stay on the dashboard, or in a comment.

A priority's or a parking's pull request is yours to merge, under `merge: self` too. A comment that asks for the change is quicker: a session applies it, and `factory run` merges it.

A comment is taken up by the next pass, five minutes at most by default. On a done card with no open discussion it may take some passes more: the bridge reads 20 such cards a pass, in turn, besides those the workspace's latest activity names. `--once` reads all.

### Who answers

A comment waits for the next `factory run`, wherever that runs, unless `start` is true. With no `discussions: true` in the repository's adapter no session answers, and the card says so.

`start: true` lets the bridge ask the dashboard for one reply at a time once a discussion has been quiet, on GitHub or on the board. The dashboard starts none while the run is paused, a session of that clone is running, the budgets or the account's limits have no room, or the last session on that issue got stuck. With no `inbox:` in the adapter, a request from the board is also filed by a paid session, and only where `start` is true.

Set it only for a clone whose own run log is the one `factory run` writes, or where no `factory run` runs at all. **Never set it for a clone that receives a copied run log**: the bridge cannot see that machine's sessions, and would pay for a second one beside them. The clone then needs what `factory step` needs: a login for the model, the repository's toolchain, and the token above. Nothing there merges an agreed change: that waits for a `factory run` or a `factory merge <ID>`.

Stopping the dashboard ends the session it is running, and waits for it.

## Reading the board

| Column | Holds |
|---|---|
| Backlog, a page beside the columns | `filing`, `unready`, `blocked`, `parked` |
| To Do | `ready` |
| In Progress | `claimed`, `questioned`, `needs-owner`, `needs-person`, `planned`, `building`, `refuted` |
| In Review | `built`, `verified`, `shipped`, `commented`, `conflicted`, a decision `proposed` or `judged`, and a `done` item or a decision made that something still waits on |
| Done | a `done` item nothing waits on, a decision made and not asked about, and an item no longer listed |

These are the columns Kaneo gives a new project (D-288). Each card carries the exact state, the next step, the cost and, where the engine dates it, the day the wait began. Its description has the branch, the pull request and what is asked of you.

An item merged with a criterion to try says `done, to try`, and its Next step names each one left: `try AC-2, try AC-3`. `answer` there means that a question or a proposal on its GitHub issue waits for you (T-149).

A row of Kaneo's Backlog page shows none of that, so there a card has one label: `blocked`, `parked`, or `request` for `filing` and `unready`. On the bridge's own cards those three names are the bridge's, and it takes one off that is not right, whoever put it there. It touches no other label, and none on a card of your own.

You may reorder the columns, add your own, and make cards of your own. The bridge leaves a card with no `Factory id` alone, but for one in To Do where accounts are listed. Do not duplicate one of its cards: the copy has the same id, so the bridge leaves it as it is and names it on every pass.

What the board does not show:

- the decisions of a repository whose adapter does not run the owner judge, since `factory status` lists none there;
- sessions running now, since they are read from the processes of the machine `factory run` is on;
- anything newer than the last pass;
- that a repository stopped answering. Its cards stay as they were, and the bridge's log says so.

### What waits on you

A card waits on a person when a criterion is to try, a question or a proposal on its issue wants an answer, a judge passed the call to a person, or the owner is to read or merge its pull request. Name an account in `kaneo.assignee` and the bridge assigns it those cards, wherever they stand, and takes the assignment back once nothing waits. Kaneo's My tasks page then lists them for every project.

- Any member of the workspace can be named; they need not be in `accounts`. To list the members with their user ids: `curl -H "x-api-key: $(cat /etc/factory-bridge/kaneo.key)" http://127.0.0.1:5173/api/workspace/<workspace id>/members`.
- A card assigned to anyone else stays theirs, waiting or not. One you assign to the named account yourself is cleared when nothing waits on it (D-291). A pass writes from the board it read when it began that project, so an assignment you make in the minutes a long first pass takes can be replaced.
- When you name another account, clear the old one's assignments by hand: the bridge reads them as another person's.
- My tasks lists 100 cards at most, and leaves out those in a final column. Do not make a column other than Done final.
- Kaneo tells the account of each new assignment, unless the bridge's key is that account's own.

## A board made before T-153

The bridge once made eight columns. It now uses four, and moves its own cards by itself; your own cards stay where they are.

1. Stop the bridge.
2. Look at your own cards in Ready, which becomes To Do. Where accounts are listed, one made since `relay_from` is a request on the first pass: move those that are none to Backlog.
3. Move what still waits in Requests to To Do. The bridge no longer reads that column.
4. Update the bridge and start it. The first pass moves every card of its own, and gives Ready, In progress and In review the names Kaneo gave them, unless you had renamed them.
5. Delete Requests, Blocked, Needs you and Parked in Kaneo. It refuses while a card is in one: move or delete the cards of your own that are left there.

The owner's three looks at the board with this repository alone (T-155 AC-1) start after this.

## When something does not answer

The bridge prints to stderr (`journalctl -u factory-bridge`), and each line names the repository or Kaneo:

- `<name>: dashboard <url> did not answer: …; its cards are left as they are`: the pass goes on with the next repository.
- `kaneo <url> did not answer: …`: the pass ends. A 401 here is a wrong or expired key.
- `<name>: <ID>'s card was not written: …`: Kaneo refused that card alone.
- `<name>: nobody is assigned: Kaneo refused kaneo.assignee <id>: …`: the account is no member of the workspace, or the bridge's own is no Admin there. Everything else was written.
- `<name>: <ID>'s label was not written: …`: Kaneo refused that label alone.
- `<name>: its dashboard could not ask the forge about <ID>, …`: those cards stay as they are, since their pull requests are not known, and the others are written. Look at `gh auth status` on this machine.
- `<name>: its dashboard says: …`: the dashboard answered with a note, a failed fetch for one, so its cards may be behind.
- `<name>: its discussions were not read, so nothing done on the board is taken up: …`: the dashboard is an older `factory`, or could not ask the forge. A card somebody changed is left as it is until a pass can ask.
- `<name>: <ID>'s comments: …`: a comment was not relayed, or a reply not copied, this time. The next pass tries again, and finds what was already written.
- `<name>: <ID>'s reply on issue #<n> waits: …`: why no session was started.

Each later pass reads the board again and writes what is still missing.
