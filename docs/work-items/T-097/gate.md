---
tool: gate
command: make check
sha: 62d376db4b52efe40624ede884841f498eacbf5f
result: fail
exit: 2
tree: af50cf6dfa1aeb41a97faab758dd9b92defa9524
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 5ae89b266d3eedcc2a1c0dc5dd8c386e6fdded1db2ebab1eeb1a94c9c64a0b2f
signed: "no"
smoke_command: make smoke
smoke_sha: 62d376db4b52efe40624ede884841f498eacbf5f
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: fail

`make check` at 62d376db4b52efe40624ede884841f498eacbf5f, exit 2. The full output is gate.log, sha256 5ae89b266d3eedcc2a1c0dc5dd8c386e6fdded1db2ebab1eeb1a94c9c64a0b2f. The last 30 lines of it:

```
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/testing/testing.go:2042 +0xf0
created by testing.(*T).Run in goroutine 3360
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/testing/testing.go:2101 +0x3a8

goroutine 18518 [chan receive]:
testing.(*testState).waitParallel(0xd7d3dec0d20)
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/testing/testing.go:2220 +0x158
testing.(*T).Parallel(0xd7d3e5acd88)
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/testing/testing.go:1804 +0x1a0
github.com/GermanDZ/software-factory/internal/runner.TestFileReadsANewItem.func4.1(0xd7d3e5acd88)
	/Users/germandz/personal-code/software-factory-worktrees/T-097/internal/runner/file_test.go:117 +0x40
testing.tRunner(0xd7d3e5acd88, 0xd7d3dcd9320)
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/testing/testing.go:2036 +0xc4
created by testing.(*T).Run in goroutine 3834
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/testing/testing.go:2101 +0x3a8
FAIL	github.com/GermanDZ/software-factory/internal/runner	600.207s
ok  	github.com/GermanDZ/software-factory/internal/state	363.537s
ok  	github.com/GermanDZ/software-factory/internal/testgit	15.237s
ok  	github.com/GermanDZ/software-factory/internal/tools	28.777s
ok  	github.com/GermanDZ/software-factory/steps	4.462s
ok  	github.com/GermanDZ/software-factory/tools/bench	191.726s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	227.362s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	231.744s
ok  	github.com/GermanDZ/software-factory/tools/smoke	52.981s
ok  	github.com/GermanDZ/software-factory/tools/stage	98.743s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	35.345s
FAIL
make: *** [test] Error 1
```

## Smoke

`make smoke` at 62d376db4b52efe40624ede884841f498eacbf5f: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
