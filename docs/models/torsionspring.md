# Torsion spring Go model

The `models/torsionspring` package builds one solid from a diameter-constrained circular sketch and a helical
Decad sweep with two tangent extensions. The coil starts on +X and advances along +Z. `DefaultParams()` sets
the dimensions from the reference shape. `Params.Validate()` checks the input ranges before construction.
`Build(ctx, doc, params)` adds the body to the supplied document and returns its profile, path and coil pitch.

The tests measure the ends and joins on the built body, compare the leg axes to the helix tangents, and check
the projected angle. Decad checks the closed region and verifies the boundary and volume of its tessellation.

```sh
go test ./models/torsionspring
go run ./tools/render -all -model torsionspring
```

[Parameter defaults and ranges](../../models/torsionspring/README.md)
