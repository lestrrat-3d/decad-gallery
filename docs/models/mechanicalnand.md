# Mechanical NAND

Call `mechanicalnand.Build(ctx, doc, p)` with a fresh Decad document and a `mechanicalnand.Params`.
Set either boolean field `A` or `B` to true to pull its input out. Both default to false.
The returned model groups the 14 solids under Frame, Inputs, Outputs, Pads and Returns.
Call `mechanicalnand.BuildPair(ctx, doc, p, freeA)` to drive a second gate's B from the first tip
position. The pair also includes a connecting bar in Couplings. The free input of the second gate
takes the boolean value `freeA`.
The model uses the shared sketch verification and edge finishing helpers.

Run the focused build, geometry checks and image generation from the repository root.

```sh
go test ./models/mechanicalnand
go run ./tools/render -all -model mechanicalnand
```

TestGate measures the positions and clearance of the 14 bodies at each input combination,
verifies the meshes and bevels and checks that the output spans both inputs and follows the farther end.
TestPair checks all eight combinations of the three independent inputs. It measures contact patches
between the seated output pad, coupling bar and driven input pad on the common horizontal plane.
The poses describe the geometry. They do not simulate friction, elastic forces or binding.
