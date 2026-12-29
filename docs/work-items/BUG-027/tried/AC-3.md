---
verdict: accepted
by: GermanDZ
date: "2026-12-21"
---

The v0.4.1 tag (3de856f0, pushed 2026-12-21 on the owner's request) ran .github/workflows/release.yml as GitHub Actions run 50760591408: make check passed, make dist built factory_darwin_arm64 and factory_linux_amd64, and gh release create published https://github.com/GermanDZ/software-factory/releases/tag/v0.4.1 with both binaries and SHA256SUMS, where run 47662008204 (v0.3.0) failed make check on the missing git identity. The first tag after this item, v0.4.0 (run 50669963470, 2026-12-20), got past the git identity but failed make check on TestFactoryRunWaitsOnA429, a test that only held in the Europe/Madrid zone; that was filed and fixed as BUG-051 (#368) before v0.4.1 was tagged. v0.4.0 is left a tag with no release.
