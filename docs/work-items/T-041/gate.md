---
tool: gate
command: make check
sha: aca967bc71ca6f94e9f1f62f35d0a1f72f388e1c
result: pass
exit: 0
tree: 714608c8318b8ef35c8286d2df0d97c1b4ff0b00
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 49bfe1275b790d32030e53dab17dfb0db9253aabaa9e5d9552fd90cb18caecb0
signed: "no"
smoke_command: make smoke
smoke_sha: aca967bc71ca6f94e9f1f62f35d0a1f72f388e1c
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at aca967bc71ca6f94e9f1f62f35d0a1f72f388e1c, exit 0. The full output is gate.log, sha256 49bfe1275b790d32030e53dab17dfb0db9253aabaa9e5d9552fd90cb18caecb0. The last 15 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	328.186s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.371s
ok  	github.com/GermanDZ/software-factory/internal/brief	20.600s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	38.486s
ok  	github.com/GermanDZ/software-factory/internal/items	0.969s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.315s
ok  	github.com/GermanDZ/software-factory/internal/runner	207.233s
ok  	github.com/GermanDZ/software-factory/internal/state	101.499s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.465s
ok  	github.com/GermanDZ/software-factory/steps	0.311s
ok  	github.com/GermanDZ/software-factory/tools/bench	39.708s
ok  	github.com/GermanDZ/software-factory/tools/process	27.386s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at aca967bc71ca6f94e9f1f62f35d0a1f72f388e1c: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
