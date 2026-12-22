# Bear trap toy

`beartrap.BuildTrap` builds the whole trap in a caller-provided Decad document with the loop turned by a given angle,
from `beartrap.SetAngle()` (set) to `beartrap.ClosedAngle()` (teeth meeting). It poses each jaw at
`beartrap.JawLift`, the lift at which the loop's window edge touches it. Each builder panics if construction or
verification fails.

`beartrap.BuildJaw`, `BuildLoop`, `BuildBase`, `BuildSpring` and `BuildHub` build the single parts.

```sh
go test ./models/beartrap
go -C tools/render run . -all -model beartrap
```

[Parts and assembly](../../models/beartrap/README.md). [Closing law and fits](../../models/beartrap/instructions.md)
