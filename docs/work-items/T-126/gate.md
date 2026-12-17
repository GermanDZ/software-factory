---
tool: gate
command: make check
sha: 66cdd283cc1a2b010a84862260acbb8afdeed5fd
result: pass
exit: 0
tree: a5594451e4b6a193ca9a889690f835047c3d40ce
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: a5aed6c138c507de462fc3f6369f2fdee39c528a79ee83c03e31900c6280d3d4
signed: "no"
smoke_command: make smoke
smoke_sha: 66cdd283cc1a2b010a84862260acbb8afdeed5fd
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 66cdd283cc1a2b010a84862260acbb8afdeed5fd, exit 0. The full output is gate.log, sha256 a5aed6c138c507de462fc3f6369f2fdee39c528a79ee83c03e31900c6280d3d4. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.038s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.014s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.280s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	18.951s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.012s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.212s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.743s
ok  	github.com/GermanDZ/software-factory/internal/items	0.280s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.113s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	152.195s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.035s
ok  	github.com/GermanDZ/software-factory/internal/state	47.852s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.627s
ok  	github.com/GermanDZ/software-factory/internal/tools	3.381s
ok  	github.com/GermanDZ/software-factory/steps	0.186s
ok  	github.com/GermanDZ/software-factory/tools/bench	14.564s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	49.742s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	3.628s
ok  	github.com/GermanDZ/software-factory/tools/process	48.659s
ok  	github.com/GermanDZ/software-factory/tools/smoke	5.512s
ok  	github.com/GermanDZ/software-factory/tools/stage	14.668s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.215s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	120.730s
ok  	github.com/GermanDZ/software-factory/internal/state	56.361s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 66cdd283cc1a2b010a84862260acbb8afdeed5fd: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
