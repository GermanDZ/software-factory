---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: c331f13b08334cf7e66dd4478da676307bcb8f5f
result: pass
exit: 0
tree: 5e2e70e49c3785ef87c268e340d39508331303f7
host: Linux 7.0.14-35-pve x86_64
log: gate.log
log_sha256: e9eb9c3d345d4c8ceda7477c407257d1f619e305151946ba79aabe38dddb42a7
signed: "no"
smoke_command: make smoke
smoke_sha: c331f13b08334cf7e66dd4478da676307bcb8f5f
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at c331f13b08334cf7e66dd4478da676307bcb8f5f, exit 0. The full output is gate.log, sha256 e9eb9c3d345d4c8ceda7477c407257d1f619e305151946ba79aabe38dddb42a7. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.339s
ok  	github.com/GermanDZ/software-factory/internal/items	0.148s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.004s
ok  	github.com/GermanDZ/software-factory/internal/product	0.042s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	76.352s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.009s
ok  	github.com/GermanDZ/software-factory/internal/state	25.062s
ok  	github.com/GermanDZ/software-factory/internal/testbin	3.374s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.258s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.199s
ok  	github.com/GermanDZ/software-factory/steps	0.501s
ok  	github.com/GermanDZ/software-factory/tools/bench	76.649s
ok  	github.com/GermanDZ/software-factory/tools/churn	1.100s
ok  	github.com/GermanDZ/software-factory/tools/gate	3.244s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	39.498s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.028s
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.972s
ok  	github.com/GermanDZ/software-factory/tools/process	323.930s
ok  	github.com/GermanDZ/software-factory/tools/replay	195.029s
ok  	github.com/GermanDZ/software-factory/tools/replay/realcases	144.368s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	3.634s
ok  	github.com/GermanDZ/software-factory/tools/stage	8.904s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	9.563s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	76.403s
ok  	github.com/GermanDZ/software-factory/internal/state	49.889s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at c331f13b08334cf7e66dd4478da676307bcb8f5f: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
