# T-063 ship notes

## Not checked

- Nit: the criteria's tests live in `docs/work-items/T-063/bin/gotcha_test.go`, a Go package inside the item's directory, because AC-3 allows no file outside `docs/gotchas.md` and `docs/work-items/T-063`. A package anywhere else needs a new test file in an existing package, and a package in the item's directory itself would need a line in `docs/architecture/development-view.md` (`TestDevelopmentViewNamesEveryPackage`). The architecture test skips `bin` directories, and `go test ./...` still runs this one in `make check`. Moving the tests into `tools/process` is a later item's call; no decision is recorded, since `docs/decisions/` is outside AC-3's list too.
- Nit: the AC-3 test skips when the checkout has no `origin/main`, and on any branch with no T-063 commit that `origin/main` lacks. After the merge it checks nothing, by design, so a later branch's diff never fails it. It cannot check AC-3's "`make check` passes"; the gate does that.
