---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: f6ce0b3f1fe7c1bc80f7cff9d58c51aec10ac21a
result: pass
exit: 0
tree: b62fbf25236f268eb8e24cb934b0d41d5789d1e8
host: Linux 7.0.14-35-pve x86_64
log: gate.log
log_sha256: c2664b9be02260b63a75324e2bf7b2f47eb6171516949fcb36ecad3e52444e88
signed: "no"
smoke_command: make smoke
smoke_sha: f6ce0b3f1fe7c1bc80f7cff9d58c51aec10ac21a
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at f6ce0b3f1fe7c1bc80f7cff9d58c51aec10ac21a, exit 0. The full output is gate.log, sha256 c2664b9be02260b63a75324e2bf7b2f47eb6171516949fcb36ecad3e52444e88. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.064s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.655s
ok  	github.com/GermanDZ/software-factory/internal/items	0.103s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.003s
ok  	github.com/GermanDZ/software-factory/internal/product	0.023s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	100.921s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.007s
ok  	github.com/GermanDZ/software-factory/internal/state	30.944s
ok  	github.com/GermanDZ/software-factory/internal/testbin	3.382s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.282s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.126s
ok  	github.com/GermanDZ/software-factory/steps	0.434s
ok  	github.com/GermanDZ/software-factory/tools/bench	84.379s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.444s
ok  	github.com/GermanDZ/software-factory/tools/gate	1.286s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	23.277s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.017s
ok  	github.com/GermanDZ/software-factory/tools/mutants	3.090s
ok  	github.com/GermanDZ/software-factory/tools/process	175.052s
ok  	github.com/GermanDZ/software-factory/tools/replay	112.347s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.362s
ok  	github.com/GermanDZ/software-factory/tools/stage	7.633s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	12.310s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	74.956s
ok  	github.com/GermanDZ/software-factory/internal/state	44.971s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at f6ce0b3f1fe7c1bc80f7cff9d58c51aec10ac21a: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
