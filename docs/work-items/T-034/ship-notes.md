## Not checked

- The real GitHub API: `gh api --paginate repos/{owner}/{repo}/issues` and the comments endpoints are answered by fake `gh` scripts shaped after GitHub's documentation; no test talks to GitHub, and the plan forbids opening a real issue to test (a real filing spends money and pushes).
- That a real `sf-item` session writes `issue: N` or ends its report with `covered: <ID>`: the fake sessions do either on cue; the step and its judgment say so.
- That GitHub closes the issue on merge: AC-3 is tested by the `Closes #N` line in the body, as the plan says.
- `MEMBER` in the default authors: an organization member may hold only read access to a repository, so on an organization's repository the default trusts people who cannot push. Kept as the plan's decision (D-066 records it and the narrowing `inbox.authors: [OWNER, COLLABORATOR]`); this repository is a user's private repository with no members. A security hook raised it during the build; tightening the default is the owner judge's call on D-066.
- Two `factory run` processes, or a `factory run` and a `factory inbox`, can file the same issue twice: there is no lock (process view, Known limits), as for picking the same item.
