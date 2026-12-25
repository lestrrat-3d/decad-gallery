# Cube puzzle

## Purpose

Construct a 3x3 twisty cube puzzle, 57 mm overall (19 mm layer pitch), printed in PLA, from exact Decad bodies: 8 corner
pieces, 12 edge pieces and 6 center pieces that turn on a concentric spherical shell, one printed core inside, six
center stacks (sleeve, bolt, nut) and 54 colored tiles. The pieces keep the proportions of a known printed cube: flat
sided blocks, R3 rounds on the visible faces, R5 (corner, edge) and R6 (center) inner rounds that ease turning, and
concentric spherical bearing shells. The model fixes the defects of that cube:

- Its corner foot was asymmetric. The short side collided with a center stem in layer turns at 30 to 60 degrees.
- Its mushroom center head (R5.5) could not pass the R5.0 tongue opening, so a center could not go in last.
- It had about 1.4 mm of radial slop and no inward stop.
- It had no assembly order, and its colored tiles fitted poorly.

Success is checked by the model's tests, never by eye:

- Every piece is built from real Decad bodies, and the three raw blocks match the Decad reference volumes (corner
  5769.8229, edge 5825.8269, center 5722.8650 mm^3).
- All parts clear each other in the assembled pose by their fit class. Layer turns about X, Y and Z clear continuously
  through a quarter turn. Radial play is 0.9 mm at the defaults and at most 1.2 mm at the `RadialClearance` maximum.
- A straight-line assembly order exists and is proven. A center goes in last and comes out first, from outside, and
  disassembly is the exact reverse path.
- Every piece is retained (outward witnesses), and the core stops every foot and tongue inward in every state.
- Every printed part passes `internal/cornercheck` with only the corners "Retained sharp corners" lists, plus the
  overhang check and the wall check, in its print orientation.
- Fasteners are only M2 bolts and M2 nuts from `models/fastener`. There are no springs, no other metal and no glue.
- The core is a parameter: a sphere bearing core "K" (default) or a printed spider "S".

Out of scope: magnets, springs, glue, any pitch other than 19 mm, multi-material inlay tiles (a user may still slice a
tile together with its piece) and writing decad changes in this model. Decad changes have their own designs. A Decad
refusal is fixed in Decad, never worked around here; the J1 round box and MAX's sharp J1 are recorded known decad
gaps (see "Junction rounds").

All lengths are in millimeters and all angles in degrees.

### Junction rounds: J1, J2 and J3 rounded

The model has three concave junctions ("junction blends"):

- J1: on the corner piece, where the R5 rounds of the corner column rise from the foot's `Rout` sphere. Above
  `InnerRound` 5.82 at `Rout` 22.90 (case MAX, `InnerRound` 6) the column's cylinders lie wholly outside `Rout`, so
  J1 is one closed edge between `Rout` and the corner sphere, with no cylinder or flat edges.
- J2: on the edge piece, where each tongue slab face `|x| = TongueHalfWidth` meets the lobe underside (`Ru` sphere).
- J3: on the edge piece, where each tongue neck face (`y = -9.75`, `z = -9.75`) meets the arm top on the `Rout` sphere.

J1 is rounded at `CornerRootRound` 0.5 by one `Fillet` on the corner core wherever it is the six-edge loop and the
parameters lie in the J1 round box: `InnerRound` at most `J1MaxInnerRound` 5.08 and `RadialClearance` at most
`J1MaxRadialClearance` 0.54 (`J1Rounded`). Outside the box J1 stays the sharp six-edge loop (case RI55, `InnerRound`
5.5), because decad refuses the round at some grid points outside the box with one of four messages (a known decad
gap): the sphere chain's "flat member ... is too short at radius 0.5 to build", its "ball of radius 0.5 touches the
corner sphere ..., which is built only above radius ...", its "ball meets the corner sphere", and its "window on face
7 leaves no margin". The box is the largest rectangle of a probe grid (`RadialClearance` 0.45 to 0.60 by 0.01,
`InnerRound` 5.00 to 5.24 by 0.02) in which every point rounds J1, one grid step inside the last such points. Many
`InnerRound` values fail earlier, in "corner block inner round", with or without J1 (another known decad gap): on the
grid 5.04, 5.06, 5.12, 5.14, 5.20 and 5.22, and off the grid most values tried (5.015, 5.03, 5.065, 5.075, 5.079),
with "a three-edge sphere needs the circular wall's recorded radius to equal the fillet radius; the held radii are
5.0300000000000011 and 5.0300000000000002 mm" or "the offset drops a section feature". MAX's closed J1 edge stays
sharp: decad has no blend for an edge between two spheres.

J2 is rounded by one `Fillet` of both arcs on the edge core, at `LobeRound`: `LobeRootRound` 0.5, or
`LobeRootRoundWide` 0.55 where the 0.5 round would end less than 0.05 past the arm corner W (the point where the slab face's
landing line on the R5 plan round meets `Rout`). The setback depends almost only on `RadialClearance`: 0.55 is chosen
for `RadialClearance` above about 0.556, whatever `SideClearance` is. At MAX (`RadialClearance` 0.60) the 0.5 round
ends only 0.0015 past W. That is closer than decad can separate two held points, so decad refuses it; the 0.55 round
ends 0.071 past W. Every other test case takes 0.5.

J3 is rounded at `ArmRootRound` 0.8 by one `Fillet` of its six edges on the edge core, after J2 (decad builds the chain's
end on the slab face only where J2's round carries the R5 cylinder past the slab face). The radius is a root rounded
below half its section (see "Rounds below half their section"). Decad builds it with `IsSolid` true, and the pockets
cut, at every setting measured where the edge block and J2 build: DEF, MIN, SIDE, MAX and RI55; `InnerRound` 5.0 to 6.0
at the default clearances; `RadialClearance` 0.45 to 0.60 (including the J2 near-tie point 0.556) with `SideClearance`
0.45 and 0.60 at `InnerRound` 5.0; and the corners of the J1 round box. Many other settings fail earlier, in "edge
block inner round" or in J2. Where decad refuses J3 the model returns decad's error, as it does for J2 and the block
rounds, and never works around it. `JunctionMargin` and the `InnerRound` floor of 5.0 keep the layout J2 and J3 need.

| Body | Count | Placement | Print |
| --- | --- | --- | --- |
| Corner piece | 8 | canonical piece at the `(-,-,-)` octant, rotated copies elsewhere | one visible face on the bed |
| Edge piece | 12 | canonical piece along X at `y, z < 0`, rotated copies | one visible face on the bed |
| Center piece | 6 | canonical piece on `-Z`, rotated copies | visible face on the bed |
| Tile | 54 | one canonical tile copied into every pocket | visible face on the bed |
| Center sleeve | 6 | one per center axis | flange top on the bed |
| M2 x 18 bolt, M2 nut | 6 each | one stack per center | bought |
| K core (default) | 2 hemispheres, 2 keys | core centered on the origin | seam face on the bed; keys on end |
| K joint bolts and nuts | 2 M2 x 25 bolts, 2 nuts | through the hemispheres | bought |
| S core (`CoreSpider`) | 1 spider | replaces K | -Z seat on the bed |

The test cases build these rounds:

| Case | Settings | J1 | J2 | J3 |
| --- | --- | --- | --- | --- |
| DEF | Defaults | R0.5 | R0.5 (ends 0.175 mm past the arm corner) | R0.8 |
| SPIDER | Defaults, spider core | R0.5 | R0.5 (as DEF) | R0.8 |
| MIN | Every minimum | R0.5 | R0.5 (as DEF) | R0.8 |
| SIDE | Defaults, `SideClearance` 0.60 | R0.5 | R0.5 (ends 0.171 mm past the arm corner) | R0.8 |
| RI55 | Defaults, `InnerRound` 5.5 | Sharp: above `J1MaxInnerRound` 5.08, outside the J1 round box | R0.5 (ends 0.175 mm past the arm corner) | R0.8 |
| MAX | Every maximum | Sharp: one closed edge that Decad cannot round yet (and outside the J1 round box) | R0.55: a 0.5 round would end 1.5 µm past the arm corner, and Decad refuses it | R0.8 |

## Local frame and vocabulary

- The cube center is the origin. +X, +Y, +Z are the cube's face axes.
- Canonical pieces: the corner at the `(-,-,-)` octant, the edge along X at `y, z < 0`, the center on `-Z`.
- "Axial" `a` is the distance from the origin along a center's outward axis. "Radial" is distance from the origin.
- `Ball(r)` is a full revolve of a semicircle, a sphere of radius `r` at the origin. `Box[x0,x1]x[y0,y1]x[z0,z1]` is an
  extruded rectangle. `RevolveX(...)` is a full revolve about the X axis. `Rin`, `Ru`, `Rout` and `RK` are spheres.
- A "piece" is a corner, edge or center block with its feet, tongues and shell cuts. A "stack" is a center's sleeve,
  bolt and nut.
- The README's [Parts and names](README.md#parts-and-names) section shows each named feature of the printed parts on a
  numbered diagram.

## Inputs, defaults and limits

| Field | Default | Valid range | Meaning |
| --- | ---: | --- | --- |
| `Core` | `CoreSphere` | `CoreSphere`, `CoreSpider` | core architecture K or S |
| `RadialClearance` | 0.45 | 0.45 to 0.60 | `Ru - Rout` and `Rin - RK` |
| `SideClearance` | 0.45 | 0.45 to 0.60 | `FootPlane - TongueHalfWidth` |
| `FaceRound` | 3.0 | 2.5 to 3.0 | visible-face loop round `rf` |
| `InnerRound` | 5.0 | 5.0 to `min(6.0, rf + 3.0)` | corner and edge inner round `ri` |
| `CenterInnerRound` | 6.0 | `rf + 1.0` to `rf + 3.0` | center plan round `rc` |
| `CenterRadialGap` | 0.25 | 0.25 to 0.40 | center bore to sleeve journal, radial |
| `CenterAxialGap` | 0.25 | 0.25 to 0.40 | center tube end to seat, and center shoulder to sleeve flange |
| `TileBead` | 0.12 | 0 to 0.20 | snap bead height; 0 builds a plain press fit |

- A field fails when `!(v >= lo - 1e-9 && v <= hi + 1e-9)`, which also rejects NaN and infinities. Every inequality in
  validation and derivation takes this 1e-9 tolerance in the permissive direction. Computed values such as `Ru - 0.30`
  are never compared exactly. An unknown `Core` is an error. Every message starts `cubepuzzle: ` and names the field.
- Range limits: a pocket stays inside the flat region with 0.5 or more of margin (`rf <= 3.0`, `rc <= rf + 3.0`,
  `ri <= rf + 3.0`). A loop fillet needs arcs larger than its radius (`rc >= rf + 1.0`; `ri >= 5.0` is above
  `rf + 1.0`, because `rf <= 3.0`). Fit ranges add 0.10 (Regular) or 0.05 (Tight) to the gallery fit minimum for the
  mesh bound of every Boolean result.
- Junction layout. The edge's slab face `|x| = w` (w is `TongueHalfWidth`) must land on the edge's R5 plan round, not on
  the flat beside it, so that J2 and J3 keep their topology. `JunctionMargin = w - (EdgeHalfLength -
  InnerRound)` must be at least 0.15. It is 0.30 at the defaults and at the minimum case, 0.15 at `SideClearance` 0.60
  with `InnerRound` 5.0 (case `SIDE`), and 1.15 at the maximum case. Within the ranges it always holds. The check
  guards later range changes. This is why the `InnerRound` floor is 5.0 and not `rf + 1.0`.

## Fixed dimensions

| Name | Value | Meaning |
| --- | ---: | --- |
| `Pitch` | 19.0 | layer pitch |
| `HalfSize` | 28.5 | cube half-width (57.0 overall) |
| `CornerInner` | 10.0 | corner block inner faces at `|x|, |y|, |z| = 10.0` |
| `EdgeHalfLength` | 9.25 | edge and center blocks span `+-9.25` across their layer |
| `LayerInner` | 9.75 | edge and center block inner faces |
| `Rin` | 21.0 | inner face of feet and tongues |
| `Ru` | 23.5 | underside of every block |
| `FootPlane` | 5.0 | corner foot boundary planes, all three |
| `FootRound` | 2.0 | round of the foot octant's three meeting edges |
| `TongueTip` | 5.0 | tongue tip plane distance from the face axis |
| `CenterTubeRadius` | 4.5 | center tube outer radius |
| `CenterCut` | 22.0 | center block kept only at `a >= 22.0` |
| `Seat` | 15.0 | axial position of each core seat face |
| `KBoreRadius` | 4.95 | K bore radius (tube 4.5 + 0.45) |
| `SleeveJournalRadius` | 2.2 | sleeve journal radius |
| `SleeveFlangeRadius` | 3.2 | sleeve flange radius |
| `SleeveFlangeStart` | 22.6 | flange underside, axial |
| `SleeveTop` | 25.8 | flange top = bolt head top, axial |
| `TileThickness` | 2.0 | tile thickness |
| `TileHalf` | 5.65 | tile half-width (11.3 square) |
| `TileCornerRadius` | 2.4 | tile plan corner radius |
| `TileTopChamfer` | 0.3 | chamfer of the tile's visible-face loop |
| `PocketHalf` | 5.70 | pocket half-width: tile plus 0.05 press-fit gap |
| `PocketCornerRadius` | 2.45 | pocket corner radius |
| `PocketDepth` | 2.05 | pocket depth: tile plus 0.05 floor gap |
| `BeadLevel` | 0.6 | bead and groove center height above the tile's floor-facing face |
| `CounterboreRadius` | 3.65 | center counterbore: flange 3.2 plus 0.45 |
| `CenterBoltLength` | 18 | M2 x 18 |
| `JointBoltLength` | 25 | M2 x 25 (K only) |
| `CornerRootRound` | 0.5 | J1 round radius: the corner column's root on `Rout` |
| `LobeRootRound` | 0.5 | J2 round radius: the edge's slab face to the lobe underside |
| `LobeRootRoundWide` | 0.55 | J2 round radius where `LobeRootRound` would end less than 0.05 past the arm corner W |
| `ArmRootRound` | 0.8 | J3 round radius: the edge's neck face to the arm top on `Rout` |
| `J1MaxInnerRound` | 5.08 | J1 round box: largest `InnerRound`; above it J1 stays sharp |
| `J1MaxRadialClearance` | 0.54 | J1 round box: largest `RadialClearance`; above it J1 stays sharp |
| `ChainTolerance` | 0.01 | document chain tolerance |

Pocket margin: the center face's flat region is `+-(9.25 - rf)` with corner radius `rc - rf`. Corner and edge flat
regions are larger. A 5.70 pocket with R2.45 corners lies at least 0.55 inside every flat region at the defaults
(`9.25 - 3.0 - 5.70` along a side; 0.55 across the corner). Derivation checks the margin, 0.5 or more, for every
parameter case.

## Derived values

| Value | Formula | Default |
| --- | --- | ---: |
| `Rout` | `Ru - RadialClearance` | 23.05 |
| `RK` | `Rin - RadialClearance` | 20.55 |
| `TongueHalfWidth` `w` | `FootPlane - SideClearance` | 4.55 |
| `CenterBoreRadius` | `SleeveJournalRadius + CenterRadialGap` | 2.45 |
| `CenterBoreTop` | `CenterBoreRadius + 0.4` | 2.85 (3.0 at the maximum case) |
| `CenterTubeEnd` | `Seat + CenterAxialGap` | 15.25 |
| `CenterShoulder` | `SleeveFlangeStart - CenterAxialGap` | 22.35 |
| `PocketFloor` | `HalfSize - PocketDepth` | 26.45 |
| `TileUnderside` | `HalfSize - TileThickness` | 26.5 |
| `HeadToTileGap` | `TileUnderside - SleeveTop` | 0.70 |
| `JointTilt` | `asin(7.5 sqrt(2) / RK)` in degrees | 31.07 (31.33 at the maximum case) |
| `BluntRadius` | `3.2 / cos(JointTilt) + 0.6` | 4.336 (4.346 at the maximum case) |
| `JunctionMargin` | `w - (EdgeHalfLength - InnerRound)` | 0.30 |
| `J1Rounded` | the column's plan-round cylinders meet `Rout` (steps.md, corner step 4: `d > 0`) and the J1 round box holds (`InnerRound` <= `J1MaxInnerRound`, `RadialClearance` <= `J1MaxRadialClearance`) | true (false at MAX and RI55) |
| `LobeRound` | `LobeRootRound`, or `LobeRootRoundWide` where the J2 round would end less than 0.05 past W (steps.md, `Derive`) | 0.5 (0.55 at the maximum case) |

- Center bolt tip: `a = SleeveTop - 2.0 - 18 = 5.8`. Center nut cavity: `a` from 11.0 to 13.0.
- Derivation checks `CenterBoreTop <= SleeveFlangeRadius - 0.2` (1e-9 rule), so the center shoulder overlaps the sleeve
  flange underside radially by 0.2 or more in every case. `JointTilt` and `BluntRadius` are zero for `CoreSpider`.
- Derivation returns an error, never a panic, for any inconsistent case. It also carries the six center sites and the
  two joint sites (see "Fasteners"), the eight corner sign vectors, the twelve edge directions and the six center axes.
- Radial play at the defaults is `0.45 + 0.45 = 0.90`; at the `RadialClearance` maximum it is `0.60 + 0.60 = 1.20`.
  The piece shell between `Rin` and `Ru` is 2.5 thick (feet and tongues occupy `Rin` to `Rout`, 2.05 thick at the
  defaults), and the core sphere `RK` is `Rin - RadialClearance`.

## Construction and feature order

### Rules for every piece

- No shared surfaces. Two operands of one Boolean never share a coplanar face, a concentric sphere of the same radius,
  an edge lying on the other's face, or a tangent contact. Where a face must continue across operands, one operand
  alone produces it and the other extends at least 0.3 mm past it into material or air. `steps.md` repeats the overlap
  amounts for every Boolean.
- Sphere-like cutters are revolves. A sphere is a full `Revolve` of a semicircle. A cutter that is a sphere with cones
  near given planes is one `Revolve` about the planes' common normal axis.
- An inside corner in a revolve profile that "Corners and roots" needs rounded is a tangent arc in the same sketch,
  never a separate `Fillet` on a mesh result.
- Every sketch is fully constrained (`sketch.FullyConstrained`, DOF 0, no redundancy, no conflict) and verified before
  use. Build one canonical corner, edge, center and tile, then place copies.

### Raw blocks

Each block is a rectangle extrude with plan-corner sketch fillets, a partial R`ri` chain fillet, then one R`rf`
fillet over the complete visible-face loops. Blocks are built in a local frame and moved by a pure translation `T`.

| Block | Local box | Step 1: sketch and extrude | Step 2: fillet R`ri` | Step 3: fillet R`rf` | `T` |
| --- | --- | --- | --- | --- | --- |
| Corner | `[0,18.5]^3` | rectangle `[0,18.5]^2` at z = 0, plan corner `ri` at `(18.5,18.5)` only, extrude 18.5 | top chain: line along Y at `(18.5,0,18.5)`, arc ending `(18.5,18.5-ri,18.5)`, line along X at `(0,18.5,18.5)` | three complete loops of faces `y=0`, `z=0`, `x=0` (with the step-2 arcs) in one call | `(-28.5,-28.5,-28.5)` |
| Edge | x `+-9.25`, y, z `[0,18.75]` | rectangle x `+-9.25`, y `[0,18.75]` at z = 0, plan corners `ri` at `(+-9.25,18.75)`, extrude 18.75 | top chain: line along Y at `(9.25,0,18.75)`, arc, line along X, arc, line along Y at `(-9.25,0,18.75)` | complete loops of faces `y=0` and `z=0` in one call | `(0,-28.5,-28.5)` |
| Center | x, y `+-9.25`, z `[0,18.75]` | rectangle `+-9.25` at z = 0, all four plan corners `rc`, extrude 18.75 | none | outer loop of the extrude's start cap | `(0,0,-28.5)` |

- At the default rounds the volumes equal the references within the mesh bound plus 5e-4. Other radii have no
  reference; they must build and pass every other check.
- The corner block's inner faces lie at `-10` and the edge and center blocks' inner faces at `-9.75`. The corner face
  gap is 0.75 to the edge block and the edge-to-center gap is 0.5.

### Corner piece (canonical `(-,-,-)`)

```
FootOct  = Box[-40,-5]^3 with its three edges meeting at (-5,-5,-5) filleted FootRound (one fillet call)
FootBlob = FootOct intersect Ball(Rout)
Core     = (CornerBlock union FootBlob) - Ball(Rin)
Rounded  = Fillet(Core, J1 edges, CornerRootRound)          (one call)
Corner   = Rounded - TilePocketTools(3 faces)
```

- `FootOct`'s far faces at -40 lie outside `Ball(Rout)`, so they never appear.
- The foot is symmetric under the corner's three-fold axis, so every corner twist presents 5.0 to every face axis.
- Junction J1 (where the column's R5 rounds rise from the foot's `Rout` top) is rounded at `CornerRootRound` 0.5 before
  the pockets are cut, wherever `J1Rounded` holds. Bed-parallel sections read the round at a slant where the J1 loop
  runs nearly parallel to the bed; those readings are listed ("Retained sharp corners"). Outside the J1 round box
  J1 stays the sharp six-edge loop, and at MAX it is one closed edge between `Rout` and the R6 corner sphere that
  stays sharp. Both are listed under "Retained sharp corners" and "Unread corners".
- Bed-parallel sections read the foot-plane and `Rout` edges as tips low on the foot. They are listed as retained
  corners, with no geometry change.

### Edge piece (canonical along X, `y, z < 0`)

```
w        = TongueHalfWidth
ArmBlob  = Box[-(w+1), w+1] x [-24, -4] x [-24, -4] intersect Ball(Rout)
SlabBox  = Box[-w, w] x [-40, -TongueTip] x [-40, -TongueTip], with both tip-face loops rounded R0.75
BarrelX  = RevolveX(profile of "Barrel profile" below)
S        = BarrelX - SlabBox
Core     = ((EdgeBlock union ArmBlob) - S) - Ball(Rin)
Rounded  = Fillet(Core, J2 arcs, LobeRound)                (one call)
Edge     = Rounded - TilePocketTools(2 faces)
```

Barrel profile, in (x, rho) with rho the distance from the X axis. `rhoE = sqrt(Ru^2 - 9.25^2)` is 21.603, and `xA` is
where the circle meets the 45 degree line below (8.540 at the defaults).

- A circle of radius `Ru` centered at the origin, drawn as a whole circle so Decad records `Ru` exactly.
- The axis line `rho = 0` across the whole circle, from `x = -(Ru + 1)` to `Ru + 1`.
- Two vertical lines `x = +-9.75` from the axis up to the cone lines' outer ends.
- Two 45 degree cone lines, one per side. The right one runs through `(9.25, rhoE + 1.0)` with slope +1 from the circle
  crossing at `xA` out to `(9.75, rhoE + 1.5)`, and extends 1 mm past the circle into the circle's inside. The left
  one is its mirror image.
- The profile is the union of three regions: the upper half disc between `x = +-9.75`, and the two small regions between
  the circle, a cone line and a vertical line. The union is the region under the larger of the circle and the cone
  lines.

Result of the Boolean order:

- The block outside `Ru` stays (the lobes). Inside `Ru` only the slab `|x| <= w` stays: the neck, whose faces are the
  block's own inner faces `y, z = -9.75`. The arms are the slab intersected with the shell `[Rin, Rout]`, with `y` or
  `z` in `[-9.75, -5]`, and the tips lie at `-TongueTip`.
- No shared surfaces: `ArmBlob`'s planes at `|x| = w + 1` and at `y, z = -4` lie 1.0 past `SlabBox`'s `|x| = w` and
  `-TongueTip`. `BarrelX`'s planes at `|x| = 9.75` lie 0.5 outside the block's `+-9.25` faces. `Ball(Rout)` and
  `BarrelX` (radius `Ru`) are distinct spheres.
- The cone lines blunt the acute tip where the `Ru` cut meets the block's slab faces `x = +-9.25` (51.9 degrees in a
  print-plane section at the defaults). The cut leaves a flat of 0.8 or more in that section. The cone only removes
  material.
- Junction J2 (slab side to lobe underside) is rounded at `LobeRound` before the pockets are cut. Bed-parallel
  sections read the round at a slant; those readings are listed ("Retained sharp corners"). Junction J3 (neck face to
  arm top) is rounded at `ArmRootRound` after J2, and is read the same way.
- Each tongue tip's two side edges are rounded on the slab primitive before the sphere cuts. The extra loop edges at
  -40 and their rounds stay at coordinate magnitude at least 39.25, outside `Rout`. The shared edge and its round
  have `abs(x) <= 4.55` and `abs(y), abs(z) <= 5.75`, so their radius is below 9.4, inside `Rin = 21`. The tip's
  `Rin` and `Rout` edges await Decad support for fillet edges ending on spheres.
- Bed-parallel sections read the slab-face and `Rout` edges of the tongue as tips low on the arm. They are listed as
  retained corners.

### Center piece (canonical on `-Z`)

```
rhoC         = sqrt(Ru^2 - CenterCut^2)                           (8.261)
F            = (5.0, sqrt((Ru - 0.5)^2 - 25))                     (5.0, 22.450): root round center, in (rho, a)
CenterCutter = RevolveZ(profile in (rho, a): (0, 9.0) -> (14.0, 9.0) -> (14.0, CenterCut) -> (rhoC, CenterCut)
               -> arc of the Ru circle (center origin) inward and up to (Ru/(Ru - 0.5)) F  (5.109, 22.938)
               -> arc R0.5 about F, tangent to both neighbours, to (4.5, F.a)
               -> (4.5, CenterTubeEnd + 0.6) -> (3.9, CenterTubeEnd) -> (0, CenterTubeEnd) -> close)
Bores        = RevolveZ(profile: (0, 14.0) -> (CenterBoreRadius, 14.0) -> (CenterBoreRadius, CenterShoulder - 0.4)
               -> (CenterBoreTop, CenterShoulder) -> (CounterboreRadius, CenterShoulder)
               -> (CounterboreRadius, PocketFloor + 0.5) -> (0, PocketFloor + 0.5))
Center       = ((CenterBlock - CenterCutter) - Bores) - TilePocketTool(1 face)
```

- `CenterCutter` is one revolve that holds everything the center is not inside the block: below the tube end, outside
  the tube, below the `Ru` sphere and below `CenterCut`. The root round is a sketch fillet inside one profile, not a
  tangent contact between operands. No shared surfaces: its bottom (a = 9.0) lies 0.75 below the block's inner face
  (9.75), its outer cylinder (rho 14.0) lies outside the block's plan corners (13.08 at most), and its plane
  `a = CenterCut` is no block face.
- `CenterCut` removes the knife-edge slivers that the `Ru` sphere would leave around the R6 corners, between `a = 20.97`
  and `21.6`. It leaves a wall of 0.98 or more at the cap sides. The edge where that plane meets the `Ru` sphere is a
  convex material edge of 159 degrees.
- The tube and cap root (air angle 79 degrees, total turn 101 degrees) is an R0.5 round, tangent to the tube wall and to
  the `Ru` sphere. It opens upward in print, as "Corners and roots" requires. The round keeps 0.449 from the edge
  tongue-tip corner (rho 5.0, a 22.50 on `Rout`; the corner is 0.051 from F), 0.001 under the 0.45 nominal and above
  the 0.35 Regular requirement. "Part fits" lists it as an exception.
- The bore-top 45 degree chamfer has leg 0.4. The shoulder flat spans rho `CenterBoreTop` to 3.65 and overlaps the
  flange underside (rho 2.7 to 3.2) over rho 2.85 to 3.2 at the defaults and 3.0 to 3.2 at the maximum case, so the
  shoulder-to-flange gap is exactly `CenterAxialGap` and the total axial play is `2 CenterAxialGap` (0.50).
- The chamfer clears the sleeve's R0.5 journal and flange round by 0.29 or more at the defaults and 0.50 at the maximum
  case. The tube-end outer chamfer (leg 0.6) clears the K bore floor round by 0.566.
- The center turns on the sleeve journal (gap 0.25). The tube in the K bore (0.45) and the counterbore around the
  flange (0.45) do not touch.

### Tiles and pockets

Let `s` be the signed distance outward from the tile outline `L` (a rounded square `+-5.65` with R2.4 corners) and `h`
the height above `BeadLevel` (tile: above the tile's floor-facing face; pocket: above `PocketFloor + 0.05`).

- **Tile** (canonical: floor-facing face on z = 0, visible face on z = 2.0): an extrude of `L`, height 2.0, with the
  visible-face loop chamfered `TileTopChamfer`.
- **Bead** (`TileBead = b > 0`): the region `s <= b` and `s + |h| <= b + 0.05` (a 90 degree V ridge with a 0.1 flat band
  at the apex). Build it as one plate: an extrude of `L` offset by `b`, with caps at `|h| = b + 0.05 + 0.3`, both cap
  loops chamfered `b + 0.3` (equal setback). The chamfers meet the caps at `s = -0.3`, 0.3 inside the tile, so no plate
  edge lies on the tile wall. Union the plate with the tile.
- **Pocket tool**: an extrude of `L` offset by 0.05 (`+-5.70`, R2.45) from 1.0 above the face to `PocketDepth` below it.
- **Groove** (`b > 0`): the bead grown by 0.05 along every normal: the region `s <= b + 0.05` and `s + |h| <= b +
  0.1207` (0.1207 is `0.05 + 0.05 sqrt(2)`). Build it as one plate: `L` offset by `b + 0.05`, caps at `|h| = b +
  0.4207`, both cap loops chamfered `b + 0.35` (equal setback). The chamfer runs from the wall at `|h| = 0.0707` to the
  cap at `s = -0.30`, inside the pocket void. Union the plate with the pocket tool. The bead-to-groove gap is 0.05 at the
  band and along both flanks.
- **Pocket centers** (canonical frames, on each visible face): corner faces `x = -28.5` at `(y, z) = (-19.25, -19.25)`,
  `y = -28.5` at `(x, z) = (-19.25, -19.25)`, `z = -28.5` at `(x, y) = (-19.25, -19.25)`. Edge faces `z = -28.5` at
  `(x, y) = (0, -19.125)` and `y = -28.5` at `(x, z) = (0, -19.125)`. Center face `z = -28.5` at `(0, 0)`. Pocket
  sides run parallel to the face edges.
- Fit: a press fit, 0.05 per side and 0.05 at the floor. The bead snaps into the groove. The 0.3 chamfer on the tile's
  visible-face edge leaves a small V groove against the pocket wall, the pry point for removing a center tile. Pockets
  have no scallop.

### Center sleeve (one per axis)

A revolve about the center axis, profile in (rho, a):

```
(1.3, 15.0) -> (2.2, 15.0) -> (2.2, 22.1) -> arc R0.5 tangent to both, center (2.7, 22.1), to (2.7, 22.6)
-> (3.2, 22.6) -> (3.2, 25.8) -> (2.2, 25.8) -> (2.2, 23.8) -> (1.3, 23.8) -> close to (1.3, 15.0)
```

- Journal rho 2.2 (wall 0.9), flange rho 3.2 from 22.6 to 25.8 (3.2 long), head pocket rho 2.2 and 2.0 deep (1.2 of
  material under it), bore rho 1.3 (M2 clearance 2.6). The journal and flange inside corner opens upward in print
  (flange on the bed), so it is an R0.5 round.
- The head pocket's floor corner (2.2, 23.8) opens downward in print and stays sharp ("Retained sharp corners").
- A printed sleeve variant shifts every flange vertex, the journal end of the round and the head pocket's vertices (so the pocket stays 2.0 deep and the
  head stays flush) by `trim` along the axis, with
  `trim` in `[-0.4, 0]`. A negative `trim` reduces the center's axial play by `-trim`. The assembled model uses
  `trim = 0`.

### Core K (`CoreSphere`, default)

Two hemispheres, upper (`z >= 0`) and lower (`z <= 0`), each a full revolve about Z of: `(0, 0)` to `(RK - 0.5, 0)`,
then to the point on the sphere arc at arc length 0.5 from the equator, then along the arc to the pole, then down the
axis. The 0.5 chamfer at the seam rim finishes the large seam face. Each hemisphere is cut separately with only the
tools listed for it:

| Feature | Applied to | Tool |
| --- | --- | --- |
| Own +-Z bore | its half | revolve: rho `KBoreRadius` from a = 15.0 to `RK + 1`; floor and wall inside corner R0.5 in the profile |
| +-X, +-Y bores | both | the same revolve about each axis, joined with a teardrop roof prism: an extrude along the axis from `a = 15.8` to `RK + 1.5` of the polygon `(-3.6,-1) (3.6,-1) (3.6,3.825) (1.0,6.425) (-1.0,6.425) (-3.6,3.825)` in (across, height away from the seam); the start cap's outer loop is chamfered on every edge ("Teardrop start cap") |
| Own +-Z bolt hole | its half | `m2fastener.RoundedHoleTool` of the center site |
| +-X, +-Y bolt holes | both | `RoundedHoleTool`; half grooves on the seam |
| Own +-Z nut cavity (enclosed) | its half | `m2fastener.HexPocketTool(site, 2.0)` with one R0.5 fillet over both cap outer loops of the tool; hex `a` in `[11, 13]`, corners on the 2.51 circle |
| +-X, +-Y nut cavities (split by the seam) | both | as the +-Z cavity tool, centered on the seam, corners along the seam-parallel axis, so each half has a flat roof 2.5 wide |
| Joint bolt holes | both | `RoundedHoleTool` of the joint site |
| Joint head counterbore | upper | revolve about the joint axis: rho 3.2 from z = 13.5 to `RK + 1`; floor and wall corner R0.5 in the profile |
| Joint head pocket | upper | `m2fastener.PocketTool(joint site)` |
| Joint nut counterbore | lower | revolve about the joint axis: rho 3.2 from z = -13.6 to `-(RK + 1)`; floor and wall corner R0.5 |
| Joint nut pocket | lower | `RoundedHexPocketTool(joint site, 3.0, 0.5)` (2.0 plus the 1.0 stock, opening on the counterbore floor) |
| Counterbore rim blunting | each counterbore | a 45 degree frustum revolve about the line through the origin along `n` (below) |
| Key pockets | both | extrude of a rounded rectangle 6.2 x 3.2, corners R1.05, from 1.0 past the seam to 2.2 into the half; closed-end cap loop chamfered 0.5; centers `(7.5, -7.5)` and `(-7.5, 7.5)`, long side radial |

- **Teardrop roof.** The roof's 45 degree lines (`across + height = 7.425`) lie 0.30 outside the 4.95 bore circle. The
  prism sides at +-3.6 cross the circle at height 3.397 at 43 degrees, and the union leaves a 136.7 degree material edge
  there. The flat top (2.0 wide, height 6.425) is a bridge.
- **Teardrop start cap.** Every edge of the start cap's outer loop is chamfered, so that no bed-parallel section reads an
  inside turn over 45 degrees:
  - The side edges (vertical) and the top and bottom edges take a 0.5 equal-setback chamfer. A section crosses a side
    chamfer as a 45 degree line. The top edge is parallel to the bed and opens downward, where "Corners and roots"
    asks exactly this 45 degree chamfer of leg 0.5. The bottom edge lies outside the half.
  - The roof edges (inclined 45 degrees) take an asymmetric chamfer: 0.5 on the cap and `sqrt(2)/2` (0.70711) on the roof
    face. An equal setback would trace a line at 54.7 degrees to the axis in every section. With `sqrt(2)/2` the
    section trace runs `sqrt(2)/2` across and `sqrt(2)/2` along the axis: turns 45 and 45 degrees, 1.0 apart.
  - Overhang: the side chamfers face sideways. The top chamfer's normal has a print-axis component of -0.7071, just above
    `-sin 45.5 = -0.7133`. The roof chamfer normal is `(0.577, 0.577, -0.577)` in (across, height, axial), 0.577 from
    horizontal. None is a downward triangle past the limit.
  - The vertices where the chamfer bands meet (sides to roof at height 3.825, roof to top at 6.425) are not covered by
    a hand analysis. The print checks sweep them.
- **Teardrop start at a = 15.8.** The bore revolve's floor round runs from (rho 4.45, a 15.0) to its tangent circle on the
  wall at a = 15.5. The prism starts 0.3 past that circle. Between a = 15.0 and 15.8 the bore has no roof prism: its
  cylinder top and the top part of its floor round form a ceiling band 0.8 long, supported by the bore floor. That band
  is an allowed overhang zone, and the floor round's top part is on the unread list.
- **Counterbore rim blunting.** The joint axes meet the dome at `P_J = (+-7.5, +-7.5, +-sqrt(RK^2 - 112.5))` (z 17.601 at
  the defaults), where the sphere normal `n = P_J / RK` tilts `JointTilt` (31.07 degrees) from the axis. The vertical
  counterbore (rho 3.2) reaches `3.2 / cos(JointTilt)` (3.736) from `P_J` along the slope. The blunting tool is one
  revolve about the line through the origin along `n`, profile in (t along `n`, r from the line), with `Rc =
  BluntRadius` and `tS = sqrt(RK^2 - Rc^2)` (20.087): `(tS - Rc + 1.32, 0) -> (tS - Rc + 1.32, 1.32) -> (RK + 1.0, Rc +
  RK + 1.0 - tS) -> (RK + 1.0, 0) -> close`.
  - It is a 45 degree cone that meets the sphere in the circle `r = Rc`. The cylinder's downhill rim point lies 3.970
    from the `n` line, so the cone clears it by 0.367 (0.361 at the maximum case). The resulting rim edges are obtuse
    (104 and 124 degrees). Across the slope the cut reaches 1.17 or less beyond the cylinder wall and stays above z
    14.70 (upper half).
  - The cone is truncated at `r = 1.32` because its apex would sit 0.009 below the upper counterbore floor at the
    defaults. The bottom disc lies in the counterbore air, 0.27 or more from the wall and 0.44 above the floor at the
    defaults. The lower half mirrors it (its floor at -13.6 adds 0.1).
  - Rim tips (listed, no geometry change): sections read tips of 121.5 to 138.5 degrees at heights 15.125 and 15.375 near
    `(+-8.64, +-10.90)` and `(+-10.90, +-8.64)`, on the dome circle, where bed-parallel sections cross the rim edge near
    its lowest point and cut it nearly along its length. The edge's true angle is obtuse. No blunting shape removes
    these readings.
- **Keys** (2): an extrude of a rounded rectangle 6.0 x 3.0, corners R0.95, height 4.2, with both cap loops chamfered
  0.55. Location fit: 0.10 per side and 0.10 at each end (pocket 6.2 x 3.2, R1.05, 2.2 deep per half). The keys drop
  into the lower pockets and the joint bolts trap them. The key chamfer clears the pocket's 0.5 ceiling chamfer by
  0.177 normal. The halves can shift up to 0.20 relative to each other, a step the 0.5 seam rim chamfer leads the feet
  over.
- **Key pocket corners** are R1.05, so that sections inside the 0.5 ceiling chamfer band (z 1.7 to 2.2) still read a
  corner radius of 0.55 or more.
- **Seam-split nut cavity** (+-X, +-Y): the bolt axis lies in the seam, so any cavity is cut by the seam. A pocket open to
  an outer face would open on the bearing sphere or on the bore seat (head side, which cannot take tension). The nut
  drops into the lower half's groove before the halves close.
- Material around pockets and bores (1.0 or more by the Fasteners rules; key pockets 0.8 or more by "Root width"), at
  the defaults:
  - the +-Z cavity and each seam cavity: 2.0 to their own bore floor (a = 13 to 15), the closest void;
  - the joint counterbore (with blunting) to the +-Z bore: 1.70 in both halves, also at the maximum case;
  - the key pocket to the X and Y bolt half grooves: 3.31, and to the seam cavities 4.55 (4.40 to the unrounded hex);
  - the joint head pocket and joint nut pocket to the +-Z cavities: 5.5 or more.
- The bore revolve ends at `RK + 1` and the roof prism at `RK + 1.5`, so their caps never coincide.

### Core S (`CoreSpider`)

- Body: a revolve about Z of `(0,-15) -> (6.0,-15) -> (16.0,-5.0) -> (16.0,5.0) -> (6.0,15) -> (0,15)`, then cut by four
  boxes `x >= 15`, `x <= -15`, `y >= 15`, `y <= -15`, each 1.0 past the body. Seats: discs `z = +-15` (rho 6) and flats `x,
  y = +-15` (`|other| <= 5.57`, `|z| <= 5`). The farthest point is 16.8 from the origin, 4.2 or more inside every piece in
  every state.
- Bolt holes: `RoundedHoleTool` on all six sites.
- Nut cavity and slot: one keyhole tool per site, an extrude along the bolt axis over `a` in `[11, 13]` of one polygon: the
  hexagon half away from the slot (corners on 2.51, flats parallel to the slot direction) joined to a rectangle of
  width 4.347 (the hex across flats) running from the center to 1.0 outside the body. Both cap loops are filleted R0.5.
  Slot directions: +-X and +-Y along +z; +-Z along `(x + y) / sqrt(2)`.
- The spider prints on the -Z seat; the lower cone is exactly 45 degrees, so it needs no support. The center stacks,
  centers and pieces are the same as with K.

### Placement

Rotated copies of one canonical body: each copy rotates about the origin by the right-hand rule (angles in degrees).
The canonical body is position 1 itself. Each piece is symmetric under its own stabilizer (corner three-fold, edge
flip), so the choice of rotation does not change the geometry.

| Corners `(sx,sy,sz)` | Axis, angle | Edges (dir) | Axis, angle | Centers | Axis, angle |
|---|---|---|---|---|---|
| (-,-,-) | canonical | (0,-,-) | canonical | -Z | canonical |
| (+,+,-) | z, 180 | (0,+,-) | x, 90 | +Z | x, 180 |
| (+,-,+) | y, 180 | (0,-,+) | x, -90 | -X | y, 90 |
| (-,+,+) | x, 180 | (0,+,+) | x, 180 | +X | y, -90 |
| (+,-,-) | z, 90 | (-,0,-) | z, -90 | -Y | x, -90 |
| (-,+,-) | z, -90 | (+,0,-) | z, 90 | +Y | x, 90 |
| (+,+,+) | (1,0,-1), 180 | (-,0,+) | (1,1,0), 180 | | |
| (-,-,+) | x, -90 | (+,0,+) | (1,-1,0), 180 | | |
| | | (-,-,0) | y, 90 | | |
| | | (+,-,0) | y, -90 | | |
| | | (-,+,0) | (1,0,1), 180 | | |
| | | (+,+,0) | (1,0,-1), 180 | | |

Derivation asserts that each rotation maps the canonical direction onto the target within 1e-12. Tiles: one canonical
tile is placed on each pocket, and a piece's copy places its tiles by the same rotation. Stacks are built directly on
each axis, not copied, because their K or S corner direction differs per axis.

### Bodies and containers

| Container | Bodies |
| --- | --- |
| `Corners` | 8 |
| `Edges` | 12 |
| `Centers` | 6 |
| `Tiles` | 54 |
| `Sleeves` | 6 |
| `Core Halves` (K) or `Core` (S) | 2 or 1 |
| `Keys` (K) | 2 |
| `Bolts` | 8 (K) or 6 (S) |
| `Nuts` | 8 (K) or 6 (S) |

Each is a child of the document root. See [Body containers](../../docs/model-pipeline.md#body-containers). The document
must pass `VerifyContainers`.

## Part fits

Each distinct fit takes a class from [Part clearances](../../docs/model-pipeline.md#part-clearances). Every printed piece
is a mesh Boolean result, whose mesh bound carries inherited displacement. The nominal clearance therefore adds 0.10
(Regular) or 0.05 (Tight) to the gallery minimum. The press fit keeps the gallery's 0.05 and is proven to 0.02. The
proven lower bound must meet the "Required" column.

| Fit | Class | Nominal | Required |
| --- | --- | ---: | ---: |
| Piece to piece (face and layer gaps, foot to tongue side, shells) | Regular | 0.45 or more | 0.35 |
| Exception: center root round to the edge tongue-tip corner | Regular | 0.4488 | 0.35 |
| Exception: edge J2 round to the corner foot edge | Regular | 0.420 | 0.35 |
| Piece to core, piece to keys and joint fasteners | Regular | 0.45 or more | 0.35 (radius bound) |
| Center tube to K bore, counterbore to flange | Regular | 0.45 | 0.35 |
| Center bore to journal, tube end to seat, shoulder to flange (overlap rho `CenterBoreTop` to 3.2) | Tight | 0.25 | 0.20 |
| Tile to pocket (sides, floor, bead to groove) | Press fit | 0.05 | 0.02 |
| Key to key pocket (sides, ends) | Location fit (exception to the 0.05 press fit) | 0.10 | 0.02 |
| Head top to tile underside | Loose | 0.70 | 0.50 |
| Fastener to host (shank in hole, nut in cavity) | Fasteners rules | 0.3 and 0.2 | greater than 0 |

- Press fits are proven to 0.02, not 0.03, following the planetary gearbox collar precedent
  (`models/planetarygearbox/collars_helpers_test.go`).
- Clamped contacts (designed to touch, excluded from the clearance check, checked by bounds and no section overlap at
  heights 0.05 off the contact face): the sleeve's inner end on the core seat (`a = 15`); the upper hemisphere on the
  lower at the seam; the center bolt head on the sleeve head-pocket floor; a joint bolt head on its head-pocket floor;
  a bolt thread in its nut.
- Tiles are meshed at chord 0.003 in the clearance and turn checks. A plain tile (`TileBead` 0) is a brep body whose mesh
  bound at chord 0.01 is 0.0099, which proves only 0.018 of the 0.05 press fit against a corner pocket (under the 0.02
  requirement); at 0.003 the bound is about 0.003 and every case proves 0.024 or more.
- Mesh bounds (chord 0.01 unless noted): edge piece 0.010037 at chord 0.015 (the faceted end of the J3 round holds the bound; 0.010040 at MIN, 0.011973 at SIDE, 0.010344 at MAX, and Decad refuses a finer chord), center 0.002563, sleeve 0.009027, tile 0.000912, key
  0.044034 (faceted chamfer cones; it does not shrink with the chord), spider 0.003167. Corner pieces use chord 0.025 for
  every check (the foot blob's held floor is 0.022099 and the corner piece measures 0.022101; Decad refuses chord 0.01). K hemispheres use chord 0.02 (floor
  0.012666). The motion check uses chord 0.02. The print checks use the `cornercheck` defaults.
- Margins this leaves (nominal minus the bound sum): corner to edge 0.388 (J2 round exception; 0.413 at SIDE), corner to center 0.425, edge to center root
  exception 0.436, corner to hemisphere 0.415, edge to hemisphere 0.427, tube to K bore 0.435, tube end to seat 0.235,
  center to sleeve 0.238, tile to corner pocket 0.027, tile to edge pocket 0.039, tile to center pocket 0.047, key to
  pocket 0.043.
- Stop rule: a measured corner or edge piece bound above 0.029 means the tile press fit on that piece cannot reach
  0.02, and the work stops and reports.
- The J2 round fills the concave corner that the corner foot edge (plane `x = -5` meeting `Rout`) sits in. The round's
  tube centre lies `r` from the slab face and from `Ru`, at `(w + r, sqrt((Ru - r)^2 - (w + r)^2))` in the plane
  through X; the foot edge lies 0.080 from it at the defaults, so the nominal gap is 0.420 (`r` 0.5, both clearances
  0.45). With either clearance at 0.60 the foot edge faces an end of the round, and the round lies 0.459 (SIDE) or 0.603
  (MAX) from the foot edge. "Part fits" lists it as an exception.
- Radius bounds: each corner and edge body's lower bound of its distance to the origin, less each K hemisphere's
  largest vertex radius plus its bound, is 0.35 or more (nominal 0.45). Spider vertices lie at `|v| <= 16.9`. These
  hold in every turn state, because turns preserve radius.
- Tiles: each tile's bounds lie inside its piece's block box and 26.4 or more from the origin along the face normal, so
  layer-plane separation covers tiles in every turn.

The model is Mixed: the printed fits are adjustable and the bolts and nuts are fixed nominal parts.

## Fasteners

The only bought parts are M2 bolts and M2 nuts from `models/fastener` (the `M2` preset of `internal/m2fastener`).
Nominal size, never modified.

| Site | Head | Dir | Corner (K) | Corner (S) | Length | Cavity |
|---|---|---|---|---|---:|---:|
| Center on axis `u` | `25.8 u` | `-u` | +-Z: x; +-X: y; +-Y: x | +-Z: `(x + y) / sqrt(2)`; +-X, +-Y: z | 18 | 12.8 |
| Joint 1 (K) | `(7.5, 7.5, 13.5)` | `-z` | x | none | 25 | 25.1 |
| Joint 2 (K) | `(-7.5, -7.5, 13.5)` | `-z` | x | none | 25 | 25.1 |

- Center: the head top is flush with the sleeve flange top (`a = 25.8`). The nut sits at `a` in `[11.2, 12.8]`, in the
  cavity `[11.0, 13.0]`, and the tip at `a = 5.8` lies inside the hole (it ends at 4.8). 2.0 of core remains between the
  cavity and the seat.
- Joint: the head top is flush with the upper counterbore floor (z = 13.5). The nut sits at `z` in `[-13.4, -11.8]`, in a
  pocket open on the lower counterbore floor `z = -13.6`, and the tip at `z = -13.5` lies inside the pocket.
- Head pocket: radius 2.2 (head 3.8 across plus 0.3 radial clearance), as deep as the head is tall (2.0). Bolt clearance
  hole: radius 1.3. Nut cavity: circle through the nut's corners plus 0.2, radius 2.51, 2.0 high. The center bolt is
  M2 x 18 and the joint bolt M2 x 25, both standard lengths.
- Each center is backed out 5.5 mm during assembly (about 14 turns at 0.4 pitch, with about 4 turns still engaged in the
  nut).
- Why the K +-Z nuts sit in enclosed cavities. The AGENTS Fasteners rule prefers a hex pocket open to a face. A pocket
  open to the seam would join both +-Z pockets into one tunnel after the core closes, so a nut freed by unscrewing its
  bolt could slide out of reach. Every other face is the bearing sphere or the bore seat. The enclosed cavity is
  therefore the only solution that keeps the nut captive. The nut is dropped in during a print pause (see "Printing
  and bed").
- Why the K seam nuts sit in split cavities. The X and Y bolt axes lie in the seam plane, so any cavity is cut in half
  by the seam. A pocket open to an outer face would open on the bearing sphere or the bore seat, which cannot take the
  bolt's tension. The nut is dropped into the lower half's groove before the halves close, and counts as enclosed once
  the clamped halves close it ("Split shafts" rule for a seam-cut cavity).
- S core: every nut slides into a keyhole slot on the spider; the S core keeps its open slots, so a center bolt
  unscrewed fully frees its nut into the 4.2 mm gap between spider and pieces. "Assembly and disassembly" gives the
  shake-out step.
- Counterbore rim blunting and the lower counterbore radius 3.2: the nut's corners (2.31) and the hex pocket's
  corners (2.51) stay inside the counterbore floor's flat part (out to rho 2.7, where the R0.5 floor round starts), and
  the nut passes through the 6.4 mm bore.

## Sleeve exception: clamped bushing

The center sleeve is a clamped bushing on the steel M2 bolt, not a printed shaft. It carries one integral collar, the
3.2 mm flange, and takes inner thrust on the core seat. The AGENTS "Split shafts" and "Arbor collars" rules therefore do
not apply to it. A shaft reading would need split halves with cross bolts and a second collar, and no such layout fits
inside the radius-4.5 center tube. The sleeve is a revolve about its own axis and prints with its flange on the bed.

## Assembly and disassembly

K core:

1. Print both hemispheres. At each print pause (see "Printing and bed") drop that half's +-Z nut into its cavity.
2. Drop the +-X and +-Y nuts into the lower hemisphere's seam grooves. Drop the two keys into the lower pockets.
3. Close the hemispheres. Fit both joint nuts in the lower counterbore pockets and both M2 x 25 bolts from the upper
   side, and tighten snug. The joint bolts go in before any stack, because their axis passes through the +-Z center's
   space.
4. Mount all six stacks backed out 5.5 mm: fit the center on its sleeve, pass an M2 x 18 through the sleeve, and thread
   it about 4 turns into the nut.
5. Place all 8 corners, each straight in along its diagonal.
6. Place all 12 edges, each straight in along its bisector.
7. Drive each stack home (straight in by 5.5 mm) and tighten snug. The sleeve stops the bolt, and the center keeps its
   0.50 axial play.
8. Press in the 54 tiles.

S core: slide the six nuts into the spider's keyhole slots, then do steps 4 to 8.

Disassembly is the exact reverse of steps 4 to 8:

1. Pry out the six center tiles at their chamfer grooves.
2. Back out all six stacks: unscrew each center bolt 5.5 mm (about 14 turns, with about 4 turns left in the nut) and
   pull its center out until the sleeve's head-pocket floor meets the bolt head.
3. Remove all 12 edges, each straight out along its bisector.
4. Remove all 8 corners, each straight out along its diagonal.
5. Unscrew the six bolts fully and lift off the stacks. With K every nut stays captured in the closed core.

S core nut shake-out:

- Unscrew an S center bolt fully only after disassembly step 4, with the spider held slot-up over a tray. The freed nut
  then stays in its slot or drops onto the tray.
- If a nut comes loose with pieces in place, lift out that face's stack along its removal path, turn the open face down
  and shake the cube until the nut falls out through the opening. Refit it in its slot by the full disassembly above.

Single-face service (tension change, tile replacement): lift one stack out straight. With K, unscrew that bolt fully; its
nut stays captured. With S, back the bolt out 5.5 mm only, because unscrewing it fully needs the shake-out step.
Tension is changed per face by printing a sleeve variant with a negative `trim` (-0.1 to -0.4 tightens), and globally
(K) by reprinting the core at another `RadialClearance`.

Straight-line argument: each assembly move is a translation along the piece's own diagonal, bisector or axis, and each
disassembly move is the reverse. Section "Geometry checks" lists the sweeps that prove each move clears. The corner and
edge tiles are present during disassembly but absent from the assembly sweeps; they add no obstacle, because each tile
lies inside its own piece's block box on an outer face, and each removal moves its piece straight outward, away from the
neighbouring pieces' tile-bearing faces.

Turning: one outer layer per axis (+X, +Y, +Z) suffices. Relative to the core, a middle-slice turn is a whole-cube
rotation plus both outer layers turning back, and outer layers never meet each other. A center turns on its own sleeve
(both are surfaces of revolution about the axis within 2 mm of each other), so the turning center's clearance to its
own sleeve, bolt, nut and the core is the same at every angle.

## Printing and bed

| Part | Orientation (print axis) | Supports | Notes |
|---|---|---|---|
| Corner | one visible face on the bed (canonical: `z = -28.5` down, axis +z) | build plate only, under foot overhangs on the `Rout` face | `Rin` faces up; the pocket floor on the bed face is an 11.4 bridge |
| Edge | one visible face on the bed (`z = -28.5` down) | build plate only, under arm overhangs on the `Rout` face | |
| Center | visible face on the bed | none | counterbore shoulder: flat downward ring rho 2.85 to 3.65 (0.8 wide), then the 45 degree bore chamfer |
| Tile | visible face on the bed | none | bead lower flank at 45 degrees; top chamfer at the bed edge |
| Sleeve | flange top on the bed | none | head pocket floor is a 4.4 bridge |
| K hemisphere | seam face on the bed | none | print pause for the +-Z nut; grooves, hex roofs, key ceilings and teardrop tops are bridges of 6 mm or less |
| Key | standing on its 6 x 3 face | none | |
| Spider | -Z seat on the bed | none | |

- Print pause height. Pause after the last layer whose top lies in `[12.72, 12.8]` (`|z|`), not at the 13.0 roof (at 0.08
  and 0.10 layers that layer ends exactly at 12.8). The roof R0.5 round starts at 12.5 and narrows each hex flat by `0.5 -
  sqrt(0.25 - (h - 12.5)^2)`: 0.10 at 12.8 (opening 4.147 across flats) but 0.20 at 12.9 (opening 3.947, under the nut's
  4.0; flat clearance is 0.174). The nut rests on the floor round about 0.12 up, so its top sits at about 12.72. A
  paused layer below 12.72 would leave the nut standing proud of the print.
- Support enforcers and blockers are slicer settings. The README states them. The overhang check proves that no support
  is needed on `Rin` and `Ru` faces.
- Layer height 0.08 to 0.10 mm for the hemispheres and every sphere-faced piece; nozzle 0.4.
- Allowed downward faces (everything else must not face downward past 45.5 degrees): the bed face and its edge rounds
  (the R3 round on the bed face leans past 45.5 degrees for its first 0.86 mm, so a downward face within 1.0 of the bed
  is the part's own foot), the `Rout` faces of feet and arms (supported), the J1 round
  between a foot's `Rout` face and the corner column (supported with that face), the J3 round between an arm's `Rout`
  face and the neck face (supported with that face), the tile pockets (the floor of the pocket on the
  bed face, and the roofs of the pockets on the vertical faces, grooves included), the center shoulder ring, the sleeve
  head-pocket floor, the +-X and +-Y bore ceiling band (a 15.0 to 15.8), the teardrop tops, and bridges: any other
  downward face of a K hemisphere or the spider whose void is 6.0 or less across in its narrowest horizontal direction at
  that height (K flat roofs, hex roofs, bolt half grooves, key pocket ceilings and spider slot ceilings are all bridges;
  the chord is also measured up to 0.8 in from where a roof leaves through the body's surface). The `Rin` and `Ru` spherical faces, the K dome, the sleeve journal and the flange
  underside must have none.

## Corners and roots

Apply [Corners and roots](../../docs/model-pipeline.md#corners-and-roots) to every printed part in the orientation of
"Printing and bed".

- Sections. For the sphere-faced parts (corner, edge, center, both K hemispheres, spider) read `cornercheck.CheckAt` at
  `h_k = h_bed + 0.125 + 0.25 k` up to the part's top, skipping any height within 0.02 of a bed-parallel planar face
  level. `MidHeights` cuts only between planar levels, so it skips runs that end on a sphere, such as the K dome rim (z
  15 to 20.55). For the tile, sleeve and key read `cornercheck.Check` (`MidHeights`).
- Inside corners are rounded 0.5 or more: the sleeve's journal and flange round (R0.5), the center root round (R0.5),
  the bore floors (R0.5), the cavity and counterbore floors (R0.5), the key pocket corners (R1.05) and every other
  inside corner of a revolve profile.
- Corners that open downward take a 45 degree chamfer of the same leg length: the top edge of the teardrop start cap
  (0.5), the tube-end outer chamfer (0.6) and the center bore-top chamfer (0.4).
- Stressed roots: the tongue arm is a feature that bends in use. Its root (J3) takes the 0.8 round `ArmRootRound`. The
  foot and arm walls are 1.2 mm or more.
- Walls: feet and arms 1.2 or more (they bend); center tube at the counterbore 0.8 or more (0.85 nominal); sleeve journal
  0.8 or more (0.9); center cap side wall at `a = 22.0` 0.8 or more (0.98); tile pocket wall to the R3 surface 0.8 or
  more; key pocket wall 0.8 or more (3.31); material around every fastener pocket and between the joint counterbores
  and the +-Z bores 1.0 or more.
- Surface edge finishing: the K seam face rim carries a 0.5 chamfer. No other planar face reaches 400 mm^2 (measured by
  planar face group).
- Parts pressed on a shaft take 1.6 mm walls: the sleeve is a clamped bushing, not a press fit, and the tiles sit in
  pockets, so the rule has no part to apply to.

## Retained sharp corners

"Section-read" corners are passed to `cornercheck` as `Exempt` entries. A non-Optional entry must claim at least one
finding, so it exists only in the cases where its feature exists. An entry is Optional only when its corner reads near the
50 degree limit, so that it reads over on some meshes and under on others (within 1.5 degrees of the limit), or when a
probe read a feature on one piece and not on an identical feature of another. "Unread" corners lie on edges parallel to
the bed, which no bed-parallel section can cut. Each is listed here with its location and reason, and is never passed
to `cornercheck`. Any finding that no section-read entry claims is a failure.

### Section-read corners

| Part | Corner | Reason | `Near` | Cases |
|---|---|---|---|---|
| Corner | Floor-to-wall corners of the pockets on the vertical faces `x = -28.5`, `y = -28.5` | Mating pair with the tile's floor-face edge, both sharp | within 0.3 of that pocket's floor plane and within its outline offset plus 0.3 | all |
| Corner | Groove bottoms in those two pockets. Optional | Mating with the tile bead. Optional because the same groove on the corner read nothing while the identical groove on the edge read four findings, so the notch reads near the limit | within 0.3 of the groove band loop | `TileBead > 0` |
| Edge | The same two entries for the pocket on `y = -28.5` (the groove entry is non-Optional: it claimed four findings) | as above | as above | as above |
| K upper | +Z cavity hex corners | Mating corners with the nut | `cornercheck.Annulus` about the axis, rho 1.8 to 2.8 (the roof round moves section corners inward by up to 0.58), heights `a` in `[11, 13]` | K |
| K lower | -Z cavity hex corners; joint nut pocket hex corners | Mating corners with the nut | as above, about each axis, at that cavity's or pocket's heights | K |
| Spider | +-Z keyhole hex corners | Mating corners with the nut | as above, about +-Z | SPIDER |
| Corner | Section tips where the foot planes `x = -5`, `y = -5` meet the `Rout` sphere, on the foot islands below about z -16.4 (25 to 59 degrees material angle in section) | The true edge angle is 77.4 to 77.5 degrees (`90 - asin(5 / Rout)`), above the 60 degree minimum. A bed-parallel section cuts the edge obliquely and reads a stretched tip. Precedent: `models/turbinefan/instructions.md` "Retained sharp corners and edges", blade leading-edge row. No geometry change | canonical corner, `abs(abs(p) - Rout) <= 0.3`, within 0.3 of `x = -5` or `y = -5`, `z <= -15` | all |
| Edge | Section tips where the tongue slab faces `abs(x) = w` meet the `Rout` sphere, below about z -20.4 | Same reason; true edge angle 78.6 to 78.9 degrees (`90 - asin(w / Rout)`) | canonical edge, `abs(abs(p) - Rout) <= 0.3`, `abs(abs(x) - w) <= 0.3`, `z <= -19` | DEF, SPIDER, MIN, MAX |
| Edge | Section tips where the slab faces `abs(x) = w` meet the `Rin` sphere (10 findings at heights -18.875 to -19.875, 120.7 to 132.2 degrees) | Same oblique-section reason; true edge angle 77.5 degrees (`90 - asin(w / Rin)`) | canonical edge, `abs(abs(p) - Rin) <= 0.3`, `abs(abs(x) - w) <= 0.3`, `z <= -17` | all |
| Edge | Section tips where the tongue tip plane `y = -5` meets the `Rout` sphere (4 findings at heights -22.125 and -22.375, 146.0 to 160.8 degrees) | Same reason; true edge angle 77.5 degrees (`90 - asin(5 / Rout)`) | canonical edge, `abs(abs(p) - Rout) <= 0.3`, within 0.3 of `y = -5` | all |
| Corner | Section tip where the foot's R2 round (the edge `x = y = -5`) meets the `Rout` sphere (5 findings in every case; 1 at (-5.911, -5.330, -21.625), 188.5 degrees on the earlier barrel) | Same oblique-section reason; true edge angle 70.5 degrees | canonical corner, `abs(abs(p) - Rout) <= 0.3`, within 2.3 of the line `x = y = -7`, `z <= -20` | all |
| Spider | Section tips where the +-X and +-Y keyhole slot side walls (2.17 from the site axis) leave through the upper cone (8 findings at height 8.125, 125.2 to 125.8 degrees) | Same oblique-section reason; true edge angle about 83 degrees | within 0.3 of a slot wall plane, `abs(rho - (21 - z)) <= 0.3`, `z` in `[5, 15]` | SPIDER |
| K both | +-X and +-Y bore floor R0.5 rounds, read at a slant (50.5 to 63 degrees at heights 3.125 to 4.6) | A true R0.5 round. A bed-parallel section off the bore axis chords it into a sharper turn. Precedent: `models/turbinefan/instructions.md` "Retained sharp corners and edges", hub counterbore floor round and socket floor round rows; `cornercheck.SplitReach` | `cornercheck.Annulus` about each X and Y axis, rho 4.3 to 5.0, and `a` in `[14.9, 15.6]` | K |
| K both | X and Y bolt-hole far-end R0.55 rounds at `a = 4.8`, read at a slant (up to 61 degrees) | Same slant reason; `m2fastener.RoundedHoleTool` geometry | Annulus about each X and Y axis, rho 0.6 to 1.4, and `a` in `[4.7, 5.5]` | K |
| K both | Seam cavity hex side rounds at the end caps (48.6 degrees, 1.4 under the limit). Optional | Same slant reason | Annulus about each X and Y axis, rho 1.0 to 2.8, and `a` in `[10.9, 11.6]` or `[12.4, 13.1]` | K |
| Spider | +-X and +-Y bolt-hole far-end R0.55 rounds (49.7 degrees). Optional | Same slant reason | Annulus about each X and Y axis, rho 0.6 to 1.4, and `a` in `[4.7, 5.5]` | SPIDER |
| Spider | +-X and +-Y keyhole cap R0.5 rounds where the caps meet the lower hex flats (58 degrees at heights -1.375 to -2.375) | Same slant reason | Annulus about each X and Y axis, rho 1.0 to 2.8, and `a` in `[10.9, 11.6]` or `[12.4, 13.1]` | SPIDER |
| K both | Section tips where the rim-blunting cone meets the dome, just above the rim's lowest point (121.5 to 138.5 degrees at heights 15.125 and 15.375) | The rim edge's true angle is obtuse (104 to 124 degrees), and sections near its lowest point cut it nearly along its length. Any non-horizontal dome opening has such a point, so no blunting shape removes them | `cornercheck.Annulus` about each joint axis, rho 3.2 to 4.5, and `abs(z)` in `[14.4, 15.8]` | K |
| K both | Teardrop start-cap chamfer vertices at the flat top: where the roof-edge chamfers meet the top-edge chamfer, a section 0.05 under the flat top (height 6.425) reads the two chamfer turns together over the 0.4 window (4 findings in each half, 51.9 to 52.8 degrees, at a = 16.25 along each +-X and +-Y bore, 0.79 off the bore axis) | Each chamfer turns 45 degrees; the section sums two of them within the 0.4 window, 1.9 to 2.8 degrees over the limit. Found by the Task 10 print check; not in the earlier probes | `abs(a)` in `[15.8, 16.7]` along each X and Y bore axis, `abs(abs(z) - 6.375) <= 0.3`, within 1.5 of the bore axis horizontally; inside corners only | K |
| Corner | J1 round R0.5 (`CornerRootRound`), read at a slant where the J1 loop runs nearly parallel to the bed, near its highest and lowest points (44 findings, at heights -16.875 to -10.125, 50.3 to 105.3 degrees) | A true R0.5 round; a bed-parallel section that cuts it nearly along its length chords it into a sharper turn. Precedent: the K bore floor round row above | canonical corner, findings (the test keeps only inside findings) with `abs(abs(p) - Rout) <= 1.0` and `max(x, y, z) <= -9`, turn at most 115 degrees (a sharp J1 reads 127 or more, so it fails the check) | `J1Rounded` (DEF, SPIDER, MIN, SIDE) |
| Corner | J1 loop outside the J1 round box: the six-edge loop left sharp (48 findings at RI55). Pending decad blends | Decad refuses the round with one of four messages (see "Junction rounds"); at RI55 "the sphere chain's ball of radius 0.5 touches the corner sphere at ..., which is built only above radius ..." (0.744) | canonical corner, findings (the test keeps only inside findings) with `abs(abs(p) - Rout) <= 1.0` and `max(x, y, z) <= -9` | not `J1Rounded`, six-edge loop (RI55) |
| Corner | J1 as one closed edge (`InnerRound` above about 5.82; MAX): the inside corner where the R6 corner sphere meets the foot's `Rout` top, sharp (42 findings at MAX, at heights -15.625 to -10.625, 127.4 to 167.8 degrees). Pending a decad blend for a closed sphere-sphere edge | The column's R6 cylinders lie wholly outside `Rout`, so J1 is one closed edge between `Rout` and the corner sphere; decad has no blend for an edge between two spheres | canonical corner, findings (the test keeps only inside findings) with `abs(abs(p) - Rout) <= 1.0` and `max(x, y, z) <= -9` | not `J1Rounded`, closed edge (MAX) |
| Edge | J2 round (`LobeRound`), read at a slant where the round runs nearly parallel to the bed (89 to 96 findings by case: 96 in DEF, SPIDER, MIN and SIDE, 94 in RI55, 89 in MAX; at heights -20.625 to -9.875) | A true round; a bed-parallel section that cuts it nearly along its length chords it into a sharper turn. Precedent: the K bore floor round row above. Where it ends on J3 the turn is J3's, which the J3 row also claims | canonical edge, findings (the test keeps only inside findings) with `abs(abs(x) - w) <= 1.0` and `abs(abs(p) - Ru) <= 1.0` | all |
| Edge | J3 round (`ArmRootRound`) on the neck face `y = -9.75`, read at a slant where the round runs nearly parallel to the bed (14 findings in every case; at DEF at heights -21.375 to -20.375, 79.0 to 116.3 degrees; 75.7 to 145.8 degrees over the cases) | A true R0.8 round; a bed-parallel section that cuts it nearly along its length chords it into a sharper turn. Precedent: the K bore floor round row above. A sharp J3 reads up to 177.8 degrees at the defaults | canonical edge, findings (the test keeps only inside findings) within 1.0 of `y = -9.75`, `abs(x) <= w + 1`, `abs(abs(p) - Rout) <= 1.0`, turn at most 150 degrees | all |
| Edge | Section tips where the slab face meets `Rout` just above the end of the J3 round on the neck face `z = -9.75` (2 findings in DEF and SPIDER, at heights -8.625 and -8.375, 123.3 degrees; none in MIN, SIDE, MAX and RI55). Optional | The true edge of the slab face and `Rout` is 101.4 degrees (the normals are 78.6 degrees apart, cos = w / Rout), above the 60 degree minimum. The round's faceted end (a held mesh with bound 0.010) lies where the section reads the edge, and the section turns 123.3 degrees. Precedent: the corner foot-plane tip row above. No geometry change | canonical edge, `abs(abs(p) - Rout) <= 0.3`, `abs(abs(x) - w) <= 0.3`, `z` from the end of the round on `Rout`, `-(LayerInner - ArmRootRound) Rout / (Rout + ArmRootRound)` (-8.667 at the defaults), to 0.5 above it | all |

The junction `Near` regions come from the geometry in closed form (sphere, plane and cylinder equations of
`Dimensions`), never from copied points. The circle-built barrel may move the J2 and J3 findings, and the print check run
measures them again; a junction entry that claims nothing in a case where the junction exists is a failure to resolve in
the model's tests, not a reason to hide the corner.

### Unread corners (edges parallel to the bed)

| Part | Corner | Reason |
|---|---|---|
| Corner, edge, center | Floor-to-wall corner and groove of the pocket on the bed face; bed-parallel runs of the vertical-face pocket loops | Mating pair with the tile (floor-face edge, bead) |
| Center | Shoulder-to-counterbore wall corner (rho 3.65, `a = CenterShoulder`), opens downward, sharp | A 0.5 chamfer would come within 0.14 of the sleeve flange corner, under the Regular 0.35 |
| Tile | Floor-face edge | Mating pair with the pocket floor corner |
| Sleeve | Head-pocket floor corner (2.2, 23.8), opens downward, sharp | Head seat: a 0.5 chamfer leaves a flat only to rho 1.7, inside the 1.9 head radius |
| K upper | Joint head-pocket floor corner (z 11.5), opens upward, sharp (`m2fastener.PocketTool`) | Head seat: a 0.5 round leaves a flat only to rho 1.7 |
| K both | +-Z cavity roof round R0.5 (a = 13), opens downward; the rule asks a 45 degree chamfer of leg 0.5 | At the nut's top face (0.2 below the roof) a 0.5 chamfer reaches 0.3 in from the wall, past the nut's 0.17 flat clearance; the round reaches 0.10 |
| K both | Seam cavity hex corners (roof corners, seam corners) | Mating corners with the nut |
| K both | Seam cavity roof-to-end-cap rounds R0.5, open downward | Same nut reason as the +-Z roof |
| Spider | +-X and +-Y keyhole hex corners (horizontal edges) | Mating corners with the nut |
| Spider | Keyhole roof-cap rounds R0.5, open downward (+Z at a 13, -Z at a 11, +-X and +-Y roof edges) | Same nut reason as the K +-Z roof |
| Corner | The portions of a sharp J1 that run parallel to the bed (its highest and lowest points): MAX's closed edge, and the six-edge loop outside the J1 round box. Pending decad blends | Bed-parallel edges that no section cuts; decad cannot round them yet (see "Retained sharp corners") |
| Corner | Lowest part of each sphere-cylinder piece of the J1 round R0.5 (about 11.5 mm above the bed), opens downward; the rule asks a 45 degree chamfer there | One `Fillet` rounds the whole J1 loop, and sections read its other parts, where a round is required. The part is about 0.6 mm2 beside the supported `Rout` face ("Printing and bed"). Precedent: the K bore floor round row below |
| K both | Top part of the +-X and +-Y bore floor R0.5 round (a 15.0 to 15.5, near the bore top), opens downward; the rule asks a 45 degree chamfer there | One revolve profile serves the whole floor loop, and sections read its side parts, where a round is required. A chamfer all round would also read over 45 degrees at a slant. The downward part is 0.5 long inside the 0.8 ceiling band |

### Rounds below half their section

The J3 round (`ArmRootRound` 0.8 against a 1.03 half section) is listed here, because 1.03 would leave only 0.338 to
the -Z center's cap corner (under the Regular 0.35), and 0.85 keeps 0.456. The radius is 0.8 because it is the
radius swept against the current decad, which builds J3 at all 33 swept points that reach J3, the named cases
included. Larger radii such as 0.85 have not been swept against it. The 0.8 round keeps 0.483 at the defaults
(measured; every case proves the piece-to-piece gaps of "Part fits" at 0.35 or more, DEF's least being 0.42).

## Geometry checks

These are the checks the model's tests make (every case builds with a verified tessellation; no failure output may
carry a body, mesh, section outline or `Model` value).

- Parameter cases: `DEF` (defaults, K); `SPIDER` (defaults with `CoreSpider`); `MIN` (every range minimum, K,
  `TileBead = 0`); `MAX` (every range maximum, K); `SIDE` (defaults with `SideClearance` 0.60, the smallest junction landing
  margin, 0.15); `RI55` (defaults with `InnerRound` 5.5, outside the J1 round box: J1 stays the sharp six-edge loop).
  `SIDE` runs in the build, clearance and corner checks only; `RI55` runs in the build (B1) and corner checks only.
- B: every case builds, body counts as listed, containers verified, every sketch fully constrained, every body solid with
  one shell. Invalid parameters, NaN, nil context or document and a cancelled context add no body and name the
  field in the error. `BuildSleeve` rejects `trim` outside `[-0.4, 0]` the same way.
- V: raw blocks against the reference volumes (`|V - ref| <= bound + 5e-4`); closed-form volumes (K hemisphere blank,
  sleeve, tile body without bead and chamfer) within bound plus 1e-3; regression pins for every final canonical piece,
  hemisphere, spider and key (`|V - pin| <= bound + 0.5`), recorded in "Representative cases".
- C: every pair of bodies filtered by bounding boxes expanded 1 mm, in the assembled pose, meets its fit class's required
  lower bound (clamped contacts excluded); radius bounds; exterior witnesses (neither body of a pair contains the
  other); tile bounds.
- T: sampled turns of the +X, +Y and +Z outer layers at 15, 30, 45, 60, 75 and 90 degrees (turning set: the nine pieces
  of the layer with their tiles; stationary: everything else, with the layer's own stack) keep the fit class minimum of
  each pair: 0.35 for pieces, 0.20 for the turning center against the core and its own sleeve, bolt and nut, and 0.50
  for the turning center's tile against the stack. A continuous check over 512 intervals of 90 degrees uses clearance
  `0.30 + (R + bound) pi / (4 512) + 1e-6`, where R is the turning part's greatest distance from the axis. It uses 512
  intervals, not 128: a corner reaches R of about 39 to 40, so 128 intervals would charge about 0.24 on top of 0.30,
  which is more than the 0.45 nominal gap of every adjacent pair, and the first interval would fail for a cube that
  meets its own gaps. The continuous check meshes the parts at chord 0.02 (corners 0.025) and leaves the tiles out,
  because the layer-plane gap covers them (tile bounds, above). A pair whose distance ranges to the origin, or whose
  ranges along the turn axis, are apart by more than 0.30 plus both mesh bounds is proven for every angle at once,
  because a turn keeps both; only the other pairs are swept. A turning center keeps 0.20 to its own sleeve, bolt, nut
  and the core at 0, 15, ..., 90 degrees.
- R: retention and extraction witnesses. A witness is a point that the displaced piece and another part both hold, so the
  straight move would overlap them. Decad's own point query decides first (exact records, and the operation history
  of a mesh Boolean). A mesh body leaves a point undecided unless a ball round it exceeds the body's whole
  symmetric-difference bound, and then the witness is read from the verified mesh: it must lie farther from the mesh than
  the mesh bound, and three rays must agree on its side. The corner's witnesses are read the same way; the nearest, the
  R4 point 0.02 inside the `Rin` sphere, lies 0.0251 from the corner's verified mesh, beyond its mesh bound of 0.0221. Each also
  lies outside the `Rin` ball, an operand of the corner and an exact record.
  R1: the canonical corner moved by `(-1,-1,-1) / sqrt(3)`; the witness
  `q = (Rout - 0.1) u + (-1,-1,-1) / sqrt(3)` with `u = (-7,-14,-16) / |.|` lies inside the moved corner and inside the
  edge `(0,-,-)` (in its lobe, `abs(x)` about 7.8). R2: the edge `(0,-,-)` moved by `(0,-1,-1) / sqrt(2)`; the witness
  `q = p0 + (0,-1,-1) / sqrt(2)` with `p0 = (0, -7, -sqrt((Rout - 0.1)^2 - 49))` lies inside the moved edge and the -Z
  center. R3: the -Z center moved by `CenterAxialGap + 0.3` along -Z with the sleeve fixed; the witness `p0 = (rho_w,
  CenterShoulder - 0.1)` with `rho_w = (CenterBoreTop + SleeveFlangeRadius) / 2` lies inside the center and its moved
  image `a = CenterShoulder - 0.1 + CenterAxialGap + 0.3` lies inside the flange. R4 (K): the canonical corner and edge
  moved inward by `RadialClearance + 0.05` along their directions; a witness 0.02 inside the foot or arm `Rin` face
  lies inside the moved piece and the hemisphere. R5: the same moves scaled to `gap - 0.05` keep the clearance
  positive. R6: the canonical corner moved 1.0 along `d = Rz(+-30 degrees) (-1,-1,-1) / sqrt(3)` (the diagonal tilted
  about the cube edge `(-,-,.)`; `d+ = (-0.2113, -0.7887, -0.5774)`, `d- = (-0.7887, -0.2113, -0.5774)`); the witness
  `q+- = (Rout - 0.1) u+- + d+-` with `u+ = (-7,-14,-16) / |.|`, `u- = (-14,-7,-16) / |.|` lies inside the moved corner's
  foot and inside the edge `(0,-,-)` for `d+` and `(-,0,-)` for `d-` (its lobe, `|q| = 23.93`, 0.43 outside `Ru`).
- A: translation sweeps. Each sweep moves one rigid set along a line from a start pose to home through whole steps, and
  every sampled pose keeps the clearance `0.20 + step / 2` to every part that stays. A point of the moving set lies
  within `step / 2` of a sampled pose along the line, so the continuous clearance is at least 0.20. A pose where no part
  of the moving set lies within 1 mm (by box) of a staying part is proven by the boxes alone. A1 to A3 leave the tiles out
  (they are pressed in last); A4 keeps them, because it is also the single-face service path. Each starts with
  exterior witnesses (neither body of a nearby pair contains the other) at the start pose.
  - A1: each corner from 40 mm out to home along its diagonal, in steps of 0.2 (clearance 0.30; the least proven
    corner gap is 0.40). The other seven corners, the six stacks backed out 5.5 (center, sleeve and bolt displaced; the
    nut stays in the core) and the core with its keys and joint fasteners are in place. The edges go in after the
    corners, so they are absent.
  - A2: each edge from 40 out along its bisector, in steps of 0.2, with all corners, the other 11 edges, the backed-out
    stacks and the core in place.
  - A3: each stack (center, sleeve, bolt as one rigid set) from 5.5 backed out to home, in steps of 0.05 (clearance
    0.225; the Tight fit of the tube end against the seat is proven at 0.235), with all 20 pieces, the other five stacks
    and the core at home.
  - A4: each stack from 40 out to home in steps of 0.05, with all 20 pieces, the tiles (except that center's own) and
    the other five stacks home ("center last, from outside").
  - Pairs that touch by design are not held to the clearance: the sleeve against the core seat (at offset `o` above the
    seat it must keep `min(base, o - step)`, and it is left out at home, where the clamped contacts check covers it) and a
    center bolt in its own nut (a screw reaches it by a helix, which a translation cannot model; the fastener checks
    cover it).
- P: corners (as above): every printed part in its print orientation, in every case including `SIDE`, reads no corner that
  "Retained sharp corners" does not list, and every non-optional row claims a finding. Overhang (a triangle is downward
  when its normal's print-axis component is below `-sin(45.5 degrees)`; the forbidden and allowed zones of "Printing and
  bed"; the supported `Rout` area is logged). Walls: the fixed figures as formulas (the foot and arm shell `Rout - Rin`,
  the tongue slab, the center tube at the counterbore, the sleeve journal), and, read on sections as the least distance
  between two loops less both loops' proven distance to the surface: the center's cap side wall at `a = 22.02`, the
  tile pocket wall on the bed face of the corner, edge and center at 0.125 to 2.0 above the bed, and the key pockets of
  the halves at `abs(z) = 1.0`, each 0.8 or more; and the wall between the joint counterbores and the +-Z bore at
  `abs(z)` 15.25 to 19.2, 1.0 or more (1.70 where the blunting cone meets the dome). Surface edge finishing: the K seam
  face is the only planar face group of 400 mm^2 or more (read from the verified mesh), and its rim stops 0.5 inside the
  sphere.
- F: each head top flush with its face within 1e-6, each nut inside its cavity or pocket (bounds), each tip inside a
  hole and not outside a face, no fastener overlaps the parts it passes through, 1.0 or more of material round every
  pocket and under every head pocket.

## Not applicable

Look-alike part marks do not apply: the 54 tiles are identical, and the two K hemispheres differ visibly (counterbore
depths, head pockets against hex pockets), so the model has no "Look-alike parts" section. Gear train clearances, arbor
collars and split shafts do not apply (see "Sleeve exception: clamped bushing"). Thin pins do not apply: the model has
no printed straight cylinder with a radius under 2 mm (the sleeve is a bushing of radius 3.2, and the keys are
rounded-rectangle bars). No part is pressed on a shaft. Every printed shaft-like part is covered by the sleeve exception.

## Representative cases

| Case | Params | `Rout` | `RK` | `w` | `CenterBoreTop` | `CenterTubeEnd` | `CenterShoulder` | `JunctionMargin` | `JointTilt` | `BluntRadius` |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| DEF | defaults, K | 23.05 | 20.55 | 4.55 | 2.85 | 15.25 | 22.35 | 0.30 | 31.073440 | 4.336107 |
| SPIDER | defaults, `CoreSpider` | 23.05 | 20.55 | 4.55 | 2.85 | 15.25 | 22.35 | 0.30 | 0 | 0 |
| MIN | every minimum, `TileBead` 0 (`FaceRound` 2.5, `CenterInnerRound` 3.5) | 23.05 | 20.55 | 4.55 | 2.85 | 15.25 | 22.35 | 0.30 | 31.073440 | 4.336107 |
| MAX | every maximum (`RadialClearance` 0.60, `SideClearance` 0.60, `InnerRound` 6.0, gaps 0.40, `TileBead` 0.20) | 22.90 | 20.40 | 4.40 | 3.00 | 15.40 | 22.20 | 1.15 | 31.327654 | 4.346160 |
| SIDE | defaults with `SideClearance` 0.60 | 23.05 | 20.55 | 4.40 | 2.85 | 15.25 | 22.35 | 0.15 | 31.073440 | 4.336107 |
| RI55 | defaults with `InnerRound` 5.5 (above `J1MaxInnerRound`) | 23.05 | 20.55 | 4.55 | 2.85 | 15.25 | 22.35 | 0.80 | 31.073440 | 4.336107 |

- Other derived values at every case: `PocketFloor` 26.45, `TileUnderside` 26.5 and `HeadToTileGap` 0.70. `CenterBoreRadius` is
  2.45 (2.60 at MAX).
- Raw block volumes at the default rounds: corner 5769.8229, edge 5825.8269, center 5722.8650 mm^3.
- Measured volumes (regression pins, `TestCubePuzzleVolumePins`; each is tested as `|V - pin| <= mesh bound + 0.5`, with
  the mesh bound at the chord of "Part fits"). They are labeled regression pins, not independent references:

  | Body | Pin (mm^3) | Chord | Mesh bound |
  | --- | ---: | ---: | ---: |
  | Corner piece (before tiles) | 5603.6001 | 0.025 | 0.022101 |
  | Edge piece (before tiles) | 4724.8075 | 0.015 | 0.011224 |
  | Center piece (before its tile) | 1690.9513 | 0.01 | 0.002563 |
  | K upper hemisphere | 16082.9486 | 0.02 | 0.012666 |
  | K lower hemisphere | 16085.5970 | 0.02 | 0.012666 |
  | Key | 67.7430 | 0.01 | 0.044034 |
  | Spider | 15040.7981 | 0.01 | 0.003167 |

## Sliding edge cap

The edge revision 5 print set uses the default stock edge and two stock tiles. Its cap carries both original tile
pockets, including the accepted 0.79 mm outer rims. The split plane is 25.50 mm from the cube origin along the
outward diagonal of the two tiled faces. The cap sits on the split face with both pockets facing up. The carrier
stands on the stock edge end with the rail rising from the build plate.

The carrier's dovetail has a 4.80 mm neck, a 7.80 mm head and a 2.70 mm height. The blind cap track has 0.10 mm of
horizontal clearance per flank and 0.15 mm of roof clearance. A 5.40 mm ramp rises 0.430 mm to a square holding
face. The socket leaves 0.160 mm over the crest and the holding face catches after 0.140 mm of withdrawal.
The flanks allow 0.180 mm of rigid lift, so the parts must flex 0.100 mm more during insertion.

Print one carrier, one cap and two tiles. The accepted converter study used PLA, a 0.4 mm nozzle, 0.42 mm lines,
three Arachne walls, 15% infill and a 0.12 mm first layer. The carrier uses 0.20 mm layers with supports from the bed
under the exposed shoulder, a 45° support threshold, a 0.20 mm top gap and a 4 mm outer brim. The cap and tiles use
0.06 mm layers with supports off. The cap bridges 8.17 mm at the track, 2.80 mm at the socket and 2.90 mm at the mouth.
The original converter parts fit in the print trial. Parts from the gallery generator still need a print trial.

In a CAD check of the gallery bodies at the default dimensions, the exported edge cleared all 12 continuous
quarter-turn cases with 103 stock neighbors. No repository test repeats this motion check. `TestSlidingEdge`
checks each part's container,
single solid shell, boundary-verified mesh, print bounds and volume, not motion.

## Sliding corner cap

The corner revision 1 print set uses the default stock corner and three stock tiles. One cap carries all three
original pockets and their 0.79 mm outer rims. The split plane lies 28.85 mm from the cube origin along the
outward corner diagonal. The slide axis points along (2, −1, −1) in cube coordinates. The corner uses the same
working dovetail, ramp and socket dimensions as the sliding edge cap. The rounded cap keeps the stock pocket
floors 2.12 mm apart at their closest sampled corners.

Print the cap on its split face and each tile on its flat face at 0.06 mm, with supports off. Print the
carrier on its 40.87 mm² flat foot at 0.20 mm with supports from the bed and the same support settings as the
edge carrier. Remove support from the exposed shoulders and rail mouth. The original converter parts printed
successfully. Parts from the gallery generator still need a print trial.

In a CAD check of the gallery bodies at the default dimensions, all three tile seats cleared by more than 0.020 mm, and
the gallery corner cleared 12 continuous quarter turns with 102 stock neighbors. No repository test repeats these
clearance and motion checks. `TestSlidingCorner` checks each part's container,
single solid shell, boundary-verified mesh, print bounds and volume, not clearance or motion.

## Feature names

The README's [Parts and names](README.md#parts-and-names) diagrams number these features. This table gives each
feature's term in the code and docs, and how its edges are finished.

### Corner piece

| # | Name | Code or docs term | Edges |
| --- | --- | --- | --- |
| 1 | Face round | `FaceRound` (3.0) | Rounded R3. |
| 2 | Tile pocket | `TilePocketTools`, `PocketHalf`, `PocketDepth` | Plan corners R2.45. The floor and groove corners are sharp, to mate with the tile. |
| 3 | Block inner face | `CornerInner` (10.0), "block inner faces" | Its edges to the visible faces are R3, and to the other inner faces R5 (#10). |
| 4 | Column | "corner column" (J1) | Its inner faces meet in R5 rounds (#10). |
| 5 | Foot | `FootOct`, `FootBlob` | See #6 to #9. |
| 6 | Foot inner face | `Rin` (21.0) | Its edges to the foot planes are sharp. |
| 7 | Foot plane | `FootPlane` (5.0) | Sharp where it meets `Rin` and `Rout`. The `Rout` edges of the x and y planes are retained sharp corners. |
| 8 | Foot round | `FootRound` (2.0) | Rounded R2. |
| 9 | J1 junction | J1, `CornerRootRound` (0.5) | Rounded R0.5 for `InnerRound` up to 5.08 and `RadialClearance` up to 0.54 (`J1MaxInnerRound`, `J1MaxRadialClearance`). Sharp outside that box, where Decad refuses the round, and where J1 is one closed edge (`InnerRound` 6). |
| 10 | Inner round | `InnerRound` (5.0) | Rounded R5. |

### Edge piece

| # | Name | Code or docs term | Edges |
| --- | --- | --- | --- |
| 1 | Face round | `FaceRound` (3.0) | Rounded R3. |
| 2 | Tile pocket | `TilePocketTools` | As on the corner. |
| 3 | Block side face (proposed) | `EdgeHalfLength` (9.25). instructions.md once calls these the block's "slab faces", the name it also gives the tongue faces (#9). | R3 to the visible faces and R5 to the inner faces (#4). The barrel cone (#8) blunts its edge with the lobe underside. |
| 4 | Inner round | `InnerRound` (5.0) | Rounded R5. |
| 5 | Block inner face | `LayerInner` (9.75), "block inner faces" | R3 to the visible faces. |
| 6 | Lobe, +X side | "lobes", `Ru` (23.5) | Its underside meets the tongue at J2 (#15), rounded. |
| 7 | Lobe, -X side | "lobes", `Ru` | As #6. |
| 8 | Barrel cone (proposed) | cone lines of `BarrelX` | It is the blunting. Its own edges are sharp. |
| 9 | Tongue | `TongueHalfWidth` (4.55), `SlabBox` | Its side faces meet the lobes at J2, rounded. Their edges with `Rin` and `Rout` are sharp. |
| 10 | Neck | "neck" | It meets the arm tops at J3 (#16), rounded. |
| 11 | Arm under the -Z center | "arms", `Rin`, `Rout` | Sharp edges. Its root, J3, is rounded. |
| 12 | Arm under the -Y center | "arms", `Rin`, `Rout` | As #11. |
| 13 | Tongue tip | `TongueTip` (5.0), "tongue tip plane" | Side edges rounded R0.75 on the slab primitive. The `Rin` and `Rout` edges stay sharp until Decad can fillet sphere ends. |
| 14 | Arm top | `Rout` (23.05) | Sharp edges. |
| 15 | J2 junction | J2, `LobeRootRound` (0.5), `LobeRootRoundWide` (0.55) | Rounded R0.5; R0.55 where a 0.5 round would end less than 0.05 mm past the arm corner (`RadialClearance` above about 0.556) (MAX: 1.5 µm, and Decad refuses it). See "Junction rounds". |
| 16 | J3 junction | J3, `ArmRootRound` (0.8) | Rounded R0.8. See "Junction rounds". |

### Center piece

| # | Name | Code or docs term | Edges |
| --- | --- | --- | --- |
| 1 | Face round | `FaceRound` (3.0) | Rounded R3. |
| 2 | Plan round | `CenterInnerRound` (6.0) | Rounded R6. |
| 3 | Tile pocket | `TilePocketTool` | As on the corner. |
| 4 | Cap | "cap", `CenterCut` (22.0) | R3 to the visible face, R6 plan rounds. |
| 5 | Cap cut face (proposed) | `CenterCut` (22.0) | Its edges are sharp: 159° to the underside and 90° to the cap's side faces. |
| 6 | Underside | `Ru` (23.5) | See #5 and #7. |
| 7 | Root round | "root round" | Rounded R0.5. |
| 8 | Tube | `CenterTubeRadius` (4.5) | See #7 and #9. |
| 9 | Tube end | `CenterTubeEnd` (15.25) | Its outer edge is chamfered 0.6. |
| 10 | Bore | `CenterBoreRadius` (2.45) | See #11. |
| 11 | Bore-top chamfer | `CenterBoreTop`, "bore-top chamfer" | Chamfered 0.4. |
| 12 | Shoulder | `CenterShoulder` (22.35) | Its corner to the counterbore wall is a retained sharp corner. |
| 13 | Counterbore | `CounterboreRadius` (3.65) | See #12. |

### K core

| # | Name | Code or docs term | Edges |
| --- | --- | --- | --- |
| 1 | Upper core half | "upper hemisphere" |  |
| 2 | Lower core half | "lower hemisphere" |  |
| 3 | Bearing sphere | `RK` (20.55) |  |
| 4 | Seam face | "seam face" | Its rim is chamfered (#5). |
| 5 | Seam rim chamfer | "seam rim" | Chamfered 0.5. |
| 6 | ±Z bore | `KBoreRadius` (4.95) | Floor corner rounded R0.5. |
| 7 | Seat | `Seat` (15.0) | Floor corner rounded R0.5. |
| 8 | Center bolt hole | `m2fastener.RoundedHoleTool` | Far end rounded R0.55. |
| 9 | ±Z nut cavity | `m2fastener.HexPocketTool` | Cap rounds R0.5. Hex corners sharp, to mate with the nut. |
| 10 | ±X and ±Y bore | `KBoreRadius`, "teardrop roof" | Floor corner R0.5. The teardrop start cap is chamfered. |
| 11 | Bolt half groove | "half grooves" | Far end rounded R0.55. |
| 12 | Seam nut cavity | "seam-split nut cavity" | Roof rounds R0.5. Hex corners sharp. |
| 13 | Joint head counterbore | "joint head counterbore" | Floor corner rounded R0.5. |
| 14 | Joint head pocket | `m2fastener.PocketTool` | Floor corner sharp, the head seat. |
| 15 | Joint bolt hole | `m2fastener.RoundedHoleTool`, `JointSites` |  |
| 16 | Joint nut counterbore | "joint nut counterbore" | Floor corner rounded R0.5. |
| 17 | Joint nut pocket | `m2fastener.RoundedHexPocketTool` | R0.5 rounds. Hex corners sharp, to mate with the nut. |
| 18 | Counterbore rim blunting | `BluntRadius` | Obtuse edges, sharp. |
| 19 | Key pocket | "key pockets" | Corners R1.05, ceiling chamfered 0.5. |
| 20 | Location key | "keys" | Corners R0.95, ends chamfered 0.55. |

### S core spider

| # | Name | Code or docs term | Edges |
| --- | --- | --- | --- |
| 1 | Spider | `CoreSpider` |  |
| 2 | ±Z seat | `Seat` (15.0), "discs" | Sharp edges. |
| 3 | Flat seat | `Seat`, "flats" | Sharp edges. |
| 4 | Bolt hole | `m2fastener.RoundedHoleTool` | Far end rounded R0.55. |
| 5 | Keyhole slot | "keyhole tool" | Cap loops rounded R0.5. Hex corners sharp. |

### Center stack

| # | Name | Code or docs term | Edges |
| --- | --- | --- | --- |
| 1 | Inner end | "inner end", `Seat` (15.0) | Sharp edges. |
| 2 | Journal | `SleeveJournalRadius` (2.2) | See #3. |
| 3 | Journal round | "journal and flange round" | Rounded R0.5. |
| 4 | Flange | `SleeveFlangeRadius` (3.2), `SleeveFlangeStart` (22.6) |  |
| 5 | Flange top | `SleeveTop` (25.8) | Sharp edges. |
| 6 | Head pocket | "head pocket" | Floor corner sharp, the head seat. |
| 7 | Sleeve bore | "bore" (radius 1.3) |  |
| 8 | Bolt head | `models/fastener` M2 preset | Bought. |
| 9 | Bolt shank | `models/fastener` M2 preset | Bought. |
| 10 | Nut | `models/fastener` M2 preset | Bought. |
