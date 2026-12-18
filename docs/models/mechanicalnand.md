# Mechanical NAND

Call `mechanicalnand.Build(ctx, doc, p)` with a fresh Decad document and a `mechanicalnand.Params`.
Set either boolean field `A` or `B` to true to lower its input. Both default to false.
The returned model groups the seven solids under Frame, Inputs and Outputs.
The model uses the shared sketch verification and edge finishing helpers.

Run the focused build, geometry checks and image generation from the repository root.

```sh
go test ./models/mechanicalnand
go run ./tools/render -all -model mechanicalnand
```

TestGate measures the positions and clearance of the seven bodies at each input combination,
verifies the meshes and bevels and checks that the output spans both inputs and follows the higher end.
The four poses describe the geometry. They do not simulate friction or binding.
