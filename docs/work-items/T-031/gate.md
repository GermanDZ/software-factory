---
tool: gate
command: make check
sha: 5cc0a45fb1dc652bf62638b5c5c608c71dbd6be9
result: pass
exit: 0
tree: aea3be02e2b8172c8d2e9c9492a25befcc9b4af7
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: a47b0d8dc112fcbd5e02b146d5f77ee7b84279f030eb86ae7ec541e10848613f
signed: "no"
smoke_command: make smoke
smoke_sha: 5cc0a45fb1dc652bf62638b5c5c608c71dbd6be9
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 5cc0a45fb1dc652bf62638b5c5c608c71dbd6be9, exit 0. The full output is gate.log, sha256 a47b0d8dc112fcbd5e02b146d5f77ee7b84279f030eb86ae7ec541e10848613f. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	237.891s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.390s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.095s
ok  	github.com/GermanDZ/software-factory/internal/items	0.968s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.430s
ok  	github.com/GermanDZ/software-factory/internal/runner	59.718s
ok  	github.com/GermanDZ/software-factory/internal/state	59.239s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.581s
ok  	github.com/GermanDZ/software-factory/steps	0.254s
ok  	github.com/GermanDZ/software-factory/tools/bench	14.650s
ok  	github.com/GermanDZ/software-factory/tools/process	3.424s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 5cc0a45fb1dc652bf62638b5c5c608c71dbd6be9: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
