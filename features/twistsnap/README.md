# Twist-snap joint

**Build status:** Not built yet.

![Twist-snap demo locked, cut in half through the axis: the orange plug sits in the blue socket, and each lug sits under the 45 degree ledge of its groove](images/hero.png)

Push the male part into the female part with its two lugs in the entry slots. Turn it 90 degrees counterclockwise,
seen from the male side. Each lug slides along its groove under a 45 degree ledge. Near the end of the turn it rides
over a small bump on the groove floor and drops into place with a click, its flat leading face just short of the
groove's end wall. No part of the joint is a spring: the bump stands a little taller than the lug's free axial room,
and the plastic gives as the lug passes over it.

![Exploded along the joint's axis: the male flange with its plug and two lugs above the female block, turned to the entry pose so the lugs line up with the two entry slots](images/exploded.png)

| Socket | Plug |
| --- | --- |
| ![Female block from above: the socket's chamfered mouth, the two entry slots, and the grooves turning counterclockwise from them, each with a bump on its floor](images/female.png) | ![Male block from below: the plug with its chamfered tip, and the two lugs with their small root rounds and the hollow in each lug bottom](images/male.png) |

## The click

The bump's side that faces the groove's end wall, the end flank, is the joint's one real choice:

- At 45 degrees (`DefaultParams()`), the end flank is as gentle as the side the lug climbs to lock. A firm twist back
  climbs it again, so the joint comes apart by hand.
- At 90 degrees (`PermanentParams()`), the end flank is a vertical wall. Turning back pushes the hollow's vertical face
  flat against it, and the lug cannot climb it. The joint stays shut.

Each close-up cuts both parts across the locked lug, 15 mm from the axis, so the cut face shows the bump on the blue
groove floor and the hollow in the orange lug above it.

![Close-up of the 45 degree click: the bump on the groove floor has two 45 degree sides, and the hollow in the lug above it matches them with a gap](images/latch-45.png)

![Close-up of the 90 degree click: the bump's side toward the end wall is vertical, and the hollow's matching face stands just beyond it](images/latch-90.png)

How hard the twist is, and whether the 45 degree joint stays shut under vibration, is unproven. No part has been
printed yet, and a test print settles it.

Each lug meets the plug with a 0.5 mm round. The gallery's rule for loaded roots asks for half the lug's width, 5 mm,
but the owner chose the small round to keep the lugs' straight sides. A round that size would also need reliefs cut
into the socket. How strong the lug roots are is unproven until a test print.

The joint's frame must have U, V and N along world axes. `Apply` refuses a tilted frame with an error.

## Demo parts

| Part | Image | Role |
| --- | --- | --- |
| Female block | ![Female block](images/parts/female.png) | A 56 mm square block, 22 mm deep, holding the socket. |
| Male block | ![Male block](images/parts/male.png) | A 56 mm square flange, 8 mm thick, carrying the plug and its two lugs. |

Print the female block on its bottom face and the male block on its flange's top face, with the plug pointing up.
Neither needs support: the ledges and the lug tops are 45 degree cones.

See the [construction contract](instructions.md) for the sizes, the fits and the retained sharp corners.
See the [Go API and build commands](../../docs/features/twistsnap.md) to add the joint to your own parts.
