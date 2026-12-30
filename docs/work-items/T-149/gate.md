---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 8bb1b381f85a899134eff7184bf9b62ed484a088
result: pass
exit: 0
tree: 2e7f0014a9f365c942b68b360e6789e6ddfa5cc2
host: Linux 7.0.14-35-pve x86_64
log: gate.log
log_sha256: 86362d0c4d88af9d6504bc0d058fa742a1d53d6159e3dd34b1f4b895625edf24
signed: "no"
smoke_command: make smoke
smoke_sha: 8bb1b381f85a899134eff7184bf9b62ed484a088
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 8bb1b381f85a899134eff7184bf9b62ed484a088, exit 0. The full output is gate.log, sha256 86362d0c4d88af9d6504bc0d058fa742a1d53d6159e3dd34b1f4b895625edf24. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.808s
ok  	github.com/GermanDZ/software-factory/internal/items	0.140s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.004s
ok  	github.com/GermanDZ/software-factory/internal/product	0.030s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	123.574s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.008s
ok  	github.com/GermanDZ/software-factory/internal/state	37.504s
ok  	github.com/GermanDZ/software-factory/internal/testbin	3.387s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.353s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.647s
ok  	github.com/GermanDZ/software-factory/steps	0.917s
ok  	github.com/GermanDZ/software-factory/tools/bench	103.933s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.661s
ok  	github.com/GermanDZ/software-factory/tools/gate	1.120s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	27.614s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.033s
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.637s
ok  	github.com/GermanDZ/software-factory/tools/process	356.174s
ok  	github.com/GermanDZ/software-factory/tools/replay	201.937s
ok  	github.com/GermanDZ/software-factory/tools/replay/realcases	204.981s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	3.139s
ok  	github.com/GermanDZ/software-factory/tools/stage	7.956s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	9.548s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	102.429s
ok  	github.com/GermanDZ/software-factory/internal/state	63.380s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 8bb1b381f85a899134eff7184bf9b62ed484a088: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
