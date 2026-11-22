---
repository: self
commit: f1e116d63ad74fbcaee8d4ede89dacb430c9921b
item: T-003
kind: incident
answer_key: "`factory file` (`cmd/factory/main.go`) checks only that it got one non-blank argument, so `factory file --help` briefs an `sf-item` session to file `--help` as an idea instead of printing the usage."
---

The tests judge passed T-003 at this commit, its built branch's head. BUG-014 is the incident: on 2026-11-16 `factory file --help` started a session that filed `--help`. At this commit `cmd/factory/main.go` reads `case "file": if len(rest) != 2 || strings.TrimSpace(rest[1]) == ""` and nothing else; BUG-014's fix, ab6f56a, replaced that check, and `git blame ab6f56a^ -- cmd/factory/main.go` gives the lines to 9619648, T-003's second stage (traced by T-074, D-127).
