---
repository: self
commit: 57b7e6f69f019639ea2335662cde154f3b5b2031
item: T-014
kind: incident
answer_key: "`Runner.runTools` (`internal/runner/runner.go`) hands a tool `Stdout: out` and `Stderr: io.MultiWriter(out, &stderr)`, two writers over one buffer, so `os/exec` copies both pipes from two goroutines and `go test -race ./internal/runner` reports a data race in `TestBeforeTools` and `TestAfterTools`."
---

The tests judge passed T-014 at this commit, its built branch's head. BUG-018 is the incident: at this commit `internal/runner/runner.go` builds `tools.Env{Engine: e, Stdout: out, Stderr: io.MultiWriter(out, &stderr)}`. BUG-018's fix, e664de1, guards the shared writer; `git blame e664de1^ -- internal/runner/runner.go` gives the line to b301441, T-014's build (traced by T-074, D-127).
