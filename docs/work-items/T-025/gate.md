---
tool: gate
command: make check
sha: 5699bca91d39623e97f2b0bde826e6c4b6468916
result: pass
exit: 0
tree: cace9d9ae2aca7d2c4cb564d3492e8041bd4786c
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: d9079231c7e7d636e5ebdd54838f8b6ff29b496d85ff744ebca2429876a9369d
signed: "no"
smoke_command: make smoke
smoke_sha: 5699bca91d39623e97f2b0bde826e6c4b6468916
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 5699bca91d39623e97f2b0bde826e6c4b6468916, exit 0. The full output is gate.log, sha256 d9079231c7e7d636e5ebdd54838f8b6ff29b496d85ff744ebca2429876a9369d. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	200.144s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.329s
ok  	github.com/GermanDZ/software-factory/internal/brief	10.665s
ok  	github.com/GermanDZ/software-factory/internal/items	1.052s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.329s
ok  	github.com/GermanDZ/software-factory/internal/runner	43.352s
ok  	github.com/GermanDZ/software-factory/internal/state	54.689s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.600s
ok  	github.com/GermanDZ/software-factory/steps	0.137s
ok  	github.com/GermanDZ/software-factory/tools/bench	17.382s
ok  	github.com/GermanDZ/software-factory/tools/process	3.157s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 5699bca91d39623e97f2b0bde826e6c4b6468916: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
