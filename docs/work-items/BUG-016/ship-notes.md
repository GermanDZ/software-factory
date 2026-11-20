# BUG-016 ship notes

## Not checked

- Nit: the old test required the pilot's file to be added by exactly one commit in the whole history (`git log --diff-filter=A -- <rel>`); `pilotFiled` checks only the docs(T-038) commit that filed it. A later delete and re-add of T-057's file belongs to T-057's own history, which D-108 says a done item's test does not hold.
