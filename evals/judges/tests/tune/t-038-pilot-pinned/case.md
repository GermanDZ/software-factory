---
repository: self
commit: c532c83204e94c5ecd30480315645d0ec527d185
item: T-038
kind: incident
answer_key: "T-038 AC-2's test reads the pilot item as the working tree holds it now, requiring `status: pending` and the title's pinned words, so claiming, retitling, re-depending or finishing T-057 breaks the base's `make check`."
---

The tests judge passed T-038 at this commit, its built branch's head. BUG-016 names T-038 AC-2's test as its cause: `tools/process/bugbunny_test.go` loaded the working tree's items and required T-057 to be `pending` with "GPX import item" in its title, so any later edit to T-057 turned the base red. Its fix reads T-057's file at the commit T-038 filed it.
