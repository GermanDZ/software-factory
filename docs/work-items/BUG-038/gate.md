---
tool: gate
command: make check
sha: d05d52782f5528ab6969b7c7984ce360b7156aec
result: pass
exit: 0
tree: f1409fe24cf1e93749de0f174e423746c749cc33
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: c79ef30d7428227d1ff0d7c399b0497275b8cf7a7727ea198134b32e50dd5839
signed: "no"
smoke_command: make smoke
smoke_sha: d05d52782f5528ab6969b7c7984ce360b7156aec
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at d05d52782f5528ab6969b7c7984ce360b7156aec, exit 0. The full output is gate.log, sha256 c79ef30d7428227d1ff0d7c399b0497275b8cf7a7727ea198134b32e50dd5839. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	50.793s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	58.120s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	32.022s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	44.931s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.237s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.263s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.325s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	19.320s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.453s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.717s
ok  	github.com/GermanDZ/software-factory/internal/items	0.709s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.227s
ok  	github.com/GermanDZ/software-factory/internal/product	0.453s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	209.330s
ok  	github.com/GermanDZ/software-factory/internal/state	73.214s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.228s
ok  	github.com/GermanDZ/software-factory/internal/tools	5.321s
ok  	github.com/GermanDZ/software-factory/steps	0.464s
ok  	github.com/GermanDZ/software-factory/tools/bench	21.699s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	99.158s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	105.661s
ok  	github.com/GermanDZ/software-factory/tools/smoke	5.370s
ok  	github.com/GermanDZ/software-factory/tools/stage	18.378s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	13.190s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at d05d52782f5528ab6969b7c7984ce360b7156aec: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
