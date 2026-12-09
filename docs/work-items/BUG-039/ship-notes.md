# BUG-039 ship notes

## Not checked

- Important: a reused pid, or a zombie, holds the item. `alive` is `kill(pid, 0)`, so a start line left with no ending (SIGKILL, SIGHUP, a reboot) whose pid the system later gives another process keeps the item held, with a message that names a factory run, until that process ends. Left as D-194 §2 decides: the pid alone decides, and the message names the pid so a person can see who holds it; checking the process's name and start time per platform is a later item if it bites.
- Nit: two runs whose last reads of the log both fall before either's start line still both start; the window is between `Step`'s second read and its append. Recorded as a known limit in the process view and D-194.
