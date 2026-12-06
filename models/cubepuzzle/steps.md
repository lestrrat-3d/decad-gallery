# Cube puzzle Decad steps

Follow `instructions.md` for every dimension, limit, fit and rule; this file maps them to Sketch and Decad operations.
The package is `cubepuzzle` in `models/cubepuzzle`. It has exactly nine Go files, with these names:

| File | Holds |
| --- | --- |
| `document.go` | `NewDocument`, the shared unexported helpers (error wrapping, sketch finishing, revolve helpers) |
| `params.go` | exported constants, `CoreKind`, `Params`, `DefaultParams`, `Validate`, `Derive`, `Dimensions` |
| `blocks.go` | `cornerBlock`, `edgeBlock`, `centerBlock` and their edge selectors |
| `pieces.go` | `cornerPiece`, `edgePiece`, `centerPiece`, `pieceOperands`, the barrel and the center cutter |
| `tiles.go` | the tile, the pocket tools, bead and groove plates, pocket poses |
| `stack.go` | the center sleeve, `BuildSleeve`, the bolt and nut of one stack |
| `core.go` | the K hemispheres, keys, joint fasteners, and the S spider |
| `placement.go` | the rotation tables and the copy helpers |
| `assembly.go` | `Piece`, `Stack`, `Model`, `Build`, the containers |

Every error message starts with `cubepuzzle: `, and every Sketch or Decad error is wrapped with the step that failed
(`fmt.Errorf("cubepuzzle: <step>: %w", err)`). A Sketch or Decad refusal on the default case is a decad blocker: return
the wrapped error, and report the smallest failing case. Never replace a refused operation with different geometry,
and never add fallback geometry.

Rules that hold for every operation below:

- Decad Booleans (`Union`, `Cut`, `Intersect`) and `Transform` retire (consume) their operand bodies and return a new
  body. A body that is needed twice is built twice, or copied with `decad.Copy(body).Do(ctx)` before the first use. A
  tool is always built fresh for each cut. A failed Boolean leaves its operands live.
- Every operation takes the same `ctx`. `ctx.Err()` is checked before each major step and wrapped.
- Every sketch is on its own `sketch.NewWorld()`, on a plane from an `r3.Frame` (`CreatePlaneFromFrame`), solved with
  `Solve`, and checked with `sketchcheck.VerifyFullyConstrained` (status `FullyConstrained`, DOF 0, no redundant
  constraint, no conflict, and `report.Check()`). A `Verify` failure is a blocker: add no point-fixing constraint only
  to force DOF 0. Anchor each sketch to its origin or a reference entity, and constrain other geometry with geometric
  constraints (horizontal, vertical, tangent, point on line, angle, radius) and dimensions measured from the origin or
  between entities. Every verified sketch is appended to the list that the caller returns and `Model.Sketches` holds. That
  includes the sketches of every `fastener.Bolt` and `fastener.Nut` the model places (the six center stacks and, for
  `CoreSphere`, the two joint bolts and nuts): append `bolt.Sketches()` and `nut.Sketches()` (both exported methods of
  `models/fastener`) to the same list, in build order, right after the body is placed. The tools that `m2fastener` returns
  already hand back their sketch; keep those too.
- A 45 degree profile line carries an explicit angle constraint, never two coordinate dimensions that merely imply 45
  degrees. This applies to the three 45 degree profile corners of the center cutter chamfer (`### centerPiece`), the
  rim-blunting cone (section 7) and the spider cones (section 7), and the barrel cone lines (`### edgePiece`). At such a line
  the far end point takes one coordinate dimension, and `sketch.NewAngle(l1, l2, a)` (signed, counterclockwise from `l1`'s
  start-to-end direction to `l2`'s) fixes the other coordinate. A second dimension on that point would be redundant. The
  step for each profile states the line pair and the angle for the profile as listed; if the lines are created in the
  reverse direction, negate the angle or swap the lines.
- Never dimension a point that a later `sketch.CreateFillet` removes: the fillet deletes the corner point with every
  constraint that names it. Dimension the lines that meet at the corner instead (`NewPointOnLine` or
  `NewDistancePointLine` from the origin, horizontal and vertical constraints). This covers every rounded corner below:
  the raw-block and tile rectangles, the `CenterCutter` crossing of the `Ru` arc and the line `rho = 4.5`, the sleeve corner
  `(2.2, 22.6)`, and the bore and joint-bore floor corners.
- Where this file gives a profile and no constraint list, constrain it with horizontal, vertical, tangent, angle, radius,
  point-on-line and origin-distance constraints until `Verify` reports `FullyConstrained` with no redundancy. Arc end
  points that the arc radius already fixes take one coordinate only (`sketchcheck.DimensionArcEnd`).
- Every `r3` constructor and combiner (`NewFrame`, `FromFrame`, `Translation`, `RotationAround`, `Then`) returns an error;
  wrap and return it.
- A profile is selected with `sk.Profiles()`: it is the one valid profile with no holes unless a step names another
  rule. "Not exactly one" is an error.
- Create the lines of every closed polygon profile head to tail in one walk (each line starts where the previous one ends),
  never with some lines reversed. Decad's convex-prism chamfer reads the section's segments in that order.
- Distances are millimeters (`units.Millimeters`), angles degrees (`units.Degrees`) at the Decad boundary. Internal
  arithmetic is float64.

## 1. Document (document.go)

```go
func NewDocument(opts ...decad.DocumentOption) *decad.Document
```

`NewDocument` returns `decad.New(append([]decad.DocumentOption{decad.WithChainTolerance(units.Millimeters(
ChainTolerance))}, opts...)...)` (the chain tolerance option comes first).

Shared unexported helpers, all in this file:

- `wrap(step string, err error) error` returns `fmt.Errorf("cubepuzzle: %s: %w", step, err)`.
- `mm(v float64) units.Value` is `units.Millimeters(v)`.
- `newSketch(f r3.Frame) (*sketch.Sketch, error)` makes a world, a plane from the frame, and a sketch on it.
- `solveVerified(ctx, sk) error` solves and verifies a sketch as above. `soleProfile(sk) (*sketch.Profile, error)`
  returns the one valid profile without holes. `finishSketch(ctx, sk) (*sketch.Profile, error)` is both in one call. The
  barrel sketch (see `### edgePiece`) uses `solveVerified` and picks its own regions.
- Every `m2fastener` tool (`PocketTool`, `HoleTool`, `RoundedHoleTool`, `HexPocketTool`, `RoundedHexPocketTool`) returns the
  tool body, its sketch and an error. Keep the sketch with the model's sketches.
- `ball(ctx, doc, r float64) (*decad.Body, *sketch.Sketch, error)` builds `Ball(r)` at the origin: a sketch on the frame
  `(origin (0,0,0), U = +X, V = +Y)`. Points `a = (-r, 0)` and `b = (r, 0)`; `arc = CreateArc(origin, a, b)`; the line
  `axis = CreateLine(a, b)`. Constraints: `NewRadius(arc, r)`, `NewVerticalDistance(origin, a, 0)`, `NewHorizontal(axis)`.
  `decad.Revolve(doc, sk, profile, decad.ConstructionAxis{Origin: (0,0,0), Dir: (1,0,0)}, decad.FullRevolution{})`.
  The arc starts on the axis, so Decad records the sphere's radius exactly.
- `revolveAbout(ctx, doc, f r3.Frame, axisOrigin, axisDir r3.Vec, build func(sk *sketch.Sketch) error) (*decad.Body,
  *sketch.Sketch, error)` makes a sketch on `f`, lets `build` add the closed profile, finishes the sketch, and revolves
  the profile fully (`decad.FullRevolution{}`) about the construction axis. The axis lies in the sketch plane, and the
  profile lies on one side of it. Every revolve profile below is a closed loop of lines and tangent arcs in the sketch's
  (U, V) coordinates; "rounded corner R" means the two lines (or line and arc) meet at a corner point and
  `sketch.CreateFillet(sk, e1, e2, corner, R)` rounds it (a sketch fillet, never a `Fillet` on a body).
- `axisFrame(origin, axis r3.Vec) (r3.Frame, error)` returns the frame whose V is `axis` and whose U is the first of
  (+X, +Y, +Z) that is not parallel to `axis` and orthogonalized against it (so that U x V is a unit vector). Revolve
  profiles for a center, a bore or a sleeve are drawn in (rho, a) with U = rho and V = the axis.

## 2. Validate and derive (params.go)

Exported constants (float64 unless noted, values from "Fixed dimensions" in instructions.md): `Pitch`, `HalfSize`,
`CornerInner`, `EdgeHalfLength`, `LayerInner`, `Rin`, `Ru`, `FootPlane`, `FootRound`, `TongueTip`, `CenterTubeRadius`,
`CenterCut`, `Seat`, `KBoreRadius`, `SleeveJournalRadius`, `SleeveFlangeRadius`, `SleeveFlangeStart`, `SleeveTop`,
`TileThickness`, `TileHalf`, `TileCornerRadius`, `TileTopChamfer`, `PocketHalf`, `PocketCornerRadius`, `PocketDepth`,
`BeadLevel`, `CounterboreRadius`, `ChainTolerance`, `CenterBoltLength = 18.0`, `JointBoltLength = 25.0`,
`CornerRootRound = 0.5`, `J1MaxInnerRound = 5.08`, `J1MaxRadialClearance = 0.54`, `LobeRootRound = 0.5`,
`LobeRootRoundWide = 0.55`, `ArmRootRound = 0.8`.

```go
type CoreKind int
const ( CoreSphere CoreKind = iota; CoreSpider )
func (k CoreKind) String() string              // "sphere", "spider"; other values "CoreKind(%d)"
type Params struct {
    Core                                   CoreKind
    RadialClearance, SideClearance         float64
    FaceRound, InnerRound, CenterInnerRound float64
    CenterRadialGap, CenterAxialGap, TileBead float64
}
func DefaultParams() Params                    // 0.45, 0.45, 3.0, 5.0, 6.0, 0.25, 0.25, 0.12, CoreSphere
func (p Params) Validate() error
func (p Params) Derive() (Dimensions, error)
```

`Validate` checks, in this order, with a 1e-9 tolerance in the permissive direction (`v >= lo-1e-9 && v <= hi+1e-9`, so
NaN and infinities fail):

| # | Field | Range | Message |
| ---: | --- | --- | --- |
| 1 | `Core` | `CoreSphere` or `CoreSpider` | `cubepuzzle: Core must be CoreSphere or CoreSpider, got <n>` |
| 2 | `RadialClearance` | 0.45 to 0.60 | `cubepuzzle: RadialClearance must be from 0.45 to 0.6 mm, got <v>` |
| 3 | `SideClearance` | 0.45 to 0.60 | the same form, field `SideClearance` |
| 4 | `FaceRound` | 2.5 to 3.0 | the same form, field `FaceRound` |
| 5 | `InnerRound` | 5.0 to `min(6.0, FaceRound + 3.0)` | the same form with the computed upper limit |
| 6 | `CenterInnerRound` | `FaceRound + 1.0` to `FaceRound + 3.0` | the same form with the computed limits |
| 7 | `CenterRadialGap` | 0.25 to 0.40 | the same form |
| 8 | `CenterAxialGap` | 0.25 to 0.40 | the same form |
| 9 | `TileBead` | 0 to 0.20 | the same form |

Fields 5 and 6 are checked only after fields 4 (their limits depend on `FaceRound`). Format limits with `%g`.

`Dimensions` holds, in this order and with these names:

```go
type Dimensions struct {
    Rout, RK, TongueHalfWidth, CenterBoreRadius, CenterBoreTop, CenterTubeEnd, CenterShoulder float64
    PocketFloor, TileUnderside, HeadToTileGap                                                float64
    JointTilt, BluntRadius                                                                   float64 // degrees, mm; 0 for CoreSpider
    JunctionMargin                                                                           float64
    J1Rounded                                                                                bool
    LobeRound                                                                                float64
    CenterSites [6]m2fastener.Site // order -Z, +Z, -X, +X, -Y, +Y
    JointSites  [2]m2fastener.Site // zero for CoreSpider
    CornerSigns [8]r3.Vec; EdgeDirs [12]r3.Vec; CenterAxes [6]r3.Vec // placement order (section 8)
}
```

`Derive` calls `Validate` first, makes no geometry call, and computes (formulas of "Derived values"):
`Rout = Ru - RadialClearance`, `RK = Rin - RadialClearance`, `TongueHalfWidth = FootPlane - SideClearance`,
`CenterBoreRadius = SleeveJournalRadius + CenterRadialGap`, `CenterBoreTop = CenterBoreRadius + 0.4`,
`CenterTubeEnd = Seat + CenterAxialGap`, `CenterShoulder = SleeveFlangeStart - CenterAxialGap`, `PocketFloor =
HalfSize - PocketDepth`, `TileUnderside = HalfSize - TileThickness`, `HeadToTileGap = TileUnderside - SleeveTop`,
`JunctionMargin = TongueHalfWidth - (EdgeHalfLength - InnerRound)`, `J1Rounded = d > 0 and InnerRound <=
J1MaxInnerRound and RadialClearance <= J1MaxRadialClearance` (corner step 4), and for `CoreSphere` `JointTilt =
degrees(asin(7.5 sqrt(2) / RK))` and `BluntRadius = 3.2 / cos(JointTilt) + 0.6`.
corner W: with `w = TongueHalfWidth` and the landing `l` of edge step 6, `setback(r) = sqrt(Rout^2 - w^2 - l^2) -
sqrt((Ru - r)^2 - (w + r)^2 - l^2)` (0.175 at the defaults; at MAX 0.0015 for 0.5 and 0.071 for 0.55).

Sites. Center site `i` for axis `u = CenterAxes[i]`: `Head = SleeveTop * u`, `Dir = -u`, `Length = CenterBoltLength`,
`Cavity = SleeveTop - 13.0` (12.8), and `Corner` per core: `CoreSphere`: for axes `+-Z` `(1,0,0)`, `+-X` `(0,1,0)`,
`+-Y` `(1,0,0)`; `CoreSpider`: `+-Z` `(1,1,0)/sqrt(2)`, `+-X` and `+-Y` `(0,0,1)`. Joint sites (`CoreSphere` only): `Head =
(7.5, 7.5, 13.5)` and `(-7.5, -7.5, 13.5)`, `Dir = (0,0,-1)`, `Corner = (1,0,0)`, `Length = JointBoltLength`, `Cavity =
25.1`. Every site passes `Site.Validate()`.

After the formulas, `Derive` checks, each returning a `cubepuzzle: ` error that names the quantity (1e-9 tolerance in
the permissive direction):

1. `JunctionMargin >= 0.15`, then `LobeRound` exists (no radius meeting the 0.05 setback is an error).
2. `CenterBoreTop <= SleeveFlangeRadius - 0.2`.
3. Pocket margin `>= 0.5`. With `a = EdgeHalfLength - FaceRound` (the center face's flat half width), `rr = CenterInnerRound
   - FaceRound` (its flat corner radius), `cf = a - rr`, `cp = PocketHalf - PocketCornerRadius`: the side margin is `a -
   PocketHalf`; when `cp > cf` the corner margin is `rr - (PocketCornerRadius + sqrt(2) (cp - cf))` and otherwise the
   corner adds no limit. The margin is the smaller of the side margin and the corner margin. (At the defaults it is
   0.55.)
4. Each rotation of section 8 maps the canonical direction onto its target within 1e-12.
5. Every site validates.

## 3. Raw blocks (blocks.go)

Each block is built in a local frame at the origin, then moved to the cube's frame by one pure translation `T`:
`r3.Translation(T)` then `decad.Transform(body, t).Do(ctx)`. Size symbols: `s = 18.5`, `e = 9.25`, `h = 18.75`,
`ri = p.InnerRound`, `rf = p.FaceRound`, `rc = p.CenterInnerRound`.

Edge selection uses `decad.Edges(decad.EndpointAt(point), decad.ParallelTo(dir))` for a straight edge that has an
endpoint at `point` and runs along `dir`, and `decad.Edges(decad.EndpointAt(point), decad.Circular())` for an arc with an
endpoint at `point`. Combine with `.Or(preds...)` on the first query. Write helpers `lineAt(point, dir)` and
`arcAt(point)` that return the predicate lists, and `edgeSet(es ...)` that builds the combined query. Below, `L(p, D)` is
`lineAt` (direction X, Y or Z) and `A(p)` is `arcAt`. Fillets are `decad.Fillet(body, selector, mm(radius)).Do(ctx)`.

Plan sketch builder `prismFrom(ctx, doc, frame, u0, v0, u1, v1, corners [4]float64, height)` draws the rectangle
`[u0,u1] x [v0,v1]` in the frame's (U, V): four points `ps[i]` in the order `(u0,v0)`, `(u1,v0)`, `(u1,v1)`, `(u0,v1)`, and four
lines `ls[i]` from `ps[i]` to `ps[(i+1)%4]` (so `ls[0]` is the `v = v0` side, `ls[1]` the `u = u1` side, `ls[2]` the `v = v1`
side and `ls[3]` the `u = u0` side). Constraints: `NewHorizontal(ls[0])`, `NewVertical(ls[1])`, `NewHorizontal(ls[2])`,
`NewVertical(ls[3])`, and one position constraint per side line, never per corner point: `NewPointOnLine(origin, ls[i])` when
that side's coordinate is 0, otherwise `NewDistancePointLine(origin, ls[i], abs(coordinate))` (`ls[0]` and `ls[2]` carry `v0`
and `v1`; `ls[1]` and `ls[3]` carry `u1` and `u0`). A corner radius `corners[i] > 0` at corner `i` is
`sketch.CreateFillet(sk, ls[(i+3)%4], ls[i], ps[i], corners[i])`. `CreateFillet` removes the corner point together with every
constraint that names it, which is why the position constraints sit on the lines. Then solve, verify (the sketch must be
fully constrained after the fillets), select the profile, and `decad.Extrude(doc, sk, profile, decad.Distance{D:
mm(height), Dir: decad.Along}).Do(ctx)` along the frame's normal. The frame is `(origin (0,0,0), U = +X, V = +Y)` (normal
+Z). For a centered rectangle the origin lies inside the rectangle: each side's distance constraint still measures from
the sketch origin.

### cornerBlock

```go
func cornerBlock(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, []*sketch.Sketch, error)
```

1. `b0 = prismFrom(... 0, 0, s, s, corners {0, 0, ri, 0}, height s)`. This is the local box `[0,s]^3` with the plan
   round `ri` at `(s, s)`.
2. R`ri` over the top chain, one `Fillet` call: `edgeSet(L((s,0,s), Y), A((s, s-ri, s)), L((0,s,s), X))`.
3. R`rf` over the three complete visible-face loops, one `Fillet` call, the union of three sets with `O = (0,0,0)`:
   - face `y=0`: `L(O, X)`, `L((s,0,0), Z)`, `A((s,0,s-ri))`, `L((0,0,s), X)`, `L(O, Z)`;
   - face `z=0`: `L((s,0,0), Y)`, `A((s,s-ri,0))`, `L((0,s,0), X)`, `L(O, Y)`;
   - face `x=0`: `L((0,s,0), Z)`, `A((0,s,s-ri))`, `L((0,0,s), Y)`.
4. `Transform` by `T = (-28.5, -28.5, -28.5)`. Return the body (live, solid) and the sketches.

At the default radii the volume is 5769.8229 mm^3 and the body has 26 faces.

### edgeBlock

```go
func edgeBlock(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, []*sketch.Sketch, error)
```

1. `b0 = prismFrom(... -e, 0, e, h, corners {0, 0, ri, ri}, height h)`: x `+-e`, y `[0, h]`, extruded along +z, plan
   rounds `ri` at `(e, h)` and `(-e, h)`.
2. R`ri` over the top chain, one call: `edgeSet(L((e,0,h), Y), A((e, h-ri, h)), L((-e+ri, h, h), X), A((-e, h-ri, h)),
   L((-e,0,h), Y))`.
3. R`rf` over two complete loops, one call:
   - face `y=0`: `L((-e,0,0), X)`, `L((e,0,0), Z)`, `A((e,0,h-ri))`, `L((-e+ri,0,h), X)`, `A((-e,0,h-ri))`, `L((-e,0,0), Z)`;
   - face `z=0`: `L((e,0,0), Y)`, `A((e,h-ri,0))`, `L((-e+ri,h,0), X)`, `A((-e,h-ri,0))`, `L((-e,0,0), Y)`.
4. `Transform` by `T = (0, -28.5, -28.5)`.

At the default radii the volume is 5825.8269 mm^3 and the body has 26 faces.

### centerBlock

```go
func centerBlock(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, []*sketch.Sketch, error)
```

1. `b0 = prismFrom(... -e, -e, e, e, corners {rc, rc, rc, rc}, height h)`.
2. R`rf` over the outer loop of the extrude's start cap, one call: `decad.Edges(decad.OuterLoopOf(decad.CapStart(b0)))`
   (`b0` is the handle returned by the extrude).
3. `Transform` by `T = (0, 0, -28.5)`.

At the default radii the volume is 5722.8650 mm^3 and the body has 18 faces.

A refusal at any fillet or transform of these three blocks is a decad blocker; report the smallest failing case.

## 4. Pieces (pieces.go)

The pieces are Boolean results of the raw blocks, exact revolves and boxes. Every Boolean pair obeys the "No shared
surfaces" rule of instructions.md: the overlap amounts are in each step. Helpers (unexported):

- `box(ctx, doc, x0, x1, y0, y1, z0, z1) (*decad.Body, *sketch.Sketch, error)`: a fully constrained rectangle sketch on
  the plane `z = z0` (frame origin `(0,0,z0)`, U = +X, V = +Y) extruded along +z by `z1 - z0`. The rectangle is built as in
  `prismFrom` with no rounded corner; the frame origin lies on the plane, and the distances to the rectangle's side lines
  are measured from the sketch origin.
- `revolveRho(...)` is `revolveAbout` with `axisFrame` (section 1).

### pieceOperands

```go
func pieceOperands(ctx context.Context, doc *decad.Document, p Params, dm Dimensions, piece string) (map[string]*decad.Body, error)
```

`piece` is `"corner"`, `"edge"` or `"center"` (any other value is an error). It builds the named CSG operands of one
canonical piece, live and uncombined, for witness classification. It builds each from scratch in `doc`:

| `piece` | Keys | The piece equals |
| --- | --- | --- |
| `corner` | `CornerBlock`, `FootBlob`, `BallRin` | `(CornerBlock union FootBlob) - BallRin` |
| `edge` | `EdgeBlock`, `ArmBlob`, `S`, `BallRin` | `((EdgeBlock union ArmBlob) - S) - BallRin` |
| `center` | `CenterBlock`, `CenterCutter`, `Bores` | `(CenterBlock - CenterCutter) - Bores` |

`FootBlob` and `S` are themselves Boolean results (`FootOct intersect Ball(Rout)`, `BarrelX - SlabBox`), built as in
`cornerPiece` and `edgePiece`. The piece builders call one shared unexported function per piece (`cornerOperands`,
`edgeOperands`, `centerOperands`, each returning a struct of those bodies and the sketches) and `pieceOperands` returns
that struct's bodies by key. It does not combine them and does not cut pockets.

### cornerPiece

```go
func cornerPiece(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (*decad.Body, []*sketch.Sketch, error)
```

The canonical corner at the `(-,-,-)` octant, before tiles (pockets are cut, tiles are not placed).

1. `CornerBlock = cornerBlock(...)`.
2. `FootOct`: `box(-40, -5, -40, -5, -40, -5)` (that is `Box[-40,-5]^3`), then one `Fillet` of radius `FootRound` (2.0) over the
   three edges that meet at the vertex `(-5,-5,-5)`: `decad.Edges(decad.EndpointAt((-5,-5,-5)), decad.ParallelTo(X))`
   `.Or(EndpointAt((-5,-5,-5)), ParallelTo(Y)).Or(EndpointAt((-5,-5,-5)), ParallelTo(Z))` (`ParallelTo` takes a direction
   vector).
3. `FootBlob = Intersect(FootOct, ball(Rout))`. The far faces of the box at -40 lie outside the ball, so they never
   appear.
4. `Core = Cut(Union(CornerBlock, FootBlob), ball(Rin))`, then, when `J1Rounded`, `Core = Fillet(Core, J1,
   CornerRootRound)` in one call.
   With `ri = InnerRound`, `c = CornerInner + ri`, `s = (ri^2 + 3c^2 - Rout^2) / (2c)` and `d = 2ri^2 - s^2`:
   - `d > 0` (DEF, SPIDER, MIN, SIDE, RI55): J1 is a closed loop of six edges on `Rout`. With `f = -c + (s + sqrt(d))/2` and
     `n = -c + (s - sqrt(d))/2`, its vertices are the six points with `f` on one axis, `n` on another and `-c` on the
     third ((-10.044835, -14.331915, -15) and its permutations at the defaults). The six edges join, in order round
     the loop, `(f, n, -c)`, `(n, f, -c)`, `(-c, f, n)`, `(-c, n, f)`, `(n, -c, f)`, `(f, -c, n)` and back to
     `(f, n, -c)`. Each edge with both ends on one plane x, y or z = -c is a sphere-cylinder edge; the other three
     are sphere-sphere edges round the corner sphere's poles on the flats.
     Select each edge by its held endpoints: the one edge whose endpoints lie within 0.05 of the closed-form ends
     (`EndpointAt` compares exact positions; a Boolean result holds vertices near their exact points).
     Fillet the loop only inside the J1 round box, `InnerRound <= J1MaxInnerRound` (5.08) and `RadialClearance <=
     J1MaxRadialClearance` (0.54). Outside it decad refuses the round at some points (instructions.md "Junction
     rounds" lists the four messages), so J1 stays the sharp six-edge loop (RI55).
   - `d <= 0` (MAX): the cylinders lie outside `Rout`, and J1 is one closed edge whose points lie on `Rout` and on the
     corner sphere (centre `(-c, -c, -c)`, radius `ri`). Decad has no blend for it: no `Fillet`, J1 stays sharp.
5. `Corner = Core` with three pocket tools cut, one per visible face (`x = -28.5`, `y = -28.5`, `z = -28.5`), each a fresh
   `pocketTool` for the pose of section 5 (corner, pocket centers `(y,z) = (-19.25,-19.25)` on `x = -28.5`, `(x,z) =
   (-19.25,-19.25)` on `y = -28.5`, `(x,y) = (-19.25,-19.25)` on `z = -28.5`). Cut the tools one at a time.
6. Require `IsSolid()`.

Overlaps: `FootOct`'s planes at -5 are the foot's boundary planes (no block face lies on them: the corner block's inner
faces are at -10); its far faces at -40 lie outside `Ball(Rout)`. `Ball(Rout)` and `Ball(Rin)` are distinct spheres.
Mesh bound: the corner piece's held bound is 0.022099 (so tessellate at chord 0.025 or coarser; a tessellation at 0.01
is refused by Decad).

### edgePiece

```go
func edgePiece(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (*decad.Body, []*sketch.Sketch, error)
```

The canonical edge along X at `y, z < 0`, before tiles. `w = dm.TongueHalfWidth`.

1. `EdgeBlock = edgeBlock(...)`.
2. `ArmBlob = Intersect(box(-(w+1), w+1, -24, -4, -24, -4), ball(Rout))`.
3. `SlabBox = box(-w, w, -40, -TongueTip, -40, -TongueTip)`. Fillet the complete loops of its
   `y = -TongueTip` and `z = -TongueTip` faces together at R0.75. The extra loop edges at -40 lie outside
   `Rout`; their shared edge at `y = z = -TongueTip` lies inside `Rin` even at `x = +-w`.
4. `BarrelX` (below).
5. `S = Cut(BarrelX, SlabBox)`.
6. `Core = Cut(Cut(Union(EdgeBlock, ArmBlob), S), ball(Rin))`, then `Core = Fillet(Core, J2, dm.LobeRound)` in one
   call. J2 is two arcs, one per slab face `x = +-w`, where the face meets `Ru`. With `ri = InnerRound` and the
   landing `l = -(LayerInner + ri) + sqrt(ri^2 - (w - (EdgeHalfLength - ri))^2)`, the arc on `x = s w` (s = +-1)
   runs from `(s w, l, -sqrt(Ru^2 - w^2 - l^2))` to `(s w, -sqrt(Ru^2 - w^2 - l^2), l)` ((+-4.55, -9.7590, -20.8880)
   and (+-4.55, -20.8880, -9.7590) at the defaults). Select each arc by its held endpoints, as in corner step 4.
   Then `Core = Fillet(Core, J3, ArmRootRound)` in one call. J3 is six edges on `Rout`, three for
   each neck face `y = -LayerInner` and `z = -LayerInner`, where `e = EdgeHalfLength - InnerRound` and `P(x, a)` is the
   point `(x, a, -sqrt(Rout^2 - x^2 - a^2))` of the `y` neck (the `z` neck swaps the last two coordinates): the
   sphere-cylinder edge from `P(-w, l)` to `P(-e, -LayerInner)`, the plane-sphere edge from there to `P(e, -LayerInner)`,
   and the sphere-cylinder edge from there to `P(w, l)`. The round is a torus about each neck's axis with centre
   `LayerInner - ArmRootRound` from the origin, major `sqrt((Rout + ArmRootRound)^2 - (LayerInner - ArmRootRound)^2)`
   (22.1070 at the defaults) and minor `ArmRootRound`. J3 comes after J2, because decad builds the chain's end on the
   slab face only where J2's round has carried the plan-round cylinder past that face. Select each edge by its held
   endpoints.
7. `Edge = Core` with two pocket tools cut: faces `z = -28.5` at `(x, y) = (0, -19.125)` and `y = -28.5` at `(x, z) = (0, -19.125)`.
8. Require `IsSolid()`.

Overlaps: `ArmBlob`'s planes at `|x| = w + 1` and `y, z = -4` lie 1.0 past `SlabBox`'s `|x| = w` and `-TongueTip`;
`BarrelX`'s planes at `|x| = 9.75` lie 0.5 outside the block's `+-9.25` faces; `Ball(Rout)` and `BarrelX` (radius `Ru`)
are distinct spheres. The result keeps the block outside `Ru` (the lobes); inside `Ru` only the slab `|x| <= w` stays;
arms are the slab inside `[Rin, Rout]` with `y` or `z` in `[-9.75, -5]`.

`BarrelX` sketch (the circle-built barrel). One sketch on the frame `(origin (0,0,0), U = +X, V = +Y)`; sketch `x` is the
X axis and sketch `y` is `rho`. With `rhoE = sqrt(Ru^2 - 9.25^2)` (21.603), `c = rhoE - 8.25`, `xA = (-c + sqrt(2 Ru^2 -
c^2)) / 2` (8.540: where the line `rho = c + x` meets the circle), `LT = (9.75 - xA) sqrt(2) + 1.0` (2.711: each cone line's
length, from its top end to 1.0 past the circle):

- Entities: a circle `circ = CreateCircle(origin, Ru)` (a whole circle: Decad then records `Ru` exactly); the axis line
  `ax` from `a0 = (-(Ru+1), 0)` to `a1 = (Ru+1, 0)`; for each side `s = +1, -1`: a vertical line `vl` from `v0 = (s 9.75, 0)`
  to `t = (s 9.75, rhoE + 1.5)`, and a cone line `cl` between `c0` and `t`, where `c0 = (s (xA - 1/sqrt(2)), c + xA -
  1/sqrt(2))` for the right side and `c0 = (-(xA - 1/sqrt(2)), c + xA - 1/sqrt(2))` for the left (so each cone line extends
  1.0 past the circle crossing, into the circle's inside). The right cone line is the line `c0 -> t`, the left one is
  `t -> c0` (so its direction is `(1, -1)`).
- Constraints: `NewRadius(circ, Ru)`; `NewHorizontal(ax)`, `NewPointOnLine(origin, ax)`, `NewHorizontalDistance(origin, a1, Ru
  + 1)`, `NewHorizontalDistance(origin, a0, -(Ru + 1))`; per side: `NewPointOnLine(v0, ax)`, `NewHorizontalDistance(origin, v0, s
  9.75)`, `NewVertical(vl)`, `NewVerticalDistance(origin, t, rhoE + 1.5)`, the cone line's `NewAngle(ax, cl, +45)` for the
  right side and `NewAngle(ax, cl, -45)` for the left, and `NewDistance(c0, t, LT)`. This set is fully constrained (a
  sketch-only probe verified it: status `FullyConstrained`, DOF 0).
- Regions: `sk.Profiles()` returns six valid regions at the defaults: the lower half disc, the two outer upper half-disc
  parts (`x` beyond `+-9.75`), the middle upper half disc (`abs(x) < 9.75`, `rho` up to `Ru`), and the two small regions
  between the circle, a cone line and a vertical line (areas 1.0329). In the probe's order these are indices 0 (outer left
  upper), 1 (lower half disc), 2 (middle), 3 (outer right upper), 4 (small right) and 5 (small left). Do not rely on that order. Read each region's extent from the points of `Profile.Outer[i].Polyline` (there is no bounds
  method; a sampled arc tops out slightly under `Ru`, so compare with a 0.01 tolerance and the straight lines with 1e-6). Select
  the middle region (the one whose bounding box spans `x` from -9.75 to 9.75 and `rho` from 0 to `Ru`) and the two small
  regions (bounding boxes with `rho` from about 21.38 to `rhoE + 1.5` and `abs(x)` from `xA` to 9.75), and require exactly
  three. Pass their indices to `sk.UnionProfiles(i, j, k)`. `UnionProfiles` splits the whole circle where it must and
  refuses to split an arc, which is why the barrel is circle-built. Require the union's area to equal the sum of the
  three areas within 1e-9.
- `BarrelX = decad.Revolve(doc, sk, union, decad.ConstructionAxis{Origin: (0,0,0), Dir: (1,0,0)}, decad.FullRevolution{})`.

A refusal (for example Decad's "not supported" or a retained-record gate) at the barrel, `S`, or the edge chain is a
blocker: record the exact text, and report it.

### centerPiece

```go
func centerPiece(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (*decad.Body, []*sketch.Sketch, error)
```

The canonical center on `-Z`, before its tile. Coordinates (rho, a) with `a` the axial distance along the outward
axis: the canonical center axis is `-Z`, so the sketch frame for the center's revolves is `(origin (0,0,0), U = +X, V =
-Z)` and the revolve axis is `ConstructionAxis{Origin (0,0,0), Dir (0,0,-1)}`.

1. `CenterBlock = centerBlock(...)`.
2. `CenterCutter`: a revolve of the closed profile (vertices in (rho, a)):
   `(0, 9.0) -> (14.0, 9.0) -> (14.0, CenterCut) -> (rhoC, CenterCut)` (a line along `a = 22`), then an arc of the `Ru`
   circle (center origin) inward and up to the point `q = (Ru / (Ru - 0.5)) F` (5.109, 22.938), then an R0.5 arc about
   `F = (5.0, sqrt((Ru - 0.5)^2 - 25))` (5.0, 22.450) tangent to both neighbours, ending at `(4.5, F.a)`, then lines
   `(4.5, CenterTubeEnd + 0.6) -> (3.9, CenterTubeEnd) -> (0, CenterTubeEnd)` and closing along the axis to `(0, 9.0)`, with
   `rhoC = sqrt(Ru^2 - CenterCut^2)` (8.261). Sketch recipe: draw the `Ru` arc centered on the origin from `(rhoC,
   CenterCut)` to its crossing with the line `rho = 4.5` (at `a = sqrt(Ru^2 - 20.25)`), draw the line `rho = 4.5` from that
   crossing down to `a = CenterTubeEnd + 0.6`, and round that corner with `sketch.CreateFillet(sk, arc, line, corner, 0.5)`
   (the fillet arc's center is `F`). The chamfer line `(4.5, CenterTubeEnd + 0.6) -> (3.9, CenterTubeEnd)` is the 45 degree
   profile corner of this body: its upper end `(4.5, CenterTubeEnd + 0.6)` takes both coordinate dimensions, its lower end
   `(3.9, CenterTubeEnd)` takes the `a = CenterTubeEnd` dimension only (no `rho` dimension), and `NewAngle(axisLine,
   chamferLine, 45)` fixes its `rho`, where `axisLine` is the line `(3.9, CenterTubeEnd) -> (0, CenterTubeEnd)` as listed
   (direction `(-1, 0)`) and `chamferLine` is `(4.5, CenterTubeEnd + 0.6) -> (3.9, CenterTubeEnd)` (direction `(-1, -1)`).
   Check the lower end's `rho` is 3.9 in the solved sketch. `a = CenterTubeEnd` and `a = CenterTubeEnd + 0.6` are fixed by
   distance from the origin. The outer cylinder `rho = 14.0` and the bottom `a = 9.0` are fixed by distance from the origin.
3. `Bores`: a revolve of `(0, 14.0) -> (CenterBoreRadius, 14.0) -> (CenterBoreRadius, CenterShoulder - 0.4) ->
   (CenterBoreTop, CenterShoulder) -> (CounterboreRadius, CenterShoulder) -> (CounterboreRadius, PocketFloor + 0.5) -> (0,
   PocketFloor + 0.5) -> close` about the same axis. The segment `(CenterBoreRadius, CenterShoulder - 0.4) ->
   (CenterBoreTop, CenterShoulder)` is the 45 degree bore-top chamfer (leg 0.4).
4. `Core = Cut(Cut(CenterBlock, CenterCutter), Bores)`.
5. Cut one pocket tool at the center pose of section 5 (face `z = -28.5` at `(0, 0)`).
6. Require `IsSolid()`.

Overlaps: `CenterCutter`'s bottom (`a = 9.0`) lies 0.75 below the block's inner face (9.75); its outer cylinder (rho 14.0)
lies outside the block's plan corners (13.08 at most); its plane `a = CenterCut` is no block face. `Bores` starts at `a =
14.0`, 1.25 below the tube end (15.25), in air that the cutter already removed, and its top plane `a = PocketFloor + 0.5`
lies 0.5 inside the later pocket tool's void (the pocket floor is at `PocketFloor`), so no two operands share a surface.
The pocket is cut after the bores.

At the defaults the piece's volume is 1690.9513 mm^3 and its held bound is 0.002563.

## 5. Tiles and pockets (tiles.go)

Poses. A pocket pose is `(Center r3.Vec on the face, Normal r3.Vec outward, U r3.Vec across the face)`, with `V = Normal
x U` and the face normal pointing out of the cube. The canonical poses (centers from section "Tiles and pockets" of
instructions.md):

| Piece | Face | Center | Normal | U |
| --- | --- | --- | --- | --- |
| Corner | `x = -28.5` | `(-28.5, -19.25, -19.25)` | `(-1,0,0)` | `(0,1,0)` |
| Corner | `y = -28.5` | `(-19.25, -28.5, -19.25)` | `(0,-1,0)` | `(1,0,0)` |
| Corner | `z = -28.5` | `(-19.25, -19.25, -28.5)` | `(0,0,-1)` | `(1,0,0)` |
| Edge | `z = -28.5` | `(0, -19.125, -28.5)` | `(0,0,-1)` | `(1,0,0)` |
| Edge | `y = -28.5` | `(0, -28.5, -19.125)` | `(0,-1,0)` | `(1,0,0)` |
| Center | `z = -28.5` | `(0, 0, -28.5)` | `(0,0,-1)` | `(1,0,0)` |

The order of this table is the pocket order of `Piece.Tiles` (corner 3, edge 2, center 1).

Unexported type and functions:

```go
type pocketPose struct{ Center, Normal, U r3.Vec }
func tileBody(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, []*sketch.Sketch, error)
func pocketTool(ctx context.Context, doc *decad.Document, p Params, pose pocketPose) (*decad.Body, []*sketch.Sketch, error)
func pocketPoseTransform(pose pocketPose) (r3.Transform, error)
```

- `tileBody` builds the canonical tile: the rounded square `L` (half width `TileHalf` 5.65, corner radius
  `TileCornerRadius` 2.4: four lines and four tangent arcs, or `prismFrom` with all four corners rounded) on the plane
  `z = 0`, extruded `TileThickness` 2.0 along +z, then the cap loop at z = 2.0 (the end cap) chamfered `TileTopChamfer`
  (`decad.Chamfer(b, decad.Edges(decad.OuterLoopOf(decad.CapEnd(b))), mm(0.3)).Do(ctx)`). When `TileBead > 0`, the bead
  plate is added: an extrude of `L` offset by `b` (`b = TileBead`; offset rounded square of half width `5.65 + b`, corner
  radius `2.4 + b`), spanning `z` from `BeadLevel - (b + 0.35)` to `BeadLevel + (b + 0.35)` (caps at `|h| = b + 0.05 + 0.3`),
  with both cap loops chamfered `b + 0.3` (one `Chamfer` call over both loops: the start-cap and end-cap outer loops);
  then `Union(tile, plate)`. The chamfers meet the caps at `s = -0.3`, so no plate edge lies on the tile wall.
- `pocketTool` builds the pocket's cutter for a pose: a sketch on the frame whose origin is `Center + 1.0 * Normal`
  (1.0 above the face), U = `pose.U`, V = `-(Normal x U)` (so that the frame normal `U x V = -Normal` points into the part),
  holding the rounded square `L` offset by 0.05 (half width `PocketHalf` 5.70, corner radius `PocketCornerRadius` 2.45),
  extruded `1.0 + PocketDepth` (3.05) along the frame normal. When `TileBead > 0` the groove plate is added: an extrude of `L`
  offset by `b + 0.05` (half width `5.65 + b + 0.05`, corner radius `2.4 + b + 0.05`) with caps at `|h| = b + 0.4207` around
  the height `BeadLevel` above `PocketFloor + 0.05` (that is, at axial offset `Center - (TileThickness - BeadLevel) *
  Normal`), both cap loops chamfered `b + 0.35` (equal setback), and `Union(tool, plate)`. The chamfer runs from the wall at
  `|h| = 0.0707` to the cap at `s = -0.30`, inside the pocket void.
- `pocketPoseTransform(pose)` returns `r3.FromFrame(f)` where `f = r3.NewFrame(Center - TileThickness * Normal, U, Normal x U)`
  (origin at the tile's floor-facing face, normal `U x (Normal x U) = Normal`). Placing the canonical tile (whose floor-facing
  face is on `z = 0` and visible face on `z = 2.0`) by this transform puts the tile in its pocket, 0.05 above the pocket
  floor.

Groove-and-bead heights: the bead and the groove are centered `BeadLevel` (0.6) above the tile's floor-facing face and the
pocket floor plus 0.05 respectively, which is the same axial position.

No shared surfaces: the pocket tool starts 1.0 above the face; the groove plate's cap chamfers end inside the pocket
void (0.30 inside the pocket wall); the bead plate's caps lie inside the tile's thickness.

## 6. Center stacks (stack.go)

One stack per center axis, built directly on that axis. Frame for a sleeve on axis `u` (outward): `axisFrame` with V = `u`
(U = a vector orthogonal to `u`). Sleeve profile in (rho, a), a closed loop revolved fully about the line through the
origin along `u`:

```
(1.3, 15.0) -> (2.2, 15.0) -> (2.2, 22.1) -> arc R0.5 tangent to both, center (2.7, 22.1), to (2.7, 22.6)
-> (3.2, 22.6) -> (3.2, 25.8) -> (2.2, 25.8) -> (2.2, 23.8) -> (1.3, 23.8) -> close to (1.3, 15.0)
```

The arc is the R0.5 round between the journal wall `rho = 2.2` and the flange underside `a = 22.6`. Draw the lines `(2.2,
15.0) -> (2.2, 22.6)` and `(2.2, 22.6) -> (3.2, 22.6)` meeting at the corner `(2.2, 22.6)`, and round that corner with
`sketch.CreateFillet(sk, journalLine, undersideLine, corner, 0.5)`. The arc then runs from `(2.2, 22.1)` to `(2.7, 22.6)`
about the center `(2.7, 22.1)`. The journal radius 2.2 and the flange radius 3.2 are `SleeveJournalRadius` and
`SleeveFlangeRadius`; the profile's axial coordinates `15.0`, `22.6`, `23.8` and `25.8` are `Seat`, `SleeveFlangeStart`,
and `SleeveTop` less 2.0 and `SleeveTop`.

```go
func sleeveBody(ctx context.Context, doc *decad.Document, axis r3.Vec, trim float64) (*decad.Body, *sketch.Sketch, error)
func stackFor(ctx context.Context, doc *decad.Document, dm Dimensions, i int) (Stack, []*sketch.Sketch, error)
```

- `sleeveBody` revolves the profile about the line through the origin along `axis`. A nonzero `trim` shifts every vertex
  with `a > 22.0` (the round's two tangent points, the flange underside and top, and the head pocket's floor and rim) by
  `trim` along the axis. The vertices at `a = 15.0` stay, so the journal wall and the bore change length. `trim` is zero in
  `Build`.
- `stackFor` builds stack `i` (axis `dm.CenterAxes[i]`, site `dm.CenterSites[i]`): `sleeveBody(...)`, `m2fastener.PlaceBolt(ctx,
  doc, site)`, `m2fastener.PlaceNut(ctx, doc, site)`. Return `Stack{Sleeve, Bolt, Nut, Site}`. Return the sleeve's sketch, `bolt.Sketches()` and `nut.Sketches()` as the stack's sketches.

### BuildSleeve

```go
func BuildSleeve(ctx context.Context, doc *decad.Document, p Params, trim float64) (*decad.Body, error)
```

Builds one standalone sleeve on the +Z axis for printing. A nil `ctx` returns `cubepuzzle: context must not be nil`; a nil
`doc` returns `cubepuzzle: document must not be nil`; `p.Validate()` errors are returned; a `trim` that is NaN or outside
`[-0.4, 0]` (1e-9 tolerance) returns `cubepuzzle: trim must be from -0.4 to 0 mm, got <v>`; a cancelled `ctx` returns
`cubepuzzle: before creating geometry: %w`. No body is added in any of these cases. Otherwise it returns `sleeveBody(ctx,
doc, (0,0,1), trim)`. The sleeve geometry does not depend on `p` (it validates `p` only).

Fastener host holes for the stack are cut in the core (section 7); the sleeve has no cut other than its bore.

## 7. Core (core.go)

```go
type kCore struct {
    Halves     [2]*decad.Body     // upper, lower
    Keys       [2]*decad.Body
    JointBolts [2]*fastener.Bolt
    JointNuts  [2]*fastener.Nut
}
func coreK(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (kCore, []*sketch.Sketch, error)
func coreS(ctx context.Context, doc *decad.Document, p Params, dm Dimensions) (*decad.Body, []*sketch.Sketch, error)
```

### K hemispheres

`hemisphere(ctx, doc, dm, upper bool)` builds one blank, then cuts it. The blank is a full revolve about Z of the closed profile in
(rho, z) on the frame `(origin (0,0,0), U = +X, V = +Z)` (axis `ConstructionAxis{(0,0,0), (0,0,1)}`):

- Upper (`z >= 0`): `(0, 0) -> (RK - 0.5, 0) -> P1 -> arc to (0, RK) -> back down the axis to (0, 0)`, where `P1 = (RK cos phi, RK sin
  phi)` with `phi = 0.5 / RK` radians (the point at arc length 0.5 from the equator) and the arc is centered on the origin. The
  line from `(RK - 0.5, 0)` to `P1` is the 0.5 seam rim chamfer.
- Lower: the mirror image in `z`: the arc runs from `(0, -RK)` counter-clockwise to `P1' = (RK cos phi, -RK sin phi)`
  (`CreateArc` sweeps counter-clockwise from its start to its end), and the chamfer line joins `P1'` to `(RK - 0.5, 0)`.

The tools are cut one at a time, in the order of this table. Every tool is built fresh for each cut. A tool listed for both
halves is built twice, once per half, in the half's own orientation (the roof direction and the signs of `z` follow the
half). A tool that does not meet the half is never built for it.

| Order | Feature | Tool | Applied to |
| ---: | --- | --- | --- |
| 1 | Own +-Z bore | bore revolve about Z (below) | upper: +Z; lower: -Z |
| 2 | +-X and +-Y bores | the same bore revolve about X and Y, unioned with the teardrop roof prism (below) | both halves, four axes |
| 3 | Bolt holes | `m2fastener.RoundedHoleTool(ctx, doc, site)` for the half's own +-Z center site, the four seam center sites (+-X, +-Y), and both joint sites | own +-Z: its half; seam sites and joints: both |
| 4 | Nut cavities | `m2fastener.HexPocketTool(ctx, doc, site, 2.0)` followed by one R0.5 `Fillet` over both cap outer loops of that tool (below) | own +-Z site: its half; seam sites: both |
| 5 | Joint head counterbore | joint bore revolve (below) | upper, both joints |
| 6 | Joint head pocket | `m2fastener.PocketTool(ctx, doc, jointSite)` | upper, both joints |
| 7 | Joint nut counterbore | the joint bore revolve, mirrored | lower, both joints |
| 8 | Joint nut pocket | `m2fastener.RoundedHexPocketTool(ctx, doc, jointSite, 3.0, 0.5)` | lower, both joints |
| 9 | Counterbore rim blunting | the frustum revolve (below) | each counterbore |
| 10 | Key pockets | the key pocket extrude (below) | both halves, two pockets each |

**Bore revolve.** About the axis `u` (+-Z own axis, or X or Y), on `axisFrame((0,0,0), u)` with coordinates (rho, a): the closed
profile `(0, 15.0) -> (KBoreRadius - 0.5, 15.0)`, then the R0.5 floor round to `(KBoreRadius, 15.5)`, then `(KBoreRadius, RK +
1) -> (0, RK + 1) -> close`. The floor round is a sketch fillet at the corner `(KBoreRadius, 15.0)` of radius 0.5 (its center
is `(KBoreRadius - 0.5, 15.5)`), so the round runs from rho 4.45 at `a = 15.0` to the wall at `a = 15.5`. For the lower
half's own bore the axis is `-Z`.

**Nut cavity.** `HexPocketTool(site, 2.0)` starts at the site's `Cavity` and ends `NutCavityHeight` (2.0) later, so the tool is
exactly the cavity (`a` from 11.0 to 13.0 for a center site), with its corners on the 2.51 circle. Then:

```go
loops := decad.Edges(decad.OuterLoopOf(decad.CapStart(tool))).Or(decad.OuterLoopOf(decad.CapEnd(tool)))
tool, err = decad.Fillet(tool, loops, units.Millimeters(0.5)).Do(ctx)
```

Select `CapEnd` on the plain `HexPocketTool` result, not on `RoundedHexPocketTool`'s (that selection matches no edge). For
the seam sites (+-X, +-Y), the site's `Corner` lies along the seam-parallel axis, so each half keeps a flat roof 2.5 wide.

**Teardrop roof prism**, one per half and per seam axis `u`. The roof direction `hgt` is `+Z` for the upper half and `-Z` for the
lower; `across = hgt x u`, so that `across x hgt = u`. The polygon in (across, height) is `(-3.6, -1), (3.6, -1), (3.6,
3.825), (1.0, 6.425), (-1.0, 6.425), (-3.6, 3.825)`, drawn on the frame with origin `15.8 u` (that is `a = 15.8`), U = `across`,
V = `hgt`, so the frame normal is `u`. Constraints (12 degrees of freedom, 12 constraints, none redundant): the bottom and top edges horizontal, the two side
edges vertical, the bottom width (half width 3.6, one `NewHorizontalDistance` per bottom point from the origin), the top
half width 1.0 (one per top point), the bottom height -1 and the top height 6.425 (`NewVerticalDistance` of one bottom and
one top point), and each roof edge at 45 degrees to the bottom edge: `NewAngle(bottom, rightRoof, 135)` and
`NewAngle(bottom, leftRoof, -135)`. Create the six lines head to tail in one counter-clockwise walk, each line starting at the
end point of the previous one: bottom `(-3.6, -1) -> (3.6, -1)`, right side `(3.6, -1) -> (3.6, 3.825)`, right roof
`(3.6, 3.825) -> (1.0, 6.425)` (direction `(-1, 1)`, 135 degrees from the bottom edge), top `(1.0, 6.425) -> (-1.0, 6.425)`, left
roof `(-1.0, 6.425) -> (-3.6, 3.825)` (direction `(-1, -1)`, -135 degrees from the bottom edge) and left side `(-3.6, 3.825) ->
(-3.6, -1)`. The head-to-tail walk matters: Decad's partial cap chamfer of a convex prism (call 1 below) refuses a section whose
lines run against the walk (measured: the same polygon with the left roof and left side drawn the other way round is refused as
"the selection covers only part of a cap loop"). The height 3.825 follows from the roofs and is not dimensioned. If the sketch
reports a redundancy or a free coordinate, adjust the dimension set, not the geometry, and keep it fully constrained. `prism = decad.Extrude(doc, sk, profile, decad.Distance{D: mm(RK + 1.5 - 15.8), Dir: decad.Along}).Do(ctx)`.

**Teardrop start cap.** Chamfer every edge of the prism's start-cap outer loop in two calls. `prism` is the original extrude
handle in both calls and in every selector (the selectors resolve on the first call's result, because a result keeps its
operands' cap origins):

```go
capRef := decad.Faces(decad.FaceCreatedBy(decad.CapStart(prism)))
loop := decad.OuterLoopOf(decad.CapStart(prism))
roofs := decad.Edges(loop, decad.ParallelTo(roofDirA)).Or(loop, decad.ParallelTo(roofDirB))
rest := decad.Edges(loop, decad.ParallelTo(heightDir)).Or(loop, decad.ParallelTo(acrossDir))
r1, err := decad.Chamfer(prism, roofs, units.Millimeters(0.5)).Asymmetric(capRef, units.Millimeters(math.Sqrt2/2)).Do(ctx)
r2, err := decad.Chamfer(r1, rest, units.Millimeters(0.5)).Do(ctx)
```

`roofDirA` and `roofDirB` are the world directions of `(-1, 1)` and `(1, 1)` in (across, height), that is `-across + hgt` and
`across + hgt`; `heightDir = hgt`; `acrossDir = across`. Call 1 chamfers the two roof edges with setback 0.5 on the cap and
`sqrt(2)/2` on the roof faces. Call 2 chamfers the two sides, the top and the bottom edges with 0.5 equal setback. A
refusal of call 1 is a decad blocker: `Build` returns the wrapped error with Decad's exact text. The implementer then records
the text, removes that chamfer from this file, and lists the affected corners as retained sharp in instructions.md. Then `bore = Union(boreRevolve, r2)` and cut `bore` from the half.

The roof polygon's 45 degree lines (`across + height = 7.425`) lie 0.30 outside the 4.95 bore circle (no near-tangent
pair). The prism starts at `a = 15.8`, 0.3 past the bore revolve's floor-round tangent circle at `a = 15.5`. Between `a = 15.0`
and `15.8` the bore has no roof prism: its cylinder top and the top of its floor round form a ceiling band 0.8 long, supported
by the bore floor. The bore revolve ends at `RK + 1` and the prism at `RK + 1.5`, so their caps never coincide.

**Joint bore revolve.** The joint axes are the lines along Z through `(jx, jy) = (7.5, 7.5)` and `(-7.5, -7.5)`. Frame
`(origin (jx, jy, 0), U = +X, V = +Z)`, revolve axis `ConstructionAxis{(jx, jy, 0), (0, 0, 1)}`. Upper half (the head
counterbore): the closed profile `(0, 13.5) -> (2.7, 13.5)`, the R0.5 floor round to `(3.2, 14.0)` (center `(2.7, 14.0)`),
`(3.2, RK + 1) -> (0, RK + 1) -> close`. Lower half (the nut counterbore): the mirror in z with the floor at `-13.6`: `(0, -13.6) ->
(2.7, -13.6)`, the R0.5 round to `(3.2, -14.1)` (center `(2.7, -14.1)`), `(3.2, -(RK + 1)) -> (0, -(RK + 1)) -> close`. The floor
corner is a sketch fillet. The joint head pocket is `PocketTool(jointSite)` (radius 2.2, from 1.0 above the head's top at `z =
13.5` down to `z = 11.5`). The joint nut pocket is `RoundedHexPocketTool(jointSite, 3.0, 0.5)`: it starts at the cavity's near
face `z = -11.6`, ends at `z = -14.6`, and opens on the counterbore floor `z = -13.6`.

**Rim blunting.** For each joint axis and half, `P_J = (jx, jy, +-sqrt(RK^2 - 112.5))` (z = +-17.601 at the defaults) and `n =
P_J / RK`. The tool is a revolve about the line through the origin along `n` of the closed profile in (t along `n`, r from the
line) on the frame `(origin (0,0,0), U = n, V = m)`, where `m` is a unit vector orthogonal to `n` (for example `(-jy, jx, 0)`
normalized). With `Rc = dm.BluntRadius` and `tS = sqrt(RK^2 - Rc^2)`: `(tS - Rc + 1.32, 0) -> (tS - Rc + 1.32, 1.32) -> (RK + 1.0,
Rc + RK + 1.0 - tS) -> (RK + 1.0, 0) -> close`. The slanted line is exactly 45 degrees: it is the 45 degree profile corner of
this body. Dimension the first, second and fourth vertices fully, and the third vertex `(RK + 1.0, Rc + RK + 1.0 - tS)`
by its `t = RK + 1.0` coordinate only (no `r` dimension); `NewAngle(slantLine, axisLine, 135)` fixes its `r`, where
`slantLine` is `(tS - Rc + 1.32, 1.32) -> (RK + 1.0, Rc + RK + 1.0 - tS)` (direction `(1, 1)`) and `axisLine` is the closing
line `(RK + 1.0, 0) -> (tS - Rc + 1.32, 0)` as listed (direction `(-1, 0)`). Check the third vertex's `r` equals `Rc + RK + 1.0 -
tS` in the solved sketch. The cone meets the sphere in the circle `r = Rc`.

**Key pockets and keys.** The long side of each rectangle runs radially. Both pocket centers `(7.5, -7.5)` and `(-7.5, 7.5)` lie on
the line `y = -x`, so the long axis is `(1, -1, 0) / sqrt(2)` for both. A key pocket is an extrude of a rounded rectangle 6.2 x
3.2 (corner radius 1.05) from 1.0 past the seam to 2.2 into the half: for the upper half the frame origin is `(cx, cy, -1.0)`
with normal `+Z` and the extrude is 3.2 long; for the lower half the origin is `(cx, cy, +1.0)` with normal `-Z`. The closed
end's cap loop is chamfered 0.5: `decad.Chamfer(b, decad.Edges(decad.OuterLoopOf(decad.CapEnd(b))), mm(0.5))` on the extrude
`b`. Each key is an extrude of a rounded rectangle 6.0 x 3.0 (corner radius 0.95), 4.2 long, centered on the seam (from `z =
-2.1` to `+2.1`), long side along the same line, with both cap loops chamfered 0.55 in one `Chamfer` call over
`OuterLoopOf(CapStart(b))` and `OuterLoopOf(CapEnd(b))`. There are two keys, one per pocket center.

**Fasteners.** After both halves are cut, `m2fastener.PlaceBolt(jointSite)` and `m2fastener.PlaceNut(jointSite)` for each joint
site, and append their `Sketches()` to `coreK`'s sketches. Each half is required to be solid. Tessellate the K hemispheres at chord 0.02 or coarser (Decad refuses 0.01). The
center stacks are built in section 6.

### S core (`CoreSpider`)

`coreS` builds one body:

1. The blank: a revolve about Z of the closed profile in (rho, z): `(0,-15) -> (6.0,-15) -> (16.0,-5.0) -> (16.0,5.0) -> (6.0,15)
   -> (0,15) -> close`. The two cone lines are exactly 45 degrees: they are the two 45 degree profile corners of this body.
   Vertices `(0,-15)`, `(6.0,-15)`, `(16.0,5.0)` and `(0,15)` take both coordinate dimensions; vertex `(16.0,-5.0)` takes its
   `rho = 16.0` dimension only and vertex `(6.0,15)` takes its `z = 15` dimension only. `NewAngle(bottomLine, lowerCone, 45)`
   fixes `(16.0,-5.0)`, with `bottomLine` the line `(0,-15) -> (6.0,-15)` (direction `(1, 0)`) and `lowerCone` the line
   `(6.0,-15) -> (16.0,-5.0)` (direction `(1, 1)`). `NewAngle(upperCone, topLine, 45)` fixes `(6.0,15)`, with `upperCone` the
   line `(16.0,5.0) -> (6.0,15)` (direction `(-1, 1)`) and `topLine` the line `(6.0,15) -> (0,15)` (direction `(-1, 0)`). Check
   the solved vertices are `(16.0,-5.0)` and `(6.0,15)`.
2. Cut four boxes: `x >= 15` (`box(15, 17, -17, 17, -17, 17)`), `x <= -15`, `y >= 15` and `y <= -15`, each reaching 1.0 past the
   body's radius 16.
3. Cut `RoundedHoleTool` at all six sites (`dm.CenterSites`, which carry the S corner directions).
4. Cut one keyhole tool per site: an extrude along the site's bolt axis over `a` from 11 to 13 of one polygon in the plane
   normal to the axis. The polygon is the half hexagon (corners on the 2.51 circle, flats parallel to the slot direction)
   on the side opposite the slot, joined to a rectangle of width `2 * NutCavityRadius * cos(30 degrees)` (4.347) that runs from the axis
   out to 17 along the slot direction. The slot directions are `+z` for the +-X and +-Y sites and `(x + y)/sqrt(2)` for the +-Z
   sites. Both cap loops of the tool are filleted R0.5 (`decad.Fillet` over `OuterLoopOf(CapStart)` and `OuterLoopOf(CapEnd)`).
5. Require `IsSolid()`.

The farthest point of the spider from the origin is 16.8.

## 8. Placement (placement.go)

Rotation tables, in order (axis and angle in degrees, the right-hand rule; the vector literals are `r3.Vec` values and
`canonical` is the identity row, axis (0,0,1) and angle 0), as unexported package variables:

```go
type rotation struct{ axis r3.Vec; degrees float64 }
var cornerRotations = [8]rotation{ {(0,0,1),0} /* canonical (-,-,-) */, {(0,0,1),180} /* (+,+,-) */, {(0,1,0),180} /* (+,-,+) */,
    {(1,0,0),180} /* (-,+,+) */, {(0,0,1),90} /* (+,-,-) */, {(0,0,1),-90} /* (-,+,-) */, {(1,0,-1),180} /* (+,+,+) */, {(1,0,0),-90} /* (-,-,+) */ }
var edgeRotations = [12]rotation{ canonical /* (0,-,-) */, {(1,0,0),90} /* (0,+,-) */, {(1,0,0),-90} /* (0,-,+) */, {(1,0,0),180} /* (0,+,+) */,
    {(0,0,1),-90} /* (-,0,-) */, {(0,0,1),90} /* (+,0,-) */, {(1,1,0),180} /* (-,0,+) */, {(1,-1,0),180} /* (+,0,+) */,
    {(0,1,0),90} /* (-,-,0) */, {(0,1,0),-90} /* (+,-,0) */, {(1,0,1),180} /* (-,+,0) */, {(1,0,-1),180} /* (+,+,0) */ }
var centerRotations = [6]rotation{ canonical /* -Z */, {(1,0,0),180} /* +Z */, {(0,1,0),90} /* -X */, {(0,1,0),-90} /* +X */,
    {(1,0,0),-90} /* -Y */, {(1,0,0),90} /* +Y */ }
```

`cornerTargets` (the sign vectors in table order) are `(-1,-1,-1)`, `(1,1,-1)`, `(1,-1,1)`, `(-1,1,1)`, `(1,-1,-1)`, `(-1,1,-1)`,
`(1,1,1)`, `(-1,-1,1)`; `edgeTargets` are `(0,-1,-1)`, `(0,1,-1)`, `(0,-1,1)`, `(0,1,1)`, `(-1,0,-1)`, `(1,0,-1)`, `(-1,0,1)`,
`(1,0,1)`, `(-1,-1,0)`, `(1,-1,0)`, `(-1,1,0)`, `(1,1,0)`; `centerTargets` are `(0,0,-1)`, `(0,0,1)`, `(-1,0,0)`, `(1,0,0)`,
`(0,-1,0)`, `(0,1,0)`. `Dimensions.CornerSigns`, `EdgeDirs` and `CenterAxes` are these targets. `Derive` checks
`rotation(i).ApplyDir(canonical) == target(i)` within 1e-12 for every row (`r3.RotationAround((0,0,0), axis,
units.Degrees(degrees))`; the zero-angle row is the identity and is not constructed).

Helpers:

```go
func rotationTransform(r rotation) (r3.Transform, error)                              // identity for angle 0
func copyRotated(ctx context.Context, src *decad.Body, r rotation) (*decad.Body, error) // decad.Copy(src).Place(decad.CopyRotation{Center: origin, Axis: r.axis, Angle: units.Degrees(r.degrees)}).Do(ctx)
func copyTile(ctx context.Context, tile *decad.Body, pose pocketPose, r rotation, last bool) (*decad.Body, error)
```

`copyTile` places a canonical tile on a pocket by `decad.Copy(tile).Place(decad.CopyTransform{Transform: t})` with
`t = pocketPoseTransform(pose)` then, for a rotated piece, `t, err = t.Then(rot)` where `rot` is the rotation's transform (both
`Then` and `rotationTransform` return an error; handle it). When `last` is true it uses
`decad.Transform(tile, t)` instead (which retires the canonical tile), so that no stray canonical tile stays live.

## 9. Build and containers (assembly.go)

```go
type Piece struct { Body *decad.Body; Tiles []*decad.Body; Dir r3.Vec; Axis r3.Vec; Angle float64 }
type Stack struct { Sleeve *decad.Body; Bolt *fastener.Bolt; Nut *fastener.Nut; Site m2fastener.Site }
type Model struct {
    Corners [8]Piece; Edges [12]Piece; Centers [6]Piece; Stacks [6]Stack
    CoreHalves [2]*decad.Body; Keys [2]*decad.Body; Spider *decad.Body
    JointBolts [2]*fastener.Bolt; JointNuts [2]*fastener.Nut
    Sketches []*sketch.Sketch; Dimensions Dimensions
}
func Build(ctx context.Context, doc *decad.Document, p Params) (*Model, error)
```

`Piece.Axis` is the rotation axis exactly as the placement table of section 8 writes it (not normalized, for example `(1, 0, -1)`) and `Piece.Angle` its angle in radians; both are zero for the canonical piece (a zero `Axis`).
`CoreHalves`, `Keys`, `JointBolts` and `JointNuts` are nil for `CoreSpider`; `Spider` is nil for `CoreSphere`.

### Build

1. A nil `ctx` returns `cubepuzzle: context must not be nil`; a nil `doc` returns `cubepuzzle: document must not be nil`.
2. `p.Derive()`; return its error unchanged (it names the field). No body exists yet.
3. `ctx.Err()` returns `cubepuzzle: before creating geometry: %w`.
4. Build the canonical tile once (`tileBody`), then the canonical corner, edge and center (`cornerPiece`, `edgePiece`,
   `centerPiece`).
5. Build the 26 pieces in table order (section 8): position 0 of each table is the canonical piece itself, and every other
   position is `copyRotated` of the canonical piece by its table row. For each piece, place its 3, 2 or 1 tiles in its
   pockets (the pocket order of section 5) with `copyTile` and the piece's rotation row (the identity row for the canonical
   piece). Every placement copies the canonical tile, except the 54th and last placement, which passes `last = true` so
   that the canonical tile is consumed and no stray tile stays live.
6. Build the six stacks (`stackFor`, one per center axis, order -Z, +Z, -X, +X, -Y, +Y) and the core: `CoreSphere` builds
   the two halves, two keys, two joint bolts and nuts with `coreK`; `CoreSpider` builds the spider with `coreS`.
7. File each body in its container (below).
8. Return the `Model` with every verified sketch in `Sketches` and `Dimensions` set. `doc.VerifyContainers().Err()` must be
   nil.

A canceled `ctx` stops the build with a wrapped error before the next major step.

Counts at the defaults: 8 corners, 12 edges, 6 centers, 54 tiles, 6 sleeves, 2 K halves, 2 keys, 8 bolts, 8 nuts (K) or 6
bolts, 6 nuts and 1 spider (S). Each is filed in a container that is a child of `doc.Root()`, created with `NewChild(name)`
(one cube per document), and each body is added with `Container.AddBody`:

| Container | Bodies |
| --- | --- |
| `Corners` | 8 corner bodies |
| `Edges` | 12 edge bodies |
| `Centers` | 6 center bodies |
| `Tiles` | 54 tiles |
| `Sleeves` | 6 sleeves |
| `Core Halves` (K) or `Core` (S) | 2 hemispheres, or the spider |
| `Keys` (K) | 2 keys |
| `Bolts` | 6 center bolts, plus 2 joint bolts (K); the bolt's body is the bolt's `Body` field of `fastener.Bolt` |
| `Nuts` | 6 center nuts, plus 2 joint nuts (K) |

A stack's bolt and nut bodies come from `fastener.Bolt` and `fastener.Nut` (read their exported fields for the body to file;
the helper `m2fastener.PlaceBolt` and `PlaceNut` return those types).

The stock cube API, with the exported constants of section 2, is: `NewDocument`, `CoreKind`, `CoreSphere`,
`CoreSpider`, `(CoreKind).String`, the constants, `Params`, `DefaultParams`, `(Params).Validate`, `(Params).Derive`, `Dimensions`,
`Piece`, `Stack`, `Model`, `Build` and `BuildSleeve`.

Failure checks at each boundary: every sketch that is not fully constrained, every Boolean or Fillet or Chamfer
refusal, every missing profile, a `Derive` failure, and a cancelled context returns a wrapped error that starts
`cubepuzzle: `. A body that fails `IsSolid()` after its cuts is an error naming the part.

The unexported functions that the package's own tests call are: `cornerBlock`, `edgeBlock`, `centerBlock`, `cornerPiece`,
`edgePiece`, `centerPiece` and `pieceOperands`, with the signatures above.

## Why the K ±Z nuts sit in enclosed cavities

The AGENTS Fasteners rule prefers a hex pocket open to a face. Here every face is the bearing sphere or the bore seat, and
a pocket open to the seam would join the +Z and -Z pockets into one tunnel once the core closes: a nut freed by
unscrewing its bolt could then slide out of reach. The enclosed cavity (open only on the bolt hole) is the only layout
that keeps the nut captive. `HexPocketTool(site, 2.0)` makes it, `a` from 11.0 to 13.0, with the corners on the 2.51
circle. The nut is dropped in during a print pause after the last layer whose top lies in `[12.72, 12.8]` (`|z|`). A
pause at the 13.0 roof would leave the nut standing proud of the print: the roof's R0.5 round narrows the hex flats to
3.947 across at 12.9, under the nut's 4.0, while at 12.8 the opening is 4.147. The nut rests on the floor round, so its
top sits at about 12.72. The README states the same height and reason.

## Why the K seam nuts sit in split cavities

The +-X and +-Y bolt axes lie in the seam plane, so any cavity is cut in half by the seam. A pocket open to an outer face
would open on the bearing sphere or on the bore seat, and neither can take the bolt's tension. The nut cavity is
therefore the seam-split cavity of section 7: the hexagon with its corners along the seam-parallel axis, so each half
has a flat roof 2.5 wide. The nut drops into the lower half's groove before the halves close, and the closed halves
hold it, as the "Split shafts" rule accepts for a seam-cut cavity.

## S core nut shake-out

An S center bolt that is unscrewed fully frees its nut into the 4.2 mm gap between the spider and the pieces, because the
keyhole slot stays open. The model keeps the slots open (no geometry change). The README and the assembly text state the
shake-out. Unscrew an S center bolt fully only after step 4 of disassembly, with the spider held slot-up over a tray, so
the freed nut stays in its slot or drops on the tray. If a nut comes loose with pieces in place, lift out that face's
stack, turn the open face down, and shake the cube until the nut falls out through the opening, then refit it in its slot
by the full disassembly. With the S core a stack backs out 5.5 mm only for single-face service.

## Sliding edge cap

`BuildSlidingEdge(ctx, doc)` builds the default canonical edge and tile through the stock constructors. Transform the
edge into a frame with X along stock X, Y along (0, −1, 1), Z along (0, −1, −1), and origin 25.5 mm along unit Z.
Make box masks spanning local X [−12, 12], Y [−25, 25], and Z [−20, 0] for the carrier and [0, 19] for the cap.
Intersect a copy of the edge with the cap mask. All polygon sketches anchor the first vertex to the sketch origin.
Constrain successive edges on axis with horizontal or vertical constraints and use signed dimensions for nonzero
coordinate differences.
Close each polygon with shared endpoints, then verify the sketch before extruding.

Extrude the rail's YZ polygon from X −7.25 to 11. Its walls run from the base Z −0.25 through the neck at Z 0
to the head at Z 2.70. Intersect it with a 9 mm wide XZ prism whose 40° lead-in starts at (−6.50, 0). Join
the 2.50 mm wide latch prism, rooted at Z 2.60 with a ramp from (−0.20, 2.70) to (5.20, 3.13) and square
end at X 5.55. Join the 2.50 mm wide end fill, rising at 40° to Z 3.17 at X 8.85 and ending at X 11.
Join the rail to the carrier mask, then intersect that combined mask with the canonical edge in the split frame.

Cut the cap with the track from X −6.65 to 11. Add the flank clearance at Z 0 and extend the flank slope up
to the roof. Join the track to the two box tools from Z 2.75 to 3.29. The socket spans X [1.30, 5.69] and
Y [−1.40, 1.40]. The mouth spans X [6.62, 11] and Y [−1.45, 1.45].

Return the cap in the split frame and the carrier in its bed frame (local Y, Z, X, origin at X −9.25).
Return one tile in its stock print frame for two copies. File the solids in named containers and verify the
containers. Compare the three print bodies with the original revision 5 exports at 0.04 mm tessellation and
verify the rail, track and socket dimensions.

## Sliding corner cap

`BuildSlidingCorner(ctx, doc)` uses the default canonical corner and tile. The split frame has Z along
(−1, −1, −1), X along (2, −1, −1), Y along Z × X and its origin 28.85 mm along unit Z. The cap and carrier masks
span X and Y [−25, 25], with Z [0, 26] for the cap and [−24, 0] for the carrier. Extend the sliding-edge rail
and track tools to X 15. Keep the corner stock in cube coordinates to preserve the cylinder surface bounds at
the split. Move the cap mask and the completed track tool from the split frame into cube coordinates. Intersect
a copy of the stock with the cap mask, then cut that blank with the track. Join the rail and lower mask in the
split frame, move the combined mask into cube coordinates, and intersect it with the original stock.

The cap prints in the split frame. The carrier's bed frame, expressed in cube coordinates, has X, Y and Z along
stock Y, −Z and −X, and an origin of (−5, 0, 0). Return the stock print tile for three copies and the transforms
from carrier and tile print poses to the cap frame. Compare the three exports against the original revision 1
files at 0.04 mm and check the three tile seats using the stock pocket poses.
