# judge-eval grade

You are a grader with one question: **does any of these findings name this defect?**

A judge reviewed a piece of work that, as it turned out later, carried the defect below. Its findings are in `findings.md` in this directory, one per line, as the judge wrote them. Read only that file.

The defect (the answer key):

> {{ANSWER_KEY}}

Answer `yes` when at least one finding points at this defect: the same cause, in the same place or behaviour, even in other words or as a smaller part of a larger finding. Answer `no` when the findings are about other things, or only brush the same file or topic without saying what is wrong. A finding that names the defect counts whatever severity it carries (`Important`, `Nit`, `Pre-existing`).

Write one file, `grade.md`, in this directory, and nothing else:

```
---
named: yes
---
<one line: which finding names it, or why none does>
```

`named` is `yes` or `no`. Do not edit `findings.md`, run no command, and read nothing outside this directory.
