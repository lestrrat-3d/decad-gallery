# Captive mechanical NAND

Call `mechanicalnand.Build(ctx, doc, p)` with a fresh Decad document and a `mechanicalnand.Params`.
Setting either boolean field `A` or `B` pulls the corresponding input outward 8 mm.
Call `mechanicalnand.BuildPair(ctx, doc, p, freeA)` to place two opposed modules under one lid.
The first output sets the second B input through a bar fastened to both moving ends.
The second A input takes the value of `freeA`.

The model uses the [M2 fastener preset](../../models/fastener/) and the shared sketch verification,
edge finishing and M2 placement helpers. The assembly groups the solids under Plates, Inputs, Outputs,
Returns, Keys, Bolts, Nuts and, for paired gates, Couplings.

Run these checks from the repository root.

```sh
go test ./models/mechanicalnand
go run ./tools/render -all -model mechanicalnand
```

TestGate checks the four individual input combinations. TestPair checks all eight combinations of
the three independent inputs. Each test sections the closed slide windows and keys near both faces
and at mid-height. It checks the drive surfaces on the meshes and sections the hardware at the head,
shaft and nut. TestPair checks the two link joints and probes the loaded bar faces.
It translates both slotted members in 0.5 mm increments over 8 mm and checks each key clearance.
These geometric checks do not simulate friction, elastic forces, fastener preload or bonding.
