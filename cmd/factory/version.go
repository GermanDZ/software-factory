package main

// version is the release version, set at build time with
// -ldflags "-X main.version=…" (make dist does). Keep the name: -X on a
// variable that does not exist is silently ignored. main hands it to
// release.Version, which factory version prints (release.String) and a
// judge's verdict records (T-039).
var version string
