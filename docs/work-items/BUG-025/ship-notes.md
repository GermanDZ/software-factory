## Not checked

- Nit: notes that end inside an open code fence or a multi-line HTML comment hide what `pr` appends after them, now the template's missing sections as well as `Closes #…` and `## Decisions`. This happened before the change too (the code review's finding), and `pr` does not repair the notes' markdown; left as is.
- Nit: a missing section runs from its `## ` heading to the template's next `## ` heading, so the template's last section also takes any footer after it (a `---` rule, a closing box). The item defines a section that way (D-154 §1); ending one at a `# ` heading or a rule is a later item's call.
- Nit: notes holding a single heading the template shares (say `## Summary`) and ignoring the rest get the other sections after them, without the template's preamble. This is the boundary the item draws (some headings, not none; D-154 §1, §2), and `TestPRTemplateUnfilled`'s "notes lacking two headings" case holds it.
