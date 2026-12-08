# Twist-snap joint

The feature in `features/twistsnap` turns two caller-owned bodies into a push-and-turn latch. It cuts a socket with
two entry slots and two turning grooves into one host and adds a plug with two lugs to the other. Each groove floor
carries a small bump, and each lug bottom a matching hollow, so the lug clicks into place at the end of its 90 degree
turn. The feature makes no part of its own.

## Construction and API

`Params` holds `EndFlank` and `BumpHeight`. `EndFlank` is the slope, from the groove floor, of the bump side that
faces the groove's end wall: 45 to 90 degrees. At 45 degrees a firm twist backward climbs the bump again, so the
joint comes apart by hand. At 90 degrees that side is a vertical wall and the joint stays shut. `BumpHeight` is the
bump's height above the groove floor, 0.65 to 0.9 mm. The lug has 0.6 mm of free axial room, so `Params.Squeeze()`,
the height less 0.6, is how far the plastic gives as the lug passes over the bump: 0.05 to 0.3 mm.

`DefaultParams()` returns 45 degrees and 0.7 mm (0.1 mm squeeze), a joint that comes apart. `PermanentParams()`
returns 90 degrees and 0.8 mm (0.2 mm squeeze). `Params.Validate()` rejects values outside the ranges and values that
are not finite. The click force is unproven until a test print.

`Apply(ctx, doc, p, f, female, male)` shapes the two hosts at the frame `f`. Put the origin at the centre of the
socket mouth on the female host's top face, N out of the socket toward the male host, and U toward the first entry
slot. The female host lies below N = 0 and the male host above it. `Apply` refuses hosts that do not leave 0.8 mm of
material around the joint, and says which check failed. It retires both hosts, as Decad's Booleans do, and returns a
`Joint` with the finished `Female`, `Male` and every sketch in `Sketches`. Each sketch is verified fully constrained
before its geometry is used.

The frame's U, V and N must each lie along a world axis, in either direction. `Apply` refuses a tilted frame with an
error, because it checks each host's world-axis bounding box in the frame.

`Apply` builds the male host at the locked pose, with its lugs at 90 and 270 degrees from U. `EntryTransform(f)`
returns the turn of -90 degrees about the joint's axis that puts the lugs in the slots. Moving from entry to lock is a
+90 degree turn, counterclockwise seen from the male side.

`Apply` needs a document from `NewDocument()`, which admits held facets up to 0.05 mm where Booleans meet.

The plug is 24 mm across in a 24.5 mm bore, and the lugs stand 5 mm proud of it. Every fit between the parts has at
least 0.25 mm of gap, except 0.212 mm square to the 45 degree lug and ledge cones and 0.246 mm from each lug root
round to the edge where a slot or groove wall meets the bore. The lug roots carry 0.5 mm rounds, which stay inside
the bore, so the female needs no reliefs for them. That is below the 5 mm the gallery's stressed-root rule asks for
(half the lug's width). The owner chose it to keep the lugs' straight sides, and how strong the roots are stays
unproven until a test print. The fixed sizes, the fits, the retained sharp corners and the order
of the Decad operations are in [instructions.md](../../features/twistsnap/instructions.md) and
[steps.md](../../features/twistsnap/steps.md).

`BuildDemo(ctx, doc, p)` builds two 56 mm square blocks at the world frame, a 22 mm deep female block below z = 0 and
an 8 mm male flange above it, chamfers their large faces' edges by 0.5 mm, and applies the joint. It returns a `Demo`
with `Female`, `Male`, `Joint` and `Sketches`. The blocks sit in the containers `Socket Blocks` and `Plug Blocks`.

## Build and images

```sh
go test ./features/twistsnap
go -C tools/render run . -model twistsnap -shot readme -out ../../features/twistsnap/images
```

The readme shot writes `hero.png`, `index.png`, `exploded.png`, `female.png`, `male.png`, the part images in
`parts/`, and the latch close-ups `latch-45.png` and `latch-90.png`. `-shot` also takes `hero`, `exploded`, `female`,
`male`, `latch-45` or `latch-90` alone.

## Verification

The tests run the demo for both presets, and build the other representative cases. They check:

- Every sketch is fully constrained with DOF 0, no redundant constraints and no conflicts.
- The bounds of both blocks, their containers and `doc.VerifyContainers()`.
- The gaps at the locked and the entry pose, proven from the real meshes with `decad.MeshSurface`. The meshes' held
  bounds let the proof reach about 0.12 mm of the smallest 0.212 mm gap, so the tests prove more than 0.1 mm.
- `cornercheck.Check` on both blocks in their print orientation finds only the corners listed in `instructions.md`.
- The 0.5 mm chamfers on the blocks' large faces, on the plug tip and on the lug bottoms.
- The latch: across the locked lug, the bump's end flank stands at `EndFlank`, its ridge reaches `BumpHeight` - 0.3
  mm above the lug bottom, and the hollow's end flank lies beyond it.

They also check the refusal of hosts that do not fit and the rejection of invalid inputs.
