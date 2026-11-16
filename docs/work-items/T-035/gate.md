---
tool: gate
command: make check
sha: b5a053c7790826abb9c7ba421050add1a9c6288e
result: fail
exit: 2
tree: ff7adcf5d7750e08d7ae9a664b6de46ffaebf6f7
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 657fe0273562a40c91ff0072717d2b4c56af32655c7c13d6c40786218ffcc111
signed: "no"
smoke_command: make smoke
smoke_sha: b5a053c7790826abb9c7ba421050add1a9c6288e
smoke_result: fail
smoke_exit: 2
smoke_log: smoke.log
smoke_log_sha256: 51ba80ae3e191809bf9b0057344a82261548b7291f51c769923fdf5f9002d92a
---

# Gate: fail

`make check` at b5a053c7790826abb9c7ba421050add1a9c6288e, exit 2. The full output is gate.log, sha256 657fe0273562a40c91ff0072717d2b4c56af32655c7c13d6c40786218ffcc111. The last 7 lines of it:

```
go vet ./...
# github.com/GermanDZ/software-factory/internal/brief
internal/brief/brief.go:217:174: undefined: fence
# github.com/GermanDZ/software-factory/internal/brief
# [github.com/GermanDZ/software-factory/internal/brief]
vet: internal/brief/brief.go:217:174: undefined: fence
make: *** [lint] Error 1
```

## Smoke

`make smoke` at b5a053c7790826abb9c7ba421050add1a9c6288e: fail (exit 2). The full output is smoke.log, sha256 51ba80ae3e191809bf9b0057344a82261548b7291f51c769923fdf5f9002d92a. The last 3 lines of it:

```
# github.com/GermanDZ/software-factory/internal/brief
internal/brief/brief.go:217:174: undefined: fence
make: *** [smoke] Error 1
```
