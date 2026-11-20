# T-066 ship notes

Summary: the item and revise steps now size an item by whether its kind gets a plan; skills regenerated. The tests judge passed at bc8998c (no findings); no commits outside `docs/work-items` since, so `/code-review` and the acceptance reviewer did not run. `make check` passed after the base merge (origin/main already merged; fetch was offline).

Test plan: `make check` (lint, all tests, build).

Gotchas: none.

## Not checked

- Nit: the brief is checked by rendering the step with a brief's `Ctx` (`stepTexts` in `steps/steps_test.go`), as T-065's tests do, not by running `factory brief`; `brief.Build` renders the same `Step.Render` output, so the binary adds nothing the step text test would miss.
- Nit: the measure, kaze-webapp's T-222 and T-223 passing `sf-judge-spec` on point 2 after revision, is read by a retro after the merge, not here.
