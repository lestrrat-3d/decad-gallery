# Disc lock

`models/disclock` builds a three-disc detainer padlock. See the [README](../../models/disclock/README.md) for
pictures and the [instructions](../../models/disclock/instructions.md) for the dimensions.

## Go API

- `disclock.NewDocument()` returns a document with the 0.01 mm chain tolerance the lock's curved cuts need.
- `disclock.Build(ctx, doc, params)` adds every body in its locked pose, with the key of `params` at home, and
  returns a `*Kit`. `DefaultParams()` is the key that opens the lock.
- `disclock.BuildKey(ctx, doc, params)` adds only the key, which is the only part a code changes.
- `disclock.BuildShacklePrint(ctx, doc)` adds the shackle and its print cradle.
- `Kit.PoseAt(angle, open)` and `Kit.ReturnPose(angle)` give the moving parts' pose for a key turn, and
  `Kit.Transform(part, pose)` places a part in it. `Kit.Stop()` is where the key's opening turn ends.
- `disclock.Bodies(kit)` lists the bodies for the viewer.

## Build and check

```sh
go test ./models/disclock/
go -C tools/render run . -model disclock -shot readme -out ../../models/disclock/images
go -C tools/render run . -model disclock -shot print -out ../../.tmp/disclock-print
```

The motion tests place the real bodies at each pose and prove every pair apart with `IntersectionVolume`, falling
back to `ContactPair` when the intersection refuses. Over the sidebar's entry and the shackle's lift they prove the
whole path clear. Each pair's measured gaps at a few poses must add up to more than the most one part can move
against the other between them. The bar slides 0.05 mm ahead of the groove's flank, too close for that, so that pair
is followed in fine steps in a section across the bar, where both are prisms along the lock's axis. The rule tests
cover corners, edge finishing, containers, the disc marks, the fasteners, the part clearances and the 2 mm minimum
walls.

## Uses

- `internal/m5fastener` for the M5 bolts, nuts and their holes and pockets.
- `internal/edgefinish` for the 0.5 mm chamfers.
- `internal/cornercheck` in the tests.
