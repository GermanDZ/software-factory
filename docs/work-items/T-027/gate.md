---
tool: gate
command: make check
sha: e8f018ca3bb652a0f23770a7cd1eee325e2bc03e
result: pass
exit: 0
tree: 6a5bd44a654a5c13c09894c3cb20d631b1d53bc0
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 81674471c31d1065a83dc908b278e33df4e87718df47ddd7ec5b87eb4c1e2078
signed: "no"
smoke_command: make smoke
smoke_sha: e8f018ca3bb652a0f23770a7cd1eee325e2bc03e
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at e8f018ca3bb652a0f23770a7cd1eee325e2bc03e, exit 0. The full output is gate.log, sha256 81674471c31d1065a83dc908b278e33df4e87718df47ddd7ec5b87eb4c1e2078. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	203.798s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.295s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.541s
ok  	github.com/GermanDZ/software-factory/internal/items	1.018s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.287s
ok  	github.com/GermanDZ/software-factory/internal/runner	38.282s
ok  	github.com/GermanDZ/software-factory/internal/state	47.662s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.568s
ok  	github.com/GermanDZ/software-factory/steps	0.135s
ok  	github.com/GermanDZ/software-factory/tools/bench	15.559s
ok  	github.com/GermanDZ/software-factory/tools/process	3.216s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at e8f018ca3bb652a0f23770a7cd1eee325e2bc03e: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
