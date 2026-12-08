---
tool: gate
command: make check
sha: 368889d594b8aac97c4154f8cc88ee9d07f30551
result: pass
exit: 0
tree: 1180daacfb15f8ba57d2089db905c73c08fb0939
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: dca31e5f65abb7f8060ef438e716814c89992c36d081789a360fa1a3d7c867df
signed: "no"
smoke_command: make smoke
smoke_sha: 368889d594b8aac97c4154f8cc88ee9d07f30551
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 368889d594b8aac97c4154f8cc88ee9d07f30551, exit 0. The full output is gate.log, sha256 dca31e5f65abb7f8060ef438e716814c89992c36d081789a360fa1a3d7c867df. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	71.510s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	62.589s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	32.032s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	34.515s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.252s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.246s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.064s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	11.831s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.511s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.869s
ok  	github.com/GermanDZ/software-factory/internal/items	0.471s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.206s
ok  	github.com/GermanDZ/software-factory/internal/product	0.333s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	97.884s
ok  	github.com/GermanDZ/software-factory/internal/state	38.350s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.710s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.385s
ok  	github.com/GermanDZ/software-factory/steps	0.383s
ok  	github.com/GermanDZ/software-factory/tools/bench	23.445s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	23.940s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	27.776s
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.595s
ok  	github.com/GermanDZ/software-factory/tools/stage	10.033s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.131s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 368889d594b8aac97c4154f8cc88ee9d07f30551: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
