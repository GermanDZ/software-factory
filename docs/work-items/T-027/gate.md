---
tool: gate
command: make check
sha: b04f03601d648099b2953ca22997ce9d654a660d
result: pass
exit: 0
tree: 52bf0068a40e5836fd1f2511f136d9e0f0f60d36
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 20da4036a23394c8fcaef745b5547d26f6372430ad604c0f6a72abb9b2c9e767
signed: "no"
smoke_command: make smoke
smoke_sha: b04f03601d648099b2953ca22997ce9d654a660d
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at b04f03601d648099b2953ca22997ce9d654a660d, exit 0. The full output is gate.log, sha256 20da4036a23394c8fcaef745b5547d26f6372430ad604c0f6a72abb9b2c9e767. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	179.677s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.344s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.764s
ok  	github.com/GermanDZ/software-factory/internal/items	0.945s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.336s
ok  	github.com/GermanDZ/software-factory/internal/runner	38.819s
ok  	github.com/GermanDZ/software-factory/internal/state	48.882s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.542s
ok  	github.com/GermanDZ/software-factory/steps	0.251s
ok  	github.com/GermanDZ/software-factory/tools/bench	15.830s
ok  	github.com/GermanDZ/software-factory/tools/process	2.879s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at b04f03601d648099b2953ca22997ce9d654a660d: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
