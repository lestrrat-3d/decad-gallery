# Twist-snap joint Go emission

Generate the `decad-gallery/features/twistsnap` Go implementation from this bundle's
`inputs/features/twistsnap/instructions.md` and `inputs/features/twistsnap/steps.md`. Implement the construction,
the exported API, the unexported helpers and the parameter cases stated there. Treat `instructions.md` as the
geometry contract and `steps.md` as the Decad operation recipe. Report any contradiction before emitting code.

Read only files under this bundle for feature-specific construction. The bundled `internal/sketchcheck`, `go.mod`
and `go.sum` describe declared dependencies. You may inspect the installed Decad, Sketch, r3, units, Go and other
dependency APIs (`go doc`, the module cache) to resolve their signatures. Do not read any existing
`features/twistsnap/*.go` from any checkout, branch, ref or worktree, any scratch program under a `.tmp/` directory
outside this bundle, or any other path outside the bundle and the installed dependencies. Do not copy a prior
implementation.

Write exactly these files under the bundle's `output/` directory, in package `twistsnap`: `twistsnap.go` (constants,
`Params`, validation, `NewDocument`, `Apply`, `Joint`, `EntryTransform`), `female.go` (steps 2 to 5), `male.go`
(steps 6 to 8), `sketches.go` (the shared sketch helpers) and `demo.go` (step 9). Put nothing else in `output/`.
Every exported identifier has a doc comment. Follow Go conventions: wrapped errors with context, no panics, no
global state.

You may compile and run the candidate inside the bundle's `inputs/` tree, which is a Go module root: copy the files
into `inputs/features/twistsnap/`, build there, and edit the copy in `output/`, not the bundle's inputs. To check the
build end to end, you may write one throwaway `main` program under `inputs/` that calls `BuildDemo` with
`NewDocument()` for `DefaultParams()` and for `PermanentParams()` and prints each error. Do not edit tracked files.

Resource rule for every Go command you run (build, vet, run): use `systemd-run --user --scope -p CPUQuota=100% -p
MemoryMax=1G -p MemorySwapMax=0 nice -n 10 env GOMAXPROCS=1 timeout 900 go ...`, one command at a time. Write long
output to a file under the bundle and read it with `grep` or `tail`. Never raise the limits. If a command is killed or
runs out of memory, do not retry it: stop and report the command and the last 30 log lines.

If the steps leave a construction fact out, or a step fails when run as written (a sketch that does not verify, a
Decad refusal), do not invent geometry to get past it. Report the step, the error and what is missing. You may fix
plain Go mistakes of your own.

Report the exact generated paths, whether the demo built for both presets, any missing or wrong instruction, and any
dependency failure. The caller copies the candidate unchanged and runs the repository's tests.
