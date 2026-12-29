---
judge: spec
verdict: pass
sha: 0fef41bd454507aae537cddcfbcc7af3ce3ba960
step_hash: 95d10e9d3084
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-4: files in the stage, the stub's recorded arguments, what the command prints. Tried on today's stage with a stub `claude` and `FACTORY_PLUGIN_DIR` set by hand: `step T-2`, `run --max 1`, `file` and `inception` each reach the stub with `--plugin-dir`. AC-5: `[tried]` is right, since real walks spend money, and it names the commands |
| 2 one session's worth | yes | one script, its test, two documents and a decision |
| 3 scope in and out | yes | the seed adapter's cap is now in Scope In and in AC-2 and AC-3; inception's cap, the lookup order, `factory walk` and F-2 are out |
| 4 no open call | yes | the plugin's place, the part of D-148 superseded, the stub, and the spending call with both caps stated are drafted in Notes for proposed decisions |
| 5 within the vision | yes | studying a product in a controlled stage (D-140), M4 |

## Findings

None.
