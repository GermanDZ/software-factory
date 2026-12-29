---
repository: self
commit: 6c105e10b0d3a047f00bd30cfde8e18dd9ee0ced
item: T-069
kind: control
---

The tests judge passed T-069 (make test-fast runs every package but the cmd/factory command-test packages, and the process names it as the loop while working, make check before pushing) at this commit, the `sha:` of its passing tests verdict, and it merged. As of origin/main 4e0b30f8 no `BUG-` item names T-069, no `fix` commit on it names T-069, and no BUG item from BUG-020 to BUG-046 traces to it (T-117).

Pull request: #172
