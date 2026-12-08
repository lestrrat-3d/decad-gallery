// Package spurgear builds a cylindrical spur gear with straight involute
// teeth as a Decad solid.
//
// The gear is one root disc joined with one extruded tooth repeated around
// the gear axis, with optional native root fillets, a centered through-bore
// and chamfered outer caps. Lengths are in millimeters and angles in radians.
// The gear's inputs and derived dimensions are recorded as named entries of
// the document's parameter table, and every feature reads its values from
// that table.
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

// Params describes one spur gear. Zero values are taken literally, not as
// requests for defaults; start from DefaultParams for the defaults.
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
	// Samples is the number of fit points per flank spline, including both
	// the base and the tip. It must be at least 3.
	Samples int
	// BoreDiameter is the diameter in millimeters of a centered through-bore.
	// Zero omits the bore; a negative value is rejected.
	BoreDiameter float64
	// CapChamfer is the equal-distance setback in millimeters of the chamfer
	// on both outer cap loops. Zero omits the chamfer; a negative value is
	// rejected. The bore rims stay sharp.
	CapChamfer float64
	// Backlash is the circumferential tooth thinning j in millimeters at the
	// pitch circle. Positive values thin every tooth by j of arc, zero keeps
	// the full half-pitch tooth, and negative values thicken it. Its
	// magnitude must not exceed half the module.
	Backlash float64
	// Placement anchors the gear: its origin is the reference point on the
	// gear axis, its U and V axes span the lower cap plane, and the gear
	// extends Thickness along its normal U × V. Tooth zero is centered on U.
	// Nil selects the world frame at the origin with U = +X and V = +Y, so the
	// axis is world +Z and the caps lie at z = 0 and z = Thickness.
	Placement *r3.Frame
}

// DefaultParams returns a 17-tooth, module 1 gear with a 20° pressure angle,
// 10 mm thickness, 15 samples per flank, 0.05 mm backlash, no bore, no
// chamfer and the default world placement.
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
	}
}

// RejectPlacement returns an error naming model when p carries a Placement.
// Gear models that reuse Params without placement support call it so a
// placement is never silently ignored.
func (p Params) RejectPlacement(model string) error {
	if p.Placement != nil {
		return fmt.Errorf("%s does not support Placement", model)
	}
	return nil
}

// placement returns the gear's anchoring frame: *p.Placement, or the world XY
// frame at the origin when it is nil.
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

// toWorld maps a plane-local point of f's plane into world coordinates.
func toWorld(f r3.Frame, xy point) r3.Vec {
	return f.Origin().Add(f.U().Scale(xy.x)).Add(f.V().Scale(xy.y))
}

// validate applies the input checks shared by Build and the profile APIs.
func validate(p Params) error {
	// Finiteness comes first: a NaN passes every range comparison below.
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
	if p.PressureAngle <= 0 || p.PressureAngle >= math.Pi/2 {
		return fmt.Errorf("pressure_angle %v must lie strictly between 0 and %v", p.PressureAngle, math.Pi/2)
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
		return fmt.Errorf("backlash %v must not exceed half the module %v in magnitude", p.Backlash, p.Module/2)
	}
	if p.Placement != nil && !p.Placement.IsValid() {
		return errors.New("placement is not a valid frame")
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

// DefineParameters writes the gear's parameter table for p into t: its inputs
// and every derived dimension, by name and expression. It lets a model that
// builds gears without Build still record them. It does not validate p.
func DefineParameters(t *param.Table, p Params) error {
	return defineParameters(t, p)
}

// defineParameters writes the parameter table, one literal call per entry.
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
	if err := t.SetExpr("involute_angle", "tan(pressure_angle) - deg(pressure_angle) * pi / 180",
		units.One); err != nil {
		return fmt.Errorf("parameter involute_angle: %w", err)
	}
	if err := t.SetExpr("fillet_radius", "0.9 * root_radius * (pi / teeth - 2 * involute_angle) / 2",
		units.Millimeter); err != nil {
		return fmt.Errorf("parameter fillet_radius: %w", err)
	}
	if err := t.SetExpr("bore_tool_length", "thickness + 2 * tool_margin", units.Millimeter); err != nil {
		return fmt.Errorf("parameter bore_tool_length: %w", err)
	}
	return nil
}

// Build constructs the gear described by p in doc and returns it as one
// solid. It records the gear's parameter table in doc and accepts a document
// that already holds other bodies. ctx and doc must not be nil.
func Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	return Variant{}.Build(ctx, doc, p)
}

// Build constructs the gear described by p in doc through the variant's
// hooks and returns it as one solid. ctx and doc must not be nil. With
// LocalBuild set, the gear is built at the world origin and then moved to its
// placement; otherwise it is built in place.
func (v Variant) Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	if ctx == nil {
		return nil, errors.New("spurgear: nil context")
	}
	if doc == nil {
		return nil, errors.New("spurgear: nil document")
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

// assemble builds tooth zero and the root disc, patterns the tooth around the
// gear axis, joins everything in one union, then applies the root fillet,
// bore and cap chamfer in that order.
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
		return nil, fmt.Errorf("pattern teeth: %w", err)
	}
	// One union with the disc first and tooth zero before its copies.
	body, err := decad.Union(append([]*decad.Body{disc, tooth}, copies...)...).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("join teeth: %w", err)
	}
	if !body.IsSolid() {
		return nil, errors.New("join teeth: joined gear is not a solid")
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
		return nil, errors.New("finished gear is not a solid")
	}
	return body, nil
}

// buildRootDisc extrudes the root circle on the lower cap plane through the
// gear thickness. Its radius is bound to root_radius.
func buildRootDisc(ctx context.Context, r *run) (*decad.Body, error) {
	s, err := r.world.CreateSketch(r.lower)
	if err != nil {
		return nil, fmt.Errorf("root disc sketch: %w", err)
	}
	circle := s.CreateCircle(s.Origin(), r.d.root)
	radius := sketch.NewRadius(circle, r.d.root)
	s.AddConstraint(radius)
	if err := s.Bind(radius, r.world.Params(), "root_radius"); err != nil {
		return nil, fmt.Errorf("root disc bind root_radius: %w", err)
	}
	if err := solveVerified(ctx, s, "root disc"); err != nil {
		return nil, err
	}
	profile, err := singleProfile(s, "root disc", 1)
	if err != nil {
		return nil, err
	}
	disc, err := decad.Extrude(r.doc, s, profile, r.extent).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("extrude root disc: %w", err)
	}
	return disc, nil
}

// solveVerified solves s and requires a fully constrained sketch with no
// redundant or conflicting constraints and a passing verification report.
func solveVerified(ctx context.Context, s *sketch.Sketch, stage string) error {
	if _, err := s.Solve(ctx); err != nil {
		return fmt.Errorf("solve %s: %w", stage, err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return fmt.Errorf("verify %s: %w", stage, err)
	}
	return nil
}

// singleProfile requires exactly one valid profile with curves outer edges.
func singleProfile(s *sketch.Sketch, stage string, curves int) (*sketch.Profile, error) {
	profiles := s.Profiles()
	if len(profiles) != 1 {
		return nil, fmt.Errorf("%s profiles: got %d, expected 1", stage, len(profiles))
	}
	profile := profiles[0]
	if !profile.Valid {
		return nil, fmt.Errorf("%s profile is not valid", stage)
	}
	if len(profile.Outer) != curves {
		return nil, fmt.Errorf("%s profile curves: got %d, expected %d", stage, len(profile.Outer), curves)
	}
	return profile, nil
}

// BuildProfile draws the whole unfilleted gear outline of p on plane and
// returns the solved, verified sketch and its single hole-free profile, for
// lofts and other consumers. It serves both the ordinary and the embedded
// tooth form. ctx, world and plane must not be nil; p is validated, and its
// Placement is not applied because the caller supplies the plane.
func BuildProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params,
) (*sketch.Sketch, *sketch.Profile, error) {
	if err := profileGuards(ctx, world, plane, p); err != nil {
		return nil, nil, err
	}
	s, profile, _, err := buildGearProfile(ctx, world, plane, p, derive(p))
	if err != nil {
		return nil, nil, err
	}
	return s, profile, nil
}

// BuildTwistedProfile draws the whole gear outline like BuildProfile with
// every tooth turned counter-clockwise by twist radians about the sketch
// origin, in sketch coordinates. It also returns the 2N root contacts as
// plane-local [x, y] pairs in millimeters: the right root then the left root
// of each tooth, in ascending tooth order. In the embedded form they are the
// exact points where the flanks are trimmed at the root circle. twist must be
// finite; twist = 0 is the BuildProfile outline.
func BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, twist float64,
) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	if err := profileGuards(ctx, world, plane, p); err != nil {
		return nil, nil, nil, err
	}
	if math.IsNaN(twist) || math.IsInf(twist, 0) {
		return nil, nil, nil, fmt.Errorf("twist %v must be finite", twist)
	}
	s, profile, roots, err := buildGearProfileTwisted(ctx, world, plane, p, derive(p), twist)
	if err != nil {
		return nil, nil, nil, err
	}
	return s, profile, pairs(roots), nil
}

// profileGuards checks the arguments shared by the profile APIs.
func profileGuards(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params) error {
	if ctx == nil {
		return errors.New("spurgear: nil context")
	}
	if world == nil {
		return errors.New("spurgear: nil sketch world")
	}
	if plane == nil {
		return errors.New("spurgear: nil sketch plane")
	}
	return validate(p)
}

// buildGearProfile draws the untwisted whole-gear outline and returns its
// root contacts, right then left per tooth.
func buildGearProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions,
) (*sketch.Sketch, *sketch.Profile, []point, error) {
	return buildGearProfileTwisted(ctx, world, plane, p, d, 0)
}

// buildGearProfileTwisted draws the whole-gear outline with every tooth turned
// by twist, dispatching to the embedded outline when the base circle lies
// inside the root circle.
func buildGearProfileTwisted(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, twist float64,
) (*sketch.Sketch, *sketch.Profile, []point, error) {
	if d.base < d.root {
		return buildEmbeddedProfile(ctx, world, plane, p, d, twist)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("gear outline sketch: %w", err)
	}
	center := s.Origin()
	roots := make([]point, 0, 2*p.Teeth)
	var firstRight, prevLeft *sketch.Point
	for k := range p.Teeth {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples,
			toothAngle(p, k)+twist)
		rightPts := flankPoints(s, right, false)
		leftPts := flankPoints(s, left, true)
		leftRootXY := rootContact(left[0], d)
		rightRootXY := rootContact(right[0], d)
		leftRoot := sketchcheck.DimensionArcEnd(s, leftRootXY.x, leftRootXY.y)
		rightRoot := sketchcheck.DimensionPoint(s, rightRootXY.x, rightRootXY.y)
		roots = append(roots, rightRootXY, leftRootXY)
		last := len(rightPts) - 1

		if k == 0 {
			firstRight = rightRoot
		} else {
			s.CreateArc(center, prevLeft, rightRoot)
		}
		s.CreateLine(rightRoot, rightPts[0])
		if _, err := s.CreateFitSpline(rightPts...); err != nil {
			return nil, nil, nil, fmt.Errorf("tooth %d right flank spline: %w", k, err)
		}
		s.CreateArc(center, rightPts[last], leftPts[last])
		// The left spline keeps its base-to-tip order; the profile walks it in reverse.
		if _, err := s.CreateFitSpline(leftPts...); err != nil {
			return nil, nil, nil, fmt.Errorf("tooth %d left flank spline: %w", k, err)
		}
		s.CreateLine(leftPts[0], leftRoot)
		prevLeft = leftRoot
	}
	s.CreateArc(center, prevLeft, firstRight)

	if err := solveVerified(ctx, s, "gear outline"); err != nil {
		return nil, nil, nil, err
	}
	profile, err := singleProfile(s, "gear outline", 6*p.Teeth)
	if err != nil {
		return nil, nil, nil, err
	}
	return s, profile, roots, nil
}

// buildEmbeddedProfile draws every original base-to-tip flank and tip arc
// with one full root circle, unions all regions into one outline, and reads
// the root contacts from the certified spline trims at the root circle.
func buildEmbeddedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, twist float64,
) (*sketch.Sketch, *sketch.Profile, []point, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("embedded outline sketch: %w", err)
	}
	center := s.Origin()
	type flankID struct {
		tooth int
		left  bool
	}
	flanks := make(map[*sketch.FitSpline]flankID, 2*p.Teeth)
	for k := range p.Teeth {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples,
			toothAngle(p, k)+twist)
		rightPts := flankPoints(s, right, false)
		leftPts := flankPoints(s, left, true)
		last := len(rightPts) - 1
		rightSpline, err := s.CreateFitSpline(rightPts...)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("tooth %d right flank spline: %w", k, err)
		}
		s.CreateArc(center, rightPts[last], leftPts[last])
		leftSpline, err := s.CreateFitSpline(leftPts...)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("tooth %d left flank spline: %w", k, err)
		}
		flanks[rightSpline] = flankID{tooth: k}
		flanks[leftSpline] = flankID{tooth: k, left: true}
	}
	circle := s.CreateCircle(center, d.root)
	s.AddConstraint(sketch.NewRadius(circle, d.root))

	if err := solveVerified(ctx, s, "embedded outline"); err != nil {
		return nil, nil, nil, err
	}
	regions := s.Profiles()
	if len(regions) == 0 {
		return nil, nil, nil, errors.New("embedded outline has no region")
	}
	indices := make([]int, len(regions))
	for i, region := range regions {
		if !region.Valid {
			return nil, nil, nil, fmt.Errorf("embedded outline region %d is not valid", i)
		}
		indices[i] = i
	}
	profile, err := s.UnionProfiles(indices...)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("embedded outline union: %w", err)
	}
	if !profile.Valid {
		return nil, nil, nil, errors.New("embedded outline union is not valid")
	}
	if len(profile.Holes) != 0 {
		return nil, nil, nil, fmt.Errorf("embedded outline union has %d holes, expected 0", len(profile.Holes))
	}
	if len(profile.Outer) != 4*p.Teeth {
		return nil, nil, nil, fmt.Errorf("embedded outline curves: got %d, expected %d",
			len(profile.Outer), 4*p.Teeth)
	}

	// The root contact of each flank is where its certified trim starts: the
	// spline runs base to tip, so TStart is the root-circle crossing. Slots
	// follow tooth and side, not the boundary walk order.
	contacts := make([]point, 2*p.Teeth)
	filled := make([]bool, 2*p.Teeth)
	for _, edge := range profile.Outer {
		spline, ok := edge.Entity.(*sketch.FitSpline)
		if !ok {
			continue
		}
		id, known := flanks[spline]
		if !known {
			return nil, nil, nil, errors.New("embedded outline has an unknown flank spline edge")
		}
		if !edge.Partial || !edge.TExact {
			return nil, nil, nil, fmt.Errorf("tooth %d flank trim at the root circle is not certified", id.tooth)
		}
		slot := 2 * id.tooth
		if id.left {
			slot++
		}
		if filled[slot] {
			return nil, nil, nil, fmt.Errorf("tooth %d flank appears twice in the embedded outline", id.tooth)
		}
		x, y := spline.Eval(edge.TStart)
		if math.Abs(math.Hypot(x, y)-d.root) > 1e-8 {
			return nil, nil, nil, fmt.Errorf("tooth %d root contact radius %v is not root radius %v",
				id.tooth, math.Hypot(x, y), d.root)
		}
		contacts[slot] = point{x, y}
		filled[slot] = true
	}
	for i, ok := range filled {
		if !ok {
			return nil, nil, nil, fmt.Errorf("tooth %d has no trimmed root contact", i/2)
		}
	}
	return s, profile, contacts, nil
}

// halfAngle returns h(r), the angle between the unrotated tooth's axis and its
// left flank at radius r, using the same β as sampleFlanks.
func halfAngle(d dimensions, teeth int, r float64) float64 {
	beta := flankRotation(d.pitch, d.base, float64(teeth), d.backlash)
	q := leftFlankPoint(d.base, r, beta)
	return math.Atan2(q.y, q.x)
}

// closingRadius returns the radius Rc of the arc that closes an embedded
// tooth section: the base radius when neighbouring teeth are already apart
// there, or else halfway between the root radius and the radius where the
// flanks of neighbouring teeth meet, so the arc lies inside the root disc and
// clear of those teeth.
func closingRadius(d dimensions, teeth int) (float64, error) {
	limit := math.Pi / float64(teeth)
	if halfAngle(d, teeth, d.base) < limit {
		return d.base, nil
	}
	if halfAngle(d, teeth, d.root) >= limit {
		return 0, fmt.Errorf("neighbouring flanks still meet at the root circle radius %v", d.root)
	}
	lo, hi := d.base, d.root
	for range 200 {
		mid := (lo + hi) / 2
		if halfAngle(d, teeth, mid) > limit {
			lo = mid
		} else {
			hi = mid
		}
	}
	// hi is the end where neighbouring flanks stay apart.
	return (hi + d.root) / 2, nil
}

// buildEmbeddedTooth draws tooth zero of an embedded gear: the flanks from
// the closing radius to the tip, the tip arc, and a closing arc inside the
// root disc. The union with the root disc later cuts the flanks at the root
// circle.
func buildEmbeddedTooth(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions,
) (*sketch.Sketch, *sketch.Profile, error) {
	rc, err := closingRadius(d, p.Teeth)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth closing radius: %w", err)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth sketch: %w", err)
	}
	center := s.Origin()
	left, right := sampleFlanks(d.pitch, d.base, rc, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
	rightPts := make([]*sketch.Point, len(right))
	for i, q := range right {
		rightPts[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	leftPts := make([]*sketch.Point, len(left))
	last := len(left) - 1
	for i, q := range left {
		// The closing arc and the tip arc fix the radius of the left flank's
		// first and last points.
		if i == 0 || i == last {
			leftPts[i] = sketchcheck.DimensionArcEnd(s, q.x, q.y)
			continue
		}
		leftPts[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	if _, err := s.CreateFitSpline(rightPts...); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth right flank spline: %w", err)
	}
	s.CreateArc(center, rightPts[last], leftPts[last])
	if _, err := s.CreateFitSpline(leftPts...); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth left flank spline: %w", err)
	}
	s.CreateArc(center, rightPts[0], leftPts[0])

	if err := solveVerified(ctx, s, "embedded tooth"); err != nil {
		return nil, nil, err
	}
	profile, err := singleProfile(s, "embedded tooth", 4)
	if err != nil {
		return nil, nil, err
	}
	return s, profile, nil
}

// filletRadius returns the derived root fillet radius in millimeters.
func filletRadius(p Params, d dimensions) float64 {
	return d.fillet
}

// filletRoots fillets the ordinary gear's axial root edges with a radius in
// millimeters.
func filletRoots(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point,
	radius float64,
) (*decad.Body, error) {
	return filletRootsValue(ctx, body, frame, roots, units.Millimeters(radius))
}

// filletRootsValue fillets exactly the axial edges that rise from the saved
// root contacts. Selecting every axial edge would also take the flank joints,
// so each root edge is identified by its lower-cap corner.
func filletRootsValue(ctx context.Context, body *decad.Body, frame r3.Frame,
	roots []point, radius units.Value,
) (*decad.Body, error) {
	if len(roots) == 0 {
		return nil, errors.New("root fillet has no saved root contacts")
	}
	axis := frame.N()
	edges, err := decad.Edges(decad.ParallelTo(axis)).SelectEdges(body)
	if err != nil {
		return nil, fmt.Errorf("select axial edges: %w", err)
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
	// An axial edge may start on either cap, so test both ends; at most one
	// lies on the lower cap.
	corners := make([]r3.Vec, 0, len(roots))
	for _, edge := range edges {
		if start := edge.Start(); start != nil {
			if pos := start.Position().Value; matches(pos) {
				corners = append(corners, pos)
				continue
			}
		}
		if end := edge.End(); end != nil {
			if pos := end.Position().Value; matches(pos) {
				corners = append(corners, pos)
			}
		}
	}
	if len(corners) != len(roots) {
		return nil, fmt.Errorf("axial root edges: got %d, expected %d", len(corners), len(roots))
	}
	selection := decad.Edges(decad.ParallelTo(axis), decad.EndpointAt(corners[0]))
	for _, corner := range corners[1:] {
		selection = selection.Or(decad.ParallelTo(axis), decad.EndpointAt(corner))
	}
	filleted, err := decad.Fillet(body, selection.Exactly(len(corners)), radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("fillet root edges: %w", err)
	}
	return filleted, nil
}

// filletEmbedded fillets the 2·teeth concave axial edges where the embedded
// flanks meet the root disc.
func filletEmbedded(ctx context.Context, body *decad.Body, frame r3.Frame,
	teeth int, radius units.Value,
) (*decad.Body, error) {
	selection := decad.Edges(decad.ParallelTo(frame.N()), decad.Concave()).Exactly(2 * teeth)
	filleted, err := decad.Fillet(body, selection, radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("fillet embedded root edges: %w", err)
	}
	return filleted, nil
}

// CutThroughBore cuts a centered through-bore of diameter p.BoreDiameter from
// body and returns the result. body must span the placement's lower cap plane
// through p.Thickness along its normal; the tool reaches tool_margin past
// both caps. It records the gear's parameter table in doc first, so it works
// on a document that has not defined it. ctx, doc and body must not be nil
// and the bore diameter must be positive; p is not otherwise validated.
func CutThroughBore(ctx context.Context, doc *decad.Document, body *decad.Body,
	p Params,
) (*decad.Body, error) {
	if ctx == nil {
		return nil, errors.New("spurgear: nil context")
	}
	if doc == nil {
		return nil, errors.New("spurgear: nil document")
	}
	if body == nil {
		return nil, errors.New("spurgear: nil body")
	}
	if !(p.BoreDiameter > 0) {
		return nil, fmt.Errorf("bore_diameter %v must be positive", p.BoreDiameter)
	}
	if err := defineParameters(doc.Params(), p); err != nil {
		return nil, fmt.Errorf("bore parameters: %w", err)
	}
	return cutBore(ctx, doc, body, p)
}

// cutBore extrudes the bore tool from tool_margin below the lower cap through
// bore_tool_length and cuts it from gear, using the document's existing
// parameter table.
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
		return nil, fmt.Errorf("extrude bore tool: %w", err)
	}
	cut, err := decad.Cut(gear, tool).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("cut bore: %w", err)
	}
	return cut, nil
}

// buildBoreProfile draws the bore circle on a plane margin millimeters below
// the lower cap, so the tool spans the gear with clearance at both caps. Its
// diameter is bound to bore_diameter.
func buildBoreProfile(ctx context.Context, world *sketch.World, p Params,
	margin float64,
) (*sketch.Sketch, *sketch.Profile, error) {
	if err := defineParameters(world.Params(), p); err != nil {
		return nil, nil, fmt.Errorf("bore tool parameters: %w", err)
	}
	frame, err := placement(p)
	if err != nil {
		return nil, nil, fmt.Errorf("bore tool placement: %w", err)
	}
	lowered, err := shifted(frame, -margin)
	if err != nil {
		return nil, nil, fmt.Errorf("bore tool frame: %w", err)
	}
	plane, err := world.CreatePlaneFromFrame(lowered)
	if err != nil {
		return nil, nil, fmt.Errorf("bore tool plane: %w", err)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("bore tool sketch: %w", err)
	}
	circle := s.CreateCircle(s.Origin(), p.BoreDiameter/2)
	diameter := sketch.NewDiameter(circle, p.BoreDiameter)
	s.AddConstraint(diameter)
	if err := s.Bind(diameter, world.Params(), "bore_diameter"); err != nil {
		return nil, nil, fmt.Errorf("bore tool bind bore_diameter: %w", err)
	}
	if err := solveVerified(ctx, s, "bore tool"); err != nil {
		return nil, nil, err
	}
	profile, err := singleProfile(s, "bore tool", 1)
	if err != nil {
		return nil, nil, err
	}
	return s, profile, nil
}

// ChamferOuterCaps chamfers the outer loop of both caps of gear with an
// equal-distance setback in millimeters and returns the result. Inner loops
// such as bore rims stay sharp. ctx and gear must not be nil, gear's two cap
// references must identify its outer loops, and distance must be positive and
// finite.
func ChamferOuterCaps(ctx context.Context, gear *decad.Body,
	distance float64,
) (*decad.Body, error) {
	if ctx == nil {
		return nil, errors.New("spurgear: nil context")
	}
	if gear == nil {
		return nil, errors.New("spurgear: nil body")
	}
	if math.IsInf(distance, 0) || !(distance > 0) {
		return nil, fmt.Errorf("chamfer distance %v must be positive and finite", distance)
	}
	return chamferCaps(ctx, gear, units.Millimeters(distance))
}

// chamferCaps chamfers the outer loops of both caps. Its callers check the
// arguments.
func chamferCaps(ctx context.Context, gear *decad.Body, setback units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.OuterLoopOf(decad.CapStart(gear))).Or(
		decad.OuterLoopOf(decad.CapEnd(gear)))
	chamfered, err := decad.Chamfer(gear, selection, setback).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("chamfer caps: %w", err)
	}
	return chamfered, nil
}
