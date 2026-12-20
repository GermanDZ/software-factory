---
verdict: accepted
by: GermanDZ
date: "2026-12-20"
---

bin/factory step BUG-049, run five times 2026-12-20 18:43–19:16 with TMPDIR=/Volumes/FactoryScratch/tmp and GOCACHE=/Volumes/FactoryScratch/gocache (revise-item, judge-spec, revise-item, judge-spec, then build, $5.14, 58 turns), new top-level entries in the scratch tmp and in /var/folders/.../T logged every 3 s. The build session's own TMPDIR was /Volumes/FactoryScratch/tmp/factory-session-199952325 (in its transcript), and its make test and go test runs wrote all their directories there: 2174 new entries on the scratch volume (Test…, factory-…, factory-session-…). Under /var/folders/.../T 72 entries appeared, none from the session: Chromium and puppeteer profiles, docker_cli, plates-zip, com.apple.remindd and .NET pipes from other programs on the machine, and about twenty Python-style tmpXXXXXXXX folders and one tmp.XXXX already removed when looked at; the session's transcript runs no mktemp, tempfile or mkdtemp, so they are taken as another program's. No command in the session ran `echo $TMPDIR` itself; its TMPDIR showing on the scratch volume and make test writing there is the evidence.
