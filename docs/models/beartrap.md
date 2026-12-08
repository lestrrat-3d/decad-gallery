# Bear trap toy

`beartrap.BuildTrap` builds the whole trap in a caller-provided Decad document with the loop turned by a given angle,
from `beartrap.SetAngle()` (set) to `beartrap.ClosedAngle()` (teeth meeting). It poses each jaw at
`beartrap.JawLift`, the lift at which the loop's window edge touches it. Each builder panics if construction or
verification fails.

`beartrap.BuildTrapPosed` also takes the pan and dog angles. `beartrap.BuildJaw`, `BuildLoop`, `BuildBase`,
`BuildSpring`, `BuildHub`, `BuildPan`, `BuildDisc`, `BuildDog` and `BuildArm` build the single parts. `PanPose` and
`DogPose` turn the pan and the dog about their pivots.

```sh
go test ./models/beartrap
go -C tools/render run . -all -model beartrap
```

[Parts, closing law and fits](../../models/beartrap/README.md)
