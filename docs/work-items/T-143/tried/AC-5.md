---
verdict: accepted
by: GermanDZ
date: "2026-12-20"
---

make check at dc2d37c9 (before T-143) and ce09f8a4 (T-143's merge), 2026-12-20 12:15–12:32, one after the other on the owner's idle 8-core Mac, default TMPDIR and GOCACHE, under caffeinate, with fseventsd's %CPU (ps) sampled every 2 s. Both passed. fseventsd before: mean 17.3%, median 16.0%, p90 34.7%, max 61.1% (239 samples); after: mean 13.4%, median 11.2%, p90 26.1%, max 66.5% (213 samples), with one sample above 50% against two before. It no longer stays high: about a quarter lower on average, with brief peaks left. The same make check on /Volumes/FactoryScratch (fsevents no_log): median 13.1%, p90 27.4%, max 60.6%.
