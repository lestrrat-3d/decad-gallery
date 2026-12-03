# Hip-roof corner with a cross-shaped eaves joint

`yosemunecross.Build(ctx, doc, params)` places three eaves beams, one hip and
four jack rafters in the supplied Decad document. The returned assembly gives
the bodies and their construction sketches.

Start with `yosemunecross.DefaultParams()`. The
[construction contract](../../models/yosemunecross/instructions.md) covers the
stock cutoffs, two inboard rafter stations, hip section and joint depths. The
builder checks that the hip covers the rafter heads and that both dovetail
sockets leave material above the underside mortise.

```sh
go test ./models/yosemunecross
go run ./tools/render -all -model yosemunecross
```

Tests verify both dovetails, the two fascia planes and the nose advance. The
assembled fixtures verify the construction sketches, tessellate all eight
solids with VerifyAll, and measure their clearance in the assembled positions.
