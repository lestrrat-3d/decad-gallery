# Hip-roof corner with a T-shaped eaves joint

`yosemunet.Build(ctx, doc, params)` places two eaves beams, one locking wedge,
one hip and two jack rafters in the supplied Decad document. The returned assembly gives each
body and the construction sketches.

Start with `yosemunet.DefaultParams()` and adjust the cutoffs, hip section, wedge,
rafter station or fit described in the [construction contract](../../models/yosemunet/instructions.md).
The builder checks that the hip covers both rafter heads and that the eaves
housing and post mortise leave material for the tenon.

```sh
go test ./models/yosemunet
go run ./tools/render -all -model yosemunet
```

The tests check the assembled bodies under two sets of inputs. They verify
the construction sketches, tessellate the six solids with VerifyAll and
measure each pair's clearance in its assembled position.
