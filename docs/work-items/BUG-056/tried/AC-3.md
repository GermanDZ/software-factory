---
verdict: accepted
by: GermanDZ
date: "2026-12-31"
---

`go test -count=1 -v -run TestWriteFileThenRunOnLinux ./internal/testbin` at c7a8b9cb, run by a Claude session at the owner's request on the factory's own server (Linux 7.0.14, amd64, go1.26.7), in a container of its own with 2 CPUs and no network. As merged it passed 3 times of 3: a script held open for writing was refused with `text file busy`, and the programs written with the helper all ran while other goroutines started commands. With the two `ForkLock` lines taken out of `WriteFile` by hand it failed 3 times of 3, each time with `text file busy` in all 8 writers, within the first 50 programs of each. The owner accepted the result.
