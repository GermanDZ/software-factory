---
tool: gate
command: make check
sha: d34443919efa506236b318832f8d9a5efb0cf067
result: pass
exit: 0
tree: b3d8e45ffc9de7601abc82e1b062ac7de7bba97d
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: a0d309b3cf3d1ad54b9ece6b9d6d86c96af3fe3293cfabe3cfd7b28950b4368e
signed: "no"
smoke_command: make smoke
smoke_sha: d34443919efa506236b318832f8d9a5efb0cf067
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at d34443919efa506236b318832f8d9a5efb0cf067, exit 0. The full output is gate.log, sha256 a0d309b3cf3d1ad54b9ece6b9d6d86c96af3fe3293cfabe3cfd7b28950b4368e. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	43.330s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	43.082s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	29.908s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	39.128s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.235s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.216s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.452s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	14.884s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.226s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.425s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.838s
ok  	github.com/GermanDZ/software-factory/internal/items	0.458s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.223s
ok  	github.com/GermanDZ/software-factory/internal/product	0.313s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	119.039s
ok  	github.com/GermanDZ/software-factory/internal/state	40.082s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.766s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.571s
ok  	github.com/GermanDZ/software-factory/steps	0.362s
ok  	github.com/GermanDZ/software-factory/tools/bench	14.731s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	24.400s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	35.947s
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.657s
ok  	github.com/GermanDZ/software-factory/tools/stage	6.715s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.404s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at d34443919efa506236b318832f8d9a5efb0cf067: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
