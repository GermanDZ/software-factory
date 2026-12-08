---
judge: spec
verdict: pass
sha: 27092f938380c70f7507f1e92744b461615e78e4
step_hash: 39a04210de02
release: v0.3.1-0.20261207173428-235417bb72f7
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-2 read `factory <flag>` and `factory adopt <flag>` stdout and exit code, and the fake plugin's record and origin's heads (`TestHelpFlags`, `helpSetup`, `h.untouched` in `cmd/factory/help_test.go`); AC-3 compares the help's install lines with `factory step`'s missing-plugin error (`plugin.go:44-46`), both outputs |
| 2 one session's worth | yes | one constant shared by the error and a note appended at two help paths (`cli.go:122-129`, `parseFlags`), plus tests |
| 3 scope in and out | yes | Scope lists the two help outputs and the shared constant; leaves out new commands, installing from the binary, F-16's rework, `pluginDir`'s resolution and other commands' help |
| 4 no open call | yes | Notes draft two agent's-choice decisions (note only on help, not on a wrong call's usage; marketplace as a constant) and the F-16 ordering |
| 5 within the vision | yes | `docs/vision.md` "What it does" 5 (plugin installed once, shared by every repository) and the adopting repository's "no copy of the process in its tree"; D-014's install commands |

## Findings

None.
