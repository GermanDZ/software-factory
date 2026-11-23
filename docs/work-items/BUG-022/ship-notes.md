# BUG-022 ship notes

## Not checked

- Nit: `.gitignore`'s `*-e` ignores any new path ending in `-e`, not only sed backups, so a legitimately named new file would be left unstaged without warning. Kept broad as the item's notes chose (sed names the backup after any file it edits); AC-1's `git ls-files -ci --exclude-standard` test keeps it from hiding a file already tracked, and a new one is added with `git add -f`.
