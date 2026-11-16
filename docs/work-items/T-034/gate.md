---
tool: gate
command: make check
sha: 0d2c841d34e712df8eb39d21f1abdbc386b906f3
result: pass
exit: 0
tree: 8e6b0ea7b8ffe37e5f6fb1635879883a0be7e088
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 268ee908a8c3b97497a477a0eb2091be02e3fb24e3796c36bc237b9791a30d17
signed: "no"
smoke_command: make smoke
smoke_sha: 0d2c841d34e712df8eb39d21f1abdbc386b906f3
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 0d2c841d34e712df8eb39d21f1abdbc386b906f3, exit 0. The full output is gate.log, sha256 268ee908a8c3b97497a477a0eb2091be02e3fb24e3796c36bc237b9791a30d17. The last 15 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	238.198s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.345s
ok  	github.com/GermanDZ/software-factory/internal/brief	10.123s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	22.163s
ok  	github.com/GermanDZ/software-factory/internal/items	0.879s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.277s
ok  	github.com/GermanDZ/software-factory/internal/runner	83.499s
ok  	github.com/GermanDZ/software-factory/internal/state	62.278s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.460s
ok  	github.com/GermanDZ/software-factory/steps	0.339s
ok  	github.com/GermanDZ/software-factory/tools/bench	17.135s
ok  	github.com/GermanDZ/software-factory/tools/process	4.078s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 0d2c841d34e712df8eb39d21f1abdbc386b906f3: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
