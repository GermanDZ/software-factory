---
tool: gate
command: make check
sha: 46ae714ed1d3a57f6c2bae30de24d6796edbbf16
result: pass
exit: 0
tree: cecc1691cbc5603813c0ce15db355ccae837267b
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: ffe5827cd36a075aa9e9116f10399ccd2487a764b408ce06dd2ada4939628049
signed: "no"
smoke_command: make smoke
smoke_sha: 46ae714ed1d3a57f6c2bae30de24d6796edbbf16
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 46ae714ed1d3a57f6c2bae30de24d6796edbbf16, exit 0. The full output is gate.log, sha256 ffe5827cd36a075aa9e9116f10399ccd2487a764b408ce06dd2ada4939628049. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory	16.318s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	73.924s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	94.511s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	78.201s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	86.618s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	87.682s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	78.419s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.149s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.233s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.382s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	94.903s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.335s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.967s
ok  	github.com/GermanDZ/software-factory/internal/items	2.986s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.148s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	139.162s
ok  	github.com/GermanDZ/software-factory/internal/state	44.410s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.876s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.057s
ok  	github.com/GermanDZ/software-factory/steps	1.181s
ok  	github.com/GermanDZ/software-factory/tools/bench	57.807s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	41.417s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	57.048s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 46ae714ed1d3a57f6c2bae30de24d6796edbbf16: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
