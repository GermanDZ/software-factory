---
tests: [cmd/factory/sessiontest/title_acceptance_test.go]
---

Every test runs the built binary, online, on a clone whose adapter has `forge: github`, `discussions: true` and `inbox: {}`, with T-149's fake `gh` and fake `claude` (`discussSetup`). Here the fake session also files an item, T-1`<n>` for issue `<n>`, when its prompt is a filing's. Rows are read from `status --all --json`, the inbox from what `factory inbox` prints, comments from what the fake forge kept.

- AC-1: `TestAcceptanceT154TitleLinks`, three subtests "T-154 AC-1: …".
  - Issues by an owner, a member and a collaborator, titled with an item, a done item and a decision, one id in lower case and one title with nothing after the colon, each owe a reply under that id. The title wins over a marker in a comment; a closed issue has no row. Two inbox passes print `discussed` for each and start no session.
  - `inbox.label` and `inbox.authors` do not hold such an issue back.
  - `factory run --max 1` starts an item's step and no filing.
- AC-2: `TestAcceptanceT154Body`, four subtests "T-154 AC-2: …".
  - A body with only a stranger's comment beside it is owed a reply. The brief holds it once, the reply is posted once ending `to 0`, the row goes, and the step again starts no session. A later comment is owed its own. After a change of title nothing is owed again.
  - A body and a comment both unread are answered by one reply.
  - A question to a body alone waits on the person, until they comment.
  - An empty body and a blank one owe nothing until a comment.
- AC-3: `TestAcceptanceT154SaysWhatItIsAbout`, three subtests "T-154 AC-3: …".
  - Two passes leave one comment with the id and title. Rewording the title adds none; each change to another known id adds one, a return to the first included. None of them owes a reply, also with a title that holds a period and `<!--`.
  - On an answered body the comment brings no row back; a person's comment that quotes it and adds words does.
  - A comment the forge refused reads `stuck`, and the next pass posts it once.
- AC-4: `TestAcceptanceT154StillFiled`, four subtests "T-154 AC-4: …".
  - An unknown item, an unknown decision, an id in mid-title and an id with no colon are each filed, under a `--max` the linked issue beside them does not use up. Two strangers' issues with a known id are skipped, with no row and no comment, one of them with the owner's comment on it.
  - An issue discussed with discussions on is filed once the key is absent, or `false`.
  - An issue whose title stops naming a known id is filed, though the factory commented on it.
- AC-5: `TestAcceptanceT154OtherLinksStay`, one subtest "T-154 AC-5: …". An issue an item's `issue:` names and two with the dashboard's marker in their body, two of the three titled with another id, owe nothing for their bodies and get no comment in two passes. A comment on each is owed under the id it has kept, and a reply settles it.

Most of AC-4, and what AC-5 says of the issues linked another way, hold on the base, where a title links nothing. Each of those tests therefore also has an issue linked by its title, beside the others or before the change, and fails there until the build.

On the base every subtest fails by assertion. To check the fixtures, the tests were also run once against a rough stub in a scratch copy, not on this branch: all passed but the brief holding the body once, which the stub did not do.
