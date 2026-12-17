---
tool: gate
command: make check
sha: a5220520f1d9f3e6975ae1a6bc96a0859f9bf6b2
result: pass
exit: 0
tree: 964ad699e86bfb79f4e259eccd8642bfee175c28
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 9222b6b5763ae34f464371913071b0db1fca7f0d4f637babcaaf3b8b7676c85d
signed: "no"
smoke_command: make smoke
smoke_sha: a5220520f1d9f3e6975ae1a6bc96a0859f9bf6b2
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at a5220520f1d9f3e6975ae1a6bc96a0859f9bf6b2, exit 0. The full output is gate.log, sha256 9222b6b5763ae34f464371913071b0db1fca7f0d4f637babcaaf3b8b7676c85d. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.035s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.012s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.362s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	19.698s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.011s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.166s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.612s
ok  	github.com/GermanDZ/software-factory/internal/items	0.261s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.103s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	131.898s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.032s
ok  	github.com/GermanDZ/software-factory/internal/state	51.658s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.506s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.563s
ok  	github.com/GermanDZ/software-factory/steps	0.158s
ok  	github.com/GermanDZ/software-factory/tools/bench	11.861s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	27.875s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.927s
ok  	github.com/GermanDZ/software-factory/tools/process	49.284s
ok  	github.com/GermanDZ/software-factory/tools/smoke	4.398s
ok  	github.com/GermanDZ/software-factory/tools/stage	13.749s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.221s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	131.714s
ok  	github.com/GermanDZ/software-factory/internal/state	54.039s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at a5220520f1d9f3e6975ae1a6bc96a0859f9bf6b2: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
