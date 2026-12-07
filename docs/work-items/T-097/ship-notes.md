# T-097 ship notes

## Not checked

- Pre-existing: an overrule does not look for an unmerged `docs/<D-n>-judge` branch; if the owner judge has already pushed a verdict for the decision, the judge branch and the overrule branch both edit its status line, and whichever merges second conflicts. The dashboard's overrule did the same before T-097; refusing or warning is a change to what an overrule means, left for its own item.
- Pre-existing: the new decision's id comes from `NextID` with nothing reserving it, so two overrules of different decisions run at the same moment (two clones, or the dashboard and the command) can both write the same `D-n`, on branches with different names. `next-id` has always had this race across clones (gotchas: take the id right before writing, push soon after); the overrule pushes within the same command, which narrows it but does not close it.
