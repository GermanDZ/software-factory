---
tool: gate
command: make check
sha: 1b09a8c4b21d5f374b0f8bc42ced2ffade3615af
result: fail
exit: 2
tree: e6b5077087b8a789a28a068e28e002e4caa7d5f7
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 7d302c5460343d64c7204d57ece168fe783e44b76ddd6ae5cec11fb37758f8e6
signed: "no"
smoke_command: make smoke
smoke_sha: 1b09a8c4b21d5f374b0f8bc42ced2ffade3615af
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`make check` at 1b09a8c4b21d5f374b0f8bc42ced2ffade3615af, exit 2. The full output is gate.log, sha256 7d302c5460343d64c7204d57ece168fe783e44b76ddd6ae5cec11fb37758f8e6. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.069s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.014s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.913s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	19.049s
--- FAIL: TestLocked (0.00s)
    --- FAIL: TestLocked/the_locked_environment_holds_no_credential,_every_plain_variable_in_order,_and_the_push_lock_last_whatever_came_in (0.00s)
        locked_test.go:76: #92: failed on input environ.lockedInput{env:[]string(nil)}
FAIL
FAIL	github.com/GermanDZ/software-factory/internal/environ	0.015s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.207s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.909s
ok  	github.com/GermanDZ/software-factory/internal/items	0.559s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.008s
ok  	github.com/GermanDZ/software-factory/internal/product	0.144s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	150.657s
ok  	github.com/GermanDZ/software-factory/internal/state	50.584s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.964s
ok  	github.com/GermanDZ/software-factory/internal/tools	3.021s
ok  	github.com/GermanDZ/software-factory/steps	0.189s
ok  	github.com/GermanDZ/software-factory/tools/bench	16.773s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	29.863s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	45.064s
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.737s
ok  	github.com/GermanDZ/software-factory/tools/stage	6.498s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.544s
FAIL
make: *** [test] Error 1
```

## Smoke

`make smoke` at 1b09a8c4b21d5f374b0f8bc42ced2ffade3615af: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
