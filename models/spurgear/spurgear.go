// Package spurgear builds parametric cylindrical spur gears with straight
// involute teeth as Decad solids.
//
// A gear is one root disc joined with one extruded tooth repeated about the
// gear axis, optionally with native root fillets, a centered through-bore and
// chamfered outer caps. Lengths are in millimeters and angles in radians.
// The package also exposes the whole-gear outline, a standalone tooth
// section, involute flank sampling and the finishing operations so other gear
// models (helical, herringbone, bevel) reuse the same construction.
package spurgear

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/sketch/param"
	"github.com/lestrrat-3d/units"
)

// Params describes one spur gear. Zero fields are not default requests; use
// DefaultParams for defaults.
type Params struct {
	// Module is the tooth module m in millimeters. It must be positive.
	Module float64
	// Teeth is the tooth count N. It must be at least 3.
	Teeth int
	// PressureAngle is the pressure angle α in radians, strictly between 0
	// and π/2.
	PressureAngle float64
	// Thickness is the axial thickness h in millimeters. The lower cap lies on
	// the reference plane and the upper cap h above it along the normal.
	Thickness float64
	// Samples is the number of fit points per involute flank, at least 3.
	Samples int
	// BoreDiameter is the diameter in millimeters of a centered through-bore.
	// Zero omits the bore. It must be nonnegative and smaller than the root
	// diameter.
	BoreDiameter float64
	// CapChamfer is the equal-distance setback in millimeters of the chamfer
	// on both outer cap loops. Zero omits the chamfer. The bore rims stay
	// sharp.
	CapChamfer float64
	// Backlash is the circumferential tooth thinning j in millimeters at the
	// pitch circle. Positive values thin every tooth by j of arc, zero keeps
	// the full half-pitch tooth, and negative values thicken the tooth. Its
	// magnitude must not exceed Module/2.
	Backlash float64
	// Placement is the reference frame: its origin is the reference point on
	// the gear axis, its U and V axes span the lower cap plane, and its normal
	// U × V is the gear axis. Tooth zero is centered on U. Nil selects the
	// world XY frame at the origin, so the axis is world +Z.
	Placement *r3.Frame
}

// DefaultParams returns the default gear: module 1 mm, 17 teeth, a 20°
// pressure angle, 10 mm thick, 15 samples per flank, no bore, no chamfer,
// 0.05 mm backlash and the world placement.
func DefaultParams() Params {
	return Params{
		Module:        1,
		Teeth:         17,
		PressureAngle: 20 * math.Pi / 180,
		Thickness:     10,
		Samples:       15,
		BoreDiameter:  0,
		CapChamfer:    0,
		Backlash:      0.05,
		Placement:     nil,
	}
}

// RejectPlacement returns an error naming model when p.Placement is set. Gear
// models that reuse Params without placement support call it so a placement
// is never silently ignored.
func (p Params) RejectPlacement(model string) error {
	if p.Placement != nil {
		return fmt.Errorf("%s does not support Placement", model)
	}
	return nil
}

// placement returns the gear's reference frame: p.Placement, or the world XY
// frame at the origin when it is nil.
func placement(p Params) (r3.Frame, error) {
	if p.Placement != nil {
		return *p.Placement, nil
	}
	return r3.NewFrame(r3.NewVec(0, 0, 0), r3.NewVec(1, 0, 0), r3.NewVec(0, 1, 0))
}

// shifted returns f moved by dist millimeters along its normal.
func shifted(f r3.Frame, dist float64) (r3.Frame, error) {
	return r3.NewFrame(f.Origin().Add(f.N().Scale(dist)), f.U(), f.V())
}

// toWorld maps sketch coordinates in f's plane to a world position.
func toWorld(f r3.Frame, xy point) r3.Vec {
	return f.Origin().Add(f.U().Scale(xy.x)).Add(f.V().Scale(xy.y))
}

// DefineParameters writes the spur gear parameter table for p into t, so a
// model that builds its gears without Build still records them. It does not
// validate p.
func DefineParameters(t *param.Table, p Params) error {
	return defineParameters(t, p)
}

// defineParameters writes the inputs and derived dimensions as named entries,
// one literal call per name, so the names and expressions read from source.
func defineParameters(t *param.Table, p Params) error {
	if err := t.SetValue("module", units.Millimeters(p.Module)); err != nil {
		return fmt.Errorf("define parameter module: %w", err)
	}
	if err := t.SetNumber("teeth", float64(p.Teeth)); err != nil {
		return fmt.Errorf("define parameter teeth: %w", err)
	}
	if err := t.SetValue("pressure_angle", units.Radians(p.PressureAngle)); err != nil {
		return fmt.Errorf("define parameter pressure_angle: %w", err)
	}
	if err := t.SetValue("thickness", units.Millimeters(p.Thickness)); err != nil {
		return fmt.Errorf("define parameter thickness: %w", err)
	}
	if err := t.SetNumber("samples", float64(p.Samples)); err != nil {
		return fmt.Errorf("define parameter samples: %w", err)
	}
	if err := t.SetValue("bore_diameter", units.Millimeters(p.BoreDiameter)); err != nil {
		return fmt.Errorf("define parameter bore_diameter: %w", err)
	}
	if err := t.SetValue("cap_chamfer", units.Millimeters(p.CapChamfer)); err != nil {
		return fmt.Errorf("define parameter cap_chamfer: %w", err)
	}
	if err := t.SetValue("backlash", units.Millimeters(p.Backlash)); err != nil {
		return fmt.Errorf("define parameter backlash: %w", err)
	}
	if err := t.SetExpr("tool_margin", "1", units.Millimeter); err != nil {
		return fmt.Errorf("define parameter tool_margin: %w", err)
	}
	if err := t.SetExpr("pitch_radius", "module * teeth / 2", units.Millimeter); err != nil {
		return fmt.Errorf("define parameter pitch_radius: %w", err)
	}
	if err := t.SetExpr("base_radius", "pitch_radius * cos(pressure_angle)", units.Millimeter); err != nil {
		return fmt.Errorf("define parameter base_radius: %w", err)
	}
	if err := t.SetExpr("root_radius", "(module * teeth - 2.5 * module) / 2", units.Millimeter); err != nil {
		return fmt.Errorf("define parameter root_radius: %w", err)
	}
	if err := t.SetExpr("tip_radius", "(module * teeth + 2 * module) / 2", units.Millimeter); err != nil {
		return fmt.Errorf("define parameter tip_radius: %w", err)
	}
	if err := t.SetExpr("involute_angle", "tan(pressure_angle) - deg(pressure_angle) * pi / 180", units.One); err != nil {
		return fmt.Errorf("define parameter involute_angle: %w", err)
	}
	if err := t.SetExpr("fillet_radius", "0.9 * root_radius * (pi / teeth - 2 * involute_angle) / 2", units.Millimeter); err != nil {
		return fmt.Errorf("define parameter fillet_radius: %w", err)
	}
	if err := t.SetExpr("bore_tool_length", "thickness + 2 * tool_margin", units.Millimeter); err != nil {
		return fmt.Errorf("define parameter bore_tool_length: %w", err)
	}
	return nil
}

// validate applies the input checks and limits shared by Build, BuildProfile,
// BuildTwistedProfile and BuildToothSection. Each error names the parameter,
// its offending value and its limit.
func validate(p Params) error {
	if p.Module <= 0 {
		return fmt.Errorf("module %g must be positive", p.Module)
	}
	if p.Thickness <= 0 {
		return fmt.Errorf("thickness %g must be positive", p.Thickness)
	}
	if p.Teeth < 3 {
		return fmt.Errorf("teeth %d must be at least 3", p.Teeth)
	}
	if p.Samples < 3 {
		return fmt.Errorf("samples %d must be at least 3", p.Samples)
	}
	if p.PressureAngle <= 0 || p.PressureAngle >= math.Pi/2 {
		return fmt.Errorf("pressure angle %g must lie strictly between 0 and π/2 (%g)",
			p.PressureAngle, math.Pi/2)
	}
	if p.BoreDiameter < 0 {
		return fmt.Errorf("bore diameter %g must not be negative", p.BoreDiameter)
	}
	if p.CapChamfer < 0 {
		return fmt.Errorf("cap chamfer %g must not be negative", p.CapChamfer)
	}
	if math.IsNaN(p.Backlash) || math.IsInf(p.Backlash, 0) {
		return fmt.Errorf("backlash %g must be finite", p.Backlash)
	}
	if math.Abs(p.Backlash) > p.Module/2 {
		return fmt.Errorf("backlash %g must not exceed module/2 (%g) in magnitude",
			p.Backlash, p.Module/2)
	}
	if p.Placement != nil && !p.Placement.IsValid() {
		return fmt.Errorf("placement %+v is not a valid frame", *p.Placement)
	}

	d := derive(p)
	if d.root <= 0 {
		return fmt.Errorf("root radius %g must be positive", d.root)
	}
	if d.base <= 0 {
		return fmt.Errorf("base radius %g must be positive", d.base)
	}
	if d.tip <= d.base {
		return fmt.Errorf("tip radius %g must exceed base radius %g", d.tip, d.base)
	}
	if p.BoreDiameter >= 2*d.root {
		return fmt.Errorf("bore diameter %g must be smaller than the root diameter %g",
			p.BoreDiameter, 2*d.root)
	}
	if math.IsNaN(d.fillet) || math.IsInf(d.fillet, 0) {
		return fmt.Errorf("root fillet radius %g must be finite", d.fillet)
	}
	return nil
}

// checkSketchArgs rejects nil arguments of the exported sketch builders.
func checkSketchArgs(ctx context.Context, world *sketch.World, plane *sketch.Plane) error {
	if ctx == nil {
		return errors.New("context must not be nil")
	}
	if world == nil {
		return errors.New("world must not be nil")
	}
	if plane == nil {
		return errors.New("plane must not be nil")
	}
	return nil
}

// solveAndVerify solves s and requires a fully constrained sketch with no
// redundant or conflicting constraints.
func solveAndVerify(ctx context.Context, s *sketch.Sketch) error {
	if _, err := s.Solve(ctx); err != nil {
		return fmt.Errorf("solve sketch: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return fmt.Errorf("verify sketch: %w", err)
	}
	return nil
}

// singleProfile requires exactly one valid region in s with wantOuter outer
// boundary curves and returns it.
func singleProfile(s *sketch.Sketch, wantOuter int) (*sketch.Profile, error) {
	profiles := s.Profiles()
	if len(profiles) != 1 {
		return nil, fmt.Errorf("profile: got %d regions, want 1", len(profiles))
	}
	profile := profiles[0]
	if !profile.Valid {
		return nil, errors.New("profile: region is not valid")
	}
	if len(profile.Outer) != wantOuter {
		return nil, fmt.Errorf("profile: got %d outer curves, want %d", len(profile.Outer), wantOuter)
	}
	return profile, nil
}

// Build constructs the spur gear described by p in doc and returns its one
// solid body. ctx and doc must not be nil. A document that already holds
// bodies accepts the new gear; the root disc and teeth are consumed by the
// join, so a fresh document holds one body afterward.
func Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	return Variant{}.Build(ctx, doc, p)
}

// Build constructs the gear described by p in doc with the variant's
// parameter, tooth and root-fillet hooks and returns its one solid body.
// ctx and doc must not be nil. When LocalBuild is set, the gear is built at
// the world origin and then placed.
func (v Variant) Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	if ctx == nil {
		return nil, errors.New("spur gear: context must not be nil")
	}
	if doc == nil {
		return nil, errors.New("spur gear: document must not be nil")
	}
	if v.LocalBuild {
		return v.buildLocal(ctx, doc, p)
	}
	r, err := v.begin(ctx, doc, p)
	if err != nil {
		return nil, err
	}
	return v.assemble(ctx, r)
}

// assemble builds the gear from a prepared run: tooth zero, the root disc,
// N-1 patterned tooth copies joined with them in one union, then the optional
// root fillet, bore and cap chamfer.
func (v Variant) assemble(ctx context.Context, r *run) (*decad.Body, error) {
	tooth, err := v.tooth(ctx, r)
	if err != nil {
		return nil, fmt.Errorf("tooth: %w", err)
	}
	disc, err := buildRootDisc(ctx, r)
	if err != nil {
		return nil, fmt.Errorf("root disc: %w", err)
	}
	copies, err := decad.PatternCopies(tooth, decad.CircularPattern{
		Center: r.frame.Origin(),
		Axis:   r.frame.N(),
		Count:  r.teeth,
	}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("tooth pattern: %w", err)
	}
	// One union with the disc first and tooth zero before its copies.
	body, err := decad.Union(append([]*decad.Body{disc, tooth}, copies...)...).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("join teeth: %w", err)
	}
	if !body.IsSolid() {
		return nil, errors.New("join teeth: joined body is not a solid")
	}

	if v.RootFillet != nil {
		body, err = v.RootFillet(ctx, r.doc, body, r.frame)
	} else if r.d.fillet > 0 {
		body, err = filletSpurRoots(ctx, r.doc, body, r, r.d.base < r.d.root)
	}
	if err != nil {
		return nil, fmt.Errorf("root fillet: %w", err)
	}

	if r.p.BoreDiameter > 0 {
		body, err = cutBore(ctx, r.doc, body, r.p)
		if err != nil {
			return nil, fmt.Errorf("bore: %w", err)
		}
	}
	if r.p.CapChamfer > 0 {
		setback, err := r.doc.Param("cap_chamfer")
		if err != nil {
			return nil, fmt.Errorf("cap chamfer: read parameter cap_chamfer: %w", err)
		}
		body, err = chamferCaps(ctx, body, setback)
		if err != nil {
			return nil, fmt.Errorf("cap chamfer: %w", err)
		}
	}
	if !body.IsSolid() {
		return nil, errors.New("final body is not a solid")
	}
	return body, nil
}

// buildRootDisc draws the root circle on the lower plane, binds its radius to
// root_radius, and extrudes it through the gear thickness.
func buildRootDisc(ctx context.Context, r *run) (*decad.Body, error) {
	s, err := r.world.CreateSketch(r.lower)
	if err != nil {
		return nil, fmt.Errorf("create sketch: %w", err)
	}
	circle := s.CreateCircle(s.Origin(), r.d.root)
	radius := sketch.NewRadius(circle, r.d.root)
	s.AddConstraint(radius)
	if err := s.Bind(radius, r.world.Params(), "root_radius"); err != nil {
		return nil, fmt.Errorf("bind root_radius: %w", err)
	}
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, err
	}
	profile, err := singleProfile(s, 1)
	if err != nil {
		return nil, err
	}
	disc, err := decad.Extrude(r.doc, s, profile, r.extent).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("extrude: %w", err)
	}
	return disc, nil
}

// BuildProfile draws the whole unfilleted gear outline on plane and returns
// the solved, fully constrained sketch with its one profile. It serves both
// the ordinary and the embedded-flank branch. ctx, world and plane must not
// be nil; p is validated as for Build, and its Placement does not move the
// outline, which lies in plane's own coordinates.
func BuildProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params) (*sketch.Sketch, *sketch.Profile, error) {
	if err := checkSketchArgs(ctx, world, plane); err != nil {
		return nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	if err := validate(p); err != nil {
		return nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	s, profile, _, err := buildGearProfile(ctx, world, plane, p, derive(p))
	if err != nil {
		return nil, nil, err
	}
	return s, profile, nil
}

// BuildTwistedProfile draws the whole gear outline as BuildProfile does, with
// every tooth turned by an extra twist radians about the sketch origin (the
// plane is not turned). twist must be finite; zero gives the BuildProfile
// outline.
//
// It also returns the 2N root contacts in sketch coordinates: the right root
// then the left root of each tooth, in ascending tooth order. In the embedded
// branch they are the exact points where the flanks are trimmed by the root
// circle.
func BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, twist float64) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	if err := checkSketchArgs(ctx, world, plane); err != nil {
		return nil, nil, nil, fmt.Errorf("twisted gear profile: %w", err)
	}
	if err := validate(p); err != nil {
		return nil, nil, nil, fmt.Errorf("twisted gear profile: %w", err)
	}
	if math.IsNaN(twist) || math.IsInf(twist, 0) {
		return nil, nil, nil, fmt.Errorf("twisted gear profile: twist %g must be finite", twist)
	}
	s, profile, roots, err := buildGearProfileTwisted(ctx, world, plane, p, derive(p), twist)
	if err != nil {
		return nil, nil, nil, err
	}
	return s, profile, pairs(roots), nil
}

// buildGearProfile draws the untwisted whole-gear outline and returns its
// root contacts, right then left per tooth in ascending tooth order.
func buildGearProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, []point, error) {
	return buildGearProfileTwisted(ctx, world, plane, p, d, 0)
}

// buildGearProfileTwisted draws the whole-gear outline with tooth k at
// toothAngle(p, k)+twist, dispatching to the embedded outline when the base
// circle lies inside the root circle.
func buildGearProfileTwisted(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	if d.base < d.root {
		return buildEmbeddedProfile(ctx, world, plane, p, d, twist)
	}
	return buildOrdinaryProfile(ctx, world, plane, p, d, twist)
}

// buildOrdinaryProfile draws the ordinary outline: per tooth two radial lines,
// two flank splines and a tip arc, with root arcs joining each tooth's left
// root to the next tooth's right root. Corners stay unrounded; the solid gets
// native fillets after the join.
func buildOrdinaryProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("gear profile: create sketch: %w", err)
	}
	center := s.Origin()
	roots := make([]point, 0, 2*p.Teeth)
	var firstRightRoot, previousLeftRoot *sketch.Point
	for k := range p.Teeth {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash,
			p.Samples, toothAngle(p, k)+twist)
		t := createOrdinaryToothPoints(s, left, right, d)
		roots = append(roots, t.rightContact, t.leftContact)
		if k == 0 {
			firstRightRoot = t.rightRoot
		} else {
			s.CreateArc(center, previousLeftRoot, t.rightRoot)
		}
		if err := drawOrdinaryToothCurves(s, t); err != nil {
			return nil, nil, nil, fmt.Errorf("gear profile: tooth %d: %w", k, err)
		}
		previousLeftRoot = t.leftRoot
	}
	s.CreateArc(center, previousLeftRoot, firstRightRoot)

	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	profile, err := singleProfile(s, 6*p.Teeth)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	return s, profile, roots, nil
}

// flankRef identifies one drawn flank spline by tooth index and side.
type flankRef struct {
	tooth int
	right bool
}

// buildEmbeddedProfile draws the embedded outline: every tooth's original
// base-to-tip flanks and tip arc plus one full root circle, then unions every
// region into one outline. The flanks are trimmed where they cross the root
// circle, and the returned root contacts are those exact trim points.
func buildEmbeddedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("embedded profile: create sketch: %w", err)
	}
	center := s.Origin()
	flanks := make(map[*sketch.FitSpline]flankRef, 2*p.Teeth)
	last := p.Samples - 1
	for k := range p.Teeth {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash,
			p.Samples, toothAngle(p, k)+twist)
		rightPts := make([]*sketch.Point, p.Samples)
		for i, q := range right {
			rightPts[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
		}
		leftPts := make([]*sketch.Point, p.Samples)
		for i, q := range left {
			if i == last {
				leftPts[i] = sketchcheck.DimensionArcEnd(s, q.x, q.y)
				continue
			}
			leftPts[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
		}
		rightSpline, err := s.CreateFitSpline(rightPts...)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("embedded profile: tooth %d right flank spline: %w", k, err)
		}
		s.CreateArc(center, rightPts[last], leftPts[last])
		leftSpline, err := s.CreateFitSpline(leftPts...)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("embedded profile: tooth %d left flank spline: %w", k, err)
		}
		flanks[rightSpline] = flankRef{tooth: k, right: true}
		flanks[leftSpline] = flankRef{tooth: k, right: false}
	}
	circle := s.CreateCircle(center, d.root)
	s.AddConstraint(sketch.NewRadius(circle, d.root))

	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, nil, fmt.Errorf("embedded profile: %w", err)
	}
	regions := s.Profiles()
	if len(regions) == 0 {
		return nil, nil, nil, errors.New("embedded profile: sketch has no region")
	}
	indices := make([]int, len(regions))
	for i, region := range regions {
		if !region.Valid {
			return nil, nil, nil, fmt.Errorf("embedded profile: region %d is not valid", i)
		}
		indices[i] = i
	}
	profile, err := s.UnionProfiles(indices...)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("embedded profile: union regions: %w", err)
	}
	if !profile.Valid {
		return nil, nil, nil, errors.New("embedded profile: union outline is not valid")
	}
	if len(profile.Holes) != 0 {
		return nil, nil, nil, fmt.Errorf("embedded profile: union outline has %d holes, want 0",
			len(profile.Holes))
	}
	if len(profile.Outer) != 4*p.Teeth {
		return nil, nil, nil, fmt.Errorf("embedded profile: got %d outer curves, want %d",
			len(profile.Outer), 4*p.Teeth)
	}

	// Place each contact by the identity of the trimmed spline, not by the
	// boundary walk order. The spline runs base to tip and the root circle
	// cuts off its base, so TStart is the native trim parameter at the root.
	contacts := make([]point, 2*p.Teeth)
	filled := make([]bool, 2*p.Teeth)
	for _, edge := range profile.Outer {
		spline, ok := edge.Entity.(*sketch.FitSpline)
		if !ok {
			continue
		}
		ref, ok := flanks[spline]
		if !ok {
			return nil, nil, nil, errors.New("embedded profile: boundary spline is not a drawn flank")
		}
		side := "left"
		slot := 2*ref.tooth + 1
		if ref.right {
			side = "right"
			slot = 2 * ref.tooth
		}
		if !edge.Partial || !edge.TExact {
			return nil, nil, nil, fmt.Errorf(
				"embedded profile: tooth %d %s flank: root trim not certified (partial %t, exact %t)",
				ref.tooth, side, edge.Partial, edge.TExact)
		}
		if filled[slot] {
			return nil, nil, nil, fmt.Errorf("embedded profile: tooth %d %s flank appears twice",
				ref.tooth, side)
		}
		x, y := spline.Eval(edge.TStart)
		if dist := math.Abs(math.Hypot(x, y) - d.root); dist > 1e-8 {
			return nil, nil, nil, fmt.Errorf(
				"embedded profile: tooth %d %s root contact lies %g from the root circle, want <= 1e-8",
				ref.tooth, side, dist)
		}
		contacts[slot] = point{x, y}
		filled[slot] = true
	}
	for slot, ok := range filled {
		if !ok {
			side := "right"
			if slot%2 == 1 {
				side = "left"
			}
			return nil, nil, nil, fmt.Errorf("embedded profile: tooth %d %s root contact missing",
				slot/2, side)
		}
	}
	return s, profile, contacts, nil
}

// closingRadius returns the radius of the arc that closes an embedded tooth
// section: the base radius when neighbouring flanks stay apart there,
// otherwise the midpoint between the radius where they would meet and the
// root radius, so the arc lies inside the root disc and clear of the
// neighbours.
func closingRadius(p Params, d dimensions) (float64, error) {
	teeth := float64(p.Teeth)
	half := math.Pi / teeth
	halfAngle := func(r float64) float64 {
		return flankHalfAngle(d.pitch, d.base, teeth, d.backlash, r)
	}
	if halfAngle(d.base) < half {
		return d.base, nil
	}
	if h := halfAngle(d.root); h >= half {
		return 0, fmt.Errorf(
			"embedded tooth: flank half-angle %g at the root circle (radius %g) reaches half pitch %g; "+
				"no closing radius exists inside the root circle", h, d.root, half)
	}
	// The half-angle falls as the radius grows: lo stays at or above half
	// pitch and hi below it.
	lo, hi := d.base, d.root
	for range 200 {
		mid := (lo + hi) / 2
		if halfAngle(mid) >= half {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + d.root) / 2, nil
}

// buildEmbeddedTooth draws tooth zero of an embedded-flank gear on plane: the
// right flank from the closing radius to the tip, the tip arc, the left flank
// back down, and an arc about the gear axis at the closing radius. The flanks
// cross the root circle; the union with the root disc trims them there.
func buildEmbeddedTooth(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, error) {
	rc, err := closingRadius(p, d)
	if err != nil {
		return nil, nil, err
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: create sketch: %w", err)
	}
	center := s.Origin()
	left, right := sampleFlanks(d.pitch, d.base, rc, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
	last := p.Samples - 1
	rightPts := make([]*sketch.Point, p.Samples)
	for i, q := range right {
		rightPts[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	leftPts := make([]*sketch.Point, p.Samples)
	for i, q := range left {
		if i == 0 || i == last {
			// The closing and tip arcs fix the radial coordinate.
			leftPts[i] = sketchcheck.DimensionArcEnd(s, q.x, q.y)
			continue
		}
		leftPts[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	if _, err := s.CreateFitSpline(rightPts...); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: tooth 0 right flank spline: %w", err)
	}
	s.CreateArc(center, rightPts[last], leftPts[last])
	if _, err := s.CreateFitSpline(leftPts...); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: tooth 0 left flank spline: %w", err)
	}
	s.CreateArc(center, rightPts[0], leftPts[0])

	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: %w", err)
	}
	profile, err := singleProfile(s, 4)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: %w", err)
	}
	return s, profile, nil
}

// filletRoots fillets the ordinary gear's axial root edges with radius
// millimeters. See filletRootsValue.
func filletRoots(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point,
	radius float64) (*decad.Body, error) {
	return filletRootsValue(ctx, body, frame, roots, units.Millimeters(radius))
}

// filletRootsValue fillets exactly the axial edges of an ordinary gear that
// start or end at a saved root contact. roots are sketch coordinates in
// frame's plane. Selecting every axial edge would also pick flank joints, so
// each edge is matched to a root by an endpoint; Decad does not fix which cap
// an edge starts on, so both endpoints are tested.
func filletRootsValue(ctx context.Context, body *decad.Body, frame r3.Frame,
	roots []point, radius units.Value) (*decad.Body, error) {
	if len(roots) == 0 {
		return nil, errors.New("fillet roots: no root contacts")
	}
	axis := frame.N()
	edges, err := decad.Edges(decad.ParallelTo(axis)).SelectEdges(body)
	if err != nil {
		return nil, fmt.Errorf("fillet roots: select axial edges: %w", err)
	}
	targets := make([]r3.Vec, len(roots))
	for i, root := range roots {
		targets[i] = toWorld(frame, root)
	}
	matches := func(pos r3.Vec) bool {
		for _, target := range targets {
			if pos.Sub(target).Len() <= 1e-6 {
				return true
			}
		}
		return false
	}
	corners := make([]r3.Vec, 0, len(roots))
	for _, edge := range edges {
		if start := edge.Start().Position().Value; matches(start) {
			corners = append(corners, start)
			continue
		}
		if end := edge.End().Position().Value; matches(end) {
			corners = append(corners, end)
		}
	}
	if len(corners) != len(roots) {
		return nil, fmt.Errorf("fillet roots: matched %d axial root edges, want %d",
			len(corners), len(roots))
	}
	selection := decad.Edges(decad.ParallelTo(axis), decad.EndpointAt(corners[0]))
	for _, corner := range corners[1:] {
		selection = selection.Or(decad.ParallelTo(axis), decad.EndpointAt(corner))
	}
	filleted, err := decad.Fillet(body, selection.Exactly(len(corners)), radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("fillet roots: fillet %d edges: %w", len(corners), err)
	}
	return filleted, nil
}

// filletEmbedded fillets the 2*teeth concave axial edges of an embedded-flank
// gear, where the trimmed flanks meet the root disc.
func filletEmbedded(ctx context.Context, body *decad.Body, frame r3.Frame,
	teeth int, radius units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.ParallelTo(frame.N()), decad.Concave()).Exactly(2 * teeth)
	filleted, err := decad.Fillet(body, selection, radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("fillet embedded roots: fillet %d concave axial edges: %w", 2*teeth, err)
	}
	return filleted, nil
}

// CutThroughBore cuts a centered through-bore of p.BoreDiameter millimeters
// from body, a gear spanning the placement frame's lower cap plane through
// p.Thickness along its normal. It first writes the spur parameter table for
// p into doc, so callers need not have defined it.
//
// ctx, doc and body must not be nil, and the bore diameter must be positive;
// otherwise it returns an error before touching doc. It does not run the
// gear validator.
func CutThroughBore(ctx context.Context, doc *decad.Document, body *decad.Body,
	p Params) (*decad.Body, error) {
	if ctx == nil {
		return nil, errors.New("through-bore: context must not be nil")
	}
	if doc == nil {
		return nil, errors.New("through-bore: document must not be nil")
	}
	if body == nil {
		return nil, errors.New("through-bore: body must not be nil")
	}
	if !(p.BoreDiameter > 0) {
		return nil, fmt.Errorf("through-bore: bore diameter %g must be positive", p.BoreDiameter)
	}
	if err := defineParameters(doc.Params(), p); err != nil {
		return nil, fmt.Errorf("through-bore: %w", err)
	}
	cut, err := cutBore(ctx, doc, body, p)
	if err != nil {
		return nil, fmt.Errorf("through-bore: %w", err)
	}
	return cut, nil
}

// cutBore extrudes the bore tool and cuts it from gear, reading the margin
// and tool length from doc's existing parameter table without redefining it,
// so variant expressions stay intact.
func cutBore(ctx context.Context, doc *decad.Document, gear *decad.Body, p Params) (*decad.Body, error) {
	margin, err := doc.Param("tool_margin")
	if err != nil {
		return nil, fmt.Errorf("read parameter tool_margin: %w", err)
	}
	length, err := doc.Param("bore_tool_length")
	if err != nil {
		return nil, fmt.Errorf("read parameter bore_tool_length: %w", err)
	}
	world := sketch.NewWorld()
	s, profile, err := buildBoreProfile(ctx, world, p, margin.Base())
	if err != nil {
		return nil, err
	}
	tool, err := decad.Extrude(doc, s, profile, decad.Distance{D: length, Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("extrude bore tool: %w", err)
	}
	cut, err := decad.Cut(gear, tool).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("cut bore: %w", err)
	}
	return cut, nil
}

// buildBoreProfile draws the bore circle on a plane margin millimeters below
// the placement frame's lower cap, so the extruded tool overshoots both caps
// by margin. It defines the spur parameters on world's table to bind the
// diameter to bore_diameter.
func buildBoreProfile(ctx context.Context, world *sketch.World, p Params,
	margin float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := defineParameters(world.Params(), p); err != nil {
		return nil, nil, fmt.Errorf("bore profile: %w", err)
	}
	frame, err := placement(p)
	if err != nil {
		return nil, nil, fmt.Errorf("bore profile: placement frame: %w", err)
	}
	// The tool plane lies below the lower cap, so it never is world XY, even
	// without a placement.
	toolFrame, err := shifted(frame, -margin)
	if err != nil {
		return nil, nil, fmt.Errorf("bore profile: shift frame: %w", err)
	}
	plane, err := world.CreatePlaneFromFrame(toolFrame)
	if err != nil {
		return nil, nil, fmt.Errorf("bore profile: create plane: %w", err)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("bore profile: create sketch: %w", err)
	}
	circle := s.CreateCircle(s.Origin(), p.BoreDiameter/2)
	diameter := sketch.NewDiameter(circle, p.BoreDiameter)
	s.AddConstraint(diameter)
	if err := s.Bind(diameter, world.Params(), "bore_diameter"); err != nil {
		return nil, nil, fmt.Errorf("bore profile: bind bore_diameter: %w", err)
	}
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("bore profile: %w", err)
	}
	profile, err := singleProfile(s, 1)
	if err != nil {
		return nil, nil, fmt.Errorf("bore profile: %w", err)
	}
	return s, profile, nil
}

// ChamferOuterCaps chamfers the outer loops of both cap faces of gear with an
// equal-distance setback of distance millimeters. Bore rims and other inner
// loops stay sharp. ctx and gear must not be nil, and distance must be
// positive and finite. It does not run the gear validator.
func ChamferOuterCaps(ctx context.Context, gear *decad.Body, distance float64) (*decad.Body, error) {
	if ctx == nil {
		return nil, errors.New("cap chamfer: context must not be nil")
	}
	if gear == nil {
		return nil, errors.New("cap chamfer: body must not be nil")
	}
	if math.IsInf(distance, 0) || !(distance > 0) {
		return nil, fmt.Errorf("cap chamfer: distance %g must be positive and finite", distance)
	}
	return chamferCaps(ctx, gear, units.Millimeters(distance))
}

// chamferCaps chamfers both cap faces' outer loops by setback. It checks no
// arguments; its callers do.
func chamferCaps(ctx context.Context, gear *decad.Body, setback units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.OuterLoopOf(decad.CapStart(gear))).Or(
		decad.OuterLoopOf(decad.CapEnd(gear)))
	chamfered, err := decad.Chamfer(gear, selection, setback).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("chamfer outer caps: %w", err)
	}
	return chamfered, nil
}
