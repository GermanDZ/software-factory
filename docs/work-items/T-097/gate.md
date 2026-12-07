---
tool: gate
command: make check
sha: 0b08228d208796d0f14bbb4b03f6cb51e59f445a
result: fail
exit: 2
tree: d6bc1d81cd89e209cc722768f0155cc09293ccf3
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 108494e76247c2dd5d13c8e53985e003a7740c53894ef70fea841611806eee7f
signed: "no"
smoke_command: make smoke
smoke_sha: 0b08228d208796d0f14bbb4b03f6cb51e59f445a
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: fail

`make check` at 0b08228d208796d0f14bbb4b03f6cb51e59f445a, exit 2. The full output is gate.log, sha256 108494e76247c2dd5d13c8e53985e003a7740c53894ef70fea841611806eee7f. The last 30 lines of it:

```
goroutine 7575 [chan receive]:
testing.tRunner.func1()
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/testing/testing.go:1993 +0x3c8
testing.tRunner(0x4faf57e3c6c8, 0x1029fa680)
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/testing/testing.go:2042 +0x100
created by testing.(*T).Run in goroutine 732
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/testing/testing.go:2101 +0x3a8

goroutine 7574 [chan receive]:
testing.tRunner.func1()
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/testing/testing.go:1993 +0x3c8
testing.tRunner(0x4faf57e3c488, 0x1029fa678)
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/testing/testing.go:2042 +0x100
created by testing.(*T).Run in goroutine 732
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/testing/testing.go:2101 +0x3a8
FAIL	github.com/GermanDZ/software-factory/internal/runner	600.350s
ok  	github.com/GermanDZ/software-factory/internal/state	414.120s
ok  	github.com/GermanDZ/software-factory/internal/testgit	14.968s
ok  	github.com/GermanDZ/software-factory/internal/tools	28.990s
ok  	github.com/GermanDZ/software-factory/steps	2.424s
ok  	github.com/GermanDZ/software-factory/tools/bench	180.229s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	216.616s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	207.524s
ok  	github.com/GermanDZ/software-factory/tools/smoke	29.408s
ok  	github.com/GermanDZ/software-factory/tools/stage	78.649s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	19.348s
FAIL
make: *** [test] Error 1
```

## Smoke

`make smoke` at 0b08228d208796d0f14bbb4b03f6cb51e59f445a: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
