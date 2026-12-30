---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 0114d8f819d2c50227d16506f9a3679e49625b69
result: fail
exit: 3
tree: e509b9ba6c1a05a88d28f10e79b8d81b9e34223e
host: Linux 7.0.14-35-pve x86_64
log: gate.log
log_sha256: c127d121f632ebe63d7be82276ecbf524ab33cd8dbae4dc3c806cebab810c405
signed: "no"
smoke_command: make smoke
smoke_sha: 0114d8f819d2c50227d16506f9a3679e49625b69
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 0114d8f819d2c50227d16506f9a3679e49625b69, exit 3. The full output is gate.log, sha256 c127d121f632ebe63d7be82276ecbf524ab33cd8dbae4dc3c806cebab810c405. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/product	0.053s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	102.274s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.018s
ok  	github.com/GermanDZ/software-factory/internal/state	30.935s
ok  	github.com/GermanDZ/software-factory/internal/testbin	3.366s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.240s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.418s
ok  	github.com/GermanDZ/software-factory/steps	0.390s
ok  	github.com/GermanDZ/software-factory/tools/bench	84.436s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.335s
ok  	github.com/GermanDZ/software-factory/tools/gate	1.387s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	23.631s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.031s
ok  	github.com/GermanDZ/software-factory/tools/mutants	3.144s
ok  	github.com/GermanDZ/software-factory/tools/process	263.574s
ok  	github.com/GermanDZ/software-factory/tools/replay	176.712s
ok  	github.com/GermanDZ/software-factory/tools/replay/realcases	135.223s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	4.413s
ok  	github.com/GermanDZ/software-factory/tools/stage	12.878s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	11.999s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	76.653s
ok  	github.com/GermanDZ/software-factory/internal/state	46.243s
go build -o bin/factory ./cmd/factory
gate: make check passed; the owner merges this one, since the branch changes paths under checks: against its merge-base:
  Makefile
  tools/process/replaycases_test.go
```

## Smoke

`make smoke` at 0114d8f819d2c50227d16506f9a3679e49625b69: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
