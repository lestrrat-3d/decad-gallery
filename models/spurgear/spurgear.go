// Package spurgear builds cylindrical gears with straight involute teeth.
//
// Lengths are in millimeters and angles are in radians. A gear stands on its
// reference plane: the lower cap lies on the plane, the gear axis passes
// through the reference point along the plane's normal, and tooth zero is
// centered on the plane's U axis. Without a placement the axis is world +Z and
// the lower cap is at z=0.
//
// Build makes a complete gear. The profile, tooth-section, flank and finishing
// functions serve other gear models that reuse the same teeth.
package spurgear

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/sketch/param"
	"github.com/lestrrat-3d/units"
)

const (
	// rootMatchTolerance is how far, in millimeters, an edge end may lie from
	// a computed root contact. The join can move a corner by rounding.
	rootMatchTolerance = 1e-6
	// rootTrimTolerance is how far, in millimeters, a trimmed flank may end
	// from the root circle.
	rootTrimTolerance = 1e-8
	// closingRadiusSteps is the fixed number of bisection steps of the
	// embedded tooth's closing radius.
	closingRadiusSteps = 200
)

// Params describes a spur gear. Lengths are in millimeters and angles are in
// radians. Zero fields are not replaced by defaults; start from DefaultParams.
type Params struct {
	// Module is the tooth module in millimeters: the pitch diameter divided by
	// the tooth count. It must be positive.
	Module float64
	// Teeth is the tooth count. It must be at least 3.
	Teeth int
	// PressureAngle is the pressure angle in radians, between 0 and pi/2.
	PressureAngle float64
	// Thickness is the axial thickness in millimeters. It must be positive.
	Thickness float64
	// Samples is the number of fit points per flank, both ends included. It
	// must be at least 3.
	Samples int
	// BoreDiameter is the diameter in millimeters of the centered through
	// bore. Zero omits the bore.
	BoreDiameter float64
	// CapChamfer is the equal-distance setback in millimeters of the chamfer
	// round the outer edge of both caps. Bore rims stay sharp. Zero omits the
	// chamfer.
	CapChamfer float64
	// Backlash is the amount in millimeters by which each tooth is thinned,
	// measured along the pitch circle. Zero keeps the full half-pitch tooth. A
	// positive value thins the tooth and a negative value thickens it. Its size
	// must not exceed half the module.
	Backlash float64
	// Placement is the reference point and plane of the gear. The gear axis
	// runs along the frame's normal through its origin, the lower cap lies on
	// the frame's plane, and tooth zero is centered on its U axis. Nil selects
	// the world XY frame at the origin.
	Placement *r3.Frame
}

// DefaultParams returns the default gear: module 1 mm, 17 teeth, a pressure
// angle of 20 degrees (given in radians), 10 mm thick, 15 samples per flank and
// 0.05 mm of backlash. It has no bore, no cap chamfer and no placement.
func DefaultParams() Params {
	return Params{
		Module:        1,
		Teeth:         17,
		PressureAngle: 20 * math.Pi / 180,
		Thickness:     10,
		Samples:       15,
		Backlash:      0.05,
	}
}

// RejectPlacement returns an error that names model when p has a Placement.
// Gear models that reuse Params but always build at the world origin call it, so
// that a placement is never silently ignored.
func (p Params) RejectPlacement(model string) error {
	if p.Placement != nil {
		return fmt.Errorf("%s does not support Placement", model)
	}
	return nil
}

// validate checks the inputs and the limits on the derived dimensions.
func validate(p Params) error {
	// A NaN passes every range comparison below, so finiteness comes first.
	for _, input := range []struct {
		name  string
		value float64
	}{
		{"module", p.Module},
		{"thickness", p.Thickness},
		{"pressure_angle", p.PressureAngle},
		{"bore_diameter", p.BoreDiameter},
		{"cap_chamfer", p.CapChamfer},
	} {
		if !isFinite(input.value) {
			return fmt.Errorf("%s %v must be finite", input.name, input.value)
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
		return fmt.Errorf("pressure_angle %v must be greater than 0 and less than pi/2 radians", p.PressureAngle)
	}
	if p.BoreDiameter < 0 {
		return fmt.Errorf("bore_diameter %v must not be negative", p.BoreDiameter)
	}
	if p.CapChamfer < 0 {
		return fmt.Errorf("cap_chamfer %v must not be negative", p.CapChamfer)
	}
	if !isFinite(p.Backlash) {
		return fmt.Errorf("backlash %v must be finite", p.Backlash)
	}
	if math.Abs(p.Backlash) > p.Module/2 {
		return fmt.Errorf("backlash %v must lie within %v of zero, half the module", p.Backlash, p.Module/2)
	}
	if p.Placement != nil && !p.Placement.IsValid() {
		return fmt.Errorf("placement with origin %v is not a valid frame", p.Placement.Origin())
	}

	d := derive(p)
	if d.root <= 0 {
		return fmt.Errorf("root radius %v must be positive", d.root)
	}
	if d.base <= 0 {
		return fmt.Errorf("base radius %v must be positive", d.base)
	}
	if d.tip <= d.base {
		return fmt.Errorf("tip radius %v must exceed base radius %v", d.tip, d.base)
	}
	if p.BoreDiameter >= 2*d.root {
		return fmt.Errorf("bore_diameter %v must be less than root diameter %v", p.BoreDiameter, 2*d.root)
	}
	if radius := filletRadius(p, d); !isFinite(radius) {
		return fmt.Errorf("root fillet radius %v must be finite", radius)
	}
	return nil
}

// placement returns the gear's reference frame, the world frame by default.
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

// toWorld returns the world position of xy on the plane of f.
func toWorld(f r3.Frame, xy point) r3.Vec {
	return f.Origin().Add(f.U().Scale(xy.x)).Add(f.V().Scale(xy.y))
}

// DefineParameters writes the gear's inputs and derived dimensions into t as
// named parameters, with lengths in millimeters and angles in radians. A model
// that builds its gears without Build calls it to record them. It does not
// validate p.
func DefineParameters(t *param.Table, p Params) error {
	return defineParameters(t, p)
}

// defineParameters writes the parameter table. Names and expressions stay
// string literals, one call each, so that a generator can read them here.
func defineParameters(t *param.Table, p Params) error {
	if err := t.SetValue("module", units.Millimeters(p.Module)); err != nil {
		return fmt.Errorf("define module: %w", err)
	}
	if err := t.SetNumber("teeth", float64(p.Teeth)); err != nil {
		return fmt.Errorf("define teeth: %w", err)
	}
	if err := t.SetValue("pressure_angle", units.Radians(p.PressureAngle)); err != nil {
		return fmt.Errorf("define pressure_angle: %w", err)
	}
	if err := t.SetValue("thickness", units.Millimeters(p.Thickness)); err != nil {
		return fmt.Errorf("define thickness: %w", err)
	}
	if err := t.SetNumber("samples", float64(p.Samples)); err != nil {
		return fmt.Errorf("define samples: %w", err)
	}
	if err := t.SetValue("bore_diameter", units.Millimeters(p.BoreDiameter)); err != nil {
		return fmt.Errorf("define bore_diameter: %w", err)
	}
	if err := t.SetValue("cap_chamfer", units.Millimeters(p.CapChamfer)); err != nil {
		return fmt.Errorf("define cap_chamfer: %w", err)
	}
	if err := t.SetValue("backlash", units.Millimeters(p.Backlash)); err != nil {
		return fmt.Errorf("define backlash: %w", err)
	}
	if err := t.SetExpr("tool_margin", "1", units.Millimeter); err != nil {
		return fmt.Errorf("define tool_margin: %w", err)
	}
	if err := t.SetExpr("pitch_radius", "module * teeth / 2", units.Millimeter); err != nil {
		return fmt.Errorf("define pitch_radius: %w", err)
	}
	if err := t.SetExpr("base_radius", "pitch_radius * cos(pressure_angle)", units.Millimeter); err != nil {
		return fmt.Errorf("define base_radius: %w", err)
	}
	if err := t.SetExpr("root_radius", "(module * teeth - 2.5 * module) / 2", units.Millimeter); err != nil {
		return fmt.Errorf("define root_radius: %w", err)
	}
	if err := t.SetExpr("tip_radius", "(module * teeth + 2 * module) / 2", units.Millimeter); err != nil {
		return fmt.Errorf("define tip_radius: %w", err)
	}
	if err := t.SetExpr("involute_angle", "tan(pressure_angle) - deg(pressure_angle) * pi / 180", units.One); err != nil {
		return fmt.Errorf("define involute_angle: %w", err)
	}
	if err := t.SetExpr("fillet_radius", "0.9 * root_radius * (pi / teeth - 2 * involute_angle) / 2", units.Millimeter); err != nil {
		return fmt.Errorf("define fillet_radius: %w", err)
	}
	if err := t.SetExpr("bore_tool_length", "thickness + 2 * tool_margin", units.Millimeter); err != nil {
		return fmt.Errorf("define bore_tool_length: %w", err)
	}
	return nil
}

// Build makes the gear described by p in doc and returns it as one solid body.
//
// The gear is a root disc joined to N copies of one tooth, with filleted roots
// when the derived fillet radius is positive, then the optional bore and cap
// chamfer. doc may already contain other bodies. Build also defines the gear's
// parameters in the document's parameter table.
func Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	return Variant{}.Build(ctx, doc, p)
}

// Build makes the gear described by p in doc with the hooks of v, and returns
// it as one solid body. The zero Variant builds the plain spur gear. When
// v.LocalBuild is set, the gear is built at the world origin and then moved to
// p.Placement. Lengths are in millimeters and angles are in radians.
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

// assemble makes the gear from a prepared run: one tooth, the root disc, the
// pattern and join, then the root fillets, bore and cap chamfer.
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
		return nil, fmt.Errorf("pattern %d teeth: %w", r.teeth, err)
	}
	// One union takes every operand. A chain of unions would send each result
	// through the next join.
	body, err := decad.Union(append([]*decad.Body{disc, tooth}, copies...)...).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("join root disc and %d teeth: %w", r.teeth, err)
	}
	if !body.IsSolid() {
		return nil, errors.New("join root disc and teeth: result is not solid")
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
			return nil, fmt.Errorf("through bore: %w", err)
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
		return nil, errors.New("finished gear is not solid")
	}
	return body, nil
}

// buildRootDisc extrudes the root circle through the gear's thickness.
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
		return nil, fmt.Errorf("sketch: %w", err)
	}
	profile, err := singleProfile(s, 1)
	if err != nil {
		return nil, fmt.Errorf("profile: %w", err)
	}
	disc, err := decad.Extrude(r.doc, s, profile, r.extent).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("extrude: %w", err)
	}
	return disc, nil
}

// BuildProfile draws the outline of the whole gear on plane, without root
// fillets, bore or chamfer. Lengths are in millimeters. Tooth zero is centered
// on the sketch X axis.
//
// It returns the solved and verified sketch with the outline's profile. The
// plane alone positions the outline; p.Placement is validated but not applied.
func BuildProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params) (*sketch.Sketch, *sketch.Profile, error) {
	if err := checkProfileArguments(ctx, world, plane); err != nil {
		return nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	if err := validate(p); err != nil {
		return nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	s, profile, _, err := buildGearProfile(ctx, world, plane, p, derive(p))
	if err != nil {
		return nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	return s, profile, nil
}

// BuildTwistedProfile draws the outline of BuildProfile with every tooth turned
// by twist, in radians, counterclockwise about the sketch origin. The teeth turn
// in sketch coordinates; the plane does not turn.
//
// It returns the solved and verified sketch, the outline's profile and the 2N
// root contacts, where the flanks meet the root circle. The contacts are [x, y]
// sketch coordinates in millimeters: the right root and then the left root of
// each tooth, in ascending tooth order.
func BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, twist float64) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	return Variant{}.BuildTwistedProfile(ctx, world, plane, p, twist)
}

// BuildTwistedProfile draws the outline of the package function
// BuildTwistedProfile with the dimensions that v.Define leaves in the parameter
// table. It uses no other hook of v. The twist is in radians, counterclockwise.
//
// The root contacts are [x, y] sketch coordinates in millimeters: the right root
// and then the left root of each tooth, in ascending tooth order.
func (v Variant) BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, twist float64) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	if err := checkProfileArguments(ctx, world, plane); err != nil {
		return nil, nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	if err := validate(p); err != nil {
		return nil, nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	if !isFinite(twist) {
		return nil, nil, nil, fmt.Errorf("gear profile: twist %v must be finite", twist)
	}
	d, err := v.derive(p)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	s, profile, roots, err := buildGearProfileTwisted(ctx, world, plane, p, d, twist)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	return s, profile, coordinatePairs(roots), nil
}

// derive reads the dimensions of p after v.Define has changed the parameter
// table of a scratch document.
func (v Variant) derive(p Params) (dimensions, error) {
	doc := decad.New()
	if err := defineParameters(doc.Params(), p); err != nil {
		return dimensions{}, err
	}
	if v.Define != nil {
		if err := v.Define(doc.Params()); err != nil {
			return dimensions{}, fmt.Errorf("define variant parameters: %w", err)
		}
	}
	return readDimensions(doc)
}

// buildGearProfile draws the whole outline and returns its root contacts: the
// right root and then the left root of each tooth, in ascending tooth order.
func buildGearProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, []point, error) {
	return buildGearProfileTwisted(ctx, world, plane, p, d, 0)
}

// buildGearProfileTwisted is buildGearProfile with every tooth turned by twist
// radians about the sketch origin.
func buildGearProfileTwisted(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	if d.base < d.root {
		return buildEmbeddedProfile(ctx, world, plane, p, d, twist)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("create outline sketch: %w", err)
	}
	center := s.Origin()
	roots := make([]point, 0, 2*p.Teeth)
	var firstRightRoot, lastLeftRoot *sketch.Point
	for k := range p.Teeth {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash,
			p.Samples, toothAngle(p, k)+twist)
		tooth := newOrdinaryTooth(s, left, right, d)
		roots = append(roots, tooth.rightContact, tooth.leftContact)
		if k == 0 {
			firstRightRoot = tooth.rightRoot
		} else {
			s.CreateArc(center, lastLeftRoot, tooth.rightRoot)
		}
		if err := tooth.draw(s); err != nil {
			return nil, nil, nil, fmt.Errorf("tooth %d: %w", k, err)
		}
		lastLeftRoot = tooth.leftRoot
	}
	s.CreateArc(center, lastLeftRoot, firstRightRoot)
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, nil, fmt.Errorf("outline sketch: %w", err)
	}
	profile, err := singleProfile(s, 6*p.Teeth)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("outline: %w", err)
	}
	return s, profile, roots, nil
}

// buildEmbeddedProfile draws the whole outline of a gear whose base circle lies
// inside its root circle. The flanks cross the root circle, and the union of the
// sketch regions trims them there.
func buildEmbeddedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("create embedded outline sketch: %w", err)
	}
	// slots maps each flank spline to the index of its root contact: 2k for the
	// right flank of tooth k and 2k+1 for the left one.
	slots := make(map[*sketch.FitSpline]int, 2*p.Teeth)
	for k := range p.Teeth {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash,
			p.Samples, toothAngle(p, k)+twist)
		rightPoints := dimensionRightFlank(s, right)
		leftPoints := dimensionLeftFlank(s, left, false)
		rightFlank, err := s.CreateFitSpline(rightPoints...)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("tooth %d: create right flank spline: %w", k, err)
		}
		slots[rightFlank] = 2 * k
		s.CreateArc(s.Origin(), rightPoints[len(rightPoints)-1], leftPoints[len(leftPoints)-1])
		leftFlank, err := s.CreateFitSpline(leftPoints...)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("tooth %d: create left flank spline: %w", k, err)
		}
		slots[leftFlank] = 2*k + 1
	}
	circle := s.CreateCircle(s.Origin(), d.root)
	s.AddConstraint(sketch.NewRadius(circle, d.root))
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, nil, fmt.Errorf("embedded outline sketch: %w", err)
	}

	regions := s.Profiles()
	if len(regions) == 0 {
		return nil, nil, nil, errors.New("embedded outline: got 0 regions, expected at least 1")
	}
	indices := make([]int, len(regions))
	for i, region := range regions {
		if !region.Valid {
			return nil, nil, nil, fmt.Errorf("embedded outline: region %d of %d is not valid", i, len(regions))
		}
		indices[i] = i
	}
	profile, err := s.UnionProfiles(indices...)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("embedded outline: join %d regions: %w", len(regions), err)
	}
	if !profile.Valid {
		return nil, nil, nil, errors.New("embedded outline: joined profile is not valid")
	}
	if len(profile.Holes) != 0 {
		return nil, nil, nil, fmt.Errorf("embedded outline: got %d holes, expected 0", len(profile.Holes))
	}
	if expected := 4*p.Teeth + seamSplits(profile.Outer); len(profile.Outer) != expected {
		return nil, nil, nil, fmt.Errorf("embedded outline: got %d outer curves, expected %d",
			len(profile.Outer), expected)
	}
	contacts, err := trimmedContacts(profile.Outer, slots, d.root)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("embedded outline: %w", err)
	}
	return s, profile, contacts, nil
}

// seamSplits counts the places where two neighbouring boundary edges lie on the
// same circle. The union splits a root arc there when the arc passes over the
// circle's seam.
func seamSplits(outer []sketch.BoundaryEdge) int {
	splits := 0
	for i := range outer {
		previous, ok := outer[(i+len(outer)-1)%len(outer)].Entity.(*sketch.Circle)
		if !ok {
			continue
		}
		if current, ok := outer[i].Entity.(*sketch.Circle); ok && current == previous {
			splits++
		}
	}
	return splits
}

// trimmedContacts returns the point where each flank meets the root circle, in
// slot order. Each spline's identity names its tooth and side, so the order does
// not depend on where the boundary walk starts.
func trimmedContacts(outer []sketch.BoundaryEdge, slots map[*sketch.FitSpline]int, root float64) ([]point, error) {
	contacts := make([]point, len(slots))
	filled := make([]bool, len(slots))
	found := 0
	for i := range outer {
		edge := &outer[i]
		flank, ok := edge.Entity.(*sketch.FitSpline)
		if !ok {
			continue
		}
		slot, ok := slots[flank]
		if !ok {
			return nil, fmt.Errorf("boundary edge %d lies on an unknown spline", i)
		}
		tooth, side := slot/2, slotSide(slot)
		if filled[slot] {
			return nil, fmt.Errorf("tooth %d: %s flank appears more than once in the boundary", tooth, side)
		}
		if !edge.Partial {
			return nil, fmt.Errorf("tooth %d: %s flank is not trimmed at the root circle", tooth, side)
		}
		if !edge.TExact {
			return nil, fmt.Errorf("tooth %d: %s flank trim is not certified", tooth, side)
		}
		// Both splines run from base to tip, so the trim that starts the edge
		// is the root contact on either side.
		x, y := flank.Eval(edge.TStart)
		// The negated comparison also rejects a NaN coordinate.
		if miss := math.Abs(math.Hypot(x, y) - root); !(miss <= rootTrimTolerance) {
			return nil, fmt.Errorf("tooth %d: %s root contact is %v from the root circle, limit %v",
				tooth, side, miss, rootTrimTolerance)
		}
		contacts[slot] = point{x, y}
		filled[slot] = true
		found++
	}
	if found != len(slots) {
		for slot, ok := range filled {
			if !ok {
				return nil, fmt.Errorf("tooth %d: %s root contact is missing: got %d contacts, expected %d",
					slot/2, slotSide(slot), found, len(slots))
			}
		}
	}
	return contacts, nil
}

// slotSide names the flank of a root contact index.
func slotSide(slot int) string {
	if slot%2 == 0 {
		return "right"
	}
	return "left"
}

// closingRadius returns the radius of the arc that closes an embedded tooth
// inside the root disc, clear of the neighbouring teeth.
func closingRadius(p Params, d dimensions) (float64, error) {
	teeth := float64(p.Teeth)
	beta := flankRotation(d.pitch, d.base, teeth, d.backlash)
	// halfAngle is the angle from the tooth axis to the left flank. It falls as
	// the radius grows.
	halfAngle := func(radius float64) float64 {
		mirrored := mirroredInvolute(d.base, radius)
		flank := rotate(mirrored.x, mirrored.y, beta)
		return math.Atan2(flank.y, flank.x)
	}
	limit := math.Pi / teeth
	if halfAngle(d.base) < limit {
		return d.base, nil
	}
	if angle := halfAngle(d.root); angle >= limit {
		return 0, fmt.Errorf("neighbouring teeth meet at the root circle of radius %v: tooth half angle %v must be below %v",
			d.root, angle, limit)
	}
	lo, hi := d.base, d.root
	for range closingRadiusSteps {
		mid := (lo + hi) / 2
		if halfAngle(mid) > limit {
			lo = mid
		} else {
			hi = mid
		}
	}
	// Neighbouring flanks stay apart at hi, so stay on that side of the root.
	return (hi + d.root) / 2, nil
}

// buildEmbeddedTooth draws tooth zero of a gear whose base circle lies inside
// its root circle. The section starts inside the root disc, and the later join
// cuts its flanks at the root circle.
func buildEmbeddedTooth(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, error) {
	start, err := closingRadius(p, d)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth closing radius: %w", err)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create embedded tooth sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, start, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
	rightPoints := dimensionRightFlank(s, right)
	leftPoints := dimensionLeftFlank(s, left, true)
	if _, err := s.CreateFitSpline(rightPoints...); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth 0: create right flank spline: %w", err)
	}
	s.CreateArc(s.Origin(), rightPoints[len(rightPoints)-1], leftPoints[len(leftPoints)-1])
	if _, err := s.CreateFitSpline(leftPoints...); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth 0: create left flank spline: %w", err)
	}
	s.CreateArc(s.Origin(), rightPoints[0], leftPoints[0])
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth sketch: %w", err)
	}
	profile, err := singleProfile(s, 4)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth profile: %w", err)
	}
	return s, profile, nil
}

// filletRoots rounds the ordinary root edges with a radius in millimeters.
func filletRoots(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point,
	radius float64) (*decad.Body, error) {
	return filletRootsValue(ctx, body, frame, roots, units.Millimeters(radius))
}

// filletRootsValue rounds the axial edges that stand on the given root contacts.
// Flank joints are axial edges too, so the direction alone does not select the
// roots.
func filletRootsValue(ctx context.Context, body *decad.Body, frame r3.Frame,
	roots []point, radius units.Value) (*decad.Body, error) {
	if len(roots) == 0 {
		return nil, errors.New("match root edges: got 0 root contacts, expected at least 1")
	}
	axis := frame.N()
	edges, err := decad.Edges(decad.ParallelTo(axis)).SelectEdges(body)
	if err != nil {
		return nil, fmt.Errorf("select axial edges: %w", err)
	}
	contacts := make([]r3.Vec, len(roots))
	for i, root := range roots {
		contacts[i] = toWorld(frame, root)
	}
	isRoot := func(position r3.Vec) bool {
		for _, contact := range contacts {
			if position.Sub(contact).Len() <= rootMatchTolerance {
				return true
			}
		}
		return false
	}
	// The endpoint selector compares exactly, so keep the edge's own position
	// and not the computed contact. An edge may start on either cap.
	corners := make([]r3.Vec, 0, len(roots))
	for _, edge := range edges {
		if start := edge.Start().Position().Value; isRoot(start) {
			corners = append(corners, start)
		} else if end := edge.End().Position().Value; isRoot(end) {
			corners = append(corners, end)
		}
	}
	if len(corners) != len(roots) {
		return nil, fmt.Errorf("match root edges: got %d edges, expected %d", len(corners), len(roots))
	}
	selection := decad.Edges(decad.ParallelTo(axis), decad.EndpointAt(corners[0]))
	for _, corner := range corners[1:] {
		selection = selection.Or(decad.ParallelTo(axis), decad.EndpointAt(corner))
	}
	filleted, err := decad.Fillet(body, selection.Exactly(len(corners)), radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("fillet %d root edges: %w", len(corners), err)
	}
	return filleted, nil
}

// filletEmbedded rounds the edges where the flanks of an embedded gear leave the
// root disc. They are the only concave axial edges of the joined body.
func filletEmbedded(ctx context.Context, body *decad.Body, frame r3.Frame,
	teeth int, radius units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.ParallelTo(frame.N()), decad.Concave()).Exactly(2 * teeth)
	filleted, err := decad.Fillet(body, selection, radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("fillet %d embedded root edges: %w", 2*teeth, err)
	}
	return filleted, nil
}

// CutThroughBore cuts a centered bore of p.BoreDiameter millimeters through body
// and returns the result.
//
// The body must span from the lower cap plane of p to p.Thickness millimeters
// above it. The diameter must be positive: unlike in Build, zero is an error.
// The function defines the spur gear parameters of p in the document's parameter
// table, and does not otherwise validate p.
func CutThroughBore(ctx context.Context, doc *decad.Document, body *decad.Body,
	p Params) (*decad.Body, error) {
	if ctx == nil {
		return nil, errors.New("through bore: context must not be nil")
	}
	if doc == nil {
		return nil, errors.New("through bore: document must not be nil")
	}
	if body == nil {
		return nil, errors.New("through bore: body must not be nil")
	}
	// The negated comparison also rejects NaN.
	if !(p.BoreDiameter > 0) {
		return nil, fmt.Errorf("through bore: bore_diameter %v must be positive", p.BoreDiameter)
	}
	if err := defineParameters(doc.Params(), p); err != nil {
		return nil, fmt.Errorf("through bore: %w", err)
	}
	cut, err := cutBore(ctx, doc, body, p)
	if err != nil {
		return nil, fmt.Errorf("through bore: %w", err)
	}
	return cut, nil
}

// cutBore cuts the bore with the parameters already in the document's table. It
// does not define them again, which would discard a variant's expressions.
func cutBore(ctx context.Context, doc *decad.Document, gear *decad.Body, p Params) (*decad.Body, error) {
	margin, err := doc.Param("tool_margin")
	if err != nil {
		return nil, fmt.Errorf("read tool_margin: %w", err)
	}
	s, profile, err := buildBoreProfile(ctx, sketch.NewWorld(), p, margin.Base())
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

// buildBoreProfile draws the bore circle margin millimeters below the lower cap.
// The tool then passes both caps, so no tool face lies on a gear face.
func buildBoreProfile(ctx context.Context, world *sketch.World, p Params,
	margin float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := defineParameters(world.Params(), p); err != nil {
		return nil, nil, fmt.Errorf("bore parameters: %w", err)
	}
	frame, err := placement(p)
	if err != nil {
		return nil, nil, fmt.Errorf("bore placement: %w", err)
	}
	below, err := shifted(frame, -margin)
	if err != nil {
		return nil, nil, fmt.Errorf("shift bore frame: %w", err)
	}
	plane, err := world.CreatePlaneFromFrame(below)
	if err != nil {
		return nil, nil, fmt.Errorf("create bore plane: %w", err)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create bore sketch: %w", err)
	}
	circle := s.CreateCircle(s.Origin(), p.BoreDiameter/2)
	diameter := sketch.NewDiameter(circle, p.BoreDiameter)
	s.AddConstraint(diameter)
	if err := s.Bind(diameter, world.Params(), "bore_diameter"); err != nil {
		return nil, nil, fmt.Errorf("bind bore_diameter: %w", err)
	}
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("bore sketch: %w", err)
	}
	profile, err := singleProfile(s, 1)
	if err != nil {
		return nil, nil, fmt.Errorf("bore profile: %w", err)
	}
	return s, profile, nil
}

// ChamferOuterCaps chamfers the outer edge of both caps of gear and returns the
// result. The distance is the equal setback in millimeters on the cap and on the
// wall. It must be positive: unlike in Build, zero is an error. Bore rims stay
// sharp. The gear's own cap references must identify its two caps.
func ChamferOuterCaps(ctx context.Context, gear *decad.Body, distance float64) (*decad.Body, error) {
	if ctx == nil {
		return nil, errors.New("chamfer outer caps: context must not be nil")
	}
	if gear == nil {
		return nil, errors.New("chamfer outer caps: body must not be nil")
	}
	if !isFinite(distance) || distance <= 0 {
		return nil, fmt.Errorf("chamfer outer caps: distance %v must be positive and finite", distance)
	}
	return chamferCaps(ctx, gear, units.Millimeters(distance))
}

// chamferCaps chamfers the outer loop of both caps. The outer-loop selector
// leaves bore rims out. The callers check the arguments.
func chamferCaps(ctx context.Context, gear *decad.Body, setback units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.OuterLoopOf(decad.CapStart(gear))).Or(
		decad.OuterLoopOf(decad.CapEnd(gear)))
	chamfered, err := decad.Chamfer(gear, selection, setback).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("chamfer outer caps: %w", err)
	}
	return chamfered, nil
}
