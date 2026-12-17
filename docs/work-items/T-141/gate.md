---
tool: gate
command: make check
sha: d85b3acb2f431314fe024603c0dfe57df802263b
result: pass
exit: 0
tree: 85bd954e494e58e17926a8a234f2e70d634fea19
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 50007bc96c01d8d450e6f9faf4cd2c30c1fdd94f9cfc61abbed3212198c464be
signed: "no"
smoke_command: make smoke
smoke_sha: d85b3acb2f431314fe024603c0dfe57df802263b
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at d85b3acb2f431314fe024603c0dfe57df802263b, exit 0. The full output is gate.log, sha256 50007bc96c01d8d450e6f9faf4cd2c30c1fdd94f9cfc61abbed3212198c464be. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	44.092s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	44.736s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	29.210s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	47.491s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.084s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.013s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.314s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	16.997s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.011s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.174s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.083s
ok  	github.com/GermanDZ/software-factory/internal/items	0.406s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.008s
ok  	github.com/GermanDZ/software-factory/internal/product	0.165s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	126.999s
ok  	github.com/GermanDZ/software-factory/internal/state	47.487s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.642s
ok  	github.com/GermanDZ/software-factory/internal/tools	3.038s
ok  	github.com/GermanDZ/software-factory/steps	0.174s
ok  	github.com/GermanDZ/software-factory/tools/bench	13.026s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	26.367s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	34.901s
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.151s
ok  	github.com/GermanDZ/software-factory/tools/stage	6.153s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.494s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at d85b3acb2f431314fe024603c0dfe57df802263b: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
