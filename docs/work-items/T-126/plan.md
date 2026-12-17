# T-126 plan: A session runs in an OS sandbox the adapter turns on: it writes only in its worktree and reaches only the hosts the adapter names

## Owner questions

None.

## Answers taken

- **The runner wraps the session's process; Claude Code's own `sandbox` setting is not used** (the item's Notes, confirmed here; agent's choice, drafted below as D-NNN-a). Claude Code's sandbox holds only its Bash tool: its `Edit` and `Write` tools, hooks and MCP servers run outside it, and since D-216 a runner session loads no setting source, so it would reach the CLI only through `--settings`. It cannot be reached by a fake `claude` either, so every criterion would become `[tried]`. Wrapping the process holds the whole tree, a fake included, so AC-1 to AC-5 stay tests.
- **Linux (`bwrap`) is not built in this item** (agent's choice, D-NNN-a §6). No machine in this loop runs Linux: the gate runs locally on macOS and `check.yml` runs only by hand (`.github/workflows/check.yml:6`). Code for `bwrap` and its network bridge would merge untested. On Linux, `session.sandbox: true` refuses to start, saying `bwrap` support is not built (that is AC-4's behaviour). A later item builds it.
- **Which sessions are sandboxed**: the ones `Runner.Step` starts, that is `factory step` and `factory run`, judges included (agent's choice, D-NNN-a §1). `adopt`, `inception`, `file`, `retro`, `study-design`, `study` and `walk` run in the checkout or a stage, and they are not fenced yet. The inbox's `file` session is the next one worth fencing: it is filed as a later item.
- **The adapter turns it on** (the item's title): `session.sandbox` is repository content read from the base, like `allowed_tools` (D-010). A merged branch can turn it off, just as it can change `allowed_tools`. An operator flag that forces it on is a later item if wanted. This narrows what a session can do today; it widens nothing. So none of this is an owner question under D-005 §3 / D-054 §2.
- **Loopback stays open** (agent's choice, D-NNN-b §3). This repository's own tests (httptest servers, the dashboard's tests, AC-2's own test) connect to `127.0.0.1:<random>`, so the fence allows outbound connections to loopback on any port, and only non-loopback addresses go through the proxy. A service listening on the operator's loopback is reachable: a known limit.
- **No owner question about `~/.claude.json` or the Keychain.** Both stay reachable (Claude Code needs them to log in), and both were reachable before. They are written down as known limits with later items (D-NNN-a Consequences), not asked.

## Facts

- A session is started in one place: `Runner.claudeWith` (`internal/runner/runner.go:1681`). It builds the arguments (`:1719`–`:1746`), resolves `bin` through `environ.Command(r.Environ, bin, args...)` (`:1747`), takes the locked environment when `locked` (`:1750`–`:1756`, `locked := tag != "adopt"` at `:1688`), adds `claudeMDEnv` and `r.Env` (`:1757`–`:1760`), and runs it with `runSession` (`:1765`).
- `runSession` (`internal/runner/runner.go:1867`) sets `Setpgid` and ends the group at the limit or on a signal. `sandbox-exec` execs its command in the same process, so wrapping keeps one group and one pid.
- `Runner.Step` (`internal/runner/runner.go:344`) reads the engine and runs `r.checkModels(e.Adapter)` (`:354`) before the brief, the before tools and the worktree. A check placed there returns an error with nothing logged and nothing claimed. It makes the worktree at `:429` and starts each attempt's session with `r.claude(e.Adapter, wt, st, prompt, sessionID, id)` (`:469`). `factory run` reaches sessions through `Step` too.
- Other callers of `r.claude`/`claudeWith`: `adopt.go:94`, `retro.go:78`, `runner.go:1352` (inception), `runner.go:1460` (file, in `r.Root`), `study.go:190`, `studydesign.go:73`, `walk.go:194`. None passes the item's worktree.
- `sessionOpts` (`internal/runner/runner.go:1677`) is how one caller narrows one session (`drop`, `deny`). Every caller but study passes `sessionOpts{}` through `r.claude` (`:1668`). This is the extension point the sandbox uses.
- `adapter.Session` (`internal/adapter/adapter.go:693`–`:710`) holds `permission_mode`, `allowed_tools`, `max_budget_usd`, `worktrees`, `retries`, `timeout`, `keep_days`; there is no `sandbox` or `network` yet. `unknownKeys` (`:854`) walks the struct, so new yaml fields are known keys with no extra code. Defaults are set at `:953`, and value checks at `:831`.
- The runner never sets `CLAUDE_CONFIG_DIR` or `TMPDIR` for a session (grep over `internal/` and `cmd/factory/internal/cli`). `CLAUDE_CONFIG_DIR` is read only to find the plugin (`cmd/factory/internal/cli/plugin.go:117`). So "`~/.claude` as the runner keeps it" means the operator's `$CLAUDE_CONFIG_DIR`, else `$HOME/.claude`, with `HOME` taken from the session's environment.
- `environ.Locked` (`internal/environ/environ.go:187`) drops the forge and SSH credential variables and makes an empty `GH_CONFIG_DIR` under the run log's directory, `<git-common-dir>/factory` (`Runner.logDir`, `internal/runner/runner.go:2008`). That directory sits inside the clone's git directory, which the sandbox leaves writable.
- Since T-125, every runner session gets `--setting-sources "" --strict-mcp-config --add-dir <dir>` (`runner.sessionSources`, `internal/runner/runner.go:2214`). So the operator's `sandbox` settings no longer reach a session (D-216 Consequences, first bullet), and the OS sandbox is this item's to add.
- `sandbox-exec` is at `/usr/bin/sandbox-exec` on this machine (Darwin 27.0.0); `bwrap` is absent. Tried on 2026-12-17: a profile `(allow default)(deny file-write*)(allow file-write* (subpath D))` refused `touch` outside D with `Operation not permitted` and left no file; `(deny file-read* (subpath "$HOME/.ssh"))` made `ls ~/.ssh` fail; `(deny network-outbound)(allow network-outbound (remote ip "localhost:*"))` made a direct `curl` fail to resolve (no DNS) and let it reach the loopback proxy port. **A `subpath` under `/var/folders/...` (a `mktemp -d` path) did not match** until it was written as `/private/var/...`: the profile needs resolved paths. A `sandbox-exec` inside another `sandbox-exec` (both `(allow default)`) ran.
- This machine's git config signs no commits (`commit.gpgsign` and `gpg.format` unset). An operator who signs with an SSH or GPG key would have their session's commits fail once `~/.ssh`/`~/.gnupg` are denied.
- `go env` here: `GOCACHE=$HOME/Library/Caches/go-build`, `GOMODCACHE=$HOME/go/pkg/mod`.
- Test seams already in use: an in-process `Runner{Claude: fake, Env: ..., Environ: ..., Engine: ...}` with a shell fake that writes what it saw to `$OUT` (`internal/runner/locked_test.go:19`–`:48`). The command-level tests use `factorytest.PlugFake`/`PlugEnv` (`cmd/factory/internal/factorytest/plugin.go:70`, `:85`), where `PlugEnv` sets `HOME` to a temp dir.
- This repository's adapter does not turn the sandbox on (`.claude/factory.yml:109`–`:113`), and this item does not change it. Turning it on is a later item (the item's Notes).

## Stages

Invariants kept (process view, "For the next milestones"): **stateless processes**, since the proxy lives only while its session runs, and a killed runner leaves no state, only a temp directory; **one session per item, in its own worktree**; **bounded**, since the proxy closes with the session and the start-up probe has a timeout. Physical view: **the operator, not the repository, widens permissions**. The adapter can only turn the fence on and name hosts for a fence that did not exist before, and it cannot add writable paths. Extension points: `sessionOpts` for one caller's session (as `factory study` uses it), and a new package `internal/sandbox`, which goes in the development view's package map. The views do not cover an OS fence around a session. This is a new runtime piece (a proxy goroutine) and a new deployment piece (`sandbox-exec`), so D-NNN-a and D-NNN-b are written before the code (process.md §4).

### Stage 1: the switch, the macOS file fence and the credential reads (AC-1, AC-3, AC-5)

Adds:
- `internal/sandbox/`, a new package with no dependency on `runner`:
  - `Find(goos string) (Wrapper, error)`: on darwin, `/usr/bin/sandbox-exec` by absolute path, never through `PATH`, since a `PATH`-shadowed wrapper would void the fence. Elsewhere it returns an error naming D-NNN-a §6: `bwrap` support is not built.
  - `Spec{Home, Worktree, GitDir, Tmp, ClaudeDir string; Extra []string; ProxyPort int}`, and `Profile(Spec) string` for the SBPL text. Every path is resolved with `filepath.EvalSymlinks` before it is written.
  - `Probe(w Wrapper) error`: runs `/usr/bin/true` under a minimal profile with a 10 s timeout. It catches a nested sandbox that refuses `sandbox_apply`.
- `adapter.Session.Sandbox bool` (`yaml:"sandbox"`) and `Network []string` (`yaml:"network"`). `network` is read only when `sandbox` is true. When true, each entry must be a host name (letters, digits, `.`, `-`; no scheme, port, path or `*`), or the adapter fails to load naming the entry. When false, `network` is never validated (AC-3).
- In `runner`: `sessionOpts.sandbox bool`. `Step` passes `e.Adapter.Session.Sandbox` through `claudeWith` instead of `r.claude`. `Runner.sandboxFind` is a seam, `nil` meaning `sandbox.Find(runtime.GOOS)`. `Runner.checkSandbox(a)`, called in `Step` right after `checkModels`, finds the wrapper and probes it, and returns `session.sandbox is on and the sandbox cannot start: <why>`. In `claudeWith`, when `o.sandbox` is set:
  - make a per-session temp directory (`os.MkdirTemp("", "factory-session-")`, resolved), and set `TMPDIR` to it in the session's environment;
  - read `GOCACHE` and `GOMODCACHE` with `go env` in the session's environment, outside the sandbox, only when `go` is on its `PATH`;
  - write the profile;
  - set `cmd.Path`/`cmd.Args` to `sandbox-exec -f <profile> <resolved claude> <args>`;
  - after the session, remove the temp directory with the walk's `removeAll` (it makes `0555` directories writable first) and keep the profile beside the transcript as `sessions/<name>.sb`.
- The profile is `(version 1)(allow default)`, then:
  - `(deny file-write*)`, then allow writes under the worktree, the clone's git common directory, the session's `TMPDIR`, the Claude directory, `GOCACHE`, `GOMODCACHE`, `$HOME/.claude.json*` (regex; Claude Code rewrites it through a temp file beside it), `/dev/null`, `/dev/zero`, `/dev/tty*`, `/dev/fd/*` and `/dev/dtracehelper`;
  - then deny writes again to the Claude directory's instruction files: `settings.json`, `settings.local.json`, `CLAUDE.md`, `commands/`, `agents/`, `skills/`, `hooks/`, `output-styles/`. In SBPL the last matching rule wins, so these come after the allows;
  - then `(deny file-read* file-write* …)` for `$HOME/.ssh`, `.aws`, `.config/gcloud`, `.config/gh`, `.gnupg`, `.netrc`, `.docker`, `.kube`;
  - no network rule yet in this stage.

Tests, which reach the system through `Runner.Step` in-process with a shell fake `claude` and the real `/usr/bin/sandbox-exec`; on a GOOS other than darwin they skip, naming D-NNN-a §6:
- `internal/runner/sandbox_test.go`, `T-126 AC-1`: with `sandbox: true`, the fake writes `$OUTSIDE/f` (a temp dir outside the worktree), `$HOME/f`, `$HOME/.claude/settings.json`, `$TMPDIR/ok`, `<worktree>/ok` and a file under the git dir, and records each exit code in the worktree. The outside writes fail and their files do not exist afterwards; the inside ones succeed. A second case: the fixture worktree holds a tiny Go module (no dependencies) and a `Makefile` whose `check:` runs `go vet ./... && go test -count=1 ./...`. The fake runs `make check`, which exits 0.
- `T-126 AC-3`: with `sandbox` unset and `network: ["not a host"]`, the adapter loads, the outside write succeeds, the fake's `$TMPDIR` is the runner's own (not a `factory-session-` directory) and no `*_PROXY` variable is in its environment, so no sandbox was set up.
- `T-126 AC-5`: the fixture `HOME` holds `.ssh/id_test`. With `sandbox: true`, `cat "$HOME/.ssh/id_test"` fails. With it unset (the control), it succeeds.
- Unit tests in `internal/sandbox` (paths resolved, last-match order, the regex escaping of a path holding `"` or `\`) and in `internal/adapter` (a bad host name is refused only under `sandbox: true`).

Docs, in the same commit: physical view (a `sandbox-exec` row in The pieces, a trust-boundary bullet, known limits); process view (One step: the check before the brief, the wrapped start); logical view, line 207 (`session.sandbox`, `session.network`); development view (the package map, the dependencies: `runner → sandbox`); a scenario `docs/architecture/scenarios/T-126.md`; gotchas (Running sessions); D-NNN-a written as a file.

Leaves alone: the network (stage 2), every session `Step` does not start, the gate's command (BUG-033 / a later item), and this repository's adapter.

### Stage 2: the host allowlist proxy and the start-up check (AC-2, AC-4)

Adds:
- `internal/sandbox/proxy.go`:
  - `Proxy{Allow []string; Dial func(ctx, network, addr string) (net.Conn, error); Log func(string)}`, with `Start() (port int, stop func(), err error)`. It listens on `127.0.0.1:0` only.
  - It handles `CONNECT host:port`: the host is lower-cased and matched exactly against `Allow`, with any port allowed. It answers `403` to any other host, `405` to any non-CONNECT method, and `502` when the dial fails. On success it hijacks the connection and copies both ways. A refused host is logged once per session through `Log` (the runner's `logf`): `sandbox: refused <host> (not in session.network)`.
  - `Dial` is a seam; `nil` means a `net.Dialer` with a 10 s timeout.
- The runner starts one proxy per session, in `claudeWith`, before the process, and stops it after `runSession`. The allow list is `session.network` plus `runner.claudeHosts` (`api.anthropic.com`, plus whatever hosts the real-session check in Verification shows the CLI needs, such as its OAuth token host), plus the host of `ANTHROPIC_BASE_URL` when the session's environment sets it. The session's environment gets:
  - `HTTPS_PROXY`, `https_proxy`, `HTTP_PROXY`, `http_proxy`, `ALL_PROXY` and `all_proxy` set to `http://127.0.0.1:<port>`;
  - `NO_PROXY` and `no_proxy` set to `localhost,127.0.0.1,::1`;
  - `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1`.
- The profile gains `(deny network-outbound)`, then allows `(remote ip "localhost:*")` and `(remote unix-socket (subpath <session TMPDIR>))` and `(subpath <worktree>)`. Every other unix socket is denied: `/var/run/docker.sock`, the ssh-agent's socket and `mDNSResponder`, so there is no DNS inside and the proxy resolves.
- `checkSandbox` also starts the proxy once and stops it. A proxy that does not come up fails the check. `Runner.sandboxListen` is a seam, `nil` meaning `net.Listen`.

Tests, in-process through `Runner.Step` as in stage 1, darwin only:
- `T-126 AC-2`: `network: ["allowed.test"]`. A test server runs on loopback, and the proxy's `Dial` seam sends `allowed.test:80` to it. The fake runs three commands:
  - `curl -sf -p -x "$HTTPS_PROXY" http://allowed.test/`: it gets the server's body;
  - `curl -sf -p -x "$HTTPS_PROXY" http://denied.test/`: it fails, and the proxy logged the refusal;
  - `curl -sf --noproxy '*' -m 3 http://192.0.2.1/` (TEST-NET, so a direct connect): it fails at once with `Operation not permitted`, not after a timeout.

  With `sandbox` unset, the third command times out or is refused by the network, not denied: that branch is AC-3's and needs no assertion here.
- `T-126 AC-4`, three cases, each asserting that `Step` returns an error saying the sandbox cannot start with the reason, that the fake never ran (no `$OUT/argv`), and that no run log line and no claim were written:
  - `sandboxFind` returns "no sandbox-exec";
  - a wrapper whose `Exec` is a script that exits 1, which stands for a refused `sandbox_apply`;
  - `sandboxListen` fails.

  A command-level case in `cmd/factory/sessiontest` is not added: the seam is in-process, and `factory step` prints `Step`'s error as it does for `checkModels`.
- Unit tests in `internal/sandbox` for the proxy: allowed and refused hosts, upper case, a port, a non-CONNECT method, a dial error.

Docs, in the same commit: the process view (the proxy's lifetime), the physical view (the proxy as a piece, the allowlist in trust boundaries), the scenario, D-NNN-b as a file, and gotchas.

Leaves alone: plain-HTTP forwarding (CONNECT only, D-NNN-b §2), a wildcard in `network`, and Linux.

## Decisions to record

### D-NNN-a — A session `factory step` starts runs under `sandbox-exec` when `session.sandbox` is true: it writes only in its worktree, the clone's git directory and the runner's short list, and reads no credential directory

**status**: proposed. Origin: T-126; every call below is the agent's choice unless the item named it.

**Context**: A session is held by rules (`lockedOut`, `environ.CredentialVars`, D-096; `sessionSources`, D-216), not by its environment. It runs `make` and `go` under `--permission-mode auto`, and the inbox brings strangers' text into briefs. Claude Code's own `sandbox` setting fences only its Bash tool and, since D-216, never reaches a runner session from a settings file.

**Decision**:
1. **Scope.** `adapter.Session.Sandbox` (`session.sandbox`, default false) wraps every session `Runner.Step` starts (`factory step`, `factory run`, judges included). Sessions of `adopt`, `inception`, `file`, `retro`, `study-design`, `study` and `walk` are not wrapped yet.
2. **The runner wraps the process**, so every child is held: the CLI, its tools, hooks and MCP servers, and a fake in tests. The wrapper is `/usr/bin/sandbox-exec` by absolute path, never found through `PATH`.
3. **Writable**:
   - the worktree; the clone's git common directory (the run log, worktree metadata and objects live there, so a session can still edit `.git/config` as before);
   - a per-session `TMPDIR` the runner makes and removes;
   - the Claude directory (`$CLAUDE_CONFIG_DIR`, else `$HOME/.claude`, from the session's environment) and `$HOME/.claude.json*`;
   - `go env GOCACHE` and `GOMODCACHE`, read outside the sandbox when `go` is on the session's `PATH`;
   - the device files a shell needs.

   Then denied again: the Claude directory's `settings.json`, `settings.local.json`, `CLAUDE.md`, `commands/`, `agents/`, `skills/`, `hooks/` and `output-styles/`, so a session cannot plant instructions for the operator's next hand-run session. The adapter cannot add a writable path: the list is the runner's.
4. **Unreadable and unwritable**: `$HOME/.ssh`, `.aws`, `.config/gcloud`, `.config/gh` (the item's four), and `.gnupg`, `.netrc`, `.docker`, `.kube`.
5. **Start-up check.** Before the brief, the before tools or a claim, `Step` finds the wrapper and runs `/usr/bin/true` under it with a 10 s limit. Any failure ends the step with `session.sandbox is on and the sandbox cannot start: <why>`, with no run log line, as `checkModels` does.
6. **macOS only for now.** On any other OS the check fails saying `bwrap` support is not built. A later item builds it (`bwrap` with `--unshare-net` and a relay to the proxy), where a machine in the loop can run it.
7. Every path in the profile is resolved (`EvalSymlinks`): `sandbox-exec` matches real paths, and `/var` and `/tmp` are links on macOS. The profile is kept beside the session's transcript as `sessions/<name>.sb`, pruned with it.

**Consequences**:
- A session cannot write outside its fence, nor read the listed credential directories, nor plant hooks or settings for the operator's hand-run sessions.
- Known limits, each a later item:
  - `$HOME/.claude.json` stays writable, and its `mcpServers` reach the operator's interactive sessions (a per-runner `CLAUDE_CONFIG_DIR` would close it);
  - the login Keychain is reachable through `/usr/bin/security`, which the CLI itself uses to log in, so a token another tool keeps there (gh's) can be read; the network fence is what holds it in;
  - reads beyond item 4 are not fenced (the item's Scope);
  - a symlink `commands.worktree` makes into the checkout is read-only through the fence;
  - tools that cache under `~/Library/Caches` (staticcheck) or write `os.UserConfigDir()` (Go telemetry) cannot, and must tolerate it or be pointed elsewhere by the adapter's commands;
  - an operator who signs commits with a key under `~/.ssh` or `~/.gnupg` gets failing commits in a sandboxed session.
- A merged branch can turn the fence off, as it can change `allowed_tools` (D-010); an operator flag that forces it on is a later item if wanted.

**Supersedes**: nothing.

### D-NNN-b — A sandboxed session reaches only loopback and, through a CONNECT proxy the runner starts for it, the hosts in `session.network` and the CLI's own

**status**: proposed. Origin: T-126; agent's choice unless the item named it.

**Context**: `sandbox-exec` filters by address and port, not host name, so a host allowlist needs a proxy (the item's Notes).

**Decision**:
1. **One proxy per session**, a goroutine of the runner listening on `127.0.0.1:<random>`, started before the session and stopped after it. The session gets `HTTPS_PROXY`, `HTTP_PROXY` and `ALL_PROXY` pointing at it, each in upper and lower case (curl reads only the lower-case `http_proxy`). It also gets `NO_PROXY=localhost,127.0.0.1,::1` and `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1`.
2. **CONNECT only.** A `CONNECT host:port` whose host, lower-cased, equals an entry of `session.network` or of the runner's own list is tunnelled, on any port; any other host gets `403`, and any other method `405`. Entries are exact host names: no wildcard, scheme or port. A refusal is logged once per host per session (`sandbox: refused <host> (not in session.network)`), so the operator learns what to add.
3. **The fence**: outbound connections only to loopback (any port: the repository's own tests listen there, and the proxy is there), and unix sockets only under the session's `TMPDIR` and worktree. There is no DNS inside: the proxy resolves.
4. **The runner adds the CLI's hosts itself** (`runner.claudeHosts`: `api.anthropic.com`, the OAuth host the real-session check finds, and the host of `ANTHROPIC_BASE_URL` when set). `session.network` names only what the repository's commands need.
5. `session.network` is read only under `session.sandbox: true`, and validated only then.
6. A proxy that does not start fails `Step`'s start-up check (D-NNN-a §5).

**Consequences**:
- A client that ignores the proxy has no route out.
- A plain-HTTP fetch through `HTTP_PROXY` (absolute-form `GET`) is refused: allowed hosts are reached over TLS or by CONNECT.
- Services on the operator's loopback are reachable: a known limit.

**Supersedes**: nothing.

## Verification

- `make test-fast` while working. Before ship, `make check` (`TEST_P=8 TEST_PARALLEL=8` on an idle machine).
- `go test -count=1 -run 'Sandbox|T126' ./internal/sandbox ./internal/runner ./internal/adapter -v`: the AC-1 to AC-5 subtests run, not skip, on macOS.
- `grep -rn "T-126 AC-" --include='*_test.go' .` names each of AC-1 to AC-5 once or more.
- **A real session under the sandbox, once, before ship** (the spec judge's ask). A fake `claude` cannot show the Keychain login, `~/.claude.json`, the CLI's hosts through the proxy, or its writes. Use `make stage FACTORY_STAGE=<empty dir> FACTORY_SEED=<a seed>` (or any scratch clone with a bare origin), commit `session: {sandbox: true}` to its base's `.claude/factory.yml`, and run `bin/factory step <ID>` on its first item with the real `claude`. Expect the session to log in, answer and end, and the run log line to read normally. The runner's log shows any `sandbox: refused <host>` lines: add each host the CLI needs to `runner.claudeHosts`, and write what was found into D-NNN-b §4 and the physical view. Then, in the same stage, check by hand that `touch ~/x` and `cat ~/.ssh/known_hosts` fail from the session's Bash tool (ask it in the prompt, or read the transcript).
- **This repository's `make check` under the profile, by hand**: take a kept `sessions/<name>.sb` from a sandboxed run, edit its worktree path to this worktree, and run `sandbox-exec -f <it> make check` here with `TMPDIR` set to a path the profile allows. Report the result in the ship notes. A failure from staticcheck's cache or Go telemetry is a gotcha and input for the later item that turns the sandbox on here; it does not refute AC-1, whose fixture is a repository with no such tool.

## For the build session

- **Resolve every path before writing it into the profile.** `/var/folders/...` (`t.TempDir()`, `os.MkdirTemp`) and `/tmp` are links to `/private/...`, and `sandbox-exec` matches only real paths. A test passes or fails on that alone.
- **SBPL: the last matching rule wins.** Write the broad deny first, then the allows, then the narrower denies (the instruction files, the credential directories).
- **Take `HOME` from the session's environment** (`environ.Get(cmd.Env, "HOME")`), not `os.UserHomeDir()`. The tests set `HOME` to a temp dir, and the operator's `CLAUDE_CONFIG_DIR` comes from the same environment.
- **Escape paths in the profile**: SBPL strings take `\"` and `\\`, and a regex (`$HOME/.claude.json*`) needs `regexp.QuoteMeta`-like escaping in SBPL's regex syntax.
- **Run `go env` outside the sandbox**, with the session's environment, before wrapping. Inside, `GOCACHE` could not be resolved to anything writable.
- **curl reads only lower-case `http_proxy`** for plain http, and Go's `ProxyFromEnvironment` never proxies `localhost`/`127.0.0.1`. Set both cases. AC-2's test uses `curl -p` (CONNECT) so that it goes through the proxy.
- **The direct-connect half of AC-2 must fail fast**: `192.0.2.1` with `-m 3`. Under the sandbox the `connect` returns `EPERM` at once; assert the message, not only the exit code, or a machine with no network would pass for the wrong reason.
- **`checkSandbox` goes right after `checkModels`** (`runner.go:354`), before `brief.Build` and the before tools, so a failed check claims nothing and logs no line (AC-4). The `factory run` loop calls `Step` per item: the check runs each time, which is cheap. Do not cache it across items.
- **The fake `claude` in the sandbox runs `/bin/sh`, `git`, `make`, `go` and `curl`**, which all must work under the profile: allow `/dev/fd/*` and `/dev/tty*` writes, or `sh` redirections fail in confusing ways.
- **Stage 1 ships no network rule.** Do not write `(deny network*)` early: the real CLI would lose its API.
- **The kept `.sb` file needs the transcript's name before the session runs**: compute the name once, before `runSession`, and use it for both files.
- **A worktree whose `commands.worktree` links ignored files from the checkout** (D-110) can read them but not write them through the fence. Say so in the gotcha.
- Stale doc to fix in the build: the physical view's trust boundary on T-125 says the operator's `sandbox.enabled` "now apply only to sessions run by hand", and D-216's Consequences name "the OS sandbox is T-126's". Add the new trust-boundary bullet beside it; D-216 itself stays as accepted.
- File the later items at ship, with `factory file`: Linux `bwrap`; a sandboxed `file` session (the inbox); a per-runner `CLAUDE_CONFIG_DIR` (closes `~/.claude.json`); this repository turning `session.sandbox` on, with its `session.network` (`proxy.golang.org`, `sum.golang.org`) after a week on a scratch repository (the item's Notes).

## Read first

- `docs/architecture/physical-view.md#the-pieces`
- `docs/architecture/physical-view.md#trust-boundaries`
- `docs/architecture/physical-view.md#known-limits`
- `docs/architecture/process-view.md#one-step`
- `docs/architecture/process-view.md#invariants-a-change-must-not-break`
- `docs/architecture/development-view.md#package-map`
- `docs/architecture/development-view.md#package-dependencies`
- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/scenarios.md#adding-or-changing-a-scenario`
- `docs/decisions/D-216.md`
- `docs/decisions/D-096.md`
- `docs/gotchas.md#running-sessions`
- `docs/gotchas.md#writing-tests`
