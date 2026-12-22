// Package spurgear builds cylindrical gears with straight involute teeth as
// decad solids. Lengths are in millimeters and angles are in radians.
package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/sketch/param"
	"github.com/lestrrat-3d/units"
)

// Params describes one spur gear. Zero fields are not replaced by defaults;
// start from DefaultParams.
type Params struct {
	// Module is the tooth module in millimeters.
	Module float64
	// Teeth is the tooth count.
	Teeth int
	// PressureAngle is the pressure angle in radians.
	PressureAngle float64
	// Thickness is the axial thickness in millimeters.
	Thickness float64
	// Samples is the number of fit points on each flank.
	Samples int
	// BoreDiameter is the diameter of the centered through-bore in millimeters.
	// Zero omits the bore.
	BoreDiameter float64
	// CapChamfer is the equal-distance setback of the outer cap chamfer in
	// millimeters. Zero omits the chamfer.
	CapChamfer float64
	// Backlash is the circumferential tooth thinning at the pitch circle in
	// millimeters. Positive values thin each tooth, zero keeps the half-pitch
	// tooth and negative values thicken it.
	Backlash float64
	// Placement is the reference point and plane of the gear: the axis runs
	// through its origin along its normal, and tooth zero is centered on U.
	// Nil selects the world XY frame at the origin.
	Placement *r3.Frame
}

// DefaultParams returns a 17-tooth, module 1 gear, 10 mm thick, with a 20 degree
// pressure angle and 0.05 mm backlash, without bore or chamfer.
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

// RejectPlacement returns an error naming model when Placement is set, for
// models that reuse Params without placement support.
func (p Params) RejectPlacement(model string) error {
	if p.Placement != nil {
		return fmt.Errorf("%s does not support Placement", model)
	}
	return nil
}

// validate applies the input checks and limits.
func validate(p Params) error {
	for _, field := range []struct {
		name  string
		value float64
	}{
		{"module", p.Module},
		{"thickness", p.Thickness},
		{"pressure_angle", p.PressureAngle},
		{"bore_diameter", p.BoreDiameter},
		{"cap_chamfer", p.CapChamfer},
	} {
		if !finite(field.value) {
			return fmt.Errorf("%s %v must be finite", field.name, field.value)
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
		return fmt.Errorf("pressure_angle %v must be above 0 and below pi/2", p.PressureAngle)
	}
	if p.BoreDiameter < 0 {
		return fmt.Errorf("bore_diameter %v must not be negative", p.BoreDiameter)
	}
	if p.CapChamfer < 0 {
		return fmt.Errorf("cap_chamfer %v must not be negative", p.CapChamfer)
	}
	if !finite(p.Backlash) || math.Abs(p.Backlash) > p.Module/2 {
		return fmt.Errorf("backlash %v must be finite and at most half the module %v in magnitude",
			p.Backlash, p.Module)
	}
	if p.Placement != nil && !p.Placement.IsValid() {
		return fmt.Errorf("placement %v is not a valid frame", *p.Placement)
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
		return fmt.Errorf("bore_diameter %v must be below the root diameter %v", p.BoreDiameter, 2*d.root)
	}
	if !finite(d.fillet) {
		return fmt.Errorf("fillet radius %v must be finite", d.fillet)
	}
	return nil
}

// placement returns the frame of the gear.
func placement(p Params) (r3.Frame, error) {
	if p.Placement != nil {
		return *p.Placement, nil
	}
	return r3.NewFrame(r3.NewVec(0, 0, 0), r3.NewVec(1, 0, 0), r3.NewVec(0, 1, 0))
}

// shifted moves f along its normal by dist millimeters.
func shifted(f r3.Frame, dist float64) (r3.Frame, error) {
	return r3.NewFrame(f.Origin().Add(f.N().Scale(dist)), f.U(), f.V())
}

// toWorld maps a point in the plane of f to world coordinates.
func toWorld(f r3.Frame, xy point) r3.Vec {
	return f.Origin().Add(f.U().Scale(xy.x)).Add(f.V().Scale(xy.y))
}

// DefineParameters writes the parameter table of p into t. It does not validate p.
func DefineParameters(t *param.Table, p Params) error {
	return defineParameters(t, p)
}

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

// readDimensions reads the derived dimensions from the document's table.
func readDimensions(doc *decad.Document) (dimensions, error) {
	var d dimensions
	for _, entry := range []struct {
		name string
		dst  *float64
	}{
		{"pitch_radius", &d.pitch},
		{"base_radius", &d.base},
		{"root_radius", &d.root},
		{"tip_radius", &d.tip},
		{"fillet_radius", &d.fillet},
		{"backlash", &d.backlash},
	} {
		value, err := doc.Param(entry.name)
		if err != nil {
			return dimensions{}, fmt.Errorf("read parameter %s: %w", entry.name, err)
		}
		*entry.dst = value.Base()
	}
	return d, nil
}

// derive reads the dimensions of p with the variant's own definitions applied.
func (v Variant) derive(p Params) (dimensions, error) {
	doc := decad.New()
	if err := defineParameters(doc.Params(), p); err != nil {
		return dimensions{}, fmt.Errorf("gear profile: %w", err)
	}
	if v.Define != nil {
		if err := v.Define(doc.Params()); err != nil {
			return dimensions{}, fmt.Errorf("gear profile: %w", err)
		}
	}
	d, err := readDimensions(doc)
	if err != nil {
		return dimensions{}, fmt.Errorf("gear profile: %w", err)
	}
	return d, nil
}

// checkProfileArgs guards the arguments shared by the outline APIs.
func checkProfileArgs(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params) error {
	if ctx == nil {
		return fmt.Errorf("nil context")
	}
	if world == nil {
		return fmt.Errorf("nil world")
	}
	if plane == nil {
		return fmt.Errorf("nil plane")
	}
	return validate(p)
}

// BuildProfile draws the unfilleted outline of the whole gear on plane and
// returns the solved, verified sketch and its profile.
func BuildProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params) (*sketch.Sketch, *sketch.Profile, error) {
	if err := checkProfileArgs(ctx, world, plane, p); err != nil {
		return nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	s, profile, _, err := buildGearProfile(ctx, world, plane, p, derive(p))
	if err != nil {
		return nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	return s, profile, nil
}

// BuildTwistedProfile is BuildProfile with every tooth turned by an extra twist
// radians about the sketch origin. It also returns the 2N root contacts as
// sketch coordinates: the right and then the left root of each tooth, in
// ascending tooth order.
func BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, twist float64) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	return Variant{}.BuildTwistedProfile(ctx, world, plane, p, twist)
}

// BuildTwistedProfile is the package BuildTwistedProfile with dimensions that
// include the variant's parameter definitions.
func (v Variant) BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, twist float64) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	if err := checkProfileArgs(ctx, world, plane, p); err != nil {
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
	contacts := make([][2]float64, len(roots))
	for i, root := range roots {
		contacts[i] = [2]float64{root.x, root.y}
	}
	return s, profile, contacts, nil
}

// buildGearProfile draws the untwisted whole-gear outline and returns its root
// contacts, right then left for each tooth.
func buildGearProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, []point, error) {
	return buildGearProfileTwisted(ctx, world, plane, p, d, 0)
}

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
	var firstRightRoot, previousLeftRoot *sketch.Point
	for k := range p.Teeth {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash,
			p.Samples, toothAngle(p, k)+twist)
		rightPoints, leftPoints := flankPoints(s, left, right)

		leftContact := rootContact(left[0], d)
		leftRoot := sketchcheck.DimensionArcEnd(s, leftContact.x, leftContact.y)
		rightContact := rootContact(right[0], d)
		rightRoot := sketchcheck.DimensionPoint(s, rightContact.x, rightContact.y)
		roots = append(roots, rightContact, leftContact)

		if k == 0 {
			firstRightRoot = rightRoot
		} else {
			s.CreateArc(center, previousLeftRoot, rightRoot)
		}
		s.CreateLine(rightRoot, rightPoints[0])
		if _, err := s.CreateFitSpline(rightPoints...); err != nil {
			return nil, nil, nil, fmt.Errorf("tooth %d: create right flank spline: %w", k, err)
		}
		s.CreateArc(center, rightPoints[len(rightPoints)-1], leftPoints[len(leftPoints)-1])
		if _, err := s.CreateFitSpline(leftPoints...); err != nil {
			return nil, nil, nil, fmt.Errorf("tooth %d: create left flank spline: %w", k, err)
		}
		s.CreateLine(leftPoints[0], leftRoot)
		previousLeftRoot = leftRoot
	}
	s.CreateArc(center, previousLeftRoot, firstRightRoot)

	if _, err := s.Solve(ctx); err != nil {
		return nil, nil, nil, fmt.Errorf("solve outline sketch: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, nil, nil, fmt.Errorf("verify outline sketch: %w", err)
	}
	profiles := s.Profiles()
	if len(profiles) != 1 {
		return nil, nil, nil, fmt.Errorf("outline profile count %d, expected 1", len(profiles))
	}
	profile := profiles[0]
	if !profile.Valid {
		return nil, nil, nil, fmt.Errorf("outline profile is not valid")
	}
	if got, want := len(profile.Outer), 6*p.Teeth; got != want {
		return nil, nil, nil, fmt.Errorf("outline curve count %d, expected %d", got, want)
	}
	return s, profile, roots, nil
}

// flankPoints creates the dimensioned fit points of one tooth. The left tip takes
// one dimension because the tip arc supplies the other relation.
func flankPoints(s *sketch.Sketch, left, right []point) ([]*sketch.Point, []*sketch.Point) {
	rightPoints := make([]*sketch.Point, len(right))
	for i, q := range right {
		rightPoints[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	leftPoints := make([]*sketch.Point, len(left))
	for i, q := range left {
		if i == len(left)-1 {
			leftPoints[i] = sketchcheck.DimensionArcEnd(s, q.x, q.y)
			continue
		}
		leftPoints[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	return rightPoints, leftPoints
}

// buildEmbeddedProfile draws the whole-gear outline whose flanks cross the root
// circle.
func buildEmbeddedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("create embedded outline sketch: %w", err)
	}
	center := s.Origin()
	// A slot is 2k for the right flank of tooth k and 2k+1 for its left flank, so
	// that contact order does not depend on the profile walk.
	slots := make(map[*sketch.FitSpline]int, 2*p.Teeth)
	for k := range p.Teeth {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash,
			p.Samples, toothAngle(p, k)+twist)
		rightPoints, leftPoints := flankPoints(s, left, right)
		rightSpline, err := s.CreateFitSpline(rightPoints...)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("tooth %d: create right flank spline: %w", k, err)
		}
		s.CreateArc(center, rightPoints[len(rightPoints)-1], leftPoints[len(leftPoints)-1])
		leftSpline, err := s.CreateFitSpline(leftPoints...)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("tooth %d: create left flank spline: %w", k, err)
		}
		slots[rightSpline] = 2 * k
		slots[leftSpline] = 2*k + 1
	}
	circle := s.CreateCircle(center, d.root)
	s.AddConstraint(sketch.NewRadius(circle, d.root))

	if _, err := s.Solve(ctx); err != nil {
		return nil, nil, nil, fmt.Errorf("solve embedded outline sketch: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, nil, nil, fmt.Errorf("verify embedded outline sketch: %w", err)
	}
	regions := s.Profiles()
	if len(regions) == 0 {
		return nil, nil, nil, fmt.Errorf("embedded outline has no region")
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
		return nil, nil, nil, fmt.Errorf("union embedded outline regions: %w", err)
	}
	if !profile.Valid {
		return nil, nil, nil, fmt.Errorf("embedded outline profile is not valid")
	}
	if len(profile.Holes) != 0 {
		return nil, nil, nil, fmt.Errorf("embedded outline hole count %d, expected 0", len(profile.Holes))
	}

	// A root arc that crosses the root circle's seam is split into two curves.
	splits := 0
	for i, edge := range profile.Outer {
		previous := profile.Outer[(i+len(profile.Outer)-1)%len(profile.Outer)]
		if c, ok := edge.Entity.(*sketch.Circle); ok {
			if other, ok := previous.Entity.(*sketch.Circle); ok && other == c {
				splits++
			}
		}
	}
	if got, want := len(profile.Outer), 4*p.Teeth+splits; got != want {
		return nil, nil, nil, fmt.Errorf("embedded outline curve count %d, expected %d", got, want)
	}

	contacts := make([]point, 2*p.Teeth)
	filled := make([]bool, 2*p.Teeth)
	for _, edge := range profile.Outer {
		flank, ok := edge.Entity.(*sketch.FitSpline)
		if !ok {
			continue
		}
		slot, known := slots[flank]
		if !known {
			return nil, nil, nil, fmt.Errorf("embedded outline has an unknown flank edge")
		}
		tooth := slot / 2
		if !edge.Partial || !edge.TExact {
			return nil, nil, nil, fmt.Errorf("tooth %d: flank trim is not certified (partial %t, exact %t)",
				tooth, edge.Partial, edge.TExact)
		}
		if filled[slot] {
			return nil, nil, nil, fmt.Errorf("tooth %d: duplicate flank edge", tooth)
		}
		// TStart is in the spline's base-to-tip direction on both sides, so it is
		// the root end however the profile walks the edge.
		x, y := flank.Eval(edge.TStart)
		if radius := math.Hypot(x, y); !(math.Abs(radius-d.root) <= 1e-8) {
			return nil, nil, nil, fmt.Errorf("tooth %d: root contact radius %v, expected %v", tooth, radius, d.root)
		}
		contacts[slot] = point{x, y}
		filled[slot] = true
	}
	for slot, ok := range filled {
		if !ok {
			return nil, nil, nil, fmt.Errorf("tooth %d: missing root contact %d", slot/2, slot%2)
		}
	}
	return s, profile, contacts, nil
}

// closingRadius returns the radius of the arc that closes an embedded tooth.
func closingRadius(p Params, d dimensions) (float64, error) {
	teeth := float64(p.Teeth)
	beta := flankRotation(d.pitch, d.base, teeth, d.backlash)
	halfAngle := func(r float64) float64 {
		mirrored := mirroredInvolute(d.base, r)
		q := rotate(mirrored.x, mirrored.y, beta)
		return math.Atan2(q.y, q.x)
	}
	limit := math.Pi / teeth
	if halfAngle(d.base) < limit {
		return d.base, nil
	}
	if at := halfAngle(d.root); at >= limit {
		return 0, fmt.Errorf("adjacent teeth meet at the root circle: half angle %v, limit %v", at, limit)
	}
	lo, hi := d.base, d.root
	for range 200 {
		mid := (lo + hi) / 2
		if halfAngle(mid) > limit {
			lo = mid
		} else {
			hi = mid
		}
	}
	// hi is the end where neighboring flanks stay apart.
	return (hi + d.root) / 2, nil
}

// buildEmbeddedTooth draws the four-curve section of one embedded tooth at angle 0.
func buildEmbeddedTooth(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, error) {
	rc, err := closingRadius(p, d)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth closing radius: %w", err)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create embedded tooth sketch: %w", err)
	}
	center := s.Origin()
	left, right := sampleFlanks(d.pitch, d.base, rc, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
	rightPoints := make([]*sketch.Point, len(right))
	for i, q := range right {
		rightPoints[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	last := len(left) - 1
	leftPoints := make([]*sketch.Point, len(left))
	for i, q := range left {
		// Both left ends lie on arcs that already fix their radius.
		if i == 0 || i == last {
			leftPoints[i] = sketchcheck.DimensionArcEnd(s, q.x, q.y)
			continue
		}
		leftPoints[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	if _, err := s.CreateFitSpline(rightPoints...); err != nil {
		return nil, nil, fmt.Errorf("create embedded right flank spline: %w", err)
	}
	s.CreateArc(center, rightPoints[last], leftPoints[last])
	if _, err := s.CreateFitSpline(leftPoints...); err != nil {
		return nil, nil, fmt.Errorf("create embedded left flank spline: %w", err)
	}
	s.CreateArc(center, rightPoints[0], leftPoints[0])

	if _, err := s.Solve(ctx); err != nil {
		return nil, nil, fmt.Errorf("solve embedded tooth sketch: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("verify embedded tooth sketch: %w", err)
	}
	profiles := s.Profiles()
	if len(profiles) != 1 {
		return nil, nil, fmt.Errorf("embedded tooth profile count %d, expected 1", len(profiles))
	}
	if !profiles[0].Valid {
		return nil, nil, fmt.Errorf("embedded tooth profile is not valid")
	}
	if got := len(profiles[0].Outer); got != 4 {
		return nil, nil, fmt.Errorf("embedded tooth outer curve count %d, expected 4", got)
	}
	return s, profiles[0], nil
}

// Build adds one spur gear solid to doc and returns it.
func Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	return Variant{}.Build(ctx, doc, p)
}

// Build adds one gear solid with the variant's hooks to doc and returns it.
func (v Variant) Build(ctx context.Context, doc *decad.Document,
	p Params) (*decad.Body, error) {
	if ctx == nil {
		return nil, fmt.Errorf("build: nil context")
	}
	if doc == nil {
		return nil, fmt.Errorf("build: nil document")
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

// assemble joins the patterned tooth and root disc, then applies the finishing.
func (v Variant) assemble(ctx context.Context, r *run) (*decad.Body, error) {
	tooth, err := v.tooth(ctx, r)
	if err != nil {
		return nil, fmt.Errorf("tooth: %w", err)
	}

	s, err := r.world.CreateSketch(r.lower)
	if err != nil {
		return nil, fmt.Errorf("create root disc sketch: %w", err)
	}
	circle := s.CreateCircle(s.Origin(), r.d.root)
	radius := sketch.NewRadius(circle, r.d.root)
	s.AddConstraint(radius)
	if err := s.Bind(radius, r.world.Params(), "root_radius"); err != nil {
		return nil, fmt.Errorf("bind root_radius: %w", err)
	}
	if _, err := s.Solve(ctx); err != nil {
		return nil, fmt.Errorf("solve root disc sketch: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, fmt.Errorf("verify root disc sketch: %w", err)
	}
	profiles := s.Profiles()
	if len(profiles) != 1 {
		return nil, fmt.Errorf("root disc profile count %d, expected 1", len(profiles))
	}
	if !profiles[0].Valid {
		return nil, fmt.Errorf("root disc profile is not valid")
	}
	disc, err := decad.Extrude(r.doc, s, profiles[0], r.extent).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("extrude root disc: %w", err)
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
		return nil, fmt.Errorf("join gear: %w", err)
	}
	if !body.IsSolid() {
		return nil, fmt.Errorf("joined gear is not solid")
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
			return nil, fmt.Errorf("read parameter cap_chamfer: %w", err)
		}
		body, err = chamferCaps(ctx, body, setback)
		if err != nil {
			return nil, err
		}
	}
	if !body.IsSolid() {
		return nil, fmt.Errorf("finished gear is not solid")
	}
	return body, nil
}

// filletRoots fillets the axial edges at the saved root contacts with a radius
// in millimeters.
func filletRoots(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point,
	radius float64) (*decad.Body, error) {
	return filletRootsValue(ctx, body, frame, roots, units.Millimeters(radius))
}

func filletRootsValue(ctx context.Context, body *decad.Body, frame r3.Frame,
	roots []point, radius units.Value) (*decad.Body, error) {
	axis := frame.N()
	edges, err := decad.Edges(decad.ParallelTo(axis)).SelectEdges(body)
	if err != nil {
		return nil, fmt.Errorf("select axial edges: %w", err)
	}
	atRoot := func(position r3.Vec) bool {
		for _, root := range roots {
			if position.Sub(toWorld(frame, root)).Len() <= 1e-6 {
				return true
			}
		}
		return false
	}
	var corners []r3.Vec
	for _, edge := range edges {
		// An axial edge may start on either cap.
		position := edge.Start().Position().Value
		if !atRoot(position) {
			position = edge.End().Position().Value
			if !atRoot(position) {
				continue
			}
		}
		corners = append(corners, position)
	}
	if len(corners) != len(roots) || len(corners) == 0 {
		return nil, fmt.Errorf("matched root edge count %d, expected %d", len(corners), len(roots))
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

// filletEmbedded fillets the concave axial edges of an embedded gear.
func filletEmbedded(ctx context.Context, body *decad.Body, frame r3.Frame,
	teeth int, radius units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.ParallelTo(frame.N()), decad.Concave()).Exactly(2 * teeth)
	filleted, err := decad.Fillet(body, selection, radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("fillet embedded root edges: %w", err)
	}
	return filleted, nil
}

// buildBoreProfile draws the bore circle on a plane margin millimeters below the
// gear's lower cap.
func buildBoreProfile(ctx context.Context, world *sketch.World, p Params,
	margin float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := defineParameters(world.Params(), p); err != nil {
		return nil, nil, fmt.Errorf("define bore parameters: %w", err)
	}
	frame, err := placement(p)
	if err != nil {
		return nil, nil, fmt.Errorf("bore placement: %w", err)
	}
	// The tool starts below the gear so that it cuts through both caps.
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
	if _, err := s.Solve(ctx); err != nil {
		return nil, nil, fmt.Errorf("solve bore sketch: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("verify bore sketch: %w", err)
	}
	profiles := s.Profiles()
	if len(profiles) != 1 {
		return nil, nil, fmt.Errorf("bore profile count %d, expected 1", len(profiles))
	}
	if !profiles[0].Valid {
		return nil, nil, fmt.Errorf("bore profile is not valid")
	}
	return s, profiles[0], nil
}

// cutBore cuts the through-bore using the document's existing parameter table.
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
	body, err := decad.Cut(gear, tool).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("cut bore: %w", err)
	}
	return body, nil
}

// CutThroughBore cuts a centered bore of p.BoreDiameter millimeters through body,
// which spans z=0 to p.Thickness in the placement frame. It writes the spur
// parameter table of p into doc. It does not otherwise validate p.
func CutThroughBore(ctx context.Context, doc *decad.Document, body *decad.Body,
	p Params) (*decad.Body, error) {
	if ctx == nil {
		return nil, fmt.Errorf("through-bore: nil context")
	}
	if doc == nil {
		return nil, fmt.Errorf("through-bore: nil document")
	}
	if body == nil {
		return nil, fmt.Errorf("through-bore: nil body")
	}
	if !(p.BoreDiameter > 0) {
		return nil, fmt.Errorf("through-bore: bore_diameter %v must be positive", p.BoreDiameter)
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

// chamferCaps chamfers the outer loops of both caps. Selecting outer loops keeps
// bore rims sharp.
func chamferCaps(ctx context.Context, gear *decad.Body, setback units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.OuterLoopOf(decad.CapStart(gear))).
		Or(decad.OuterLoopOf(decad.CapEnd(gear)))
	body, err := decad.Chamfer(gear, selection, setback).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("chamfer outer caps: %w", err)
	}
	return body, nil
}

// ChamferOuterCaps chamfers the outer loop of both caps of gear with an equal
// setback of distance millimeters.
func ChamferOuterCaps(ctx context.Context, gear *decad.Body,
	distance float64) (*decad.Body, error) {
	if ctx == nil {
		return nil, fmt.Errorf("chamfer outer caps: nil context")
	}
	if gear == nil {
		return nil, fmt.Errorf("chamfer outer caps: nil body")
	}
	if !finite(distance) || distance <= 0 {
		return nil, fmt.Errorf("chamfer outer caps: distance %v must be positive and finite", distance)
	}
	return chamferCaps(ctx, gear, units.Millimeters(distance))
}
