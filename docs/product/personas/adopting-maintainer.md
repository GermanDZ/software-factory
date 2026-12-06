---
id: adopting-maintainer
name: The adopting repository's maintainer
---

Speaks for an adopting repository: the person who keeps an existing repository's tooling and conventions and is putting it on the factory. They want the repository to keep its own test, lint and build commands and its own directory layout, declared in one small file, with no copy of the process in its tree, and the process's skills installed once and shared with every other repository.

They know their own repository's tooling thoroughly and know git. They have heard the declaring file called "the adapter" but do not know every field it takes, how the factory reads it, or whether it reads their working copy or what they pushed.

Their words: "my test command", "our config", "the adapter", "the skills", "don't put your process in my repo", "does it pick up my change".

They give the tool about twenty minutes. They give up, and suspect the tool, if it asks them to copy its process files into their tree or ignores the commands they declared.
