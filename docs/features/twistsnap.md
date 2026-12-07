# Twist-snap joint

The package at `github.com/lestrrat-3d/decad-gallery/features/twistsnap` shapes two caller-owned solids into a
quarter-turn joint. The rotor lugs go under the receiver shelves. A cantilever passes a round cam to resist
reverse rotation, and hard stops limit travel.

## Construction and API

- `DefaultParams()` returns the nominal scale and snap interference. `Params.Validate()` checks the
  ranges in the [construction contract](../../features/twistsnap/instructions.md).
- `Apply(ctx, doc, p, frame, receiver, rotor)` accepts two live solids. Put the frame origin on the receiver
  face with N toward the rotor. U points through the two entry centres. The construction contract gives the
  required host stock and the insertion direction. Apply returns the two shaped hosts at the seated entry
  pose and every verified sketch. The Decad operations consume the supplied bodies.
- Rotate the returned rotor by `LockAngle` about the frame origin and N to pose it locked. A rigid CAD pose
  at the peak of snap travel has intentional pad-cam interference. The printed spring flexes during that motion.
- `BuildDemo(ctx, doc, p)` builds two chamfered disk blanks at the world origin, applies the joint and poses
  it locked in the `Receivers` and `Rotors` containers.

## Build and images

```sh
go test ./features/twistsnap
go -C tools/render run . -model twistsnap -shot readme -out ../../features/twistsnap/images
```

The renderer builds the demo for the locked, entry and exploded poses and the individual part views.
The [feature README](../../features/twistsnap/) shows all of them.
