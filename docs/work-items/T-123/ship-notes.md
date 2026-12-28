## Not checked

- Important: `make test-churn` is above its bound of 140,000 files and this change adds to it: 140,811 on the base (74026a66), 143,068 on this branch, one run each at the defaults on 2026-12-28. `/code-review` raised it. Building the claim repository inside `ShipPRRepoFiles`' builder directly took back about 800 of the 3,100 files the first version added. The rest is `gitfixture.Built` copying each build into its snapshot, which the item's Scope leaves out. The bound is not raised (D-252); a later item can have `Built` move the build instead. `make check` does not run `make test-churn`.
- AC-3 is a try after the merge: no `make test-times` comparison was made here.
