---
tool: gate
command: make check
sha: 635b7bfa4ecbecc8cdaac05d17e8532cfc3d03af
result: pass
exit: 0
tree: e6531d2cbd8d50682e00bc2c2644f6d6913e35c6
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: ba3dd34f941dd9c6c4edd000deb01a3380710cdda87c74a8fec167e5d56d4e6c
signed: "no"
smoke_command: make smoke
smoke_sha: 635b7bfa4ecbecc8cdaac05d17e8532cfc3d03af
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 635b7bfa4ecbecc8cdaac05d17e8532cfc3d03af, exit 0. The full output is gate.log, sha256 ba3dd34f941dd9c6c4edd000deb01a3380710cdda87c74a8fec167e5d56d4e6c. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	164.503s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.257s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.056s
ok  	github.com/GermanDZ/software-factory/internal/items	0.833s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.251s
ok  	github.com/GermanDZ/software-factory/internal/runner	36.439s
ok  	github.com/GermanDZ/software-factory/internal/state	45.777s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.496s
ok  	github.com/GermanDZ/software-factory/steps	0.244s
ok  	github.com/GermanDZ/software-factory/tools/bench	15.064s
ok  	github.com/GermanDZ/software-factory/tools/process	2.878s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 635b7bfa4ecbecc8cdaac05d17e8532cfc3d03af: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
