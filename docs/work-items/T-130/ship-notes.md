## Not checked

- Nit: `internal/runner`, `internal/tools` and `tools/bench` did not finish in the build session. The machine's load was 60 to 150, and `make test`, then those three packages alone, ran past the 600 s a command can hold. They were stopped, not failed. Every other package passed, `tools/process` included, which reads the decisions and the docs. The change touches only `docs/`, so the gate at ship runs them.
- Nit: the read rests on Claude Ship's published pages, not a trial (D-231). Its claims are the vendor's.
