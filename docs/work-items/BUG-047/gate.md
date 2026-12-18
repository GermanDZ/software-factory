---
tool: gate
command: make check
sha: 0f7da315ea56831ed05bbd8f1ad3f3491f0ceaeb
result: pass
exit: 0
tree: 39fe7e140c5d1b5cc04c07bb9c004b2f6630519a
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 057a59cb6b026cf19e4c13270c9933dc19915cdac6943c2f3ae6304545dec8bf
signed: "no"
smoke_command: make smoke
smoke_sha: 0f7da315ea56831ed05bbd8f1ad3f3491f0ceaeb
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 0f7da315ea56831ed05bbd8f1ad3f3491f0ceaeb, exit 0. The full output is gate.log, sha256 057a59cb6b026cf19e4c13270c9933dc19915cdac6943c2f3ae6304545dec8bf. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.093s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.038s
ok  	github.com/GermanDZ/software-factory/internal/brief	14.661s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	36.556s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.022s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.454s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.266s
ok  	github.com/GermanDZ/software-factory/internal/items	0.658s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.017s
ok  	github.com/GermanDZ/software-factory/internal/product	0.371s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	278.200s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.073s
ok  	github.com/GermanDZ/software-factory/internal/state	90.240s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.409s
ok  	github.com/GermanDZ/software-factory/internal/tools	6.257s
ok  	github.com/GermanDZ/software-factory/steps	0.493s
ok  	github.com/GermanDZ/software-factory/tools/bench	29.099s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	47.112s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	8.733s
ok  	github.com/GermanDZ/software-factory/tools/process	81.618s
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.803s
ok  	github.com/GermanDZ/software-factory/tools/stage	8.909s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.367s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	165.567s
ok  	github.com/GermanDZ/software-factory/internal/state	67.053s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 0f7da315ea56831ed05bbd8f1ad3f3491f0ceaeb: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
