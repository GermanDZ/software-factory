---
tool: gate
command: make check
sha: dbde53c9de2036fbee66e4889b66500e9e06f2ff
result: pass
exit: 0
tree: bc3707817cad13a2fd86a32774217407312b4d6e
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: d2786b58f341f547bc32e9fee9fdaf59d82bd42a7397b67a9e08b9c8cae0a68f
signed: "no"
smoke_command: make smoke
smoke_sha: dbde53c9de2036fbee66e4889b66500e9e06f2ff
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at dbde53c9de2036fbee66e4889b66500e9e06f2ff, exit 0. The full output is gate.log, sha256 d2786b58f341f547bc32e9fee9fdaf59d82bd42a7397b67a9e08b9c8cae0a68f. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/brief	11.984s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	26.257s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.027s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.389s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.573s
ok  	github.com/GermanDZ/software-factory/internal/items	0.552s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.022s
ok  	github.com/GermanDZ/software-factory/internal/product	0.253s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	334.802s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.075s
ok  	github.com/GermanDZ/software-factory/internal/state	84.844s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.207s
ok  	github.com/GermanDZ/software-factory/internal/tools	6.878s
ok  	github.com/GermanDZ/software-factory/steps	0.422s
ok  	github.com/GermanDZ/software-factory/tools/bench	33.431s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	90.438s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	11.961s
ok  	github.com/GermanDZ/software-factory/tools/process	111.580s
ok  	github.com/GermanDZ/software-factory/tools/replay	59.726s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	5.357s
ok  	github.com/GermanDZ/software-factory/tools/stage	17.036s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	9.759s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	263.815s
ok  	github.com/GermanDZ/software-factory/internal/state	88.985s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at dbde53c9de2036fbee66e4889b66500e9e06f2ff: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
