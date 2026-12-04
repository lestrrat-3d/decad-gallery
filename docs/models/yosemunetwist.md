# Hip-roof corner with a twisted lap

`yosemunetwist.Build(ctx, doc, params)` places the 24 timber bodies of the
finished step 11 demonstrator in the supplied Decad document. The result exposes
the named bodies and their verified construction sketches.

Start with `yosemunetwist.DefaultParams()`. Change `BeamAInboard` and
`BeamBInboard` to set the inboard eaves lengths. Both must leave room
for the full brace seat. `PostHeight` sets the three base posts'
common height. `FitClearance` is in millimeters and accepts values
from 0.2 up to 1, excluding 1. The
[construction contract](../../models/yosemunetwist/instructions.md) records
the remaining dimensions and estimates.

```sh
go test ./models/yosemunetwist
go run ./tools/render -all -model yosemunetwist
```

The checks cover the cut planes of the twisted lap, the corner tenon, both
brace seats, the two hip supports and their joints, the six loose rafter
heads, the four face boards and the two mitered eaves boards. The assembly checks verify all sketches and
containers and measure clearance between the placed bodies.
