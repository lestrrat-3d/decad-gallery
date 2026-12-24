// Package spurgear builds parametric spur gears with straight involute teeth.
//
// Lengths are in millimeters and angles are in radians. A gear is one root
// disc joined to one tooth repeated about the gear axis, with optional root
// fillets, a centered through-bore and chamfered outer cap edges.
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

// rootMatchTolerance is the largest distance, in millimeters, between a saved
// root contact and the body vertex that carries it.
const rootMatchTolerance = 1e-6

// rootCircleTolerance is the largest radial error, in millimeters, of a
// trimmed root contact.
const rootCircleTolerance = 1e-8

// Params describes one spur gear. Zero fields are used as given; start from
// [DefaultParams] to get the defaults.
type Params struct {
	// Module is the tooth module in millimeters.
	Module float64
	// Teeth is the number of teeth, at least 3.
	Teeth int
	// PressureAngle is the pressure angle in radians, between 0 and pi/2.
	PressureAngle float64
	// Thickness is the axial thickness in millimeters.
	Thickness float64
	// Samples is the number of spline fit points per flank, at least 3.
	Samples int
	// BoreDiameter is the diameter of the centered through-bore in
	// millimeters. Zero omits the bore.
	BoreDiameter float64
	// CapChamfer is the equal-distance setback of the outer cap edges in
	// millimeters. Zero omits the chamfer.
	CapChamfer float64
	// Backlash is the circumferential thinning of each tooth at the pitch
	// circle in millimeters. Zero keeps the full half-pitch tooth, a positive
	// value thins the tooth, and a negative value thickens it.
	Backlash float64
	// Placement gives the reference point and plane, in millimeters. The gear
	// axis passes through the frame's origin along its normal, the lower cap
	// lies on the frame's plane, and tooth zero is centered on U. Nil selects
	// the world XY frame at the origin.
	Placement *r3.Frame
}

// DefaultParams returns a module 1 mm, 17-tooth gear, 10 mm thick, with a
// 20 degree (pi/9 radian) pressure angle, 0.05 mm of backlash, no bore, no
// chamfer and no placement.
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

// RejectPlacement returns an error naming model when p has a Placement. Gear
// models that reuse Params without placement support call it, so a placement
// is never silently ignored.
func (p Params) RejectPlacement(model string) error {
	if p.Placement != nil {
		return fmt.Errorf("%s does not support Placement", model)
	}
	return nil
}

// validate checks the inputs and derived limits shared by every gear API.
func validate(p Params) error {
	// Finiteness comes first: a NaN passes every range comparison below.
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
		if !finite(input.value) {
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
		return fmt.Errorf("pressure_angle %v must be between 0 and pi/2 radians", p.PressureAngle)
	}
	if p.BoreDiameter < 0 {
		return fmt.Errorf("bore_diameter %v must not be negative", p.BoreDiameter)
	}
	if p.CapChamfer < 0 {
		return fmt.Errorf("cap_chamfer %v must not be negative", p.CapChamfer)
	}
	if !finite(p.Backlash) {
		return fmt.Errorf("backlash %v must be finite", p.Backlash)
	}
	if math.Abs(p.Backlash) > p.Module/2 {
		return fmt.Errorf("backlash %v must be within half the module, %v", p.Backlash, p.Module/2)
	}
	if p.Placement != nil && !p.Placement.IsValid() {
		return fmt.Errorf("placement %v must be a valid frame", *p.Placement)
	}

	d := derive(p)
	if !(d.root > 0) {
		return fmt.Errorf("root radius %v must be positive", d.root)
	}
	if !(d.base > 0) {
		return fmt.Errorf("base radius %v must be positive", d.base)
	}
	if !(d.tip > d.base) {
		return fmt.Errorf("tip radius %v must exceed base radius %v", d.tip, d.base)
	}
	if p.BoreDiameter >= 2*d.root {
		return fmt.Errorf("bore_diameter %v must be less than the root diameter %v", p.BoreDiameter, 2*d.root)
	}
	if !finite(d.fillet) {
		return fmt.Errorf("fillet radius %v must be finite", d.fillet)
	}
	return nil
}

// DefineParameters writes the named inputs and derived dimensions of p into t.
// Lengths are in millimeters and the pressure angle is in radians. It lets a
// model that builds its gears without [Build] record them. It does not
// validate p.
func DefineParameters(t *param.Table, p Params) error {
	return defineParameters(t, p)
}

// defineParameters writes the parameter table. Names and expressions stay
// string literals, one call each, so generators can read them from the source.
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

// placement returns the frame of p, or the world XY frame when p has none.
func placement(p Params) (r3.Frame, error) {
	if p.Placement != nil {
		return *p.Placement, nil
	}
	return r3.NewFrame(r3.NewVec(0, 0, 0), r3.NewVec(1, 0, 0), r3.NewVec(0, 1, 0))
}

// shifted moves f by dist millimeters along its normal.
func shifted(f r3.Frame, dist float64) (r3.Frame, error) {
	return r3.NewFrame(f.Origin().Add(f.N().Scale(dist)), f.U(), f.V())
}

// toWorld maps a point of f's plane to world coordinates.
func toWorld(f r3.Frame, xy point) r3.Vec {
	return f.Origin().Add(f.U().Scale(xy.x)).Add(f.V().Scale(xy.y))
}

// Build builds the spur gear described by p in doc and returns its one solid
// body. The document may already contain other bodies. Lengths are in
// millimeters and angles are in radians.
func Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	return Variant{}.Build(ctx, doc, p)
}

// Build builds the gear described by p in doc with the variant's hooks and
// returns its one solid body. The zero Variant builds the plain spur gear.
// Lengths are in millimeters and angles are in radians.
func (v Variant) Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	if ctx == nil {
		return nil, errors.New("build gear: context must not be nil")
	}
	if doc == nil {
		return nil, errors.New("build gear: document must not be nil")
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

// assemble builds the gear from a prepared run.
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
		return nil, fmt.Errorf("pattern teeth: %w", err)
	}
	body, err := decad.Union(append([]*decad.Body{disc, tooth}, copies...)...).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("join teeth: %w", err)
	}
	if !body.IsSolid() {
		return nil, errors.New("join teeth: body is not solid")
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
			return nil, fmt.Errorf("through-bore: %w", err)
		}
	}
	if r.p.CapChamfer > 0 {
		setback, err := r.doc.Param("cap_chamfer")
		if err != nil {
			return nil, fmt.Errorf("read parameter cap_chamfer: %w", err)
		}
		body, err = chamferCaps(ctx, body, setback)
		if err != nil {
			return nil, err
		}
	}
	if !body.IsSolid() {
		return nil, errors.New("finished gear: body is not solid")
	}
	return body, nil
}

// buildRootDisc extrudes the root disc through the gear thickness.
func buildRootDisc(ctx context.Context, r *run) (*decad.Body, error) {
	s, profile, err := buildRootDiscProfile(ctx, r.world, r.lower, r.d)
	if err != nil {
		return nil, err
	}
	disc, err := decad.Extrude(r.doc, s, profile, r.extent).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("extrude: %w", err)
	}
	return disc, nil
}

// buildRootDiscProfile draws the root circle and binds its radius to the
// world's root_radius parameter, which must already be defined.
func buildRootDiscProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	d dimensions,
) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create sketch: %w", err)
	}
	radius := sketch.NewRadius(s.CreateCircle(s.Origin(), d.root), d.root)
	s.AddConstraint(radius)
	if err := s.Bind(radius, world.Params(), "root_radius"); err != nil {
		return nil, nil, fmt.Errorf("bind root_radius: %w", err)
	}
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, err
	}
	profile, err := singleProfile(s, 1)
	if err != nil {
		return nil, nil, err
	}
	return s, profile, nil
}

// BuildProfile draws the whole unfilleted gear outline on plane, centered on
// the sketch origin with tooth zero on the sketch's +X axis. It returns the
// solved, fully constrained sketch and its one closed profile, in millimeters.
// The caller's plane locates the outline; Placement, Thickness, BoreDiameter
// and CapChamfer are validated but do not change it.
func BuildProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params,
) (*sketch.Sketch, *sketch.Profile, error) {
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

// BuildTwistedProfile draws the outline of [BuildProfile] with every tooth
// turned counterclockwise about the sketch origin by twist radians. The turn is
// applied to the sketch coordinates, not to the plane.
//
// It also returns the 2*Teeth root contacts as {x, y} sketch coordinates in
// millimeters: the right root then the left root of each tooth, in ascending
// tooth order. Contacts at the same index of two outlines with different twists
// belong to the same tooth corner.
func BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, twist float64,
) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	return Variant{}.BuildTwistedProfile(ctx, world, plane, p, twist)
}

// BuildTwistedProfile draws the outline of the package function
// [BuildTwistedProfile] with the dimensions that result from the variant's
// Define hook. The twist is in radians, counterclockwise. The returned root
// contacts are {x, y} sketch coordinates in millimeters: the right root then
// the left root of each tooth, in ascending tooth order. It uses no other hook.
func (v Variant) BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, twist float64,
) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	if err := checkProfileArguments(ctx, world, plane); err != nil {
		return nil, nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	if err := validate(p); err != nil {
		return nil, nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	if !finite(twist) {
		return nil, nil, nil, fmt.Errorf("gear profile: twist %v must be finite", twist)
	}
	d, err := v.derive(p)
	if err != nil {
		return nil, nil, nil, err
	}
	s, profile, roots, err := buildGearProfileTwisted(ctx, world, plane, p, d, twist)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	return s, profile, pairs(roots), nil
}

// derive evaluates the dimensions of p after the variant's Define hook.
func (v Variant) derive(p Params) (dimensions, error) {
	doc := decad.New()
	if err := defineParameters(doc.Params(), p); err != nil {
		return dimensions{}, fmt.Errorf("gear profile: %w", err)
	}
	if v.Define != nil {
		if err := v.Define(doc.Params()); err != nil {
			return dimensions{}, fmt.Errorf("gear profile: define variant parameters: %w", err)
		}
	}
	d, err := readDimensions(doc)
	if err != nil {
		return dimensions{}, fmt.Errorf("gear profile: %w", err)
	}
	return d, nil
}

// buildGearProfile draws the untwisted whole-gear outline. The returned root
// contacts hold the right then the left root of each tooth.
func buildGearProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions,
) (*sketch.Sketch, *sketch.Profile, []point, error) {
	return buildGearProfileTwisted(ctx, world, plane, p, d, 0)
}

// buildGearProfileTwisted draws the whole-gear outline with every tooth turned
// by twist radians.
func buildGearProfileTwisted(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, twist float64,
) (*sketch.Sketch, *sketch.Profile, []point, error) {
	if d.base < d.root {
		return buildEmbeddedProfile(ctx, world, plane, p, d, twist)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("create outline sketch: %w", err)
	}
	roots := make([]point, 0, 2*p.Teeth)
	var firstRightRoot, previousLeftRoot *sketch.Point
	for k := range p.Teeth {
		tooth := newOrdinaryTooth(s, p, d, toothAngle(p, k)+twist)
		roots = append(roots, tooth.rightContact, tooth.leftContact)
		if k == 0 {
			firstRightRoot = tooth.rightRoot
		} else {
			s.CreateArc(s.Origin(), previousLeftRoot, tooth.rightRoot)
		}
		if err := tooth.draw(s); err != nil {
			return nil, nil, nil, fmt.Errorf("tooth %d: %w", k, err)
		}
		previousLeftRoot = tooth.leftRoot
	}
	s.CreateArc(s.Origin(), previousLeftRoot, firstRightRoot)
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, nil, fmt.Errorf("outline sketch: %w", err)
	}
	profile, err := singleProfile(s, 6*p.Teeth)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("outline sketch: %w", err)
	}
	return s, profile, roots, nil
}

// buildEmbeddedProfile draws the whole-gear outline of a gear whose flanks
// start inside the root circle.
func buildEmbeddedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, twist float64,
) (*sketch.Sketch, *sketch.Profile, []point, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("create embedded outline sketch: %w", err)
	}
	// slots maps each flank to its index in the ordered contact list.
	slots := make(map[*sketch.FitSpline]int, 2*p.Teeth)
	for k := range p.Teeth {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash,
			p.Samples, toothAngle(p, k)+twist)
		leftPoints, rightPoints := createFlankPoints(s, left, right, false)
		leftSpline, rightSpline, err := drawFlanks(s, leftPoints, rightPoints)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("tooth %d: %w", k, err)
		}
		slots[rightSpline] = 2 * k
		slots[leftSpline] = 2*k + 1
	}
	s.AddConstraint(sketch.NewRadius(s.CreateCircle(s.Origin(), d.root), d.root))
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, nil, fmt.Errorf("embedded outline sketch: %w", err)
	}

	regions := s.Profiles()
	if len(regions) == 0 {
		return nil, nil, nil, errors.New("embedded outline sketch: got 0 regions, expected at least 1")
	}
	indices := make([]int, len(regions))
	for i, region := range regions {
		if !region.Valid {
			return nil, nil, nil, fmt.Errorf("embedded outline sketch: region %d of %d is not valid", i, len(regions))
		}
		indices[i] = i
	}
	profile, err := s.UnionProfiles(indices...)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("join embedded outline regions: %w", err)
	}
	if !profile.Valid {
		return nil, nil, nil, errors.New("embedded outline: profile is not valid")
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

// seamSplits counts the places where the root circle's seam cuts one root arc
// into two consecutive boundary edges.
func seamSplits(outer []sketch.BoundaryEdge) int {
	count := 0
	for i, edge := range outer {
		circle, ok := edge.Entity.(*sketch.Circle)
		if !ok {
			continue
		}
		previous, ok := outer[(i+len(outer)-1)%len(outer)].Entity.(*sketch.Circle)
		if ok && previous == circle {
			count++
		}
	}
	return count
}

// trimmedContacts returns the points where the root circle trims the flanks,
// ordered by slot. A flank is identified by its spline, not by its position in
// the boundary, and its contact comes from the certified trim parameter.
func trimmedContacts(outer []sketch.BoundaryEdge, slots map[*sketch.FitSpline]int, root float64) ([]point, error) {
	contacts := make([]point, len(slots))
	filled := make([]bool, len(slots))
	for _, edge := range outer {
		flank, ok := edge.Entity.(*sketch.FitSpline)
		if !ok {
			continue
		}
		slot, ok := slots[flank]
		if !ok {
			return nil, errors.New("boundary has a spline that belongs to no tooth")
		}
		tooth, side := slot/2, sideName(slot)
		if !edge.Partial || !edge.TExact {
			return nil, fmt.Errorf("tooth %d: %s flank has no certified trim at the root circle", tooth, side)
		}
		if filled[slot] {
			return nil, fmt.Errorf("tooth %d: %s flank appears more than once in the boundary", tooth, side)
		}
		// Flanks run from base to tip, so the trim is at the lower parameter.
		x, y := flank.Eval(edge.TStart)
		if radius := math.Hypot(x, y); !(math.Abs(radius-root) <= rootCircleTolerance) {
			return nil, fmt.Errorf("tooth %d: %s root contact radius %v must equal root radius %v",
				tooth, side, radius, root)
		}
		contacts[slot] = point{x, y}
		filled[slot] = true
	}
	for slot, ok := range filled {
		if !ok {
			return nil, fmt.Errorf("tooth %d: %s flank has no root contact", slot/2, sideName(slot))
		}
	}
	return contacts, nil
}

// sideName names the flank side of a contact slot.
func sideName(slot int) string {
	if slot%2 == 0 {
		return "right"
	}
	return "left"
}

// buildEmbeddedTooth draws the four-curve section of one tooth whose flanks
// cross the root circle. An arc inside the root disc closes it.
func buildEmbeddedTooth(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions,
) (*sketch.Sketch, *sketch.Profile, error) {
	closing, err := closingRadius(p, d)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth closing radius: %w", err)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create embedded tooth sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, closing, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
	leftPoints, rightPoints := createFlankPoints(s, left, right, true)
	if _, _, err := drawFlanks(s, leftPoints, rightPoints); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth 0: %w", err)
	}
	s.CreateArc(s.Origin(), rightPoints[0], leftPoints[0])
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth sketch: %w", err)
	}
	profile, err := singleProfile(s, 4)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth sketch: %w", err)
	}
	return s, profile, nil
}

// closingRadius returns the radius of the arc that closes an embedded tooth.
// It lies inside the root disc, where neighbouring teeth stay apart.
func closingRadius(p Params, d dimensions) (float64, error) {
	limit := math.Pi / float64(p.Teeth)
	if flankHalfAngle(p, d, d.base) < limit {
		return d.base, nil
	}
	if angle := flankHalfAngle(p, d, d.root); angle >= limit {
		return 0, fmt.Errorf("neighbouring teeth meet at the root circle: half-angle %v at radius %v must be less than %v",
			angle, d.root, limit)
	}
	// The half-angle falls as the radius grows, so hi stays on the side where
	// neighbouring flanks are apart.
	lo, hi := d.base, d.root
	for range 200 {
		mid := (lo + hi) / 2
		if flankHalfAngle(p, d, mid) > limit {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (hi + d.root) / 2, nil
}

// filletRoots rounds the axial edges at the saved root contacts with a radius
// in millimeters.
func filletRoots(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point,
	radius float64,
) (*decad.Body, error) {
	return filletRootsValue(ctx, body, frame, roots, units.Millimeters(radius))
}

// filletRootsValue rounds the axial edges at the saved root contacts. Other
// axial edges join the radial lines to the flanks and must stay sharp.
func filletRootsValue(ctx context.Context, body *decad.Body, frame r3.Frame,
	roots []point, radius units.Value,
) (*decad.Body, error) {
	if len(roots) == 0 {
		return nil, errors.New("select root edges: got 0 root contacts, expected at least 1")
	}
	axis := frame.N()
	edges, err := decad.Edges(decad.ParallelTo(axis)).SelectEdges(body)
	if err != nil {
		return nil, fmt.Errorf("select axial edges: %w", err)
	}
	targets := make([]r3.Vec, len(roots))
	for i, root := range roots {
		targets[i] = toWorld(frame, root)
	}
	corners := make([]r3.Vec, 0, len(roots))
	for _, edge := range edges {
		// An edge may start on either cap, so test both of its ends.
		for _, vertex := range []*decad.Vertex{edge.Start(), edge.End()} {
			position := vertex.Position().Value
			if matchesAny(position, targets) {
				corners = append(corners, position)
				break
			}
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

// matchesAny reports whether position is within the match tolerance of a target.
func matchesAny(position r3.Vec, targets []r3.Vec) bool {
	for _, target := range targets {
		if position.Sub(target).Len() <= rootMatchTolerance {
			return true
		}
	}
	return false
}

// filletEmbedded rounds the concave axial edges, two per tooth, where the
// flanks of an embedded gear meet the root disc.
func filletEmbedded(ctx context.Context, body *decad.Body, frame r3.Frame,
	teeth int, radius units.Value,
) (*decad.Body, error) {
	selection := decad.Edges(decad.ParallelTo(frame.N()), decad.Concave()).Exactly(2 * teeth)
	filleted, err := decad.Fillet(body, selection, radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("fillet %d embedded root edges: %w", 2*teeth, err)
	}
	return filleted, nil
}

// CutThroughBore cuts the centered through-bore of p from body and returns the
// result. The body must span p.Thickness millimeters along the normal from the
// placement plane, which is world XY when p.Placement is nil. BoreDiameter, in
// millimeters, must be positive here; zero does not skip the cut. The function
// writes the parameters of p into the document's table.
func CutThroughBore(ctx context.Context, doc *decad.Document, body *decad.Body,
	p Params,
) (*decad.Body, error) {
	if ctx == nil {
		return nil, errors.New("through-bore: context must not be nil")
	}
	if doc == nil {
		return nil, errors.New("through-bore: document must not be nil")
	}
	if body == nil {
		return nil, errors.New("through-bore: body must not be nil")
	}
	if !finite(p.BoreDiameter) || p.BoreDiameter <= 0 {
		return nil, fmt.Errorf("through-bore: bore_diameter %v must be positive and finite", p.BoreDiameter)
	}
	if err := defineParameters(doc.Params(), p); err != nil {
		return nil, fmt.Errorf("through-bore: %w", err)
	}
	result, err := cutBore(ctx, doc, body, p)
	if err != nil {
		return nil, fmt.Errorf("through-bore: %w", err)
	}
	return result, nil
}

// cutBore cuts the bore with the lengths already defined in the document.
func cutBore(ctx context.Context, doc *decad.Document, gear *decad.Body, p Params) (*decad.Body, error) {
	margin, err := doc.Param("tool_margin")
	if err != nil {
		return nil, fmt.Errorf("read parameter tool_margin: %w", err)
	}
	s, profile, err := buildBoreProfile(ctx, sketch.NewWorld(), p, margin.Base())
	if err != nil {
		return nil, fmt.Errorf("bore profile: %w", err)
	}
	length, err := doc.Param("bore_tool_length")
	if err != nil {
		return nil, fmt.Errorf("read parameter bore_tool_length: %w", err)
	}
	tool, err := decad.Extrude(doc, s, profile, decad.Distance{D: length, Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("extrude bore tool: %w", err)
	}
	result, err := decad.Cut(gear, tool).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("cut bore: %w", err)
	}
	return result, nil
}

// buildBoreProfile draws the bore circle on a plane margin millimeters below
// the lower cap, so the tool passes both caps instead of ending on them.
func buildBoreProfile(ctx context.Context, world *sketch.World, p Params,
	margin float64,
) (*sketch.Sketch, *sketch.Profile, error) {
	if err := defineParameters(world.Params(), p); err != nil {
		return nil, nil, err
	}
	frame, err := placement(p)
	if err != nil {
		return nil, nil, fmt.Errorf("resolve placement: %w", err)
	}
	lower, err := shifted(frame, -margin)
	if err != nil {
		return nil, nil, fmt.Errorf("shift placement: %w", err)
	}
	plane, err := world.CreatePlaneFromFrame(lower)
	if err != nil {
		return nil, nil, fmt.Errorf("create bore plane: %w", err)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create bore sketch: %w", err)
	}
	diameter := sketch.NewDiameter(s.CreateCircle(s.Origin(), p.BoreDiameter/2), p.BoreDiameter)
	s.AddConstraint(diameter)
	if err := s.Bind(diameter, world.Params(), "bore_diameter"); err != nil {
		return nil, nil, fmt.Errorf("bind bore_diameter: %w", err)
	}
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("bore sketch: %w", err)
	}
	profile, err := singleProfile(s, 1)
	if err != nil {
		return nil, nil, fmt.Errorf("bore sketch: %w", err)
	}
	return s, profile, nil
}

// ChamferOuterCaps chamfers the outer edge loop of both caps of gear with an
// equal setback of distance millimeters and returns the result. The distance
// must be positive and finite. Inner loops, such as a bore's rims, stay sharp.
func ChamferOuterCaps(ctx context.Context, gear *decad.Body,
	distance float64,
) (*decad.Body, error) {
	if ctx == nil {
		return nil, errors.New("chamfer outer caps: context must not be nil")
	}
	if gear == nil {
		return nil, errors.New("chamfer outer caps: body must not be nil")
	}
	if !finite(distance) || distance <= 0 {
		return nil, fmt.Errorf("chamfer outer caps: distance %v must be positive and finite", distance)
	}
	return chamferCaps(ctx, gear, units.Millimeters(distance))
}

// chamferCaps chamfers the outer loops of both caps. Its callers check the
// arguments.
func chamferCaps(ctx context.Context, gear *decad.Body, setback units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.OuterLoopOf(decad.CapStart(gear))).Or(
		decad.OuterLoopOf(decad.CapEnd(gear)))
	body, err := decad.Chamfer(gear, selection, setback).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("chamfer outer caps: %w", err)
	}
	return body, nil
}
