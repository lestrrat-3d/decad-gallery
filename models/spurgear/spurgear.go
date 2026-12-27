// Package spurgear builds parametric involute spur gears with Decad. Lengths
// are in millimeters and angles are in radians.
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

// Params describes one spur gear. Zero fields are not defaults; start from
// DefaultParams.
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
	// BoreDiameter is the centered through-bore diameter in millimeters. Zero
	// omits the bore.
	BoreDiameter float64
	// CapChamfer is the setback of the outer cap chamfer in millimeters. Zero
	// omits the chamfer.
	CapChamfer float64
	// Backlash is the tooth thinning along the pitch circle in millimeters.
	// Zero keeps the half-pitch tooth; a negative value thickens the tooth.
	Backlash float64
	// Placement is the reference point and plane of the gear. Nil selects the
	// world XY frame at the origin.
	Placement *r3.Frame
}

// DefaultParams returns a 17-tooth, module 1 gear, 10 mm thick.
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

// RejectPlacement returns an error naming model when p carries a Placement, for
// models that do not support one.
func (p Params) RejectPlacement(model string) error {
	if p.Placement != nil {
		return fmt.Errorf("%s does not support Placement", model)
	}
	return nil
}

// Build adds the gear described by p to doc and returns its solid body.
func Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	return Variant{}.Build(ctx, doc, p)
}

// Build adds this variant of the gear described by p to doc and returns its
// solid body.
func (v Variant) Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	if ctx == nil || doc == nil {
		return nil, fmt.Errorf("build: context and document must not be nil")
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

// BuildProfile draws the unfilleted outline of the whole gear on plane and
// returns the solved sketch and its profile. Lengths in p are millimeters.
func BuildProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params) (*sketch.Sketch, *sketch.Profile, error) {
	if ctx == nil || world == nil || plane == nil {
		return nil, nil, fmt.Errorf("gear profile: context, world and plane must not be nil")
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

// BuildTwistedProfile draws the whole gear outline with every tooth turned by
// an extra twist radians. It also returns the root contacts in sketch
// coordinates, the right then the left root of each tooth in ascending order.
func BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, twist float64) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	return Variant{}.BuildTwistedProfile(ctx, world, plane, p, twist)
}

// BuildTwistedProfile is the package BuildTwistedProfile with this variant's
// parameter definitions applied to the dimensions.
func (v Variant) BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, twist float64) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	if ctx == nil || world == nil || plane == nil {
		return nil, nil, nil, fmt.Errorf("gear profile: context, world and plane must not be nil")
	}
	if err := validate(p); err != nil {
		return nil, nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	if math.IsNaN(twist) || math.IsInf(twist, 0) {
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
	return s, profile, pairs(roots), nil
}

func (v Variant) derive(p Params) (dimensions, error) {
	doc := decad.New()
	if err := defineParameters(doc.Params(), p); err != nil {
		return dimensions{}, fmt.Errorf("define parameters: %w", err)
	}
	if v.Define != nil {
		if err := v.Define(doc.Params()); err != nil {
			return dimensions{}, fmt.Errorf("define variant parameters: %w", err)
		}
	}
	return readDimensions(doc)
}

// DefineParameters writes the parameter table of p into t without validating p.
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

func validate(p Params) error {
	// NaN passes every ordered comparison, so finiteness comes first.
	for _, f := range []struct {
		name  string
		value float64
	}{
		{"module", p.Module},
		{"thickness", p.Thickness},
		{"pressure_angle", p.PressureAngle},
		{"bore_diameter", p.BoreDiameter},
		{"cap_chamfer", p.CapChamfer},
	} {
		if math.IsNaN(f.value) || math.IsInf(f.value, 0) {
			return fmt.Errorf("%s %v must be finite", f.name, f.value)
		}
	}
	if p.Module <= 0 {
		return fmt.Errorf("module %v must be greater than 0", p.Module)
	}
	if p.Thickness <= 0 {
		return fmt.Errorf("thickness %v must be greater than 0", p.Thickness)
	}
	if p.Teeth < 3 {
		return fmt.Errorf("teeth %d must be at least 3", p.Teeth)
	}
	if p.Samples < 3 {
		return fmt.Errorf("samples %d must be at least 3", p.Samples)
	}
	if p.PressureAngle <= 0 || p.PressureAngle >= math.Pi/2 {
		return fmt.Errorf("pressure_angle %v must be between 0 and pi/2 exclusive", p.PressureAngle)
	}
	if p.BoreDiameter < 0 {
		return fmt.Errorf("bore_diameter %v must not be negative", p.BoreDiameter)
	}
	if p.CapChamfer < 0 {
		return fmt.Errorf("cap_chamfer %v must not be negative", p.CapChamfer)
	}
	if math.IsNaN(p.Backlash) || math.IsInf(p.Backlash, 0) || math.Abs(p.Backlash) > p.Module/2 {
		return fmt.Errorf("backlash %v must be finite with magnitude at most module/2 (%v)", p.Backlash, p.Module/2)
	}
	if p.Placement != nil && !p.Placement.IsValid() {
		return fmt.Errorf("placement %v is not a valid frame", *p.Placement)
	}
	d := derive(p)
	if d.root <= 0 {
		return fmt.Errorf("root_radius %v must be greater than 0", d.root)
	}
	if d.base <= 0 {
		return fmt.Errorf("base_radius %v must be greater than 0", d.base)
	}
	if d.tip <= d.base {
		return fmt.Errorf("tip_radius %v must be greater than base_radius %v", d.tip, d.base)
	}
	if p.BoreDiameter >= 2*d.root {
		return fmt.Errorf("bore_diameter %v must be less than the root diameter %v", p.BoreDiameter, 2*d.root)
	}
	if math.IsNaN(d.fillet) || math.IsInf(d.fillet, 0) {
		return fmt.Errorf("fillet_radius %v must be finite", d.fillet)
	}
	return nil
}

func placement(p Params) (r3.Frame, error) {
	if p.Placement != nil {
		return *p.Placement, nil
	}
	return r3.NewFrame(r3.NewVec(0, 0, 0), r3.NewVec(1, 0, 0), r3.NewVec(0, 1, 0))
}

func shifted(f r3.Frame, dist float64) (r3.Frame, error) {
	return r3.NewFrame(f.Origin().Add(f.N().Scale(dist)), f.U(), f.V())
}

func toWorld(f r3.Frame, xy point) r3.Vec {
	return f.Origin().Add(f.U().Scale(xy.x)).Add(f.V().Scale(xy.y))
}

// solveOne solves and verifies s and returns its only valid profile.
func solveOne(ctx context.Context, s *sketch.Sketch, name string) (*sketch.Profile, error) {
	if _, err := s.Solve(ctx); err != nil {
		return nil, fmt.Errorf("solve %s sketch: %w", name, err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, fmt.Errorf("verify %s sketch: %w", name, err)
	}
	profiles := s.Profiles()
	if len(profiles) != 1 || !profiles[0].Valid {
		return nil, fmt.Errorf("%s sketch has %d profiles, expected 1 valid profile", name, len(profiles))
	}
	return profiles[0], nil
}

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
		leftPoints := make([]*sketch.Point, len(left))
		rightPoints := make([]*sketch.Point, len(right))
		for i := range left {
			rightPoints[i] = sketchcheck.DimensionPoint(s, right[i].x, right[i].y)
			if i == len(left)-1 {
				leftPoints[i] = sketchcheck.DimensionArcEnd(s, left[i].x, left[i].y)
				continue
			}
			leftPoints[i] = sketchcheck.DimensionPoint(s, left[i].x, left[i].y)
		}
		leftContact := rootContact(left[0], d)
		rightContact := rootContact(right[0], d)
		leftRoot := sketchcheck.DimensionArcEnd(s, leftContact.x, leftContact.y)
		rightRoot := sketchcheck.DimensionPoint(s, rightContact.x, rightContact.y)
		roots = append(roots, rightContact, leftContact)
		if k == 0 {
			firstRightRoot = rightRoot
		} else {
			s.CreateArc(center, previousLeftRoot, rightRoot)
		}
		s.CreateLine(rightRoot, rightPoints[0])
		if _, err := s.CreateFitSpline(rightPoints...); err != nil {
			return nil, nil, nil, fmt.Errorf("create right flank spline of tooth %d: %w", k, err)
		}
		s.CreateArc(center, rightPoints[len(rightPoints)-1], leftPoints[len(leftPoints)-1])
		if _, err := s.CreateFitSpline(leftPoints...); err != nil {
			return nil, nil, nil, fmt.Errorf("create left flank spline of tooth %d: %w", k, err)
		}
		s.CreateLine(leftPoints[0], leftRoot)
		previousLeftRoot = leftRoot
	}
	s.CreateArc(center, previousLeftRoot, firstRightRoot)

	profile, err := solveOne(ctx, s, "outline")
	if err != nil {
		return nil, nil, nil, err
	}
	if len(profile.Outer) != 6*p.Teeth {
		return nil, nil, nil, fmt.Errorf("outline has %d curves, expected %d", len(profile.Outer), 6*p.Teeth)
	}
	return s, profile, roots, nil
}

// flankID names the tooth and side of a flank spline.
type flankID struct {
	spline *sketch.FitSpline
	slot   int
}

func buildEmbeddedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("create embedded outline sketch: %w", err)
	}
	center := s.Origin()
	flanks := make(map[*sketch.FitSpline]flankID, 2*p.Teeth)
	for k := range p.Teeth {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash,
			p.Samples, toothAngle(p, k)+twist)
		leftPoints := make([]*sketch.Point, len(left))
		rightPoints := make([]*sketch.Point, len(right))
		for i := range left {
			rightPoints[i] = sketchcheck.DimensionPoint(s, right[i].x, right[i].y)
			if i == len(left)-1 {
				leftPoints[i] = sketchcheck.DimensionArcEnd(s, left[i].x, left[i].y)
				continue
			}
			leftPoints[i] = sketchcheck.DimensionPoint(s, left[i].x, left[i].y)
		}
		rightSpline, err := s.CreateFitSpline(rightPoints...)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("create right flank spline of tooth %d: %w", k, err)
		}
		s.CreateArc(center, rightPoints[len(rightPoints)-1], leftPoints[len(leftPoints)-1])
		leftSpline, err := s.CreateFitSpline(leftPoints...)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("create left flank spline of tooth %d: %w", k, err)
		}
		flanks[rightSpline] = flankID{rightSpline, 2 * k}
		flanks[leftSpline] = flankID{leftSpline, 2*k + 1}
	}
	circle := s.CreateCircle(center, d.root)
	s.AddConstraint(sketch.NewRadius(circle, d.root))
	if _, err := s.Solve(ctx); err != nil {
		return nil, nil, nil, fmt.Errorf("solve embedded outline sketch: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, nil, nil, fmt.Errorf("verify embedded outline sketch: %w", err)
	}
	profiles := s.Profiles()
	if len(profiles) == 0 {
		return nil, nil, nil, fmt.Errorf("embedded outline has no regions")
	}
	indices := make([]int, len(profiles))
	for i, region := range profiles {
		if !region.Valid {
			return nil, nil, nil, fmt.Errorf("embedded outline region %d of %d is not valid", i, len(profiles))
		}
		indices[i] = i
	}
	profile, err := s.UnionProfiles(indices...)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("union embedded outline regions: %w", err)
	}
	if !profile.Valid || len(profile.Holes) != 0 {
		return nil, nil, nil, fmt.Errorf("embedded outline union: valid %t with %d holes, expected valid with 0",
			profile.Valid, len(profile.Holes))
	}
	// A root arc lying over the circle's seam is split there into two curves.
	seams := 0
	for i, edge := range profile.Outer {
		previous := profile.Outer[(i+len(profile.Outer)-1)%len(profile.Outer)]
		if c, ok := edge.Entity.(*sketch.Circle); ok && previous.Entity == sketch.Entity(c) {
			seams++
		}
	}
	if expected := 4*p.Teeth + seams; len(profile.Outer) != expected {
		return nil, nil, nil, fmt.Errorf("embedded outline has %d curves, expected %d", len(profile.Outer), expected)
	}
	contacts := make([]point, 2*p.Teeth)
	filled := make([]bool, 2*p.Teeth)
	for _, edge := range profile.Outer {
		spline, ok := edge.Entity.(*sketch.FitSpline)
		if !ok {
			continue
		}
		flank, ok := flanks[spline]
		if !ok {
			return nil, nil, nil, fmt.Errorf("embedded outline has an unknown flank edge")
		}
		k := flank.slot / 2
		if !edge.Partial || !edge.TExact {
			return nil, nil, nil, fmt.Errorf("tooth %d flank trim is not certified (partial %t, exact %t)",
				k, edge.Partial, edge.TExact)
		}
		if filled[flank.slot] {
			return nil, nil, nil, fmt.Errorf("tooth %d flank appears twice in the outline", k)
		}
		// TStart is the lower natural parameter, which is the root-side trim.
		x, y := flank.spline.Eval(edge.TStart)
		if math.Abs(math.Hypot(x, y)-d.root) > 1e-8 {
			return nil, nil, nil, fmt.Errorf("tooth %d root contact radius %v, expected %v", k, math.Hypot(x, y), d.root)
		}
		contacts[flank.slot] = point{x, y}
		filled[flank.slot] = true
	}
	for slot, ok := range filled {
		if !ok {
			return nil, nil, nil, fmt.Errorf("tooth %d has no root contact on side %d", slot/2, slot%2)
		}
	}
	return s, profile, contacts, nil
}

// closingRadius picks the radius of the arc closing an embedded tooth, so that
// neighbouring teeth stay apart outside the root disc.
func closingRadius(p Params, d dimensions) (float64, error) {
	teeth := float64(p.Teeth)
	beta := flankRotation(d.pitch, d.base, teeth, d.backlash)
	half := func(r float64) float64 {
		m := mirroredInvolute(d.base, r)
		at := rotate(m.x, m.y, beta)
		return math.Atan2(at.y, at.x)
	}
	limit := math.Pi / teeth
	if half(d.base) < limit {
		return d.base, nil
	}
	if h := half(d.root); h >= limit {
		return 0, fmt.Errorf("no closing radius: flanks still meet at the root circle (radius %v, half angle %v, limit %v)",
			d.root, h, limit)
	}
	lo, hi := d.base, d.root
	for range 200 {
		mid := (lo + hi) / 2
		if half(mid) > limit {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (hi + d.root) / 2, nil
}

func buildEmbeddedTooth(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, error) {
	rc, err := closingRadius(p, d)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: %w", err)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create embedded tooth sketch: %w", err)
	}
	center := s.Origin()
	left, right := sampleFlanks(d.pitch, d.base, rc, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
	leftPoints := make([]*sketch.Point, len(left))
	rightPoints := make([]*sketch.Point, len(right))
	for i := range left {
		rightPoints[i] = sketchcheck.DimensionPoint(s, right[i].x, right[i].y)
		if i == 0 || i == len(left)-1 {
			leftPoints[i] = sketchcheck.DimensionArcEnd(s, left[i].x, left[i].y)
			continue
		}
		leftPoints[i] = sketchcheck.DimensionPoint(s, left[i].x, left[i].y)
	}
	if _, err := s.CreateFitSpline(rightPoints...); err != nil {
		return nil, nil, fmt.Errorf("create embedded right flank spline: %w", err)
	}
	s.CreateArc(center, rightPoints[len(rightPoints)-1], leftPoints[len(leftPoints)-1])
	if _, err := s.CreateFitSpline(leftPoints...); err != nil {
		return nil, nil, fmt.Errorf("create embedded left flank spline: %w", err)
	}
	s.CreateArc(center, rightPoints[0], leftPoints[0])
	profile, err := solveOne(ctx, s, "embedded tooth")
	if err != nil {
		return nil, nil, err
	}
	if len(profile.Outer) != 4 {
		return nil, nil, fmt.Errorf("embedded tooth profile has %d curves, expected %d", len(profile.Outer), 4)
	}
	return s, profile, nil
}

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
		return nil, fmt.Errorf("bind root radius: %w", err)
	}
	profile, err := solveOne(ctx, s, "root disc")
	if err != nil {
		return nil, err
	}
	disc, err := decad.Extrude(r.doc, s, profile, r.extent).Do(ctx)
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
		return nil, fmt.Errorf("join teeth: %w", err)
	}
	if !body.IsSolid() {
		return nil, fmt.Errorf("join teeth: result is not solid")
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
			return nil, fmt.Errorf("cap chamfer: %w", err)
		}
	}
	if !body.IsSolid() {
		return nil, fmt.Errorf("finished gear is not solid")
	}
	return body, nil
}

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
	matches := func(at r3.Vec) bool {
		for _, root := range roots {
			delta := toWorld(frame, root).Add(at.Scale(-1))
			if math.Sqrt(delta.Dot(delta)) <= 1e-6 {
				return true
			}
		}
		return false
	}
	corners := make([]r3.Vec, 0, len(roots))
	for _, edge := range edges {
		// A root edge may start on either cap.
		if at := edge.Start().Position().Value; matches(at) {
			corners = append(corners, at)
		} else if at := edge.End().Position().Value; matches(at) {
			corners = append(corners, at)
		}
	}
	if len(corners) != len(roots) || len(corners) == 0 {
		return nil, fmt.Errorf("matched %d root edges, expected %d", len(corners), len(roots))
	}
	selection := decad.Edges(decad.ParallelTo(axis), decad.EndpointAt(corners[0]))
	for _, corner := range corners[1:] {
		selection = selection.Or(decad.ParallelTo(axis), decad.EndpointAt(corner))
	}
	out, err := decad.Fillet(body, selection.Exactly(len(corners)), radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("fillet %d root edges: %w", len(corners), err)
	}
	return out, nil
}

func filletEmbedded(ctx context.Context, body *decad.Body, frame r3.Frame,
	teeth int, radius units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.ParallelTo(frame.N()), decad.Concave()).Exactly(2 * teeth)
	out, err := decad.Fillet(body, selection, radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("fillet %d embedded root edges: %w", 2*teeth, err)
	}
	return out, nil
}

func buildBoreProfile(ctx context.Context, world *sketch.World, p Params,
	margin float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := defineParameters(world.Params(), p); err != nil {
		return nil, nil, fmt.Errorf("define bore parameters: %w", err)
	}
	frame, err := placement(p)
	if err != nil {
		return nil, nil, fmt.Errorf("bore placement: %w", err)
	}
	// The tool starts margin below the gear so it cuts through both caps.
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
		return nil, nil, fmt.Errorf("bind bore diameter: %w", err)
	}
	profile, err := solveOne(ctx, s, "bore")
	if err != nil {
		return nil, nil, err
	}
	return s, profile, nil
}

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
	out, err := decad.Cut(gear, tool).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("cut bore: %w", err)
	}
	return out, nil
}

// CutThroughBore cuts a centered bore of p.BoreDiameter millimeters through
// body, which must span the gear thickness from the placement plane. It writes
// the spur parameters of p into doc.
func CutThroughBore(ctx context.Context, doc *decad.Document, body *decad.Body,
	p Params) (*decad.Body, error) {
	if ctx == nil || doc == nil || body == nil {
		return nil, fmt.Errorf("cut through bore: context, document and body must not be nil")
	}
	if !(p.BoreDiameter > 0) {
		return nil, fmt.Errorf("cut through bore: bore_diameter %v must be greater than 0", p.BoreDiameter)
	}
	if err := defineParameters(doc.Params(), p); err != nil {
		return nil, fmt.Errorf("cut through bore: %w", err)
	}
	out, err := cutBore(ctx, doc, body, p)
	if err != nil {
		return nil, fmt.Errorf("cut through bore: %w", err)
	}
	return out, nil
}

func chamferCaps(ctx context.Context, gear *decad.Body, setback units.Value) (*decad.Body, error) {
	// Outer loops only, so bore rims stay sharp.
	selection := decad.Edges(decad.OuterLoopOf(decad.CapStart(gear))).Or(
		decad.OuterLoopOf(decad.CapEnd(gear)))
	out, err := decad.Chamfer(gear, selection, setback).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("chamfer outer caps: %w", err)
	}
	return out, nil
}

// ChamferOuterCaps chamfers the outer loop of both caps of gear with an equal
// setback of distance millimeters.
func ChamferOuterCaps(ctx context.Context, gear *decad.Body,
	distance float64) (*decad.Body, error) {
	if ctx == nil || gear == nil {
		return nil, fmt.Errorf("chamfer outer caps: context and body must not be nil")
	}
	if !(distance > 0) || math.IsInf(distance, 0) {
		return nil, fmt.Errorf("chamfer outer caps: distance %v must be positive and finite", distance)
	}
	return chamferCaps(ctx, gear, units.Millimeters(distance))
}
