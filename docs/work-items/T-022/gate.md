---
tool: gate
command: make check
sha: 3f11ca52d7d8d587803b2de4b5cb91854f041e26
result: pass
exit: 0
tree: 5547708614b93c9721f4767049889915925d20b5
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: f9333a636b4eb318347202c171f5384227f57e95efe6eee28e2d0f0320373489
signed: "no"
---

# Gate: pass

`make check` at 3f11ca52d7d8d587803b2de4b5cb91854f041e26, exit 0. The full output is gate.log, sha256 f9333a636b4eb318347202c171f5384227f57e95efe6eee28e2d0f0320373489. The last 12 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	170.034s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.233s
ok  	github.com/GermanDZ/software-factory/internal/brief	10.483s
ok  	github.com/GermanDZ/software-factory/internal/items	1.308s
ok  	github.com/GermanDZ/software-factory/internal/runner	6.585s
ok  	github.com/GermanDZ/software-factory/internal/state	29.022s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.664s
ok  	github.com/GermanDZ/software-factory/steps	0.270s
ok  	github.com/GermanDZ/software-factory/tools/process	4.292s
go build -o bin/factory ./cmd/factory
```
