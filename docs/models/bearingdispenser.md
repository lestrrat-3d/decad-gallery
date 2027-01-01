# Bearing dispenser

The model in `models/bearingdispenser` builds a two-lane wall dispenser for ball bearings. The sizes are in
[instructions.md](../../models/bearingdispenser/instructions.md), the operations in
[steps.md](../../models/bearingdispenser/steps.md).

## API

`Params` holds the `Bearing` (`Bearing605`, the default, or `Bearing608`) and `LeverBump`, the height of the bump on each
lever's nose in mm: 0, or 0.1 to 2.0. Nil means the default 2.0. `Validate` refuses heights between 0 and 0.1, because
such a bump would be lost in printing. `Build` returns the assembled `Model`;
`BuildTestSection` returns the bottom 30 mm without the wall plate. `Bodies(m)` lists the parts by name and container.
`BearingBody` builds one bearing for display and fit checks.

## Build and images

```sh
go test ./models/bearingdispenser
go -C tools/render run . -model bearingdispenser -shot readme -out ../../models/bearingdispenser/images
```
