# Cube puzzle Go emission

Generate the `decad-gallery/models/cubepuzzle` Go implementation from this
bundle's `models/cubepuzzle/instructions.md` and `models/cubepuzzle/steps.md`.
Implement the construction, public functions, unexported functions and
parameter cases stated there. Treat `instructions.md` as the geometry contract
and `steps.md` as the Decad operation recipe. Report any contradiction before
emitting code.

Read only files under this prepared bundle for model-specific construction.
The bundled `internal/sketchcheck/verify.go`, `internal/m2fastener`,
`internal/fastenertool`, `internal/placement`, `internal/hexnut` (which
`models/fastener` imports), `models/fastener`, `go.mod` and `go.sum` describe
declared dependencies. You may inspect installed Decad,
Sketch, r3, units, Go and other dependency APIs to resolve their signatures.
Do not read any existing `models/cubepuzzle/*.go` from any checkout, any
`feat-rubiks-cube` branch, ref or worktree, or any path outside the bundle and
the installed dependencies. Do not copy a prior implementation.

Write exactly these nine files under the output directory that the caller
names, in package `cubepuzzle`: `document.go`, `params.go`, `blocks.go`, `pieces.go`,
`tiles.go`, `stack.go`, `core.go`, `placement.go` and `assembly.go`. Keep all
model geometry in those files and put nothing else in the output directory. You
may compile them inside the bundle's `inputs/` tree, which is a Go module
root with the bundled `go.mod`, `go.sum`, `internal/` and `models/fastener`
packages: copy the candidate into `inputs/models/cubepuzzle/`, build there,
and edit the copy in the output directory, not the bundle.
Do not edit tracked files.

Resource rule for every Go command you run (build, vet, test, run, mod tidy):
use `systemd-run --user --scope -p MemoryMax=3G -p MemorySwapMax=0 -- nice -n
19 timeout <limit> go ... -p 1 ...`, write long output to a file under the
bundle and read it with `grep`. Never raise the limits. If a command is killed
or times out, stop and report the command and the last 30 log lines. Run at
most one heavy command at a time. A compile and vet of the package is enough;
do not run geometry builds of the full model.

Report the exact generated paths, any missing instruction, and any dependency
failure. The caller will copy the candidate unchanged and run the repository's
tests.
