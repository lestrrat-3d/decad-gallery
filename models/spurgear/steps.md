# Spur gear Decad construction steps

Generate `models/spurgear/*.go` from this recipe and [instructions.md](instructions.md).
Use dependency versions in repository `go.mod`, `internal/sketchcheck`, and upstream
public APIs. Do not require existing spur source to interpret a step. The contract
owns formulas, defaults, numeric input guards, and case inputs; use its named sections.

## Package and API

Generate package `spurgear` at
`github.com/lestrrat-3d/decad-gallery/models/spurgear`.

| File | Responsibility |
| --- | --- |
| `involute.go` | Dimension derivation, planar rotation, involute sampling |
| `spurgear.go` | Parameters, profiles, root disc, one tooth extrusion, pattern and join for both branches, root fillet, bore, cap chamfer |
| `tooth_section.go` | Reusable ordinary tooth section |
| `spurgear_test.go` | Public body and finishing acceptance tests |
| `spurgear_profile_test.go` | Internal profile, root contact, and constraint tests |
| `tooth_section_test.go` | Public signed tooth-section tests |
| `placement_test.go` | Public placed-gear tests |

Declare `Params` using the contract's Inputs table. Expose these signatures:

```go
func DefaultParams() Params
func Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error)
func BuildProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
    p Params) (*sketch.Sketch, *sketch.Profile, error)
func BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
    p Params, twist float64) (*sketch.Sketch, *sketch.Profile, [][2]float64, error)
func DefineParameters(t *param.Table, p Params) error
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
    p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error)
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
    angle float64) ([][2]float64, [][2]float64, error)
func CutThroughBore(ctx context.Context, doc *decad.Document, body *decad.Body,
    p Params) (*decad.Body, error)
func ChamferOuterCaps(ctx context.Context, gear *decad.Body,
    distance float64) (*decad.Body, error)
func (p Params) RejectPlacement(model string) error
func (v Variant) Build(ctx context.Context, doc *decad.Document,
    p Params) (*decad.Body, error)
func (v Variant) BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
    p Params, twist float64) (*sketch.Sketch, *sketch.Profile, [][2]float64, error)
```

Write a package comment and a Go doc comment for every exported declaration and each `Params` field. Name the
units for lengths in millimeters and angles in radians. Explain the effect of zero bore and chamfer, the
default placement and the sign of backlash. Document the direction and order of flank samples and returned root
contacts. Keep short comments on non-obvious construction choices, especially the flank mirror and rotation order,
root trim identity and bore margin. Apply these comment requirements to all three emitted files.

`Params` ends with `Placement *r3.Frame`; nil selects the world frame. Add a
private `placement(p Params) (r3.Frame, error)` returning `*p.Placement` or
`r3.NewFrame(r3.NewVec(0,0,0),r3.NewVec(1,0,0),r3.NewVec(0,1,0))`, a private
`shifted(f r3.Frame, dist float64) (r3.Frame, error)` returning
`r3.NewFrame(f.Origin().Add(f.N().Scale(dist)),f.U(),f.V())`, and a private
`toWorld(f r3.Frame, xy point) r3.Vec` returning
`f.Origin().Add(f.U().Scale(xy.x)).Add(f.V().Scale(xy.y))`.

`r3.NewFrame(origin, u, v)` returns `(r3.Frame, error)`. Return both results
directly from `placement` and `shifted`; do not append a separate `nil` error.

- Return left and right base-to-tip arrays, respectively, from `InvoluteFlanks`.
- Return solved, verified sketches and their profiles from both profile APIs.
- Require nonnil context/document for `Build` and nonnil context/world/plane for
  both profile APIs. Return errors before construction when these guards fail.
- Apply Input checks and limits through one private parameter validator for
  `Build`, `BuildProfile`, `BuildTwistedProfile`, and `BuildToothSection`. It rejects a non-nil
  `Placement` whose `IsValid()` is false.
- Begin the validator with one finiteness loop over module, thickness, pressure angle, bore diameter and cap
  chamfer, in that order, before any range check, because a NaN passes every `<=` and `<` comparison. Reject a NaN
  or infinite value with `fmt.Errorf("%s %v must be finite", name, value)`, where `name` is the parameter-table
  name: `module`, `thickness`, `pressure_angle`, `bore_diameter` or `cap_chamfer`.
- Give module, thickness, tooth count, samples and pressure angle separate validation branches. Name the invalid
  parameter, give its offending value and state its limit. Apply the same rule to bore diameter, cap chamfer,
  backlash, derived radii and angle arguments. Use `derive(p)` for derived limits so validation and construction
  read the same parameter expressions.
- `RejectPlacement` returns `fmt.Errorf("%s does not support Placement", model)`
  when `p.Placement != nil`, otherwise nil.
- For `BuildToothSection`, separately reject nonfinite angles and embedded flanks. The embedded-flank error text contains `embedded`.
- Validate `InvoluteFlanks` arguments according to Reusable constructions.
- Treat `CutThroughBore` and `ChamferOuterCaps` as finishing helpers with the
  preconditions in Reusable constructions; they do not invoke the gear validator.
- `CutThroughBore` returns an error before touching the document when context,
  document or body is nil, or when the bore diameter is not positive.
  `ChamferOuterCaps` returns an error when context or body is nil, or when its
  distance is nonpositive or nonfinite. These guards apply to exported calls.
- Wrap operation errors with `%w` and stage names. Include tooth index for
  flank failures and actual/expected counts for topology failures.
  Give each plane, sketch, spline, parameter read or binding, solve, verification, extrusion and cut its own stage.
  Preserve the stage when returning an error to an exported caller. Use this rule in `buildEmbeddedTooth`,
  `buildBoreProfile`, and `CutThroughBore` as well as the main construction.

## Internal test interfaces

Preserve these package-private names so existing independent tests compile:

```go
type point struct { x, y float64 }
type dimensions struct { pitch, base, root, tip, fillet, backlash float64 }
func derive(p Params) dimensions
func buildGearProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
    p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, []point, error)
func buildGearProfileTwisted(ctx context.Context, world *sketch.World, plane *sketch.Plane,
    p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error)
func buildBoreProfile(ctx context.Context, world *sketch.World, p Params,
    margin float64) (*sketch.Sketch, *sketch.Profile, error)
func filletRoots(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point,
    radius float64) (*decad.Body, error)
func filletRadius(p Params, d dimensions) float64
```

`filletRoots` is the ordinary-branch root-matching fillet of Step 7. The embedded
fillet is a separate private helper.

Return actual root contact coordinates from `buildGearProfile`, including exact
trim contacts in the embedded branch. Keep the bore sketch separately inspectable
through `buildBoreProfile`. Other private helper names are implementation choices.

## Existing variant pipeline dependencies

`variant.go` is a handwritten dependency in this package. Do not regenerate it.
It does not declare `Variant.Build`; emit that method exactly once in
`spurgear.go` as specified in Step 2.
It declares `Variant` with these fields: `Define func(*param.Table) error`,
`Tooth func(context.Context, ToothInput) (*decad.Body, error)`, `LocalBuild bool`,
and `RootFillet func(context.Context,*decad.Document,*decad.Body,r3.Frame) (*decad.Body,error)`.
It also declares `ToothInput`, the one argument of a `Tooth` builder, with these fields:

| Field | Type | Value that `tooth` passes |
| --- | --- | --- |
| `Doc` | `*decad.Document` | The build's document, with the spur and variant parameters defined |
| `World` | `*sketch.World` | The build's sketch world, with the same parameters defined |
| `Params` | `Params` | The validated parameters |
| `Frame` | `r3.Frame` | The placement frame: origin on the gear axis, normal along the axis |
| `Lower` | `*sketch.Plane` | The lower cap plane built from `Frame` |

It also declares the per-build state `run` with fields `doc *decad.Document`,
`world *sketch.World`, `p Params`, `d dimensions`, `frame r3.Frame`,
`lower *sketch.Plane`, `extent decad.Distance`, and `teeth int`.
`begin` sets `extent` to `decad.Distance{D: thickness, Dir: decad.Along}`, with
`thickness` from `doc.Param("thickness")`. It is the gear thickness, extruded
along the lower plane's normal. Step 6 extrudes both the tooth and the root disc
with `r.extent`.
Only `tooth` fills a `ToothInput`, from `run`. Emitted code does not create one.
Do not duplicate these types or the existing methods and functions below:

```go
func (in ToothInput) Shifted(dist units.Value) (r3.Frame, error)
func (in ToothInput) PlaneAt(dist units.Value) (*sketch.Plane, error)
func (v Variant) begin(ctx context.Context, doc *decad.Document, p Params) (*run, error)
func (v Variant) BuildTooth(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error)
func (v Variant) tooth(ctx context.Context, r *run) (*decad.Body, error)
func (v Variant) buildLocal(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error)
func filletSpurRoots(ctx context.Context, doc *decad.Document, body *decad.Body,
    r *run, embedded bool) (*decad.Body, error)
```

`Shifted` returns `shifted(in.Frame, dist.Base())`, so it calls the emitted
private `shifted`. `PlaneAt` creates a world plane from that shifted frame.
`BuildTooth` calls `begin` and then `tooth`, and returns tooth zero alone.
`begin` validates inputs, defines the spur and optional variant parameters on
both tables, reads dimensions, teeth and thickness, resolves placement, and
creates the lower sketch plane. `tooth` calls the optional `Tooth` builder;
otherwise it builds and extrudes the ordinary or embedded tooth using Step 5
or Step 4b. `buildLocal` calls `begin` without placement, then the emitted
`assemble`, then places the finished body. `filletSpurRoots` computes the
ordinary root contacts and calls the emitted helpers below, or dispatches to
the embedded helper. Preserve these emitted dependency interfaces:

```go
func (v Variant) Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error)
func (v Variant) assemble(ctx context.Context, r *run) (*decad.Body, error)
func validate(p Params) error
func rotate(x, y, theta float64) point
func rootContact(basePoint point, d dimensions) point
func toothAngle(p Params, k int) float64
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point)
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
    p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error)
func buildEmbeddedTooth(ctx context.Context, world *sketch.World, plane *sketch.Plane,
    p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, error)
func filletRootsValue(ctx context.Context, body *decad.Body, frame r3.Frame,
    roots []point, radius units.Value) (*decad.Body, error)
func filletEmbedded(ctx context.Context, body *decad.Body, frame r3.Frame,
    teeth int, radius units.Value) (*decad.Body, error)
```

`rotate` applies the planar rotation from Tooth flank. `rootContact` returns
the base point scaled to the root circle, computing each coordinate as
`coordinate*d.root/d.base` in that order. `filletRootsValue` implements the
ordinary Step 7 with its supplied length; the float `filletRoots` wrapper
converts its radius with `units.Millimeters`. `filletEmbedded` implements
the embedded Step 7 selector with the supplied length.

Emit `rootContact` in `involute.go` with this exact implementation:

```go
func rootContact(basePoint point, d dimensions) point {
    return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}
```

`variant.go` calls `rootContact` directly, so omitting this helper prevents the
package from compiling.

`toothAngle` returns `2*pi*k/p.Teeth`. `sampleFlanks` implements Tooth flank
with samples ranging from `start` to `tip`, returning left then right arrays. Its
`backlash` is `j`, and it computes `δ = backlash/(2*pitch)` for the flank rotation.
Whole-gear and tooth sampling pass `d.backlash`; `InvoluteFlanks` passes `0`.
The two private section builders implement Steps 5 and 4b respectively.
Compute each local flank pair before rotation by the tooth angle. Apply that same angle to both flanks separately,
and assign the last sample radius directly to `tip` to preserve the endpoint.

`Build` delegates to `Variant{}.Build`. The method delegates to `buildLocal`
when `LocalBuild` is true; otherwise it calls `begin` and then `assemble`.
`assemble` consumes the prepared `run`: call `v.tooth` once, then extrude the
root disc, pattern the tooth once, and join once as in Step 6. Preserve the radius
binding and sketch verification for the root disc. Use this exact dispatch
after the join:

```go
if v.RootFillet != nil {
    body, err = v.RootFillet(ctx, r.doc, body, r.frame)
} else if r.d.fillet > 0 {
    body, err = filletSpurRoots(ctx, r.doc, body, r, r.d.base < r.d.root)
}
if err != nil {
    return nil, fmt.Errorf("root fillet: %w", err)
}
```

Do not duplicate root-contact construction or call `filletRoots` or
`filletEmbedded` directly from `assemble`; `filletSpurRoots` owns that dispatch.
Apply Steps 8 and 9 after that, through
the private bore routine of Step 8 and the private `chamferCaps` of Step 9, on
the already configured document. `assemble` does not call `CutThroughBore` or
`ChamferOuterCaps`. Return the final solid. Keep all per-build state in `run` and local variables.

## Step 0 — parameter table

Implement a private `defineParameters(t *param.Table, p Params) error`
(`github.com/lestrrat-3d/sketch/param`). It writes the Parameter table of
`instructions.md` with exactly these calls, in this order, each with string
literals only, no concatenation, no loops and no variables for names or
expressions. Check every error and wrap it with the parameter name:

```go
t.SetValue("module", units.Millimeters(p.Module))
t.SetNumber("teeth", float64(p.Teeth))
t.SetValue("pressure_angle", units.Radians(p.PressureAngle))
t.SetValue("thickness", units.Millimeters(p.Thickness))
t.SetNumber("samples", float64(p.Samples))
t.SetValue("bore_diameter", units.Millimeters(p.BoreDiameter))
t.SetValue("cap_chamfer", units.Millimeters(p.CapChamfer))
t.SetValue("backlash", units.Millimeters(p.Backlash))
t.SetExpr("tool_margin", "1", units.Millimeter)
t.SetExpr("pitch_radius", "module * teeth / 2", units.Millimeter)
t.SetExpr("base_radius", "pitch_radius * cos(pressure_angle)", units.Millimeter)
t.SetExpr("root_radius", "(module * teeth - 2.5 * module) / 2", units.Millimeter)
t.SetExpr("tip_radius", "(module * teeth + 2 * module) / 2", units.Millimeter)
t.SetExpr("involute_angle", "tan(pressure_angle) - deg(pressure_angle) * pi / 180", units.One)
t.SetExpr("fillet_radius", "0.9 * root_radius * (pi / teeth - 2 * involute_angle) / 2", units.Millimeter)
t.SetExpr("bore_tool_length", "thickness + 2 * tool_margin", units.Millimeter)
```

Implement `readDimensions(doc *decad.Document) (dimensions, error)` that reads
`pitch_radius`, `base_radius`, `root_radius`, `tip_radius`, `fillet_radius` and
`backlash` with `doc.Param(name)` and keeps each `Value.Base()` in `dimensions`
(`pitch`, `base`, `root`, `tip`, `fillet`, `backlash`). `build`-side code reads counts with
`doc.ParamInt("teeth")` and `doc.ParamInt("samples")`.

## Step 1 — derive points

- Implement `derive(p Params) dimensions` on a scratch document: `decad.New()`,
  `defineParameters(doc.Params(), p)`, then `readDimensions(doc)`. It returns a
  zero `dimensions` when either call fails. Implement `filletRadius(p, d)` as
  returning `d.fillet`.
- Implement Tooth flank using `math` functions. Convert counts before division;
  preserve both endpoint samples and the stated mirror/rotation order.
- Use one internal sampler accepting real-valued effective teeth and the backlash.
  Whole-gear sampling supplies `float64(p.Teeth)` and `d.backlash`;
  `InvoluteFlanks` supplies zero backlash and exports `[2]float64` pairs.
- The embedded closing radius search uses the same flank rotation, so it includes
  the backlash.
- Retain all original samples even when the root circle intersects a flank.

## Step 2 — constrain sketch points

Reuse these existing `internal/sketchcheck` helpers:

| Helper | Required behavior |
| --- | --- |
| `DimensionPoint(s,x,y)` | `s.CreatePoint(x,y)` and signed `NewHorizontalDistance(s.Origin(),point,x)` plus `NewVerticalDistance(s.Origin(),point,y)` |
| `DimensionArcEnd(s,x,y)` | Create point and add only the dimension selected by Sketch constraints |
| `VerifyFullyConstrained(ctx,s)` | Enforce every report condition in Sketch constraints and return `report.Check()` |

Use `s.Origin()` as center. Apply these helpers to the exact point classes in
Sketch constraints. Add circle constraints with
`s.AddConstraint(sketch.NewRadius(circle,radius))` or
`s.AddConstraint(sketch.NewDiameter(circle,diameter))`. Reuse endpoint pointers;
do not add coincident constraints to points that already are identical.

`s.Solve(ctx, options...)` returns `(*sketch.Result, error)`. Call it as
`_, err := s.Solve(ctx)` (or assign to an existing `err`), check `err`, then
call `sketchcheck.VerifyFullyConstrained(ctx,s)`. Only then read `s.Profiles()`
or call `s.UnionProfiles(...)`. Repeat for every sketch, including tool sketches.

`sketch.NewWorld()` returns `*sketch.World`. `(*sketch.World).CreateSketch`
takes `*sketch.Plane` and returns `(*sketch.Sketch, error)`. Check every
`CreateSketch` error before using its sketch.

`Variant` is declared in the existing `variant.go`; do not redeclare it. It has
a `LocalBuild bool` field. Define `Variant.Build` exactly once in
`spurgear.go`. Reject nil context and document. When `v.LocalBuild` is true,
return `v.buildLocal(ctx,doc,p)`. Otherwise call `v.begin(ctx,doc,p)`, check
its error, then return `v.assemble(ctx,r)`. Package `Build` delegates to
`Variant{}.Build`.

## Step 3 — build an ordinary outline

Implement `buildGearProfile`. Dispatch to Step 4 when `d.base < d.root`; otherwise:

1. Call `world.CreateSketch(plane)` and use its origin as center.
2. Iterate teeth in ascending index. Sample the rotated left/right flank arrays.
3. Create dimensioned sample points according to Step 2. Create both root
   points by scaling their base samples according to Ordinary construction; compute
   each coordinate as `x*d.root/d.base` (multiply, then divide), never with a
   precomputed `d.root/d.base` factor. Create the left root before the right root.
   Every right-flank point, including `rightPoints[0]`, must use
   `DimensionPoint`; never use `DimensionArcEnd` for a right-flank point.
4. Save right root then left root coordinates for each tooth in a `2N`-entry list.
5. Except on tooth zero, call `s.CreateArc(center,previousLeftRoot,rightRoot)`.
   Save tooth zero's right root for final closure.
6. Call `s.CreateLine(rightRoot,rightPoints[0])`.
7. Call `s.CreateFitSpline(rightPoints...)` and check its error.
8. Call `s.CreateArc(center,rightPoints[S-1],leftPoints[S-1])` for the tip.
9. Call `s.CreateFitSpline(leftPoints...)` and check its error. Preserve its
   base-to-tip parameterization; the profile traverses this side in reverse.
10. Call `s.CreateLine(leftPoints[0],leftRoot)` and save the left root.
11. After the loop, call `s.CreateArc(center,lastLeftRoot,firstRightRoot)`.
12. Solve and verify. Require exactly one valid profile from `s.Profiles()`.
13. Require `len(profile.Outer) == 6*p.Teeth`, the curve count from Ordinary
    construction. Otherwise return an error that gives the actual count and
    the expected count. Do not return the sketch or profile in that case.

Test the same curve counts. Do not round sketch corners; Step 7 applies native
solid fillets after the join.

## Step 4 — build an embedded outline

1. Create a sketch on the requested plane. Draw every tooth's two original
   fit splines and tip arc with the samples and constraints from Step 3.
   Give every right point both coordinate dimensions. Give every left point both coordinate dimensions except
   the tip, which uses `DimensionArcEnd`. The left base gets both dimensions in the whole outline.
2. Omit radial lines and individual root arcs. Call
   `s.CreateCircle(s.Origin(),d.root)` and add its radius constraint.
3. Solve and verify before extracting regions.
4. Read all `s.Profiles()`. Return an error when there is no region or when
   any region is not valid. Do not skip a region. Collect every region index.
5. Call `s.UnionProfiles(indices...)` and check its error.
6. Require `profile.Valid`, no `profile.Holes`, and the boundary count from
   Embedded profile plus the number of seam splits: the places where an edge of `profile.Outer` and the edge
   before it (cyclically) both have the same `*sketch.Circle` as `Entity`. A twisted outline can carry a root arc
   over the root circle's seam, and the union splits that arc there into two boundary curves. A root arc that
   starts exactly on the seam is not split and adds nothing. Return this union profile rather than an arbitrary
   region.
7. For each `profile.Outer` edge whose `Entity` is `*sketch.FitSpline`, require
   `edge.Partial` and `edge.TExact`.
8. Retain each tooth's right and left `*sketch.FitSpline` identities while
   creating the splines. For each trimmed boundary edge, match `edge.Entity`
   to its saved tooth and side, then place `flank.Eval(edge.TStart)` into
   `contacts[2*k]` for right or `contacts[2*k+1]` for left. Do not append in
   `profile.Outer` traversal order.
9. Require `abs(hypot(x,y)-d.root) <= 1e-8` for each saved root contact.
   Reject an unknown or duplicate edge and require every contact slot filled.
10. Return the ordered contacts with the sketch and profile.

Use native trim parameters, not polyline endpoints or reconstructed intersections.
If a trim is not certified, return an error that names the tooth.

## Step 4b — build an embedded tooth

Implement an internal `buildEmbeddedTooth(ctx,world,plane,p,d)` for the embedded
branch, with its closing-radius helper:

1. Compute `Rc` from the Embedded tooth rule in `instructions.md`. Evaluate
   the half-angle `h(r)` with the Tooth flank formulas: rotate the mirrored
   involute point at radius `r` by the same `beta` as the sampler and take
   `math.Atan2` of the rotated point. Use `Rc = d.base` when `h(d.base) < π/N`.
   Otherwise return an error naming the root circle when `h(d.root) >= π/N`.
   Otherwise bisect for `Rq` with `lo = d.base`, `hi = d.root` and a fixed 200
   iterations: set `lo = mid` when `h(mid) > π/N`, else `hi = mid`. Then use
   `Rc = (hi + d.root)/2`; `hi` is the end where neighbouring flanks stay apart.
2. Sample the flanks from `Rc` to `d.tip` with the same involute and `beta` as
   `sampleFlanks`, at angle 0, with `p.Samples` samples.
3. Create every right point with both coordinate dimensions. Create every left
   point with both dimensions except the first and the last, which receive one
   coordinate dimension through `sketchcheck.DimensionArcEnd`.
4. Create, in order: the right fit spline, the arc `s.CreateArc(center,rightTip,
   leftTip)`, the left fit spline, and `s.CreateArc(center,rightFirst,leftFirst)`.
   Reuse the same point objects at every junction.
5. Solve and verify, require one valid profile and exactly four outer curves,
   and return sketch and profile.

## Step 5 — build a standalone tooth

Implement `BuildToothSection` after its API guards and ordinary-branch check:

- Sample one tooth at the supplied angle; apply no additional tooth-index rotation.
- Create the same dimensioned flank/root points as Step 3.
- Create right radial line, right spline, right-to-left tip arc, left spline,
  and left radial line in the same order.
- Close with `s.CreateArc(center,rightRoot,leftRoot)`. The bounded region uses
  this short arc in reverse; do not use the complementary long root arc.
- Solve and verify. Require one valid profile and exactly six outer curves.
- Return sketch/profile for the caller's extrusion; apply no solid features.

## Step 6 — build the gear

Implement the shared build through Existing variant pipeline dependencies.
Its `begin` supplies the world, parameter tables, dimensions, tooth count,
placement frame and lower plane. Its `tooth` supplies tooth zero using the
appropriate section from the branches below. Both branches use these operations:

1. Resolve the placement frame. For the lower plane, use `world.XY()` when
   `p.Placement` is nil; otherwise call `world.CreatePlaneFromFrame` with the
   placement frame.

Both branches build tooth zero first and the root disc second. The union in
step 4 still takes the disc as its first body.

Ordinary branch (`d.base >= d.root`):

2. Build the tooth section once, on the lower plane with angle 0 (the Step 5
   construction, without re-validating `p`). Call
   `decad.Extrude(doc,s,profile,decad.Distance{D: thickness,
   Dir: decad.Along}).Do(ctx)` on it with `thickness` from `doc.Param("thickness")`,
   and keep the returned tooth body. Draw no section on the upper plane.
3. Build the root disc. Create a sketch on the lower plane, call
   `s.CreateCircle(s.Origin(),d.root)`, and add `sketch.NewRadius(circle,d.root)`;
   bind that radius with `s.Bind(radius,world.Params(),"root_radius")`.
   Solve and verify the sketch, require one valid profile, and extrude it
   through `thickness` as for the tooth.
4. Call `decad.PatternCopies(tooth,decad.CircularPattern{Center: frame.Origin(),
   Axis: frame.N(), Count: teeth}).Do(ctx)` for the other `N-1` teeth. Call
   `decad.Union(append([]*decad.Body{disc,tooth},copies...)...).Do(ctx)` once, with the
   disc first and the tooth before its copies. Do not draw, rotate, or extrude any other
   tooth, and do not chain `Union(gear,next)`. Require the returned body to be solid.
5. Save the root contacts for Step 7. For each tooth `k` in ascending order, rotate
   by `toothAngle(p,k)` the root coordinates of the unrotated right flank's first sample and
   of the left flank's first sample (scaled by `d.root/d.base` as in Step 3), and
   append right then left. The list has `2N` entries.

Embedded branch (`d.base < d.root`):

2. Call `buildEmbeddedTooth` once, on the lower plane, and extrude its profile
   through `thickness` as in the ordinary branch into one tooth body.
3. Build the root disc as in the ordinary branch.
4. Pattern and join exactly as in the ordinary branch (`decad.PatternCopies`
   once, then one `decad.Union(append([]*decad.Body{disc,tooth},copies...)...).Do(ctx)`).
   Return no saved root list.

Carry the returned body through Steps 7–9. After the optional bore and chamfer, check `IsSolid` on the final body
before returning it from `assemble`. This is a separate check from the solidity check immediately after the join.

Implement `buildGearProfileTwisted` as `buildGearProfile` with every tooth's angle `toothAngle(p,k)+twist`
in both the ordinary and the embedded outline; `buildGearProfile` calls it with `twist = 0`. Implement
`BuildProfile` by calling `buildGearProfile` after its guards and
discarding the root list. This API returns an unfilleted planar profile of the
whole gear for both branches. Implement `BuildTwistedProfile` with the same guards plus a finite `twist`, by
calling `buildGearProfileTwisted`, and return the root list as `[][2]float64` in the order the profile builder
saved it. Implement `Variant.BuildTwistedProfile` the same way, except that its dimensions come from a private
`(v Variant) derive(p Params) (dimensions, error)`: a scratch `decad.New()` document whose table holds
`defineParameters(p)` followed by `v.Define` when it is non-nil, read back with `readDimensions`. Return its
error, wrapped with `gear profile:`, when either write or the read fails. The method uses no other variant hook.
The package `BuildTwistedProfile` returns `Variant{}.BuildTwistedProfile(...)` unchanged, so the zero `Variant`
draws the spur outline. Implement `DefineParameters` as a thin exported wrapper of `defineParameters`.
Require the returned body to be solid. Do not reject a document because it
already contains bodies; the fresh-document body count is a test assertion.

## Step 7 — fillet root edges

Skip when the derived fillet radius is nonpositive. `radius` is the
`units.Value` from `doc.Param("fillet_radius")`, and `teeth` the count from
`doc.ParamInt("teeth")`. The private `filletRoots` keeps its float signature for
the existing tests and wraps its `radius` with `units.Millimeters`. Embedded branch: select
`decad.Edges(decad.ParallelTo(axis),decad.Concave()).Exactly(2*teeth)` and call
`decad.Fillet(body,selection,radius).Do(ctx)`; the steps below
are the ordinary branch only. Ordinary branch:

1. Use `axis := placement.N()` and
   `decad.Edges(decad.ParallelTo(axis)).SelectEdges(body)`. Pass the placement
   frame into this step.
2. For each axial edge, read `edge.Start().Position().Value`. Match the edge
   to a saved root when `toWorld(placement, root)` is within `1e-6` of that
   position. When the start does not match, test `edge.End().Position().Value`
   the same way. Decad does not fix which cap an edge starts on, so a root edge
   may run in either direction. After the ordinary join, a corner vertex holds
   either the line's recorded end or the circle fragment's computed end, and
   the two differ by rounding.
3. Save the matched endpoint's full 3D position once per matched edge. An axial edge
   has at most one endpoint on the lower cap, so at most one endpoint matches.
   Require the number of matches to equal the saved root count before
   constructing the selector.
4. Start with `decad.Edges(decad.ParallelTo(axis),decad.EndpointAt(corners[0]))`.
   Add each remaining conjunction with `.Or(decad.ParallelTo(axis),decad.EndpointAt(corner))`.
5. Call `decad.Fillet(body,selection.Exactly(len(corners)),radius).Do(ctx)`.

Use the returned body. Selecting every axial edge also selects flank joints;
include only edges matched to saved root contacts.

## Step 8 — cut a through-bore

In `Build`, call this operation only when `p.BoreDiameter > 0`. Implement a
private `cutBore(ctx context.Context, doc *decad.Document, gear *decad.Body, p Params) (*decad.Body, error)`
that uses the document's existing parameter table
without redefining it. `assemble` calls this routine so variant expressions
remain intact. The exported `CutThroughBore` initializes the standard spur
parameters on the document, then delegates to the same private routine:

1. Read `tool_margin` from `doc.Param` and use its `Base()` as the margin in millimeters. Create a world and
   call `buildBoreProfile` with it. The default margin is 1 mm, defined by the parameter table.
2. In that helper, create the frame `shifted(placement, -margin)` from
   `p`'s placement. Create its plane with `world.CreatePlaneFromFrame`, also
   when `p.Placement` is nil. Do not use `world.XY()`: the shifted frame lies
   `margin` below it. Create the sketch on that plane with `world.CreateSketch`.
   The tool then spans the placed gear along its normal.
3. Call `s.CreateCircle(s.Origin(),p.BoreDiameter/2)` and add
   `sketch.NewDiameter(circle,p.BoreDiameter)`, then bind that diameter with
   `s.Bind(diameter,world.Params(),"bore_diameter")`. `buildBoreProfile` keeps its
   signature, so it calls `defineParameters(world.Params(), p)` first.
4. Solve and verify, require exactly one valid profile, and return sketch/profile.
5. Call `decad.Extrude(doc,s,profile,decad.Distance{D: length,Dir: decad.Along}).Do(ctx)`
   to produce the tool, with `length` from `doc.Param("bore_tool_length")`.
   The exported wrapper calls `defineParameters(doc.Params(), p)` first, so
   other models can call it with a document that has not defined the table.
   The private routine and `assemble` must not redefine the document table.
6. Call `decad.Cut(gear,tool).Do(ctx)` and return its body.

## Step 9 — chamfer outer caps

Implement one private routine with this signature:

```go
func chamferCaps(ctx context.Context, gear *decad.Body, setback units.Value) (*decad.Body, error)
```

It takes the gear body and the setback as a length. It checks no arguments.
Its two callers check them first: `assemble` through `begin`, and
`ChamferOuterCaps` through its own guards.

1. Select `decad.Edges(decad.OuterLoopOf(decad.CapStart(gear))).Or(
   decad.OuterLoopOf(decad.CapEnd(gear)))`.
2. Call `decad.Chamfer(gear,selection,setback).Do(ctx)`.
3. Return its body, or its error wrapped with `%w` and the stage name.

`assemble` calls `chamferCaps` only when `p.CapChamfer > 0`. It passes the
`units.Value` from `doc.Param("cap_chamfer")` and wraps a read error with the
parameter name. The exported `ChamferOuterCaps` keeps its float signature,
applies the guards in Package and API, and calls `chamferCaps` with
`units.Millimeters(distance)`.

Use cap references and outer-loop selectors rather than face indices or every
cap edge. The bore loop must not enter the query.

## Acceptance tests

Use Acceptance cases for numeric inputs. Start with Small end-to-end before
expanding to other cases. Use `t.Context()` and `decad.New()` for real geometry.
Do not infer success from an image or only a non-error return.

| Test | Assertions |
| --- | --- |
| Small end-to-end | Root-disc and tooth sketches fully constrained; complete `Build` solid; one document body; expected z bounds; `2N` fillet roles; verified mesh |
| Reused document | Build the Small end-to-end gear twice into one document; both calls return solid bodies and the document contains two bodies |
| Default body | `IsSolid()`; one `doc.Bodies()` entry; volume `2199.93` within `Volume().Bound.Base()+0.02`; volume bound below `0.5` |
| Backlash | For `N=17`, `h=2`, `j=0` and `j=0.2`: call `BuildToothSection` at angle 0 and interpolate each `profile.Outer` edge's `Polyline` where its radius crosses the pitch radius; require two crossings at angles `±(π/(2N) - δ)` within `2e-3` rad; `Build` the gear and require the `j=0.2` volume below the `j=0` volume beyond summed bounds plus `1` |
| Default dimensions | z bounds 0 and thickness within `Bounds().Bound.Base()+1e-8`; max X strictly between `9.4` and `9.6` |
| Default fillets | Exactly `2N` distinct face origin roles starting with `fillet(0,` |
| Ordinary outline | `2N` saved roots at root radius within `1e-7`; `N` root arcs and `N` tip arcs; no other arc radius |
| Profile constraints | Independently call `Verify` on the root-disc, ordinary tooth, whole-outline and embedded sketches; assert all Sketch constraints report fields and `report.Check()` |
| Twisted outline | `BuildTwistedProfile` for `N=8`, `S=5` at twists `0` and `0.2`: solve and verify as for the other outlines; require 16 contacts, each with `abs(hypot(x,y)-root) <= 1e-7`; require the `0.2` contacts to equal the `0` contacts turned by `0.2` within `1e-9`. Repeat for the embedded case `m=0.5`, `N=24`, `α=30π/180` with 48 contacts and tolerance `1e-8` |
| Outline equivalence | Default `Build` without bore or chamfer against a loft of the `BuildProfile` outlines on both planes followed by the same root fillet: volumes agree within summed bounds plus `0.02` |
| Bore constraints | Inspect the separate bore sketch with the same report assertions |
| Bore tool | Removed box volume equals `π(b/2)²h` within both volume bounds plus `0.02`; final solid and one document body |
| Bore and chamfer | Solid; one document body; positive face-role count for `chamferCap(`; sharp bore rims on both caps |
| Chamfer only | Solid; one document body; volume and both cap areas decrease beyond summed respective error bounds |
| Embedded, no fillet | Solid; one document body; expected z bounds; positive chamfer-face count; one loop on each cap |
| Embedded, with fillet | Solid; one document body; `2N` distinct roles starting `fillet(`; one loop on each cap |
| Placed ordinary | Build the gear with and without the frame; volumes agree within summed bounds plus `0.02`; solid; one document body; bounds start at the frame origin along the normal and extend `h`; Y and Z extents are centered on the reference point with half-width within `0.1` of the tip radius |
| Placed embedded | Same assertions with root fillets, bore, and chamfer |
| Invalid backlash | `Build` with `j=m` and with `j=NaN` returns an error containing `backlash` |
| Invalid placement | `Build` with `&r3.Frame{}` returns an error containing `placement` |
| Signed tooth section | Six curves and full constraints for lower angle zero and upper positive/negative angles; rotated centroid within `1e-6` |

- Inspect cap faces with `decad.Faces(decad.FaceCreatedBy(cap)).Exactly(1).SelectFaces(body)`.
  Use `decad.CapStart(body)` and `decad.CapEnd(body)`.
- Without a bore, require one cap loop. With a bore, require two loops and one
  edge in the inner loop. Require `decad.Circle3` with requested radius within
  `1e-10`; this checks sharp bore rims after chamfering.
- For the box, call `s.CreateRectangle(-5,-5,5,5)`. Dimension A relative to
  origin by signed X/Y, A→B by horizontal width, and B→C by vertical height.
  Solve and fully verify before extruding to the case's height.
- For signed sections, compute the arithmetic mean of all `edge.Polyline`
  coordinates in `profile.Outer`; compare upper mean with rotated lower mean.
  Use polylines only for this rotation measurement, never to replace curves.
- On Small end-to-end, Bore and chamfer, and Embedded with fillet, call
  `body.Tessellate(ctx,units.Millimeters(0.1),decad.WithVerification(decad.VerifyAll))`.
  Require no error, `mesh.BoundaryVerified()`, and `mesh.VolumeVerified()`.
- Assert invalid argument errors from Package and API and Input checks and limits.
  Assert that a NaN or infinite module, thickness, pressure angle, bore diameter
  or cap chamfer fails `Build` with `<name> <value> must be finite` and adds no
  body, and fails each profile API naming the field. Numeric guards alone do not establish successful construction for every input.

## Downstream checks

| Consumer | Spur API boundary |
| --- | --- |
| `helicalgear` | Embeds `Params`; lofts `BuildToothSection` results; uses `CutThroughBore` and `ChamferOuterCaps` after assembly |
| `herringbonegear` | Uses `BuildToothSection` at lower and midpoint planes; calls helical assembly finishing |
| `bevelgear` | Uses `InvoluteFlanks` with noninteger virtual tooth count and rotation π on a back-cone plane |

Run `go test ./models/spurgear` as the focused generation gate. Exercise changed
interfaces through real consuming packages before claiming those connections
work; hand-authored arrays cannot prove this boundary. Use the repository pipeline
for isolated regeneration, broader CI, and rendering. Report an engine failure
with its parameters, the last successful operation, and the real failing build
command.
