---
tool: gate
command: make check
sha: 979a588801894848a2c0608792bf6c18697f692b
result: pass
exit: 0
tree: 764e872bc2da28e535c424b11714610183fc16c8
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 97d8ce9b68a5ed96648429632129eb37c54265f1f025bc2f3008c65350b59007
signed: "no"
smoke_command: make smoke
smoke_sha: 979a588801894848a2c0608792bf6c18697f692b
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 979a588801894848a2c0608792bf6c18697f692b, exit 0. The full output is gate.log, sha256 97d8ce9b68a5ed96648429632129eb37c54265f1f025bc2f3008c65350b59007. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	205.399s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.230s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.491s
ok  	github.com/GermanDZ/software-factory/internal/items	0.847s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.218s
ok  	github.com/GermanDZ/software-factory/internal/runner	57.811s
ok  	github.com/GermanDZ/software-factory/internal/state	51.447s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.638s
ok  	github.com/GermanDZ/software-factory/steps	0.196s
ok  	github.com/GermanDZ/software-factory/tools/bench	14.729s
ok  	github.com/GermanDZ/software-factory/tools/process	2.621s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 979a588801894848a2c0608792bf6c18697f692b: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
