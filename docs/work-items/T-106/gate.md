---
tool: gate
command: make check
sha: a572c779aca02614b193fcc573c3339a03a321be
result: pass
exit: 0
tree: f137ad49d30190836b2d00ab1cb4364cc40f2b21
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: cd2ac57f9fc6be8715748940d3a43572afeb31281d645807939a1b1c98d17bc6
signed: "no"
smoke_command: make smoke
smoke_sha: a572c779aca02614b193fcc573c3339a03a321be
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at a572c779aca02614b193fcc573c3339a03a321be, exit 0. The full output is gate.log, sha256 cd2ac57f9fc6be8715748940d3a43572afeb31281d645807939a1b1c98d17bc6. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	112.559s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	106.627s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	60.421s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	97.069s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.288s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.250s
ok  	github.com/GermanDZ/software-factory/internal/brief	17.689s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	36.443s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.663s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	2.363s
ok  	github.com/GermanDZ/software-factory/internal/items	1.066s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.241s
ok  	github.com/GermanDZ/software-factory/internal/product	0.787s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	236.471s
ok  	github.com/GermanDZ/software-factory/internal/state	116.541s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.317s
ok  	github.com/GermanDZ/software-factory/internal/tools	6.093s
ok  	github.com/GermanDZ/software-factory/steps	0.579s
ok  	github.com/GermanDZ/software-factory/tools/bench	33.151s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	51.940s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	66.728s
ok  	github.com/GermanDZ/software-factory/tools/smoke	4.488s
ok  	github.com/GermanDZ/software-factory/tools/stage	22.145s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	10.404s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at a572c779aca02614b193fcc573c3339a03a321be: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
