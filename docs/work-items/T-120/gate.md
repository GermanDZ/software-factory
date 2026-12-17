---
tool: gate
command: make check
sha: c3fba2b3e5f60fb9f0672e43bdbc543d18bb089c
result: pass
exit: 0
tree: b0654187adc49d16bc8bc198f28e7d4b0db6f982
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: eadb490d10b7ed9147a76a378abdfc6176271aec494741fc2ccd1257df3424ad
signed: "no"
smoke_command: make smoke
smoke_sha: c3fba2b3e5f60fb9f0672e43bdbc543d18bb089c
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at c3fba2b3e5f60fb9f0672e43bdbc543d18bb089c, exit 0. The full output is gate.log, sha256 eadb490d10b7ed9147a76a378abdfc6176271aec494741fc2ccd1257df3424ad. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	58.988s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.038s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.014s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.295s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	24.322s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.015s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.283s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.582s
ok  	github.com/GermanDZ/software-factory/internal/items	0.497s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.010s
ok  	github.com/GermanDZ/software-factory/internal/product	0.166s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	155.230s
ok  	github.com/GermanDZ/software-factory/internal/state	59.186s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.015s
ok  	github.com/GermanDZ/software-factory/internal/tools	4.800s
ok  	github.com/GermanDZ/software-factory/steps	0.257s
ok  	github.com/GermanDZ/software-factory/tools/bench	20.203s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	30.741s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	3.579s
ok  	github.com/GermanDZ/software-factory/tools/process	50.139s
ok  	github.com/GermanDZ/software-factory/tools/smoke	3.315s
ok  	github.com/GermanDZ/software-factory/tools/stage	14.772s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.136s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	125.274s
ok  	github.com/GermanDZ/software-factory/internal/state	56.221s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at c3fba2b3e5f60fb9f0672e43bdbc543d18bb089c: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
