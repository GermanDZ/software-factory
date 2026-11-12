---
tool: gate
command: make check
sha: a538fbd2faec737404f1df6e115613a7e7522b4b
result: pass
exit: 0
tree: 030a2876bebdde90646613e9768227564cf918fb
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: c596c065c1b41886d9b2c2c551fb15291bac8864b7000f7ad80cdd8dc365a4a0
signed: "no"
smoke_command: make smoke
smoke_sha: a538fbd2faec737404f1df6e115613a7e7522b4b
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at a538fbd2faec737404f1df6e115613a7e7522b4b, exit 0. The full output is gate.log, sha256 c596c065c1b41886d9b2c2c551fb15291bac8864b7000f7ad80cdd8dc365a4a0. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	167.569s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.296s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.251s
ok  	github.com/GermanDZ/software-factory/internal/items	0.976s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.290s
ok  	github.com/GermanDZ/software-factory/internal/runner	36.850s
ok  	github.com/GermanDZ/software-factory/internal/state	48.596s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.515s
ok  	github.com/GermanDZ/software-factory/steps	0.225s
ok  	github.com/GermanDZ/software-factory/tools/bench	14.903s
ok  	github.com/GermanDZ/software-factory/tools/process	2.821s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at a538fbd2faec737404f1df6e115613a7e7522b4b: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
