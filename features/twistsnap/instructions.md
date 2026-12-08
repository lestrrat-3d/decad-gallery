# Twist-snap joint

## Purpose

Join two caller-owned parts with a push-and-turn latch. The female part gets a round socket with two entry slots
and two turning grooves. The male part gets a round plug with two lugs. Push the plug in with the lugs in the slots,
then turn the male part 90 degrees counterclockwise, seen from the male side (from +N). Each lug slides along its
groove under a 45 degree ledge until its flat leading face reaches the groove's end wall.

Near the end of the turn each lug rides over a small radial bump on the groove floor and drops into a matching
hollow in its own bottom face. That is the click. Nothing in the joint bends on purpose: the bump is taller than the
free axial room, so the plastic squeezes a little as the lug passes over it. The material is PLA.

The feature makes no part of its own. The caller passes the two host bodies and a frame, and `Apply` returns both
hosts finished. All dimensions are in millimeters and angles in degrees.

## The end flank

The bump has two sloped sides. The side the lug meets first while locking, the entry flank, always slopes at 45
degrees, so the lug climbs it under a firm twist. The other side faces the groove's end wall. Its slope, the end
flank, is the `EndFlank` input:

- At 45 degrees the end flank is as gentle as the entry flank. A firm twist back the other way climbs it again, so
  the joint comes apart by hand. Use it for a part that must come off.
- At 90 degrees the end flank is a vertical wall. Turning back pushes the hollow's vertical face flat against the
  bump's vertical face, and the lug cannot climb it. The joint is permanent unless something breaks.
- Values between give a joint that is harder to undo the steeper the flank.

The click force is unproven. No part has been printed yet, so nobody knows how hard the twist is, or whether a
45 degree joint stays shut under vibration. A test print settles it.

## Inputs

| Input | Meaning | Default | Valid range |
| --- | --- | --- | --- |
| `EndFlank` | slope of the bump's end flank from the groove floor, in degrees | 45 | 45 to 90, inclusive |
| `BumpHeight` | how far the bump's ridge stands above the groove floor | 0.7 | 0.65 to 0.9, inclusive |

There are two presets:

| Preset | `EndFlank` | `BumpHeight` | Squeeze | Use |
| --- | --- | --- | --- | --- |
| `DefaultParams()` | 45 | 0.7 | 0.1 | comes apart by hand |
| `PermanentParams()` | 90 | 0.8 | 0.2 | does not come apart |

The squeeze is how far the plastic must give as a lug passes over a bump: `BumpHeight` less the 0.6 mm of free
axial room (0.3 mm between the lug and the groove floor plus 0.3 mm between the lug and the ledge). It must be
positive or there is no click. The range keeps it between 0.05 and 0.3 mm. Below 0.05 mm the print's own
tolerance can erase it. Above 0.3 mm a 10 mm wide PLA lug would have to give more than half its 0.6 mm of axial
room again, which risks cracking a lug or the ledge instead of clicking. The 90 degree preset takes the larger
squeeze because its click must also seat the lug firmly against the vertical face.

Reject a value outside these ranges, or one that is not finite, with an error that names the input and the range.

## Fixed sizes

These sizes do not change with the inputs.

| Name | Value | Meaning |
| --- | --- | --- |
| `BoreRadius` | 12.25 | socket bore radius |
| `BoreDepth` | 15.5 | socket floor below the socket mouth |
| `PlugRadius` | 12 | plug radius |
| `PlugLength` | 14.6 | plug tip below the male host's face |
| `LugRadius` | 17 | lug outer radius |
| `LugHalfWidth` | 5 | half the lug width (lugs are 10 wide) |
| `LugTipHeight` | 3 | height of the lug's straight outer face |
| `Play` | 0.3 | axial room between the lug and the ledge, and between the lug and the groove floor |
| `GrooveRadius` | 18 | groove outer wall radius |
| `SlotHalfWidth` | 5.25 | half the entry slot width |
| `SlotReach` | 17.25 | entry slot outer face, from the axis |
| `SlotDepth` | 13 | entry slot floor below the socket mouth |
| `BumpOffset` | 3 | the bump's ridge, measured from the locked lug's centre plane toward the end wall |
| `BumpInner`, `BumpOuter` | 13, 16.5 | radial extent of the bump |
| `HollowInner`, `HollowOuter` | 12.75, 18 | radial extent of the hollow tool (it opens through the lug's outer face at 17) |
| `ClickGap` | 0.25 | gap between each hollow flank and the matching bump flank, square to the flank |
| `LugRootRadius` | 0.5 | lug root round (the owner's choice; see "Retained sharp corners") |
| `RootOverlap` | 0.1 | how far the lug root round's circle reaches inside the plug circle |
| `SlotInner` | 8 | where the slot's and the groove's outlines close, inside the bore, measured from the axis |
| `PlugRootRadius` | 0.75 | round where the plug meets the male host's face |
| `MouthChamfer` | 1 | 45 degree lead-in chamfer at the socket mouth |
| `FloorRound` | 0.5 | round at the socket floor's rim |
| `SlotRound` | 0.5 | round at the slot's and the groove's outer corners |
| `EdgeChamfer` | 0.5 | 45 degree chamfer on the plug tip and the lug bottom edges |
| `FreeAxialRoom` | 0.6 | `2 * Play` |

Derived sizes, with N measured from the socket mouth (the frame origin, N = 0) and negative into the socket:

- Plug tip: N = `PlugEnd` = -14.6. The lug bottoms are flush with it.
- Groove floor: N = `GrooveFloor` = `PlugEnd` - `Play` = -14.9.
- Lug cone: the lug's top face is the cone N = `LugCone` - r, with `LugCone` = `PlugEnd` + `LugTipHeight` +
  `LugRadius` = 5.4. It runs at 45 degrees from the top of the lug's outer face (r = 17, N = -11.6) in to the plug
  (r = 12, N = -6.6).
- Ledge cone: the groove's ceiling is the cone N = `LedgeCone` - r, with `LedgeCone` = `LugCone` + `Play` = 5.7.
  It runs from the groove's outer wall (r = 18, N = -12.3) in to the bore (r = 12.25, N = -6.55).
- Lug root round centre distance `RootCentre` = `PlugRadius` + `LugRootRadius` - `RootOverlap` = 12.4, and its
  position along the lug, `RootAlong` = sqrt(12.4^2 - 5.5^2) = 11.113505297609752.

## Frame and hosts

`Apply` takes a right-handed frame with origin O and axes U, V and N = U x V.

- O is the centre of the socket mouth, on the female host's top face.
- N points out of the socket, toward the male part. The joint's axis is the line through O along N.
- U points from O toward the first entry slot. The second slot is at -U.
- The female host lies on the -N side of the plane N = 0 and ends at it. The male host lies on the +N side and ends at
  it. The two hosts' faces meet on that plane.

Angles a are measured about N from U toward V. At angle a, the radial direction is e(a) = cos(a) U + sin(a) V and the
tangential direction is t(a) = N x e(a), counterclockwise seen from +N. The slot frames are a = 0 and a = 180. The
lock frames are a = 90 and a = 270. In a slot or lock frame a point is written (e, t), its coordinates along e(a)
and t(a).

`Apply` builds the male part at its locked pose: its lugs sit at a = 90 and a = 270. The entry pose is the male
part turned -90 degrees about the joint's axis, which puts the lugs at a = 0 and a = 180, in the slots.
`EntryTransform(f)` returns that rigid motion. Moving the male part from the entry pose to the locked pose is a
+90 degree turn, counterclockwise from +N.

The hosts must fit the joint, and `Apply` refuses hosts that do not. Read each host's bounding box in the frame:

- The female host covers U and V within +-18.8 (the groove's outer wall plus 0.8 mm of wall), reaches N = -16.3 or
  lower (the socket floor plus 0.8 mm), and its top is at N = 0.
- The male host covers U and V within +-13.55 (the plug's root round plus 0.8 mm), its bottom is at N = 0, and it
  reaches N = 1.8 or higher (the plug sinks 1 mm into it and 0.8 mm of host stays above that).

Use the host's bounding-box bound plus 1e-6 as the tolerance of each check, and name the failed check in the error.

`Apply` needs a document made by `NewDocument`, which admits held facets up to 0.05 mm where Booleans meet (the
conical groove and lug are Boolean results that later Booleans cut against).

## Female geometry

All of it is cut from the female host, except the two bumps, which are added to it.

### Bore

The bore is a solid of revolution about the joint's axis. Its half-section in the plane of (r, N), r from the axis:

1. (0, -15.5), on the axis at the socket floor.
2. (11.75, -15.5), where the floor round starts.
3. A 0.5 round to (12.25, -15.0), centre (11.75, -15.0), tangent to the floor and the bore wall.
4. (12.25, -1), the bore wall.
5. (13.25, 0), the 45 degree mouth chamfer, 1 mm on each side.
6. (13.25, 1), 1 mm past the host's face so the cut opens cleanly.
7. (0, 1).

### Entry slots

At each slot frame (a = 0 and a = 180), a prism from N = -13 to N = +1 whose outline, in (e, t), is:

- The two side lines t = -5.25 and t = 5.25.
- The outer face e = 17.25, joined to each side line by a 0.5 round tangent to both.
- The side lines start at I = (`SlotInner`, -5.25) and (`SlotInner`, 5.25), inside the bore, and a closing line
  e = `SlotInner` joins them. The slot needs no relief for the lug's root rounds (see "Lug roots and the bore").

### Turning grooves

At each slot frame, the groove is the intersection of a plan prism and a chamber of revolution.

The plan prism runs from the groove floor N = -14.9 to N = -5. Its outline, in (e, t) of the slot frame, is:

- The entry side: the slot's side line t = -5.25, from I = (`SlotInner`, -5.25), inside the bore, out to a 0.5
  round.
- The outer wall: the circle r = 18 about the axis, joined to the entry side line and to the end wall line by a 0.5
  round tangent to both.
- The end wall: the line e = -5.25, from that round in to I' = (-5.25, `SlotInner`), inside the bore.
- A closing line from I' back to I, inside the bore. It passes 1.94 mm from the axis.

In the slot frame at a = 0, a lug locked at a = 90 has its leading face on the line e = -5, so the end wall at
e = -5.25 leaves 0.25 mm in front of it.

The chamber is a solid of revolution with the half-section (0, -16), (19, -16), (19, `LedgeCone` - 19), (`LedgeCone`
+ 6, -6), (0, -6). Its slanted side is the ledge cone N = `LedgeCone` - r. The plan prism sets the floor, the outer
wall and the ends. The chamber sets the ceiling.

### Lug roots and the bore

The lug's root rounds (see "Male geometry") are small and sit at the plug's surface, so no female wall needs a relief
for them. The nearest female material to a root round is the vertical edge where a slot's side wall (t = +-5.25)
meets the bore (r = 12.25), at (11.067971810589327, +-5.25) in the slot frame, and the matching edge where the
groove's end wall meets the bore. That edge is 0.25 mm from the plug and from the lug's side. The root round's
circle has its centre C = (11.113505297609752, 5.5) only 0.254 mm from the edge, so the edge lies inside the circle,
in the round's empty side, and the round's arc passes 0.2459 mm from it. The round's farthest point from the axis is
its tangent point on the lug side, at r = 12.1865, still under the 12.25 bore.

### Bumps

At each lock frame (a = 90 and a = 270), a bump: a triangle in the plane of (t, N) at r = 13, extruded outward along
e(a) to r = 16.5. With the groove floor at N = -14.9 and h = `BumpHeight`:

- The ridge is at (t, N) = (3, -14.9 + h).
- The entry flank runs down toward -t at 45 degrees to the floor.
- The end flank runs down toward +t, the end wall side, at `EndFlank` degrees to the floor. At 90 degrees it is
  vertical.
- The base is the line N = -15.2, 0.3 mm below the groove floor, so the bump joins the floor with volume to merge.
  Its corners are (3 - (h + 0.3), -15.2) and (3 + (h + 0.3) / tan(`EndFlank`), -15.2). At 90 degrees the second corner
  is (3, -15.2).

The ridge sits 2 mm short of the locked lug's leading face (t = 5) and 2.25 mm short of the end wall.

### Feature order

Cut the bore. Then, for a = 0 and then a = 180: build the slot prism, build the groove (plan prism, chamber,
intersection), join the groove and the slot into one tool with the groove first, and cut that tool from the host.
Then join the bump at a = 90 and then at a = 270.

Decad refuses to cut the slot after the groove (a chord-tolerance refusal where their facets meet), and cutting
the slot first leaves a 0.081 mm sliver where the slot's and the groove's rounds nearly coincide. Joining the two tools first gives the same shape with no sliver.

## Male geometry

All of it is added to the male host, except the two hollows, which are cut from it.

### Plug

A cylinder of radius 12 from N = -14.6 to N = +1, 1 mm into the male host. Its tip edge, the circle at N = -14.6,
carries a 0.5 mm 45 degree chamfer, which is the plug's lead-in. Join it to the host. Then round the circle where the
plug meets the host's face (N = 0, r = 12) with a radius of 0.75.

### Lugs

At each lock frame (a = 90 and a = 270), the lug is the intersection of a plan prism and a cone of revolution, joined
to the host.

The plan prism runs from N = -14.6 to N = -5.6. Its outline, in (e, t) of the lock frame, is symmetric about the e
axis:

- The lug sides t = -5 and t = 5, from the root round's tangent point S = (11.113505297609752, +-5) out to the outer
  arc.
- The outer arc r = 17 about the axis, from (16.24807680927192, -5) to (16.24807680927192, 5).
- On each side, the lug root round: an arc of radius 0.5 with centre C = (11.113505297609752, +-5.5), tangent to the
  side line at S. The arc turns 60 degrees from S toward the axis and ends at Q = (10.680492595717533, +-5.25), on
  the line t = +-5.25, 0.099 mm inside the plug circle. Its circle crosses the plug circle at (10.8826, +-5.0565),
  27.5 degrees round the arc from S, at 37.58 degrees.
- Two lines t = +-5.25 from Q in to (6, +-5.25), and the line e = 6 between those points. These lie inside the plug.

The five bottom edges of the prism that reach outside the plug (the two root arcs, the two side lines and the
outer arc; each has an end farther than 12 from the axis) carry a 0.5 mm 45 degree chamfer, before the intersection. The bottom edges inside the plug stay
sharp; the plug's own material covers them.

The cone of revolution has the half-section (0, -15.6), (17.5, -15.6), (17.5, `LugCone` - 17.5), (10, `LugCone` - 10),
(0, `LugCone` - 10). Its slanted side is the lug cone N = `LugCone` - r. It sets the lug's top. The plan prism sets the
bottom, the sides, the outer face and the root rounds.

A root round tangent to the plug circle would meet the plug in a tangent contact, and Decad refuses to join along
a tangent contact. The round's circle therefore reaches 0.1 mm inside the plug circle, and the outline turns 37.58
degrees where the two meet. That crease is under the 45 degrees that "Corners and roots" rounds. The overlap must
stay under 0.1414 mm to keep the crease under 45 degrees, and under 0.2832 mm for any of the round to show outside
the plug: at 0.3 mm the whole round lies inside the plug and the lug side meets the plug in a bare 65 degree
corner. Over the 0.4 mm of outline that the section check reads, the round's own 27.5 degrees and the crease add to
65 degrees, so the check reports the root (see "Retained sharp corners").

### Hollows

At each lock frame, a hollow: a triangle in the plane of (t, N) at r = 12.75, extruded outward along e(a) to r = 18.
It opens through the lug's outer face. Its flanks are the bump's flanks moved out by `ClickGap` = 0.25 mm square to
each flank. With the ridge height `Ntip` = -14.9 + h and the end flank angle θ:

- The entry flank is the line N - t = k1, with k1 = `Ntip` - 3 + 0.25 * sqrt(2).
- The end flank is the line t sin θ + N cos θ = k2, with k2 = 3 sin θ + `Ntip` cos θ + 0.25. At θ = 90 it is t = 3.25.
- The apex is where the two flanks meet: t = (k2 - k1 cos θ) / (sin θ + cos θ), N = t + k1.
- The base is the line N = -14.9, 0.3 mm below the lug bottom so the cut opens through it. Its corners are
  (-14.9 - k1, -14.9) and ((k2 + 14.9 cos θ) / sin θ, -14.9).

| Preset | Bump corners and ridge (t, N) | Hollow corners and apex (t, N) |
| --- | --- | --- |
| 45, 0.7 | (2, -15.2), (4, -15.2), (3, -14.2) | (1.9464, -14.9), (4.0536, -14.9), (3, -13.8464) |
| 90, 0.8 | (1.9, -15.2), (3, -15.2), (3, -14.1) | (1.8464, -14.9), (3.25, -14.9), (3.25, -13.4964) |

### Feature order

Chamfer the plug's tip, join the plug, round its root. Then, for a = 90 and then a = 270: build the plan prism,
chamfer its five outer bottom edges, build the cone, intersect them and join the lug to the host. Then cut the hollow
at a = 90 and then at a = 270.

## Fits

Every fit between the two parts, at both poses unless noted:

| Fit | Gap | Class |
| --- | --- | --- |
| Plug to bore | 0.25 radial | Tight |
| Lug side to slot side, and lug face to groove end wall (locked) | 0.25 | Tight |
| Lug root round to the slot side's and groove end wall's edge at the bore | 0.2459 | Tight |
| Lug top to ledge | 0.3 axial, 0.212 square to the 45 degree cones | Tight |
| Lug bottom to groove floor | 0.3 axial | Tight |
| Hollow to bump (locked) | 0.25 square to each flank | Tight |
| Lug outer face to slot outer face (entry) | 0.25 | Tight |
| Lug outer face to groove outer wall | 1.0 | Loose |
| Plug root round to mouth chamfer | 0.354 | Regular |
| Plug tip to socket floor | 0.9 | Loose |

Tight is right for this joint: it is meant to stay together, and a looser fit would let the lugs rattle under the
ledge. The male host's face rests on the female host's face at N = 0. That contact is the joint's axial stop when
the parts are pushed together, not a fit.

The tests prove each gap from the real meshes. The meshes carry held facet bounds of up to about 0.035 mm on the
female and 0.046 mm on the male, so a proof can claim at most the nominal gap less about 0.08 mm. The smallest
nominal gap, 0.212 mm at the cones, therefore proves to about 0.12 mm, not to the 0.2 mm Tight minimum. The tests
prove more than 0.1 mm at both poses, with the male host cut off above N = -0.25 to leave out the resting faces.

## Surface edge finishing and lead-ins

- The plug tip carries a 0.5 mm chamfer and is a lead-in. Its circle bounds the plug end face, which with the lug
  bottoms is a large planar face.
- The lug bottoms' outer edges carry a 0.5 mm chamfer, a lead-in into the slots.
- The socket mouth carries a 1 mm chamfer, the plug's lead-in.
- The slot mouths are not chamfered. Each slot edge on the female host's top face is a run of about 18 mm, under the
  20 mm a long edge needs, and the lugs' own chamfers guide them in.
- The hollow's edges stay sharp: a chamfer or round there would cut the engagement of the 90 degree flank (see
  "Retained sharp corners").
- The demo hosts' large faces carry 0.5 mm chamfers (see "Demo").

## Sketch constraints

Every sketch is anchored at its own origin, which lies on the joint's axis or on a frame line through it, and is
constrained with geometric and dimensional constraints. Each reports `sketch.FullyConstrained` with DOF 0, no
redundant constraints and no conflicts, for both presets. `steps.md` lists the constraints of each sketch.

## Demo

`BuildDemo` builds two 56 by 56 mm square blocks at the world frame (U = X, V = Y, N = Z):

- The female block spans N from -22 to 0. All twelve of its edges carry a 0.5 mm chamfer. Its four sides are 56 by 22
  mm, so they are large faces, and all of its edges are long.
- The male block (the flange) spans N from 0 to 8. Its eight edges around the two 56 by 56 faces carry a 0.5 mm
  chamfer. Its four vertical edges are 8 mm long, under the 20 mm a long edge needs, and stay sharp.

The chamfers are cut before `Apply`. `Apply` then shapes both blocks at the world frame. The female block goes in the
container `Socket Blocks` and the male block in `Plug Blocks`.

## Print orientation and corners

Print the female block on its bottom face (N = -22 on the bed). Print the male block on its flange's top face
(N = 8 on the bed), with the plug pointing up. Neither needs support:

- The female's overhangs are the ledge cone at 45 degrees and the bore's mouth chamfer, which opens upward.
- The male's lug tops are the 45 degree lug cone, which faces down toward the bed. The lug bottoms, the hollows and
  the bump flanks print as the top of the part.

### Retained sharp corners

- The lug roots are rounded at 0.5 mm, below the radius the "Stressed roots" rule asks for: half the lug's 10 mm
  width, 5 mm. This is the owner's choice, to keep the round 5 shape, in which the lug's sides run straight into the
  plug. A 5 mm round would reach past the slot's side walls and need reliefs cut into the female. How strong the
  0.5 mm root is stays unproven until a test print.

- The groove floor's rim, where the groove floor meets its outer wall, its end wall and its entry side, stays sharp.
  Decad refuses the 0.5 round there: the plan prism's corner rounds are 0.5 too, and where a 0.5 round at a vertical
  corner meets a 0.5 round along the floor, Decad needs the corner arc's end points to sit exactly 0.5 from its
  centre, which no point on a circle off the axes can do in floating point. This is a refusal to fix in Decad, not a
  choice. It is a corner between layers, which the section check does not read.
- The bump and the hollow keep sharp corners. They are the engagement edges of the click: rounding either would cut
  the 90 degree flank's engagement (0.5 mm at the permanent preset, the ridge height less the 0.3 mm floor gap). The
  bump's two radial ends, at r = 13 and r = 16.5, are sharp flat faces, and so is the hollow's inner end at r =
  12.75.
- The groove's end wall meets the ledge cone along a sharp slanted edge, and the lug's leading face meets the lug
  cone along a matching sharp edge. They are a mating pair kept sharp: rounding the female edge needs a round on the
  lug edge too, and Decad cannot round an edge of a Boolean result.

The sections at the middle of each run of layers miss the click and most of the cones, because the outline changes inside
one run there. The tests also cut the female at z = -14.5 (through the bumps) and z = -10 (through the grooves under
the ledge), and the male at z = -14 (through the hollows) and z = -10 (through the lugs under their cone). They find
these listed corners:

- Female, z = -10 and z = -7.45: where each groove's end wall meets the ledge cone, at (-5.25, 14.8) and (5.25,
  -14.8) at z = -10 and at (-5.25, 12.06) and (5.25, -12.06) at z = -7.45. These are the mating pair above.
- Female, z = -14.5: both radial ends of each bump, at (-3, 13), (-3, 16.5), (3, -13) and (3, -16.5). There the
  bump's section is under 0.8 mm wide, so its ends read as sharp tips.
- Male, z = -14: the hollow's inner end, at (-3.2, 12.75) and (3.2, -12.75).
- Male, at every height through the lugs: each lug root, at (+-5.06, 10.88) and (+-5.06, -10.88), where the 0.5 mm
  round and the 37.58 degree crease read as one 65 degree turn. These are the owner's 0.5 mm roots above.

The tests also excuse two readings that are not sharp corners, each only where the mesh produces it:

- A 0.5 mm slot or groove round can read just over the 50 degree limit on the female's 0.034 mm mesh. Which round
  does depends on where the mesh's chords fall.
- The slot's side wall and the groove's entry-side wall both lie on t = -5.25. Where they meet under the ledge cone,
  at about (14.8, -5.25) and (-14.8, 5.25) at z = -10 and (12.06, -5.25) and (-12.06, 5.25) at z = -7.45, their
  meshes sit up to 0.003 mm apart, and the step reads as a corner.

## Look-alike parts, fasteners and collars

The feature has none. The two blocks differ by shape, and no bought part is involved.

## Validation

Reject a nil context, document or host, an invalid frame, and inputs outside the ranges above. Reject hosts that do
not fit the joint, with the reason in the error. A Decad refusal comes back wrapped with the step that failed.

## Representative cases

| Case | `EndFlank` | `BumpHeight` |
| --- | --- | --- |
| default (releasable) | 45 | 0.7 |
| permanent | 90 | 0.8 |
| lowest bump | 45 | 0.65 |
| steepest, tallest | 90 | 0.9 |
| between | 60 | 0.75 |
