---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 8c843ff8342314606a79f2800f03b5b972ea0d95
result: fail
exit: 3
tree: 2864f655fb01e6d85aa2ece1b046712e70cc2429
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: bdb5a4e3970f872f1e496c0d98979278c20ca30a5205809b178d26952bde2fcb
signed: "no"
smoke_command: make smoke
smoke_sha: 8c843ff8342314606a79f2800f03b5b972ea0d95
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 8c843ff8342314606a79f2800f03b5b972ea0d95, exit 3. The full output is gate.log, sha256 bdb5a4e3970f872f1e496c0d98979278c20ca30a5205809b178d26952bde2fcb. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/product	0.094s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	162.928s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.032s
ok  	github.com/GermanDZ/software-factory/internal/state	53.152s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.322s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.571s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.381s
ok  	github.com/GermanDZ/software-factory/steps	0.186s
ok  	github.com/GermanDZ/software-factory/tools/bench	31.756s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.407s
ok  	github.com/GermanDZ/software-factory/tools/gate	4.866s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	23.085s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.014s
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.157s
ok  	github.com/GermanDZ/software-factory/tools/process	70.352s
ok  	github.com/GermanDZ/software-factory/tools/replay	74.314s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.910s
ok  	github.com/GermanDZ/software-factory/tools/stage	24.859s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.694s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	175.223s
ok  	github.com/GermanDZ/software-factory/internal/state	70.750s
go build -o bin/factory ./cmd/factory
gate: make check passed; the owner merges this one, since the branch changes paths under checks: against its merge-base:
  tools/process/benchreport_test.go
  tools/process/judgeevalreport_test.go
  tools/process/retros_test.go
```

## Smoke

`make smoke` at 8c843ff8342314606a79f2800f03b5b972ea0d95: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
