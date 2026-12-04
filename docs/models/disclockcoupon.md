# Disc lock test coupons

Use `disclockcoupon.Build(ctx, disclockcoupon.NewDocument(), params)` to
build the one- or three-disc coupon with the dial in its zero position
and the sidebar withdrawn. `DefaultParams` selects the single 55° disc.
The separate wrong-code dial has its drive pin 25° ahead of the right one.
The gallery uses the documented Decad chain tolerance for curved cuts and
checks certified positive intersection volume when a part is blocked.

```sh
go test ./models/disclockcoupon
go -C tools/render run . -model disclockcoupon -shot print -out ../../.tmp/disc-one
go -C tools/render run . -all -model disclockcoupon
```

The geometry checks build the real gate and timing disc, test right and
wrong disc positions against the sidebar, and check the forward and
reverse ends of each pin slot. The tests check all radial fits, both
sidebar stops, and the runner's interference with the base or cover
in wrong-code tilt poses. The three-disc check offsets the discs to
the tolerance limits. The export writes verified binary STL meshes in
the print orientation. Physical cycling and force measurement use the
[print instructions](../../models/disclockcoupon/README.md).
