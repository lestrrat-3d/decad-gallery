# Helical gear package

The `models/helicalgear` package builds the gear that the
[helical gear gallery page](../../models/helicalgear/) shows. It follows the Fusion add-in's
helical instructions, recorded in [`instructions.md`](../../models/helicalgear/instructions.md), and
reuses the spur involute tooth calculation from [`models/spurgear`](spurgear.md).

## Using the package

`Build(ctx, doc, Params)` takes a decad document and adds one gear body to it. The helix angle is the
whole twist across the thickness. The gear is one loft of the whole toothed outline to the same outline turned by
the helix angle, and its root seams are rounded with the spur fillet radius times the cosine of the helix angle.
`BuildFilletedLoft` and `Finish` are the two halves of `Build`, which `herringbonegear` reuses. `Build` requires a twist angle from 1° through 45°; use
`spurgear.Build` for zero twist.

`BuildVariantLoft` builds the same loft for a gear whose radii a `spurgear.Variant` changes, such as a gear
with more root clearance or an internal gear's tooth-space tool. Its twist may have either sign: a positive twist
turns counterclockwise going up +Z (a right-hand helix) and a negative one clockwise (left-hand). `ValidateTwist`
checks it, and accepts a size from 1° through 45°. It lofts an embedded outline (base circle inside the root circle) when the fillet radius is
not positive, and returns an error for one with a fillet. It also returns an error for an embedded outline when the
twist turns a root contact to within 1e-3 mm of the root circle's seam, where Sketch and Decad cannot build the
short root arc piece between them.

Set `Params.Placement` (an `r3.Frame`) to anchor the gear. The frame origin is the reference point on the
gear axis, its U and V axes span the reference plane that holds the lower cap, and the gear grows along
U×V. A nil `Placement` keeps the world XY plane.

## Checks

Run `go test ./models/helicalgear` to check the supported parameter cases. The test file lists the
slower real-body checks and the command for each.

The [renderer](../rendering.md) builds the hero image from the 17-tooth gear with a 3 mm bore and 0.1 mm
outer-cap chamfers. The bore matches the spur gear hero's diameter on the same Module 1, 17-tooth outline.
