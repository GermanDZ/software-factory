# T-045 ship notes

## Not checked

- Nit: the runner (`factory step`, `factory run`) does not print or log `Brief.Notes`, so a review entry left out for a missing `paths:` or `from:` line shows only on `factory brief`'s stderr; D-118 §5 chose this, and `tools/process/review_test.go` holds this repository's file whole. A later item can log the notes if a left-out rule goes unnoticed.
- Nit: the build's and the judge's whole-branch diff includes `items_dir`, while the ship's diff since a verdict excludes it (D-039 §2), so a rule whose glob covers `docs/work-items/**` triggers for the judge and not for a verified ship; this is the difference in what each step reviews, not a mismatch in the section the same diff gives.
