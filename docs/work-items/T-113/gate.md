---
tool: gate
command: make check
sha: a4a85e2d4f881509d0770f8222c046cab8252fdd
result: pass
exit: 0
tree: 114fdd9df203200061d1ab02de7d8a314ed0842c
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 289b9ebab31f4272bd802d1e70dfbbe4148a8c051fb3a2f4f19689a53b8e3f4d
signed: "no"
smoke_command: make smoke
smoke_sha: a4a85e2d4f881509d0770f8222c046cab8252fdd
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at a4a85e2d4f881509d0770f8222c046cab8252fdd, exit 0. The full output is gate.log, sha256 289b9ebab31f4272bd802d1e70dfbbe4148a8c051fb3a2f4f19689a53b8e3f4d. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	32.730s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	54.887s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.032s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.013s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.439s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	19.882s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.013s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.253s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.202s
ok  	github.com/GermanDZ/software-factory/internal/items	0.486s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.008s
ok  	github.com/GermanDZ/software-factory/internal/product	0.130s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	159.341s
ok  	github.com/GermanDZ/software-factory/internal/state	51.208s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.896s
ok  	github.com/GermanDZ/software-factory/internal/tools	4.093s
ok  	github.com/GermanDZ/software-factory/steps	0.207s
ok  	github.com/GermanDZ/software-factory/tools/bench	14.932s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	30.888s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	67.068s
ok  	github.com/GermanDZ/software-factory/tools/smoke	8.761s
ok  	github.com/GermanDZ/software-factory/tools/stage	6.446s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.364s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	108.641s
ok  	github.com/GermanDZ/software-factory/internal/state	52.936s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at a4a85e2d4f881509d0770f8222c046cab8252fdd: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
