---
tool: gate
command: make check
sha: 71ec2ac4fbcfba1a777fdbb812647452126110d6
result: fail
exit: 2
tree: 2c27d64e7489109165bed4dcb260f3a41275c46c
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 1a392db504d80d62b2ccf8902c33d9e8813dff33c00ead5640b3803eb25472d7
signed: "no"
smoke_command: make smoke
smoke_sha: 71ec2ac4fbcfba1a777fdbb812647452126110d6
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: fail

`make check` at 71ec2ac4fbcfba1a777fdbb812647452126110d6, exit 2. The full output is gate.log, sha256 1a392db504d80d62b2ccf8902c33d9e8813dff33c00ead5640b3803eb25472d7. The last 30 lines of it:

```
io.Copy(...)
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/io/io.go:388
os.genericWriteTo(0x1add37770698?, {0x100a0f800?, 0x1add37932450?})
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/os/file.go:295 +0x44
os.(*File).WriteTo(0x1add37770698?, {0x100a0f800?, 0x1add37932450?})
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/os/file.go:273 +0x5c
io.copyBuffer({0x100a0f800, 0x1add37932450}, {0x100a0f760, 0x1add37d86030}, {0x0, 0x0, 0x0})
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/io/io.go:411 +0x98
io.Copy(...)
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/io/io.go:388
os/exec.(*Cmd).writerDescriptor.func1()
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/os/exec/exec.go:602 +0x40
os/exec.(*Cmd).Start.func2(0x1add37798248?)
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/os/exec/exec.go:757 +0x30
created by os/exec.(*Cmd).Start in goroutine 6275
	/opt/homebrew/Cellar/go/1.26.7/libexec/src/os/exec/exec.go:756 +0x6c8
FAIL	github.com/GermanDZ/software-factory/internal/state	601.027s
ok  	github.com/GermanDZ/software-factory/internal/testgit	15.099s
ok  	github.com/GermanDZ/software-factory/internal/tools	34.986s
ok  	github.com/GermanDZ/software-factory/steps	4.610s
ok  	github.com/GermanDZ/software-factory/tools/bench	198.185s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	475.750s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	471.316s
ok  	github.com/GermanDZ/software-factory/tools/smoke	51.415s
ok  	github.com/GermanDZ/software-factory/tools/stage	110.583s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	34.964s
FAIL
make: *** [test] Error 1
```

## Smoke

`make smoke` at 71ec2ac4fbcfba1a777fdbb812647452126110d6: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
