# Spur gear Go emission

Generate the `decad-gallery/models/spurgear` Go implementation from this
bundle's `models/spurgear/instructions.md` and `models/spurgear/steps.md`.
Implement the construction, public functions, and parameter cases stated
there. Treat `instructions.md` as the geometry contract and `steps.md` as
the Decad operation recipe. Report any contradiction before emitting code.
Before reporting, check the Go doc comments, validation errors with offending values,
wrapped construction errors, and final solid check after finishing against the steps.

Read only files under this prepared bundle for model-specific construction.
The bundled `internal/sketchcheck/verify.go`, `go.mod`, and `go.sum` describe
declared dependencies. You may inspect installed Decad, Sketch, Go, and
other dependency APIs to resolve their signatures. Check each pinned API's
return values and errors before emitting its call sites. Do not read existing
`models/spurgear/*.go` from any checkout. Do not copy a prior implementation.

Write `involute.go`, `spurgear.go`, and `tooth_section.go` under the bundle's
`output/` directory. Use package `spurgear`. Call the existing handwritten
functions and methods listed below and declare only the generated code in
these files. Keep imports file-local: import each package in every file that
uses it, and omit dummy references added only to silence unused imports. Do not
edit tracked files. Report the exact generated paths, any missing instruction,
and any dependency failure. The caller will stage the candidate unchanged and
run the repository's tests.
