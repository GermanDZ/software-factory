---
tool: gate
command: make check
sha: 6b21af955a2b52480dc0e0347c9ba1db7c3c0600
result: pass
exit: 0
tree: e47b6b88ea98f073bce4bbdea1a0cae5624dfb3e
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 1a44573a04242a4dac4e4d3f688634d7445090ccc1279f17bc319d3dcdb4881d
signed: "no"
smoke_command: make smoke
smoke_sha: 6b21af955a2b52480dc0e0347c9ba1db7c3c0600
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 6b21af955a2b52480dc0e0347c9ba1db7c3c0600, exit 0. The full output is gate.log, sha256 1a44573a04242a4dac4e4d3f688634d7445090ccc1279f17bc319d3dcdb4881d. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	179.314s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.311s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.231s
ok  	github.com/GermanDZ/software-factory/internal/items	0.927s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.297s
ok  	github.com/GermanDZ/software-factory/internal/runner	22.335s
ok  	github.com/GermanDZ/software-factory/internal/state	31.449s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.567s
ok  	github.com/GermanDZ/software-factory/steps	0.266s
ok  	github.com/GermanDZ/software-factory/tools/bench	15.279s
ok  	github.com/GermanDZ/software-factory/tools/process	2.800s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 6b21af955a2b52480dc0e0347c9ba1db7c3c0600: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
