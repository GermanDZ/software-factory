---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 924f4b046b5f3ba613370a46fa874b5afd60837e
result: pass
exit: 0
tree: 3a8adffc61fe025b5458d7e54edddcadb3154812
host: Linux 7.0.14-35-pve x86_64
log: gate.log
log_sha256: f1dacbc85b209c1c5091fe7cd69f6b40423a770b7fae98134a9026a43b5b5973
signed: "no"
smoke_command: make smoke
smoke_sha: 924f4b046b5f3ba613370a46fa874b5afd60837e
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 924f4b046b5f3ba613370a46fa874b5afd60837e, exit 0. The full output is gate.log, sha256 f1dacbc85b209c1c5091fe7cd69f6b40423a770b7fae98134a9026a43b5b5973. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.985s
ok  	github.com/GermanDZ/software-factory/internal/items	0.125s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.004s
ok  	github.com/GermanDZ/software-factory/internal/product	0.031s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	101.948s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.006s
ok  	github.com/GermanDZ/software-factory/internal/state	30.643s
ok  	github.com/GermanDZ/software-factory/internal/testbin	3.369s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.258s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.120s
ok  	github.com/GermanDZ/software-factory/steps	0.437s
ok  	github.com/GermanDZ/software-factory/tools/bench	83.185s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.297s
ok  	github.com/GermanDZ/software-factory/tools/gate	0.829s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	22.533s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.033s
ok  	github.com/GermanDZ/software-factory/tools/mutants	3.840s
ok  	github.com/GermanDZ/software-factory/tools/process	281.556s
ok  	github.com/GermanDZ/software-factory/tools/replay	165.785s
ok  	github.com/GermanDZ/software-factory/tools/replay/realcases	140.947s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	3.611s
ok  	github.com/GermanDZ/software-factory/tools/stage	7.558s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	9.637s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	74.500s
ok  	github.com/GermanDZ/software-factory/internal/state	44.636s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 924f4b046b5f3ba613370a46fa874b5afd60837e: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
