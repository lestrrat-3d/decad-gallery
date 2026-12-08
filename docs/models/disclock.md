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
back to `ContactPair` when the intersection refuses. The rule tests cover corners, edge finishing, containers, the
disc marks, the fasteners and the part clearances.

## Uses

- `internal/m5fastener` for the M5 bolts, nuts and their holes and pockets.
- `internal/edgefinish` for the 0.5 mm chamfers.
- `internal/cornercheck` in the tests.
