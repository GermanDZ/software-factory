---
tool: gate
command: make check
sha: 4ce16a25fe0c6c0da022da14eb67e9e3a28f10a3
result: pass
exit: 0
tree: a44952a931a1ef7aa2b79a3ae6ddc4c2481d1a11
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: df70bee9dc9a3f5147f2fceaa235c631277d8a5b7e19283a82314409cc138d1b
signed: "no"
smoke_command: make smoke
smoke_sha: 4ce16a25fe0c6c0da022da14eb67e9e3a28f10a3
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 4ce16a25fe0c6c0da022da14eb67e9e3a28f10a3, exit 0. The full output is gate.log, sha256 df70bee9dc9a3f5147f2fceaa235c631277d8a5b7e19283a82314409cc138d1b. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/brief	7.766s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	19.219s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.008s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.138s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.672s
ok  	github.com/GermanDZ/software-factory/internal/items	0.287s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.098s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	214.740s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.035s
ok  	github.com/GermanDZ/software-factory/internal/state	60.376s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.802s
ok  	github.com/GermanDZ/software-factory/internal/tools	4.731s
ok  	github.com/GermanDZ/software-factory/steps	0.221s
ok  	github.com/GermanDZ/software-factory/tools/bench	17.224s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	34.131s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	5.443s
ok  	github.com/GermanDZ/software-factory/tools/process	87.688s
ok  	github.com/GermanDZ/software-factory/tools/replay	27.667s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	3.381s
ok  	github.com/GermanDZ/software-factory/tools/stage	10.605s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.303s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	146.000s
ok  	github.com/GermanDZ/software-factory/internal/state	62.789s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 4ce16a25fe0c6c0da022da14eb67e9e3a28f10a3: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
