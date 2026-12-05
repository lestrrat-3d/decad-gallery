// Package spurgear builds a parametric cylindrical spur gear with straight
// involute teeth as one Decad solid.
//
// Lengths are millimeters and angles are radians. The gear is anchored by an
// optional placement frame: its origin lies on the gear axis, the lower cap
// lies on the frame's U–V plane and the upper cap lies Thickness above it along
// the frame normal. Tooth zero is centered on U. The package also exposes the
// gear outline, a single tooth section, involute flank sampling, and the bore
// and cap chamfer finishing steps for other gear models.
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

// Params describes one spur gear. Zero fields are taken literally, not as
// requests for defaults; start from DefaultParams to get defaults.
type Params struct {
	// Module is the tooth module m in millimeters. It must be positive.
	Module float64
	// Teeth is the tooth count N. It must be at least 3.
	Teeth int
	// PressureAngle is the pressure angle α in radians, strictly between 0
	// and π/2.
	PressureAngle float64
	// Thickness is the axial thickness h in millimeters. It must be positive.
	Thickness float64
	// Samples is the number of fit points per flank, at least 3.
	Samples int
	// BoreDiameter is the diameter in millimeters of a centered through-bore.
	// Zero omits the bore; a positive value must stay below the root diameter.
	BoreDiameter float64
	// CapChamfer is the equal-distance setback in millimeters of the chamfer on
	// both outer cap loops. Zero omits the chamfer. Bore rims stay sharp.
	CapChamfer float64
	// Backlash is the circumferential tooth thinning j in millimeters, measured
	// along the pitch circle. Positive thins every tooth by j of arc, zero keeps
	// the full half-pitch tooth, and negative thickens it. Its magnitude must not
	// exceed Module/2.
	Backlash float64
	// Placement is the reference frame: its origin is the reference point on
	// the gear axis, its U and V axes span the lower cap plane and its normal
	// U × V is the gear axis. Nil selects the world XY frame at the origin, so
	// the axis is world +Z and the caps are at z=0 and z=Thickness.
	Placement *r3.Frame
}

// DefaultParams returns the default gear: module 1 mm, 17 teeth, a 20°
// pressure angle, 10 mm thick, 15 samples per flank, no bore, no chamfer,
// 0.05 mm backlash and no placement.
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

// RejectPlacement returns an error naming model when p.Placement is non-nil,
// and nil otherwise. Gear models that reuse Params without placement support
// call it so a placement is never silently ignored.
func (p Params) RejectPlacement(model string) error {
	if p.Placement != nil {
		return fmt.Errorf("%s does not support Placement", model)
	}
	return nil
}

// DefineParameters writes the gear's Parameter table for p into t: the inputs
// and the derived radii and lengths as named expressions. It does not
// validate p. A model that builds its gears without Build calls it so the
// document still records them.
func DefineParameters(t *param.Table, p Params) error {
	return defineParameters(t, p)
}

// defineParameters writes the Parameter table of p into t. Names and
// expressions are string literals so generators can read them from source.
func defineParameters(t *param.Table, p Params) error {
	if err := t.SetValue("module", units.Millimeters(p.Module)); err != nil {
		return fmt.Errorf("parameter module: %w", err)
	}
	if err := t.SetNumber("teeth", float64(p.Teeth)); err != nil {
		return fmt.Errorf("parameter teeth: %w", err)
	}
	if err := t.SetValue("pressure_angle", units.Radians(p.PressureAngle)); err != nil {
		return fmt.Errorf("parameter pressure_angle: %w", err)
	}
	if err := t.SetValue("thickness", units.Millimeters(p.Thickness)); err != nil {
		return fmt.Errorf("parameter thickness: %w", err)
	}
	if err := t.SetNumber("samples", float64(p.Samples)); err != nil {
		return fmt.Errorf("parameter samples: %w", err)
	}
	if err := t.SetValue("bore_diameter", units.Millimeters(p.BoreDiameter)); err != nil {
		return fmt.Errorf("parameter bore_diameter: %w", err)
	}
	if err := t.SetValue("cap_chamfer", units.Millimeters(p.CapChamfer)); err != nil {
		return fmt.Errorf("parameter cap_chamfer: %w", err)
	}
	if err := t.SetValue("backlash", units.Millimeters(p.Backlash)); err != nil {
		return fmt.Errorf("parameter backlash: %w", err)
	}
	if err := t.SetExpr("tool_margin", "1", units.Millimeter); err != nil {
		return fmt.Errorf("parameter tool_margin: %w", err)
	}
	if err := t.SetExpr("pitch_radius", "module * teeth / 2", units.Millimeter); err != nil {
		return fmt.Errorf("parameter pitch_radius: %w", err)
	}
	if err := t.SetExpr("base_radius", "pitch_radius * cos(pressure_angle)", units.Millimeter); err != nil {
		return fmt.Errorf("parameter base_radius: %w", err)
	}
	if err := t.SetExpr("root_radius", "(module * teeth - 2.5 * module) / 2", units.Millimeter); err != nil {
		return fmt.Errorf("parameter root_radius: %w", err)
	}
	if err := t.SetExpr("tip_radius", "(module * teeth + 2 * module) / 2", units.Millimeter); err != nil {
		return fmt.Errorf("parameter tip_radius: %w", err)
	}
	if err := t.SetExpr("involute_angle", "tan(pressure_angle) - deg(pressure_angle) * pi / 180", units.One); err != nil {
		return fmt.Errorf("parameter involute_angle: %w", err)
	}
	if err := t.SetExpr("fillet_radius", "0.9 * root_radius * (pi / teeth - 2 * involute_angle) / 2", units.Millimeter); err != nil {
		return fmt.Errorf("parameter fillet_radius: %w", err)
	}
	if err := t.SetExpr("bore_tool_length", "thickness + 2 * tool_margin", units.Millimeter); err != nil {
		return fmt.Errorf("parameter bore_tool_length: %w", err)
	}
	return nil
}

// validate applies the input checks shared by Build and the profile APIs.
// Finiteness comes first because a NaN passes every ordered comparison.
func validate(p Params) error {
	finite := []struct {
		name  string
		value float64
	}{
		{"module", p.Module},
		{"thickness", p.Thickness},
		{"pressure_angle", p.PressureAngle},
		{"bore_diameter", p.BoreDiameter},
		{"cap_chamfer", p.CapChamfer},
	}
	for _, f := range finite {
		if math.IsNaN(f.value) || math.IsInf(f.value, 0) {
			return fmt.Errorf("%s %v must be finite", f.name, f.value)
		}
	}
	if p.Module <= 0 {
		return fmt.Errorf("module %v must be positive", p.Module)
	}
	if p.Thickness <= 0 {
		return fmt.Errorf("thickness %v must be positive", p.Thickness)
	}
	if p.Teeth < 3 {
		return fmt.Errorf("teeth %d must be at least 3", p.Teeth)
	}
	if p.Samples < 3 {
		return fmt.Errorf("samples %d must be at least 3", p.Samples)
	}
	if p.PressureAngle <= 0 {
		return fmt.Errorf("pressure_angle %v must be positive", p.PressureAngle)
	}
	if p.PressureAngle >= math.Pi/2 {
		return fmt.Errorf("pressure_angle %v must be less than π/2 (%v)", p.PressureAngle, math.Pi/2)
	}
	if p.BoreDiameter < 0 {
		return fmt.Errorf("bore_diameter %v must not be negative", p.BoreDiameter)
	}
	if p.CapChamfer < 0 {
		return fmt.Errorf("cap_chamfer %v must not be negative", p.CapChamfer)
	}
	if math.IsNaN(p.Backlash) || math.IsInf(p.Backlash, 0) {
		return fmt.Errorf("backlash %v must be finite", p.Backlash)
	}
	if math.Abs(p.Backlash) > p.Module/2 {
		return fmt.Errorf("backlash %v must not exceed half the module (%v) in magnitude", p.Backlash, p.Module/2)
	}
	if p.Placement != nil && !p.Placement.IsValid() {
		f := *p.Placement
		return fmt.Errorf("placement is not a valid frame (origin %v, U %v, V %v)", f.Origin(), f.U(), f.V())
	}
	d := derive(p)
	if d.root <= 0 {
		return fmt.Errorf("root_radius %v must be positive", d.root)
	}
	if d.base <= 0 {
		return fmt.Errorf("base_radius %v must be positive", d.base)
	}
	if d.tip <= d.base {
		return fmt.Errorf("tip_radius %v must exceed base_radius %v", d.tip, d.base)
	}
	if p.BoreDiameter >= 2*d.root {
		return fmt.Errorf("bore_diameter %v must be less than the root diameter %v", p.BoreDiameter, 2*d.root)
	}
	if math.IsNaN(d.fillet) || math.IsInf(d.fillet, 0) {
		return fmt.Errorf("fillet_radius %v must be finite", d.fillet)
	}
	return nil
}

// placement returns the placement frame of p, or the world XY frame at the
// origin when p.Placement is nil.
func placement(p Params) (r3.Frame, error) {
	if p.Placement != nil {
		return *p.Placement, nil
	}
	return r3.NewFrame(r3.NewVec(0, 0, 0), r3.NewVec(1, 0, 0), r3.NewVec(0, 1, 0))
}

// shifted returns f moved dist millimeters along its normal.
func shifted(f r3.Frame, dist float64) (r3.Frame, error) {
	return r3.NewFrame(f.Origin().Add(f.N().Scale(dist)), f.U(), f.V())
}

// toWorld maps a sketch coordinate on the frame's U–V plane to world space.
func toWorld(f r3.Frame, xy point) r3.Vec {
	return f.Origin().Add(f.U().Scale(xy.x)).Add(f.V().Scale(xy.y))
}

// solveAndVerify solves s and requires it to be fully constrained. stage
// names the sketch in errors.
func solveAndVerify(ctx context.Context, s *sketch.Sketch, stage string) error {
	if _, err := s.Solve(ctx); err != nil {
		return fmt.Errorf("%s solve: %w", stage, err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return fmt.Errorf("%s verification: %w", stage, err)
	}
	return nil
}

// singleProfile returns the one valid profile of a solved sketch.
func singleProfile(s *sketch.Sketch, stage string) (*sketch.Profile, error) {
	profiles := s.Profiles()
	if len(profiles) != 1 {
		return nil, fmt.Errorf("%s profile: got %d profiles, want 1", stage, len(profiles))
	}
	if !profiles[0].Valid {
		return nil, fmt.Errorf("%s profile: profile is not valid", stage)
	}
	return profiles[0], nil
}

// Build builds the gear described by p into doc and returns it as one solid.
// The gear is a root disc joined with N straight involute teeth, with native
// root fillets when the derived fillet radius is positive, a through-bore when
// BoreDiameter is positive and chamfered outer caps when CapChamfer is
// positive. A nil Placement builds the gear on the world XY plane with its axis
// along +Z. ctx and doc must not be nil; doc may already hold other bodies.
func Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	return Variant{}.Build(ctx, doc, p)
}

// Build builds the gear for p with the variant's hooks and returns one solid.
// ctx and doc must not be nil. With LocalBuild set the gear is built at the
// world origin and then placed; otherwise it is built directly in the
// placement frame.
func (v Variant) Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	if ctx == nil {
		return nil, errors.New("build: nil context")
	}
	if doc == nil {
		return nil, errors.New("build: nil document")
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
// the circular pattern and one union, then the root fillet, the optional bore
// and the optional cap chamfer.
func (v Variant) assemble(ctx context.Context, r *run) (*decad.Body, error) {
	tooth, err := v.tooth(ctx, r)
	if err != nil {
		return nil, fmt.Errorf("tooth: %w", err)
	}
	disc, err := buildRootDisc(ctx, r)
	if err != nil {
		return nil, err
	}
	copies, err := decad.PatternCopies(tooth, decad.CircularPattern{
		Center: r.frame.Origin(),
		Axis:   r.frame.N(),
		Count:  r.teeth,
	}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("tooth pattern: %w", err)
	}
	// One union of the disc, tooth zero and its copies; chaining pairwise
	// unions would hand the evaluator a growing mesh operand.
	body, err := decad.Union(append([]*decad.Body{disc, tooth}, copies...)...).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("join: %w", err)
	}
	if !body.IsSolid() {
		return nil, errors.New("join: result is not a solid")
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
			return nil, fmt.Errorf("read cap_chamfer: %w", err)
		}
		body, err = chamferCaps(ctx, body, setback)
		if err != nil {
			return nil, err
		}
	}
	if !body.IsSolid() {
		return nil, errors.New("final gear: result is not a solid")
	}
	return body, nil
}

// buildRootDisc extrudes the root-radius disc on the lower cap plane. Its
// radius is bound to the root_radius parameter.
func buildRootDisc(ctx context.Context, r *run) (*decad.Body, error) {
	s, err := r.world.CreateSketch(r.lower)
	if err != nil {
		return nil, fmt.Errorf("root disc sketch: %w", err)
	}
	circle := s.CreateCircle(s.Origin(), r.d.root)
	radius := sketch.NewRadius(circle, r.d.root)
	s.AddConstraint(radius)
	if err := s.Bind(radius, r.world.Params(), "root_radius"); err != nil {
		return nil, fmt.Errorf("root disc radius binding: %w", err)
	}
	if err := solveAndVerify(ctx, s, "root disc"); err != nil {
		return nil, err
	}
	profile, err := singleProfile(s, "root disc")
	if err != nil {
		return nil, err
	}
	disc, err := decad.Extrude(r.doc, s, profile, r.extent).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("root disc extrusion: %w", err)
	}
	return disc, nil
}

// BuildProfile draws the whole unfilleted gear outline on plane and returns
// the solved, fully constrained sketch with its one profile, for lofts and
// other consumers. It serves both the ordinary and the embedded-flank branch.
// ctx, world and plane must not be nil; p is validated as for Build.
func BuildProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params) (*sketch.Sketch, *sketch.Profile, error) {
	if err := profileGuards(ctx, world, plane); err != nil {
		return nil, nil, err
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

// BuildTwistedProfile is BuildProfile with every tooth turned by an extra
// finite twist in radians about the sketch origin, in sketch coordinates.
// twist = 0 gives the BuildProfile outline.
//
// It also returns the 2N root contacts as [x, y] sketch coordinates: the
// right root then the left root of each tooth, in ascending tooth order. In
// the embedded branch they are the exact points where the flanks are trimmed
// by the root circle. A loft from an untwisted outline to a twisted one pairs
// each contact with the same contact turned by twist.
func BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params, twist float64) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	if err := profileGuards(ctx, world, plane); err != nil {
		return nil, nil, nil, err
	}
	if math.IsNaN(twist) || math.IsInf(twist, 0) {
		return nil, nil, nil, fmt.Errorf("gear profile: twist %v must be finite", twist)
	}
	if err := validate(p); err != nil {
		return nil, nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	s, profile, roots, err := buildGearProfileTwisted(ctx, world, plane, p, derive(p), twist)
	if err != nil {
		return nil, nil, nil, err
	}
	return s, profile, toPairs(roots), nil
}

// profileGuards rejects nil profile API arguments.
func profileGuards(ctx context.Context, world *sketch.World, plane *sketch.Plane) error {
	if ctx == nil {
		return errors.New("gear profile: nil context")
	}
	if world == nil {
		return errors.New("gear profile: nil sketch world")
	}
	if plane == nil {
		return errors.New("gear profile: nil sketch plane")
	}
	return nil
}

// buildGearProfile builds the untwisted whole-gear outline and returns its
// root contacts, right then left per tooth.
func buildGearProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, []point, error) {
	return buildGearProfileTwisted(ctx, world, plane, p, d, 0)
}

// buildGearProfileTwisted builds the whole-gear outline with tooth k at
// toothAngle(p, k) + twist, dispatching on the embedded-flank branch.
func buildGearProfileTwisted(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	if d.base < d.root {
		return buildEmbeddedOutline(ctx, world, plane, p, d, twist)
	}
	return buildOrdinaryOutline(ctx, world, plane, p, d, twist)
}

// buildOrdinaryOutline draws the ordinary outline: per tooth a right radial
// line, right spline, tip arc, left spline and left radial line, joined to
// the next tooth by a root arc. The outline has 6N curves.
func buildOrdinaryOutline(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("gear outline sketch: %w", err)
	}
	center := s.Origin()
	last := p.Samples - 1
	roots := make([]point, 0, 2*p.Teeth)
	var firstRightRoot, previousLeftRoot *sketch.Point
	for k := range p.Teeth {
		t := createOrdinaryToothPoints(s, p, d, toothAngle(p, k)+twist)
		roots = append(roots, t.rightRootXY, t.leftRootXY)
		if k == 0 {
			firstRightRoot = t.rightRoot
		} else {
			s.CreateArc(center, previousLeftRoot, t.rightRoot)
		}
		s.CreateLine(t.rightRoot, t.right[0])
		if _, err := s.CreateFitSpline(t.right...); err != nil {
			return nil, nil, nil, fmt.Errorf("gear outline tooth %d right flank spline: %w", k, err)
		}
		s.CreateArc(center, t.right[last], t.left[last])
		// The left spline keeps its base-to-tip parameterization; the
		// counter-clockwise profile walks it in reverse.
		if _, err := s.CreateFitSpline(t.left...); err != nil {
			return nil, nil, nil, fmt.Errorf("gear outline tooth %d left flank spline: %w", k, err)
		}
		s.CreateLine(t.left[0], t.leftRoot)
		previousLeftRoot = t.leftRoot
	}
	s.CreateArc(center, previousLeftRoot, firstRightRoot)

	if err := solveAndVerify(ctx, s, "gear outline"); err != nil {
		return nil, nil, nil, err
	}
	profile, err := singleProfile(s, "gear outline")
	if err != nil {
		return nil, nil, nil, err
	}
	if got, want := len(profile.Outer), 6*p.Teeth; got != want {
		return nil, nil, nil, fmt.Errorf("gear outline topology: got %d outer curves, want %d", got, want)
	}
	return s, profile, roots, nil
}

// flankSlot identifies one tooth flank in the embedded outline.
type flankSlot struct {
	tooth int
	right bool
}

// buildEmbeddedOutline draws the embedded-flank outline: every original
// base-to-tip flank and tip arc plus one full root circle, then unions all
// regions into one hole-free outline of 4N curves. The returned root contacts
// are the certified points where the root circle trims each flank.
func buildEmbeddedOutline(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("embedded outline sketch: %w", err)
	}
	center := s.Origin()
	last := p.Samples - 1
	flanks := make(map[*sketch.FitSpline]flankSlot, 2*p.Teeth)
	for k := range p.Teeth {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, toothAngle(p, k)+twist)
		rightPts := make([]*sketch.Point, p.Samples)
		leftPts := make([]*sketch.Point, p.Samples)
		for i, pt := range right {
			rightPts[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
		}
		for i, pt := range left {
			if i == last {
				leftPts[i] = sketchcheck.DimensionArcEnd(s, pt.x, pt.y)
				continue
			}
			leftPts[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
		}
		rightFlank, err := s.CreateFitSpline(rightPts...)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("embedded outline tooth %d right flank spline: %w", k, err)
		}
		s.CreateArc(center, rightPts[last], leftPts[last])
		leftFlank, err := s.CreateFitSpline(leftPts...)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("embedded outline tooth %d left flank spline: %w", k, err)
		}
		flanks[rightFlank] = flankSlot{tooth: k, right: true}
		flanks[leftFlank] = flankSlot{tooth: k, right: false}
	}
	rootCircle := s.CreateCircle(center, d.root)
	s.AddConstraint(sketch.NewRadius(rootCircle, d.root))

	if err := solveAndVerify(ctx, s, "embedded outline"); err != nil {
		return nil, nil, nil, err
	}
	regions := s.Profiles()
	if len(regions) == 0 {
		return nil, nil, nil, errors.New("embedded outline profile: no region")
	}
	indices := make([]int, len(regions))
	for i, region := range regions {
		if !region.Valid {
			return nil, nil, nil, fmt.Errorf("embedded outline profile: region %d is not valid", i)
		}
		indices[i] = i
	}
	profile, err := s.UnionProfiles(indices...)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("embedded outline union: %w", err)
	}
	if !profile.Valid {
		return nil, nil, nil, errors.New("embedded outline union: profile is not valid")
	}
	if len(profile.Holes) != 0 {
		return nil, nil, nil, fmt.Errorf("embedded outline union: got %d holes, want 0", len(profile.Holes))
	}
	if got, want := len(profile.Outer), 4*p.Teeth; got != want {
		return nil, nil, nil, fmt.Errorf("embedded outline topology: got %d outer curves, want %d", got, want)
	}

	// Contacts come from the native trim parameter of each flank fragment,
	// placed by tooth and side rather than in boundary walk order. Every flank
	// runs base to tip, so the fragment above the root circle starts at the
	// trim: TStart is the root contact for both sides.
	roots := make([]point, 2*p.Teeth)
	filled := make([]bool, 2*p.Teeth)
	for _, edge := range profile.Outer {
		flank, ok := edge.Entity.(*sketch.FitSpline)
		if !ok {
			continue
		}
		slot, ok := flanks[flank]
		if !ok {
			return nil, nil, nil, errors.New("embedded outline root trim: boundary spline is not a known flank")
		}
		side := "left"
		index := 2*slot.tooth + 1
		if slot.right {
			side = "right"
			index = 2 * slot.tooth
		}
		if !edge.Partial || !edge.TExact {
			return nil, nil, nil, fmt.Errorf("embedded outline root trim: tooth %d %s flank trim is not certified (partial %t, exact %t)", slot.tooth, side, edge.Partial, edge.TExact)
		}
		if filled[index] {
			return nil, nil, nil, fmt.Errorf("embedded outline root trim: tooth %d %s flank appears twice", slot.tooth, side)
		}
		x, y := flank.Eval(edge.TStart)
		if r := math.Hypot(x, y); math.Abs(r-d.root) > 1e-8 {
			return nil, nil, nil, fmt.Errorf("embedded outline root trim: tooth %d %s contact radius %v differs from root_radius %v", slot.tooth, side, r, d.root)
		}
		roots[index] = point{x, y}
		filled[index] = true
	}
	for i, ok := range filled {
		if !ok {
			side := "left"
			if i%2 == 0 {
				side = "right"
			}
			return nil, nil, nil, fmt.Errorf("embedded outline root trim: tooth %d %s contact missing", i/2, side)
		}
	}
	return s, profile, roots, nil
}

// closingRadius returns Rc, the radius of the arc that closes the embedded
// tooth section inside the root disc. With h(r) the left flank's half angle,
// Rc is the base radius when h(base) < π/N. Otherwise it bisects for Rq with
// h(Rq) = π/N and returns the midpoint of Rq and the root radius, so the arc
// stays clear of the neighbouring teeth.
func closingRadius(p Params, d dimensions) (float64, error) {
	teeth := float64(p.Teeth)
	limit := math.Pi / teeth
	h := func(r float64) float64 {
		return flankHalfAngle(d.pitch, d.base, teeth, d.backlash, r)
	}
	if h(d.base) < limit {
		return d.base, nil
	}
	if hr := h(d.root); hr >= limit {
		return 0, fmt.Errorf("root circle: neighbouring flanks still meet at root_radius %v (half angle %v, limit %v)", d.root, hr, limit)
	}
	lo, hi := d.base, d.root
	for range 200 {
		mid := (lo + hi) / 2
		if h(mid) > limit {
			lo = mid
			continue
		}
		hi = mid
	}
	// hi is the end where neighbouring flanks stay apart.
	return (hi + d.root) / 2, nil
}

// buildEmbeddedTooth builds the four-curve embedded tooth section at angle 0:
// the right flank from the closing radius to the tip, the tip arc, the left
// flank back down, and the closing arc. The flanks cross the root circle; the
// union with the root disc trims them there.
func buildEmbeddedTooth(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, error) {
	rc, err := closingRadius(p, d)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth closing radius: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, rc, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth sketch: %w", err)
	}
	center := s.Origin()
	last := p.Samples - 1
	rightPts := make([]*sketch.Point, p.Samples)
	leftPts := make([]*sketch.Point, p.Samples)
	for i, pt := range right {
		rightPts[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
	}
	for i, pt := range left {
		if i == 0 || i == last {
			leftPts[i] = sketchcheck.DimensionArcEnd(s, pt.x, pt.y)
			continue
		}
		leftPts[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
	}
	if _, err := s.CreateFitSpline(rightPts...); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth right flank spline: %w", err)
	}
	s.CreateArc(center, rightPts[last], leftPts[last])
	if _, err := s.CreateFitSpline(leftPts...); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth left flank spline: %w", err)
	}
	s.CreateArc(center, rightPts[0], leftPts[0])

	if err := solveAndVerify(ctx, s, "embedded tooth"); err != nil {
		return nil, nil, err
	}
	profile, err := singleProfile(s, "embedded tooth")
	if err != nil {
		return nil, nil, err
	}
	if got := len(profile.Outer); got != 4 {
		return nil, nil, fmt.Errorf("embedded tooth topology: got %d outer curves, want 4", got)
	}
	return s, profile, nil
}

// filletRoots fillets the ordinary root edges matched to roots with a radius
// in millimeters. See filletRootsValue.
func filletRoots(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point, radius float64) (*decad.Body, error) {
	return filletRootsValue(ctx, body, frame, roots, units.Millimeters(radius))
}

// filletRootsValue fillets the axial root edges of an ordinary gear. roots are
// the saved root contacts in sketch coordinates of frame. An axial edge is a
// root edge when either endpoint lies within 1e-6 mm of a root on the lower
// cap; Decad does not fix which cap an edge starts on. Flank joints are also
// axial, so only matched edges are selected.
func filletRootsValue(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point, radius units.Value) (*decad.Body, error) {
	if len(roots) == 0 {
		return nil, errors.New("root edges: no saved root contacts")
	}
	axis := frame.N()
	edges, err := decad.Edges(decad.ParallelTo(axis)).SelectEdges(body)
	if err != nil {
		return nil, fmt.Errorf("root edges: %w", err)
	}
	world := make([]r3.Vec, len(roots))
	for i, root := range roots {
		world[i] = toWorld(frame, root)
	}
	matches := func(v r3.Vec) bool {
		for _, w := range world {
			if v.Sub(w).Len() <= 1e-6 {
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
		return nil, fmt.Errorf("root edges: matched %d edges, want %d", len(corners), len(roots))
	}
	selection := decad.Edges(decad.ParallelTo(axis), decad.EndpointAt(corners[0]))
	for _, corner := range corners[1:] {
		selection = selection.Or(decad.ParallelTo(axis), decad.EndpointAt(corner))
	}
	filleted, err := decad.Fillet(body, selection.Exactly(len(corners)), radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("root fillet: %w", err)
	}
	return filleted, nil
}

// filletEmbedded fillets the 2·teeth concave axial edges where the embedded
// flanks meet the root disc.
func filletEmbedded(ctx context.Context, body *decad.Body, frame r3.Frame, teeth int, radius units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.ParallelTo(frame.N()), decad.Concave()).Exactly(2 * teeth)
	filleted, err := decad.Fillet(body, selection, radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("embedded root fillet: %w", err)
	}
	return filleted, nil
}

// CutThroughBore cuts a centered through-bore of p.BoreDiameter millimeters
// from body, which must span z=0 through p.Thickness in p's placement frame.
// It writes the spur Parameter table for p into doc first, so a document that
// has not defined it works. ctx, doc and body must not be nil and the bore
// diameter must be positive; p is not otherwise validated.
func CutThroughBore(ctx context.Context, doc *decad.Document, body *decad.Body, p Params) (*decad.Body, error) {
	if ctx == nil {
		return nil, errors.New("through-bore: nil context")
	}
	if doc == nil {
		return nil, errors.New("through-bore: nil document")
	}
	if body == nil {
		return nil, errors.New("through-bore: nil body")
	}
	if !(p.BoreDiameter > 0) || math.IsInf(p.BoreDiameter, 0) {
		return nil, fmt.Errorf("through-bore: bore_diameter %v must be positive and finite", p.BoreDiameter)
	}
	if err := defineParameters(doc.Params(), p); err != nil {
		return nil, fmt.Errorf("through-bore parameters: %w", err)
	}
	cut, err := cutBore(ctx, doc, body, p)
	if err != nil {
		return nil, fmt.Errorf("through-bore: %w", err)
	}
	return cut, nil
}

// cutBore cuts the bore using the document's existing parameter table, so a
// variant's expressions stay intact.
func cutBore(ctx context.Context, doc *decad.Document, gear *decad.Body, p Params) (*decad.Body, error) {
	margin, err := doc.Param("tool_margin")
	if err != nil {
		return nil, fmt.Errorf("read tool_margin: %w", err)
	}
	world := sketch.NewWorld()
	s, profile, err := buildBoreProfile(ctx, world, p, margin.Base())
	if err != nil {
		return nil, err
	}
	length, err := doc.Param("bore_tool_length")
	if err != nil {
		return nil, fmt.Errorf("read bore_tool_length: %w", err)
	}
	tool, err := decad.Extrude(doc, s, profile, decad.Distance{D: length, Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("bore tool extrusion: %w", err)
	}
	cut, err := decad.Cut(gear, tool).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("bore cut: %w", err)
	}
	return cut, nil
}

// buildBoreProfile draws the bore tool circle on a plane margin millimeters
// below the lower cap, so the extruded tool overshoots both caps by margin.
// Its diameter is bound to the bore_diameter parameter.
func buildBoreProfile(ctx context.Context, world *sketch.World, p Params, margin float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := defineParameters(world.Params(), p); err != nil {
		return nil, nil, fmt.Errorf("bore parameters: %w", err)
	}
	frame, err := placement(p)
	if err != nil {
		return nil, nil, fmt.Errorf("bore placement: %w", err)
	}
	// The tool plane always comes from the shifted frame, also without a
	// placement: world.XY() would start the tool at the lower cap.
	toolFrame, err := shifted(frame, -margin)
	if err != nil {
		return nil, nil, fmt.Errorf("bore tool frame: %w", err)
	}
	plane, err := world.CreatePlaneFromFrame(toolFrame)
	if err != nil {
		return nil, nil, fmt.Errorf("bore plane: %w", err)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("bore sketch: %w", err)
	}
	circle := s.CreateCircle(s.Origin(), p.BoreDiameter/2)
	diameter := sketch.NewDiameter(circle, p.BoreDiameter)
	s.AddConstraint(diameter)
	if err := s.Bind(diameter, world.Params(), "bore_diameter"); err != nil {
		return nil, nil, fmt.Errorf("bore diameter binding: %w", err)
	}
	if err := solveAndVerify(ctx, s, "bore"); err != nil {
		return nil, nil, err
	}
	profile, err := singleProfile(s, "bore")
	if err != nil {
		return nil, nil, err
	}
	return s, profile, nil
}

// ChamferOuterCaps chamfers the outer loops of both caps of gear with an
// equal-distance setback in millimeters. Bore loops are not selected, so bore
// rims stay sharp. ctx and gear must not be nil and distance must be positive
// and finite.
func ChamferOuterCaps(ctx context.Context, gear *decad.Body, distance float64) (*decad.Body, error) {
	if ctx == nil {
		return nil, errors.New("cap chamfer: nil context")
	}
	if gear == nil {
		return nil, errors.New("cap chamfer: nil body")
	}
	if math.IsNaN(distance) || math.IsInf(distance, 0) {
		return nil, fmt.Errorf("cap chamfer: cap_chamfer %v must be finite", distance)
	}
	if distance <= 0 {
		return nil, fmt.Errorf("cap chamfer: cap_chamfer %v must be positive", distance)
	}
	return chamferCaps(ctx, gear, units.Millimeters(distance))
}

// chamferCaps chamfers the outer loops of both cap faces by setback. Its
// callers check the arguments.
func chamferCaps(ctx context.Context, gear *decad.Body, setback units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.OuterLoopOf(decad.CapStart(gear))).Or(decad.OuterLoopOf(decad.CapEnd(gear)))
	chamfered, err := decad.Chamfer(gear, selection, setback).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("cap chamfer: %w", err)
	}
	return chamfered, nil
}
