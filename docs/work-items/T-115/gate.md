---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: aac47c5ac32b114ea05669c9c60df56b805c20f8
result: fail
exit: 3
tree: cf8b185b7d4d5084ea1a0ce685f6bdd163842023
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: d29c7858a966e0c24b46632be3974783c4ef41e59ed4f7a2c68da673465a5f4d
signed: "no"
smoke_command: make smoke
smoke_sha: aac47c5ac32b114ea05669c9c60df56b805c20f8
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at aac47c5ac32b114ea05669c9c60df56b805c20f8, exit 3. The full output is gate.log, sha256 d29c7858a966e0c24b46632be3974783c4ef41e59ed4f7a2c68da673465a5f4d. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/product	0.083s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	140.249s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.030s
ok  	github.com/GermanDZ/software-factory/internal/state	46.651s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.007s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.472s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.049s
ok  	github.com/GermanDZ/software-factory/steps	0.165s
ok  	github.com/GermanDZ/software-factory/tools/bench	27.623s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.200s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.284s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	20.440s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.138s
ok  	github.com/GermanDZ/software-factory/tools/process	59.933s
ok  	github.com/GermanDZ/software-factory/tools/replay	29.998s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.369s
ok  	github.com/GermanDZ/software-factory/tools/stage	5.033s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.065s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	121.689s
ok  	github.com/GermanDZ/software-factory/internal/state	54.075s
go build -o bin/factory ./cmd/factory
gate: make check passed; the owner merges this one, since the branch changes paths under checks: against its merge-base:
  .github/workflows/check.yml
  tools/process/checkworkflow_test.go
  tools/process/process_test.go
```

## Smoke

`make smoke` at aac47c5ac32b114ea05669c9c60df56b805c20f8: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
