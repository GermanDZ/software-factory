---
tool: gate
command: make check
sha: cdddf1048957dbdf0634f8f3f12a5c6b1043bc07
result: pass
exit: 0
tree: 2623fa05d7dc329a8a345293f48032645c18d300
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 37603d2424abf0e1e5b5ff9179218dbfcb13bda56382370bdc42e5b5bc53f8f6
signed: "no"
smoke_command: make smoke
smoke_sha: cdddf1048957dbdf0634f8f3f12a5c6b1043bc07
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at cdddf1048957dbdf0634f8f3f12a5c6b1043bc07, exit 0. The full output is gate.log, sha256 37603d2424abf0e1e5b5ff9179218dbfcb13bda56382370bdc42e5b5bc53f8f6. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	214.785s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.246s
ok  	github.com/GermanDZ/software-factory/internal/brief	10.789s
ok  	github.com/GermanDZ/software-factory/internal/items	0.860s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.225s
ok  	github.com/GermanDZ/software-factory/internal/runner	53.499s
ok  	github.com/GermanDZ/software-factory/internal/state	59.372s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.590s
ok  	github.com/GermanDZ/software-factory/steps	0.258s
ok  	github.com/GermanDZ/software-factory/tools/bench	17.527s
ok  	github.com/GermanDZ/software-factory/tools/process	3.540s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at cdddf1048957dbdf0634f8f3f12a5c6b1043bc07: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
