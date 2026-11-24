---
tool: gate
command: make check
sha: 0edd090b8af080b539c6d0a7ef3878bcd9c38e57
result: pass
exit: 0
tree: 537965009efc27478aa02d37287553cb5a4ea8f8
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 812af2d0f3029d72f2007e2b7b45df986d9c47b914038537ac5918b6ee118770
signed: "no"
smoke_command: make smoke
smoke_sha: 0edd090b8af080b539c6d0a7ef3878bcd9c38e57
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 0edd090b8af080b539c6d0a7ef3878bcd9c38e57, exit 0. The full output is gate.log, sha256 812af2d0f3029d72f2007e2b7b45df986d9c47b914038537ac5918b6ee118770. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	119.930s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	123.647s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	106.160s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	111.500s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.234s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.218s
ok  	github.com/GermanDZ/software-factory/internal/brief	16.361s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	109.894s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	4.506s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	4.642s
ok  	github.com/GermanDZ/software-factory/internal/items	3.847s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.341s
ok  	github.com/GermanDZ/software-factory/internal/product	1.289s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	201.206s
ok  	github.com/GermanDZ/software-factory/internal/state	53.649s
ok  	github.com/GermanDZ/software-factory/internal/testgit	2.108s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.322s
ok  	github.com/GermanDZ/software-factory/steps	1.343s
ok  	github.com/GermanDZ/software-factory/tools/bench	55.526s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	106.768s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	59.084s
ok  	github.com/GermanDZ/software-factory/tools/smoke	8.754s
ok  	github.com/GermanDZ/software-factory/tools/stage	18.468s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 0edd090b8af080b539c6d0a7ef3878bcd9c38e57: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
