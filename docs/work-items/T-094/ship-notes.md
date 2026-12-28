# T-094 ship notes

## Not checked

- Important: a session the walker starts in the background (`../factory step … &`) can outlive the walk and spend up to its cap, since `claude` runs in a process group of its own (`internal/runner/runner.go:1983`) and the walk signals only the stage's and data command's groups (`internal/runner/walk.go:391`). Read in the code, not reproduced. `factory walk` is out of this item's scope; the limit is recorded in D-262 and stopping it is an item of its own, not yet filed.
- Important: `make product-data` prints the staged clone alone, so what a J-6 walk's `factory inception` made in its own repository, and its cost, is not in the walk's data file. `tools/stage/data.sh` is not in this item's scope; recorded in D-262, an item of its own, not yet filed. The walker's record still tells what it saw.
- Nit: AC-5 is a person's try after the merge; no real session was started on a stage here.
