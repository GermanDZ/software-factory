---
tool: gate
command: make check
sha: 0eea25667d47bfdf1da60931f9c3bede9411763a
result: fail
exit: 2
tree: ae9d9346c8f220ce5b3f10f30af23d9c6d0fd86d
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: a9fd8e97158f2506ca51c91aad40c439c757330472b8ae1fe63ff844c5393108
signed: "no"
smoke_command: make smoke
smoke_sha: 0eea25667d47bfdf1da60931f9c3bede9411763a
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: fail

`make check` at 0eea25667d47bfdf1da60931f9c3bede9411763a, exit 2. The full output is gate.log, sha256 a9fd8e97158f2506ca51c91aad40c439c757330472b8ae1fe63ff844c5393108. The last 30 lines of it:

```
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/os/exec/exec.go:632 +0x38
os/exec.(*Cmd).CombinedOutput(0x1e9833a9cb60)
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/os/exec/exec.go:1047 +0x7c
github.com/GermanDZ/software-factory/cmd/factory.toolsGit(0x1e9833adcd88, {0x1e9833bdc480, 0x7d}, {0x1e9833e595c0, 0x6, 0x6})
	/Users/germandz/personal-code/software-factory-worktrees/T-010/cmd/factory/tools_test.go:25 +0x8c
github.com/GermanDZ/software-factory/cmd/factory.claimRepo(0x1e9833adcd88, {0x1e98339b8400, 0x38}, 0x1e9833e91b48)
	/Users/germandz/personal-code/software-factory-worktrees/T-010/cmd/factory/claim_test.go:28 +0x174
github.com/GermanDZ/software-factory/cmd/factory.shipPRRepoGate(0x1e9833adcd88, {0x102612641, 0x4}, {0x1026160c2, 0xc})
	/Users/germandz/personal-code/software-factory-worktrees/T-010/cmd/factory/ship_test.go:829 +0x1f8
github.com/GermanDZ/software-factory/cmd/factory.shipPRRepo(0x1e9833adcd88, {0x1026160c2, 0xc})
	/Users/germandz/personal-code/software-factory-worktrees/T-010/cmd/factory/ship_test.go:822 +0x48
github.com/GermanDZ/software-factory/cmd/factory.TestPR.func14(0x1e9833adcd88)
	/Users/germandz/personal-code/software-factory-worktrees/T-010/cmd/factory/ship_test.go:1434 +0x34
testing.tRunner(0x1e9833adcd88, 0x102923378)
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/testing/testing.go:2036 +0xc4
created by testing.(*T).Run in goroutine 2414
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/testing/testing.go:2101 +0x3a8
FAIL	github.com/GermanDZ/software-factory/cmd/factory	602.064s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.307s
ok  	github.com/GermanDZ/software-factory/internal/brief	36.630s
ok  	github.com/GermanDZ/software-factory/internal/items	3.078s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.278s
ok  	github.com/GermanDZ/software-factory/internal/runner	76.223s
ok  	github.com/GermanDZ/software-factory/internal/state	97.277s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.450s
ok  	github.com/GermanDZ/software-factory/steps	0.374s
ok  	github.com/GermanDZ/software-factory/tools/bench	61.965s
ok  	github.com/GermanDZ/software-factory/tools/process	10.573s
FAIL
make: *** [test] Error 1
```

## Smoke

`make smoke` at 0eea25667d47bfdf1da60931f9c3bede9411763a: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
