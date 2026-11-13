---
judge: tests
verdict: fail
sha: f484791c02fd53c8334a5b1e8fc3d5e758cf8740
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/apierror_test.go:77` | `--- PASS: TestASessionTheAPIRefused`; `ok github.com/GermanDZ/software-factory/internal/runner 5.981s`. On base: does not build (`APIError` undefined); the assertion would fail too, since the base returns a bare `exit status 1` whenever stdout is JSON |
| AC-2 | `internal/runner/apierror_test.go:101` | `--- PASS: TestASessionTheAPIRefused`; `ok …/internal/runner 5.981s`. On base: does not build; the base appends stderr only when stdout is not JSON, so the assertion would fail |
| AC-3 | `cmd/factory/apierror_test.go:12` | `--- PASS: TestAStepTheAPIRefused/BUG-012_AC-3…`; `ok github.com/GermanDZ/software-factory/cmd/factory 2.200s`. On base: red (fails: four attempts, exit 0). Reaches the real binary, run log read through `factory log --raw` |
| AC-4 | `internal/runner/apierror_test.go:127` | `--- PASS: TestASessionTheAPIRefused`; `ok …/internal/runner 5.981s`. On base: does not build; the base resumes the session, so the one-session count would fail as well |
| AC-5 | `internal/runner/apierror_test.go:156` | `--- PASS: TestASessionTheAPIRefused`; `ok …/internal/runner 5.981s`. On base: does not build; the criterion describes base behaviour (resume up to retries), and the test also asserts the result's text in the error, which the base lacks |
| smoke | `make smoke` | `smoke: pass` |

## Findings

- README.md:38: the usage guide still says `step` "resumes the session up to three times naming what is missing" with no word that a session the API refused (an `api_error_status` in its result) is not resumed and stops `factory run` (D-049 §2–3); add that clause to the `step` sentence and say `run` stops on it.
