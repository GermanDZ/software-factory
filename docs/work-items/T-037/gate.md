---
tool: gate
command: make check
sha: 9c0d71515c52f55a07b9975c26bc77bfbdc616b7
result: pass
exit: 0
tree: 8011e3efbfa6d48711ff1fd07834608f3ed9759b
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 77bbbab699ab6717b260cefb4e545af21a54dd5c1283776db4e66836ef12e29f
signed: "no"
smoke_command: make smoke
smoke_sha: 9c0d71515c52f55a07b9975c26bc77bfbdc616b7
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 9c0d71515c52f55a07b9975c26bc77bfbdc616b7, exit 0. The full output is gate.log, sha256 77bbbab699ab6717b260cefb4e545af21a54dd5c1283776db4e66836ef12e29f. The last 15 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	299.820s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.312s
ok  	github.com/GermanDZ/software-factory/internal/brief	20.113s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	35.589s
ok  	github.com/GermanDZ/software-factory/internal/items	0.973s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.258s
ok  	github.com/GermanDZ/software-factory/internal/runner	104.831s
ok  	github.com/GermanDZ/software-factory/internal/state	98.118s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.511s
ok  	github.com/GermanDZ/software-factory/steps	0.248s
ok  	github.com/GermanDZ/software-factory/tools/bench	24.323s
ok  	github.com/GermanDZ/software-factory/tools/process	18.094s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 9c0d71515c52f55a07b9975c26bc77bfbdc616b7: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
