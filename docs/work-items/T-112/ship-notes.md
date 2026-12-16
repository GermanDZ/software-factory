# T-112 ship notes

## Not checked

- Important (left by choice): `factory verdict` writes a `fail` answer with no Important finding (its `## Findings` reads `- no findings`) and a `pass` that lists Important findings as given. The review asked the tool to refuse both; D-205 §3 keeps that check out of the tool, since matching the verdict to its severities is the judge's rubric, not the tool's (D-001). The judge step still says to fail exactly when an Important finding stands.
