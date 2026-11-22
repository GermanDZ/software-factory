# T-071 ship notes

## Not checked

- Nit: tools/judgeeval/report.go: an `error` case counts in an arm's `mean_cost_usd` denominator but not in `graded_right.of` (nor in recall's or false flags' `of`); left as is, since an error's cost is real spend while it has no grade, and `errors` is reported beside both.
- Nit: tools/judgeeval/regression.go: a `points_at` name declared only in a `_test.go` file, or a `var` with no declared type, is not checked for narrowing (test files are not parsed; an untyped var's shape is its keyword alone); a name not declared at the head now skips the case as pointing at nothing, so neither passes silently as declined.
- Nit: a real `make judge-eval J=build` or with `A=` was not run: it spends money (D-129, the item's scope). The four build cases were run end to end with a stand-in `claude` that changes nothing: each reached `refuted`, ran `sf-build` and read `wrong fix`, as it should for a session that does nothing.
