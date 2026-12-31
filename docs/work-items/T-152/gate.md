---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 3c3181a30d557ed8f6d9fd07004f8c68e9b88177
result: pass
exit: 0
tree: c27c7fbd4e6894a778db28ee4fe8a6f5c91f068c
host: Linux 7.0.14-35-pve x86_64
log: gate.log
log_sha256: 2ab83ec5e963e93c1788d80159a60d2623635213a18db41a6c576f0b1f0df392
signed: "no"
smoke_command: make smoke
smoke_sha: 3c3181a30d557ed8f6d9fd07004f8c68e9b88177
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 3c3181a30d557ed8f6d9fd07004f8c68e9b88177, exit 0. The full output is gate.log, sha256 2ab83ec5e963e93c1788d80159a60d2623635213a18db41a6c576f0b1f0df392. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.791s
ok  	github.com/GermanDZ/software-factory/internal/items	0.124s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.004s
ok  	github.com/GermanDZ/software-factory/internal/product	0.028s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	103.934s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.006s
ok  	github.com/GermanDZ/software-factory/internal/state	30.109s
ok  	github.com/GermanDZ/software-factory/internal/testbin	3.386s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.299s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.113s
ok  	github.com/GermanDZ/software-factory/steps	0.433s
ok  	github.com/GermanDZ/software-factory/tools/bench	82.913s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.533s
ok  	github.com/GermanDZ/software-factory/tools/gate	1.074s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	24.242s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.056s
ok  	github.com/GermanDZ/software-factory/tools/mutants	4.731s
ok  	github.com/GermanDZ/software-factory/tools/process	287.088s
ok  	github.com/GermanDZ/software-factory/tools/replay	191.856s
ok  	github.com/GermanDZ/software-factory/tools/replay/realcases	162.199s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	5.601s
ok  	github.com/GermanDZ/software-factory/tools/stage	12.344s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	11.979s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	76.335s
ok  	github.com/GermanDZ/software-factory/internal/state	50.020s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 3c3181a30d557ed8f6d9fd07004f8c68e9b88177: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
