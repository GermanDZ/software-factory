---
tool: gate
command: make check
sha: d74e0dd8fd8b4f3e2c260b49c129e59514c86cc1
result: pass
exit: 0
tree: 7a7f94099455a59c38f7bbd4fe285e5363ae5bda
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 2cf37b35af3cd31e3415df24334e18bc1d241ed527bce62f2a7d575c92d034b0
signed: "no"
smoke_command: make smoke
smoke_sha: d74e0dd8fd8b4f3e2c260b49c129e59514c86cc1
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at d74e0dd8fd8b4f3e2c260b49c129e59514c86cc1, exit 0. The full output is gate.log, sha256 2cf37b35af3cd31e3415df24334e18bc1d241ed527bce62f2a7d575c92d034b0. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory	58.931s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	249.464s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	275.728s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	266.286s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	252.757s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	270.684s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	254.922s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.246s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.152s
ok  	github.com/GermanDZ/software-factory/internal/brief	25.624s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	255.551s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	7.975s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	19.236s
ok  	github.com/GermanDZ/software-factory/internal/items	9.967s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.239s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	250.306s
ok  	github.com/GermanDZ/software-factory/internal/state	56.634s
ok  	github.com/GermanDZ/software-factory/internal/testgit	3.800s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.439s
ok  	github.com/GermanDZ/software-factory/steps	1.307s
ok  	github.com/GermanDZ/software-factory/tools/bench	58.700s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	43.069s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	57.194s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at d74e0dd8fd8b4f3e2c260b49c129e59514c86cc1: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
