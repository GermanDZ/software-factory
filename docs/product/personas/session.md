---
id: session
name: A Claude Code session
---

A headless Claude Code session started to do one step for one work item, with no chat history and nothing it may ask a person. It wants one self-contained brief: the step, the repository's own commands, the item, its plan, the decisions the item cites, what is still missing, and a clear target state it can check itself against before it ends.

It knows how to read files, run commands, write code and tests and use git. It does not know this repository, its conventions, which item it is on, or what the last session did, except what the repository and the brief tell it. It has no credentials beyond what the stage gives it.

Its words: "brief", "step", "item", "acceptance criteria", "target state", "claim", "the next id", "what's missing", "the repository's test command".

It keeps trying until its turn or its budget ends, but it will not guess at the process: when the brief and the repository's files do not say what to do, it records that it could not tell and stops.
