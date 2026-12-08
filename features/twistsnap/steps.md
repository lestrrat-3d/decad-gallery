# Twist-snap joint: Decad steps

These steps compile [instructions.md](instructions.md) into Sketch and Decad operations. Package
`features/twistsnap`, import path `github.com/lestrrat-3d/decad-gallery/features/twistsnap`. Units are
millimeters and degrees. Every size named here is defined in the instructions' "Fixed sizes" table; declare each as
an exported constant with that name.

## Exported API

- The fixed sizes as exported `float64` constants, plus `PlugEnd` (-14.6), `GrooveFloor` (-14.9), `LugCone` (5.4),
  `LedgeCone` (5.7), `RootCentre` (12.4), and the variable `RootAlong` = `math.Sqrt(RootCentre*RootCentre -
  (LugHalfWidth+LugRootRadius)*(LugHalfWidth+LugRootRadius))`.
- `Params{EndFlank, BumpHeight float64}`, `DefaultParams()` (45, 0.7), `PermanentParams()` (90, 0.8),
  `Params.Validate() error`, `Params.Squeeze() float64` (`BumpHeight - FreeAxialRoom`), and the range constants
  `MinEndFlank` 45, `MaxEndFlank` 90, `MinBumpHeight` 0.65, `MaxBumpHeight` 0.9.
- `Params.BumpOutline() [3][2]float64` and `Params.HollowOutline() [3][2]float64`: the (t, N) corners of the bump
  and the hollow in the order base corner toward -t, base corner toward +t, ridge or apex, from the formulas in the
  instructions' "Bumps" and "Hollows".
- `NewDocument(opts ...decad.DocumentOption) *decad.Document`: `decad.New` with
  `decad.WithChainTolerance(units.Millimeters(ChainTolerance))` first and `opts` after it. `ChainTolerance` is 0.05.
- `Apply(ctx, doc, p, f r3.Frame, female, male *decad.Body) (*Joint, error)`. `Joint` holds `Female`, `Male` and
  `Sketches []*sketch.Sketch`, every sketch `Apply` made, in build order.
- `EntryTransform(f r3.Frame) (r3.Transform, error)`: `r3.RotationAround(f.Origin(), f.N(), units.Degrees(-90))`.
- `BuildDemo(ctx, doc, p) (*Demo, error)`, `DemoFrame() r3.Frame` (world origin, U = +X, V = +Y), and the container names
  `SocketBlocksContainerName` ("Socket Blocks") and `PlugBlocksContainerName` ("Plug Blocks"). `Demo` holds
  `Params`, `Frame`, `Female`, `Male`, `Joint` and `Sketches` (the two block sketches, then the joint's).
  Export the demo sizes `DemoSize` 56, `DemoFemaleDepth` 22, `DemoFlangeThickness` 8 and `DemoChamfer` 0.5.

Wrap every error with `twistsnap:` and the step that failed.

## Shared helpers

- Frames at angle a: `e(a) = cos(a) U + sin(a) V`, `t(a) = N x e(a)`, from the joint frame `f`.
  - Female (`exactAngleDirs`): use the exact values at 0, 90, 180 and 270 degrees (cos 1, 0, -1, 0 and sin 0, 1, 0,
    -1). With `math.Sincos(pi)` the a = 180 frame is one ulp off, so the slot's side wall is not exactly in the plane
    of the groove's entry-side wall, and Decad refuses to cut the slot after the groove.
  - Male (`angleDirs`): compute cos(a) and sin(a) with `math.Sincos(a * math.Pi / 180)`, 90 and 270 included. With
    an exactly axis-aligned lug frame at a = 90, Decad refuses to join the lug to the plug ("two operand facets
    overlap in one plane"), and with the rounded values it joins them. This is a Decad refusal to fix upstream; the
    shape is the same either way.
- `planeSketch(origin, u, v r3.Vec)`: `r3.NewFrame`, a fresh `sketch.NewWorld()`, `CreatePlaneFromFrame`,
  `CreateSketch`. The sketch's u axis is its horizontal (x) axis and v its vertical (y) axis.
- `finish(ctx, sk)`: `sk.Solve(ctx)`, then `sketchcheck.VerifyFullyConstrained(ctx, sk)` from
  `github.com/lestrrat-3d/decad-gallery/internal/sketchcheck`, then select the one profile that is `Valid` and has no
  holes. Refuse zero or several.
- `extrude(doc, sk, profile, length)`: `decad.Extrude(doc, sk, profile, decad.Distance{D:
  units.Millimeters(length), Dir: decad.Along})`. Every prism here extrudes along its plane's normal u x v.
- `revolve(doc, sk, profile)`: `decad.Revolve(doc, sk, profile, decad.ConstructionAxis{Origin: f.Origin(), Dir:
  f.N()}, decad.FullRevolution{})`.
- Booleans: before each `decad.Cut`, `decad.Union` or `decad.Intersect`, move the second operand into the first
  operand's container (`doc.ContainerOf(first)`, then `AddBody(second)`). Each Boolean retires its operands and
  returns a new body.
- A half-section sketch for a revolve lies on the plane with origin O, u = U and v = N, so its x is r and its y is N.
  The revolve axis is the sketch's vertical line x = 0.

Record every sketch in the order it is made.

## 1. Validate

Reject a nil ctx, doc, female or male, and an invalid frame (`!f.IsValid()`). Call `p.Validate()`: each input must be
finite and inside its range; the error names the input, its value and the range.

For each host, read `Bounds()`, map its eight corners into the frame with `f.ToLocal`, and take the local minimum
and maximum on each axis. With tol = `Bounds().Bound.Base()` + 1e-6, require:

- Female: min U and min V <= -18.8 + tol, max U and max V >= 18.8 - tol, min N <= -16.3 + tol, |max N| <= tol.
- Male: min U and min V <= -13.55 + tol, max U and max V >= 13.55 - tol, |min N| <= tol, max N >= 1.8 - tol.

Each refusal names the host and the failed check.

## 2. Female: bore

Half-section sketch (see "Shared helpers"). Points, then entities:

- P0 (0, -15.5), P1 (11.75, -15.5), centre K (11.75, -15), P2 (12.25, -15), P3 (12.25, -1), P4 (13.25, 0),
  P5 (13.25, 1), P6 (0, 1).
- Lines P0-P1, P2-P3, P3-P4, P4-P5, P5-P6, P6-P0, and the arc `CreateArc(K, P1, P2)` (counterclockwise from P1 to P2).

Constraints (15, for 15 degrees of freedom):

- `NewVerticalPoints(origin, P0)`, `NewVerticalDistance(P0, origin, BoreDepth)`.
- `NewHorizontal(P0P1)`, `NewRadius(arc, FloorRound)`, `NewTangent(P0P1, arc)`, `NewTangent(P2P3, arc)`.
- `NewVertical(P2P3)`, `NewHorizontalDistance(origin, P2, BoreRadius)`.
- `NewVerticalDistance(P3, origin, MouthChamfer)`, `NewHorizontalDistance(P3, P4, MouthChamfer)`,
  `NewHorizontalPoints(origin, P4)`.
- `NewVertical(P4P5)`, `NewHorizontal(P5P6)`, `NewVertical(P6P0)`, `NewVerticalDistance(origin, P6, 1)`.

`finish`, `revolve`, then `decad.Cut(female, bore)`.

## 3. Female: slot tool (for a = 0, then a = 180)

Sketch on the plane with origin O + N * (-SlotDepth), u = e(a), v = t(a). Let w = `SlotHalfWidth`, o = `SlotReach`,
r = `SlotRound`, si = `SlotInner`.

Points, in outline order:

- Im (si, -w), P1 (o - r, -w), P2 (o, -w + r), P3 (o, w - r), P4 (o - r, w), Ip (si, w).
- Arc centres K1 (o - r, -w + r) and K2 (o - r, w - r).

Entities: lines Im-P1, P2-P3, P4-Ip, Ip-Im; arcs `CreateArc(K1, P1, P2)` and `CreateArc(K2, P3, P4)`.

Constraints (14, for 14 degrees of freedom):

- Side lines: `NewHorizontal(Im-P1)`, `NewHorizontal(P4-Ip)`, `NewVerticalDistance(Im, origin, w)`,
  `NewVerticalDistance(origin, Ip, w)`.
- Closing line: `NewVertical(Ip-Im)`, `NewHorizontalDistance(origin, Im, si)`.
- Outer face: `NewVertical(P2-P3)`, `NewHorizontalDistance(origin, P2, o)`.
- Rounds: `NewRadius(arc1, r)`, `NewTangent(Im-P1, arc1)`, `NewTangent(P2-P3, arc1)`, `NewRadius(arc2, r)`,
  `NewTangent(P2-P3, arc2)`, `NewTangent(P4-Ip, arc2)`.

`finish`, extrude by `SlotDepth` + 1 (to N = +1).

## 4. Female: groove tool (for a = 0, then a = 180)

### Plan prism

Sketch on the plane with origin O + N * `GrooveFloor`, u = e(a), v = t(a). Let w = `SlotHalfWidth`, R =
`GrooveRadius`, r = `SlotRound`, rc = R - r. Points, in outline order:

- I (`SlotInner`, -w): the start of the entry side, the same point as the slot's Im.
- G1 (gx, -w) with gx = sqrt(rc^2 - (w - r)^2): the start of the first round, on the side line. Its centre is
  K1 (gx, -(w - r)).
- G2 = K1 * R / rc: the end of the first round, on the outer wall.
- G3 = K2 * R / rc, with K2 (-(w - r), gx): the start of the second round, on the outer wall.
- G4 (-w, gx): the end of the second round, on the end wall.
- I' (-w, `SlotInner`): the end of the end wall.

Entities: lines I-G1, G4-I', I'-I; arcs `CreateArc(K1, G1, G2)`, `CreateArc(origin, G2, G3)` (the
outer wall, centred on the sketch origin) and `CreateArc(K2, G3, G4)`.

Constraints (13, for 13 degrees of freedom):

- Entry side: `NewHorizontal(I-G1)`, `NewVerticalDistance(I, origin, w)`, `NewHorizontalDistance(origin, I,
  SlotInner)`.
- Outer wall: `NewRadius(outer, R)`.
- First round: `NewRadius(arc1, r)`, `NewTangent(I-G1, arc1)`, `NewTangentCircles(outer, arc1, true)`.
- Second round: `NewRadius(arc2, r)`, `NewTangent(G4-I', arc2)`, `NewTangentCircles(outer, arc2, true)`.
- End wall: `NewVertical(G4-I')`, `NewHorizontalDistance(G4, origin, w)`, `NewVerticalDistance(origin, I',
  SlotInner)`.

The closing line I'-I takes no constraint.

`finish`, extrude by -5 - `GrooveFloor` = 9.9. Round the floor's rim: `decad.Fillet(plan,
decad.Edges(decad.OuterLoopOf(decad.CapStart(plan))), units.Millimeters(SlotRound))`. The start cap is the floor at
N = `GrooveFloor`. The round on the closing line I'-I lies inside the bore, which is already cut.

### Chamber

Half-section sketch. Points C0 (0, -16), C1 (19, -16), C2 (19, `LedgeCone` - 19), C3 (`LedgeCone` + 6, -6),
C4 (0, -6); lines around them in that order. Constraints (10):

- `NewVerticalPoints(origin, C0)`, `NewVerticalDistance(C0, origin, 16)`, `NewHorizontal(C0C1)`,
  `NewHorizontalDistance(origin, C1, 19)`, `NewVertical(C1C2)`.
- `NewVerticalDistance(C2, origin, 19 - LedgeCone)`, `NewHorizontalDistance(origin, C3, LedgeCone + 6)`,
  `NewVerticalDistance(C3, origin, 6)`.
- `NewHorizontal(C3C4)`, `NewVertical(C4C0)`.

`finish`, `revolve`.

### Tool and cut

`groove = decad.Intersect(plan, chamber)`. Cut the groove first, then the slot: `female = decad.Cut(female,
groove)`, then `female = decad.Cut(female, slot)`. Do this for a = 0, then repeat steps 3 and 4 for a = 180.

## 5. Female: bumps (for a = 90, then a = 270)

Sketch on the plane with origin O + e(a) * `BumpInner`, u = t(a), v = N. Its normal is t x N = e(a), so the prism
extrudes outward. Take the three corners B1, B2, B3 from `p.BumpOutline()`: B1 and B2 on the base, B3 the ridge.
Lines B1-B2, B2-B3 and B1-B3, each created from its first-named point to its second, so the angles below read from
B1 and B2.

Constraints (6):

- `NewHorizontal(B1B2)`, and `NewVerticalDistance(B1, origin, 0.3 - GrooveFloor)`: the base sits at N =
  `GrooveFloor` - 0.3 = -15.2.
- `NewHorizontalDistance(origin, B3, BumpOffset)`, `NewVerticalDistance(B3, origin, -(GrooveFloor +
  p.BumpHeight))`.
- `NewAngle(B1B2, B1B3, 45)`: the entry flank rises at 45 degrees from the base.
- End flank: when `EndFlank` is 90, `NewVertical(B2B3)`. Otherwise `NewAngle(B1B2, B2B3, 180 - EndFlank)`, the angle
  from the base's direction (toward +t) to the flank's direction (from B2 up to B3).

Check `NewAngle`'s sign convention against `go doc github.com/lestrrat-3d/sketch.NewAngle`; the solved B2 must land
on `BumpOutline`'s B2 within 1e-6.

`finish`, extrude by `BumpOuter - BumpInner`, then `female = decad.Union(female, bump)`.

## 6. Male: plug

Sketch on the plane with origin O + N * `PlugEnd`, u = U, v = V. One circle centred on the sketch's origin point,
`CreateCircle(sk.Origin(), PlugRadius)`, with `NewRadius(circle, PlugRadius)`. `finish`, extrude by 1 - `PlugEnd` (to N = +1).

Chamfer its tip: `decad.Chamfer(plug, decad.Edges(decad.OuterLoopOf(decad.CapStart(plug))),
units.Millimeters(EdgeChamfer))`. `male = decad.Union(male, plug)`.

Root round: find the edge of `male` whose start point lies at N = 0 (|ToLocal.Z| <= 1e-6) and at distance
`PlugRadius` from the axis (within 1e-3); call its start point s. `male = decad.Fillet(male,
decad.Edges(decad.Circular(), decad.EndpointAt(s)).Exactly(1), units.Millimeters(PlugRootRadius))`.

## 7. Male: lugs (for a = 90, then a = 270)

### Plan prism

Sketch on the plane with origin O + N * `PlugEnd`, u = e(a), v = t(a). Let h = `LugHalfWidth`, R = `LugRadius`, Rr =
`LugRootRadius`, oe = sqrt(R^2 - h^2). Points, in outline order:

- Am (6, -5.25), Qm (RootAlong - qd, -5.25), Sm (RootAlong, -h), Om (oe, -h), Op (oe, h), Sp (RootAlong, h),
  Qp (RootAlong - qd, 5.25), Ap (6, 5.25), with qd = sqrt(Rr^2 - (h + Rr - 5.25)^2) = 0.4330127018922193.
- Root round centres Cm (RootAlong, -(h + Rr)) and Cp (RootAlong, h + Rr).

Entities: lines Am-Qm, Sm-Om, Op-Sp, Qp-Ap, Ap-Am; arcs `CreateArc(Cm, Sm, Qm)` and `CreateArc(Cp, Qp, Sp)` (the
root rounds, each swept counterclockwise the short way) and `CreateArc(origin, Om, Op)` (the outer arc).

Constraints (17, for 17 degrees of freedom):

- Outer arc: `NewRadius(outer, R)`.
- Sides: `NewHorizontal(Sm-Om)`, `NewHorizontal(Op-Sp)`, `NewVerticalDistance(Om, origin, h)`,
  `NewVerticalDistance(origin, Op, h)`.
- Each root round: `NewRadius(arc, Rr)`, `NewTangent(side, arc)`, `NewDistance(origin, centre, RootCentre)`.
- Root arc ends: `NewVerticalDistance(Qm, origin, 5.25)`, `NewVerticalDistance(origin, Qp, 5.25)`.
- Inner closure: `NewHorizontal(Am-Qm)`, `NewHorizontal(Qp-Ap)`, `NewVertical(Ap-Am)`,
  `NewHorizontalDistance(origin, Am, 6)`.

The line t = -5.25 meets the root round's circle at e = RootAlong - qd and e = RootAlong + qd; Qm is the inner one.
`finish`, extrude by 9 (to N = -5.6).

Chamfer the five outer bottom edges: on the prism's `Edges()`, keep each edge whose start and end both lie at N =
`PlugEnd` (|local N - PlugEnd| <= 1e-6) and that has at least one end farther than 12 from the axis (Qm and Qp
are at 11.901, the root arcs' outer ends at 12.186). Name each kept
edge with `decad.EndpointAt(start)` and `decad.EndpointAt(end)` in one branch, join the branches with `Or`, and call
`decad.Chamfer(plan, query.Exactly(5), units.Millimeters(EdgeChamfer))`. Refuse a count other than 5.

### Cone

Half-section sketch. Points L0 (0, `PlugEnd` - 1), L1 (17.5, `PlugEnd` - 1), L2 (17.5, `LugCone` - 17.5), L3 (10,
`LugCone` - 10), L4 (0, `LugCone` - 10); lines around them in that order. Constraints (10):

- `NewVerticalPoints(origin, L0)`, `NewVerticalDistance(L0, origin, 1 - PlugEnd)`, `NewHorizontal(L0L1)`,
  `NewHorizontalDistance(origin, L1, 17.5)`, `NewVertical(L1L2)`.
- `NewVerticalDistance(L2, origin, 17.5 - LugCone)`, `NewHorizontalDistance(origin, L3, 10)`,
  `NewVerticalDistance(L3, origin, 10 - LugCone)`.
- `NewHorizontal(L3L4)`, `NewVertical(L4L0)`.

`finish`, `revolve`.

### Join

`lug = decad.Intersect(plan, cone)`, then `male = decad.Union(male, lug)`. Repeat for a = 270.

## 8. Male: hollows (for a = 90, then a = 270)

Sketch on the plane with origin O + e(a) * `HollowInner`, u = t(a), v = N. Corners H1, H2, H3 from
`p.HollowOutline()`; lines H1-H2, H2-H3 and H1-H3, created in that direction. Constraints (6):

- `NewHorizontal(H1H2)`, `NewVerticalDistance(H1, origin, -GrooveFloor)` (the base is at N = `GrooveFloor`).
- `NewHorizontalDistance(origin, H3, apex t)`, `NewVerticalDistance(H3, origin, -(apex N))`.
- `NewAngle(H1H2, H1H3, 45)`.
- End flank: as in step 5, with H2-H3 in place of B2-B3.

`finish`, extrude by `HollowOuter - HollowInner`, then `male = decad.Cut(male, hollow)`.

Check at the boundary: both results are solid (`IsSolid()`). Return them in the `Joint`.

## 9. Demo

- Female block: sketch on the plane with origin (0, 0, -22), u = +X, v = +Y, a 56 by 56 square centred on the sketch
  origin: corners c0 (-28, -28), c1 (28, -28), c2 (28, 28), c3 (-28, 28) and the four lines between them in that
  order. Constrain it with `NewHorizontal(c0c1)`, `NewVertical(c1c2)`, the origin as the midpoint of both diagonals
  (`NewMidpointOf(origin, c0, c2)` and `NewMidpointOf(origin, c1, c3)`), `NewHorizontalDistance(c0, c1, 56)` and
  `NewVerticalDistance(c1, c2, 56)`. The two midpoints already make the outline a parallelogram, so a second
  horizontal or vertical constraint would be redundant. `finish`, extrude by 22.
  Chamfer all twelve edges: `decad.Chamfer(block, decad.Edges().Exactly(12), units.Millimeters(DemoChamfer))`.
- Male block: the same square on the plane through the world origin, extruded by 8. Chamfer its eight horizontal
  edges: `decad.Edges(decad.ParallelTo(r3.Vec{X: 1})).Or(decad.ParallelTo(r3.Vec{Y: 1})).Exactly(8)`.
- Create the containers with `doc.Root().ChildNamed(SocketBlocksContainerName)` and
  `ChildNamed(PlugBlocksContainerName)`, and add each block with `AddBody` before `Apply`.
- `Apply` at `DemoFrame()`.

Check at the boundary: `doc.VerifyContainers().Err()` is nil.

## 10. Geometry checks

The tests (not part of the emission) check, for both presets and every representative case that builds:

- Every sketch verifies as in "Shared helpers".
- Bounds and containers of both blocks.
- Clearances at the entry and the locked pose: the male block cut off above N = -0.25, meshed at its held bound,
  proves farther than 0.1 mm from the female mesh, with `decad.MeshSurface.ProveFartherThan`.
- Corners of both blocks with `internal/cornercheck`, the female along +N and the male along -N, at the middle of each
  run of layers and through the click and the cones.
- Edge finishing on both blocks and the plug end face.
- The latch: a section through the locked lug at r = 15 shows the bump's end flank at `EndFlank` and its ridge
  `BumpHeight - Play` above the lug bottom.
