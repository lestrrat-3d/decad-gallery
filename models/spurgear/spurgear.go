// Package spurgear builds involute spur gears as Decad solids. Lengths are in millimeters and
// angles in radians.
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

// Params describes one spur gear. Zero fields are not defaults; start from DefaultParams.
type Params struct {
	// Module is the tooth module in millimeters.
	Module float64
	// Teeth is the tooth count.
	Teeth int
	// PressureAngle is the pressure angle in radians.
	PressureAngle float64
	// Thickness is the axial thickness in millimeters.
	Thickness float64
	// Samples is the number of fit points per flank.
	Samples int
	// BoreDiameter is the centered through-bore diameter in millimeters; zero omits the bore.
	BoreDiameter float64
	// CapChamfer is the outer cap setback in millimeters; zero omits the chamfer.
	CapChamfer float64
	// Backlash is the tooth thinning at the pitch circle in millimeters. Zero keeps the full
	// half-pitch tooth; a negative value thickens it.
	Backlash float64
	// Placement is the reference point and plane; nil selects the world XY frame at the origin.
	Placement *r3.Frame
}

// DefaultParams returns the default gear: module 1, 17 teeth, 20 degree pressure angle, 10 mm thick.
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

// RejectPlacement returns an error naming model when Placement is set.
func (p Params) RejectPlacement(model string) error {
	if p.Placement != nil {
		return fmt.Errorf("%s does not support Placement", model)
	}
	return nil
}

// stageError wraps err with the stage that produced it.
func stageError(stage string, err error) error {
	return fmt.Errorf("%s: %w", stage, err)
}

func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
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

// validate applies the input checks shared by the build and profile APIs.
func validate(p Params) error {
	// Finiteness comes first because a NaN passes every ordering comparison.
	for _, item := range []struct {
		name  string
		value float64
	}{
		{"module", p.Module},
		{"thickness", p.Thickness},
		{"pressure_angle", p.PressureAngle},
		{"bore_diameter", p.BoreDiameter},
		{"cap_chamfer", p.CapChamfer},
	} {
		if !finite(item.value) {
			return fmt.Errorf("%s %v must be finite", item.name, item.value)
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
		return fmt.Errorf("pressure_angle %v must be between 0 and pi/2", p.PressureAngle)
	}
	if p.BoreDiameter < 0 {
		return fmt.Errorf("bore_diameter %v must not be negative", p.BoreDiameter)
	}
	if p.CapChamfer < 0 {
		return fmt.Errorf("cap_chamfer %v must not be negative", p.CapChamfer)
	}
	if !finite(p.Backlash) || math.Abs(p.Backlash) > p.Module/2 {
		return fmt.Errorf("backlash %v must be finite with magnitude at most module/2 (%v)", p.Backlash, p.Module/2)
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
		return fmt.Errorf("bore_diameter %v must be less than the root diameter %v", p.BoreDiameter, 2*d.root)
	}
	if !finite(d.fillet) {
		return fmt.Errorf("fillet radius %v must be finite", d.fillet)
	}
	return nil
}

// defineParameters writes the gear's parameter table.
func defineParameters(t *param.Table, p Params) error {
	if err := t.SetValue("module", units.Millimeters(p.Module)); err != nil {
		return stageError("parameter module", err)
	}
	if err := t.SetNumber("teeth", float64(p.Teeth)); err != nil {
		return stageError("parameter teeth", err)
	}
	if err := t.SetValue("pressure_angle", units.Radians(p.PressureAngle)); err != nil {
		return stageError("parameter pressure_angle", err)
	}
	if err := t.SetValue("thickness", units.Millimeters(p.Thickness)); err != nil {
		return stageError("parameter thickness", err)
	}
	if err := t.SetNumber("samples", float64(p.Samples)); err != nil {
		return stageError("parameter samples", err)
	}
	if err := t.SetValue("bore_diameter", units.Millimeters(p.BoreDiameter)); err != nil {
		return stageError("parameter bore_diameter", err)
	}
	if err := t.SetValue("cap_chamfer", units.Millimeters(p.CapChamfer)); err != nil {
		return stageError("parameter cap_chamfer", err)
	}
	if err := t.SetValue("backlash", units.Millimeters(p.Backlash)); err != nil {
		return stageError("parameter backlash", err)
	}
	if err := t.SetExpr("tool_margin", "1", units.Millimeter); err != nil {
		return stageError("parameter tool_margin", err)
	}
	if err := t.SetExpr("pitch_radius", "module * teeth / 2", units.Millimeter); err != nil {
		return stageError("parameter pitch_radius", err)
	}
	if err := t.SetExpr("base_radius", "pitch_radius * cos(pressure_angle)", units.Millimeter); err != nil {
		return stageError("parameter base_radius", err)
	}
	if err := t.SetExpr("root_radius", "(module * teeth - 2.5 * module) / 2", units.Millimeter); err != nil {
		return stageError("parameter root_radius", err)
	}
	if err := t.SetExpr("tip_radius", "(module * teeth + 2 * module) / 2", units.Millimeter); err != nil {
		return stageError("parameter tip_radius", err)
	}
	if err := t.SetExpr("involute_angle", "tan(pressure_angle) - deg(pressure_angle) * pi / 180", units.One); err != nil {
		return stageError("parameter involute_angle", err)
	}
	if err := t.SetExpr("fillet_radius", "0.9 * root_radius * (pi / teeth - 2 * involute_angle) / 2", units.Millimeter); err != nil {
		return stageError("parameter fillet_radius", err)
	}
	if err := t.SetExpr("bore_tool_length", "thickness + 2 * tool_margin", units.Millimeter); err != nil {
		return stageError("parameter bore_tool_length", err)
	}
	return nil
}

// DefineParameters writes the parameter table of p into t. It does not validate p.
func DefineParameters(t *param.Table, p Params) error {
	return defineParameters(t, p)
}

// InvoluteFlanks returns the left and right flanks, in that order, each sampled from the base
// radius to the tip radius and turned by angle radians. It applies no backlash, and
// effectiveTeeth is used unrounded. Radii are in millimeters.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64) ([][2]float64, [][2]float64, error) {
	for _, item := range []struct {
		name  string
		value float64
	}{
		{"pitch", pitch}, {"base", base}, {"tip", tip}, {"effective teeth", effectiveTeeth}, {"angle", angle},
	} {
		if !finite(item.value) {
			return nil, nil, fmt.Errorf("involute flanks: %s %v must be finite", item.name, item.value)
		}
	}
	switch {
	case base <= 0:
		return nil, nil, fmt.Errorf("involute flanks: base %v must be positive", base)
	case pitch <= base:
		return nil, nil, fmt.Errorf("involute flanks: pitch %v must exceed base %v", pitch, base)
	case tip <= pitch:
		return nil, nil, fmt.Errorf("involute flanks: tip %v must exceed pitch %v", tip, pitch)
	case effectiveTeeth <= 0:
		return nil, nil, fmt.Errorf("involute flanks: effective teeth %v must be positive", effectiveTeeth)
	case samples < 3:
		return nil, nil, fmt.Errorf("involute flanks: samples %d must be at least 3", samples)
	}
	left, right := sampleFlanks(pitch, base, base, tip, effectiveTeeth, 0, samples, angle)
	return pairs(left), pairs(right), nil
}

func pairs(points []point) [][2]float64 {
	out := make([][2]float64, len(points))
	for i, q := range points {
		out[i] = [2]float64{q.x, q.y}
	}
	return out
}

// solve solves and verifies s.
func solve(ctx context.Context, s *sketch.Sketch, stage string) error {
	if _, err := s.Solve(ctx); err != nil {
		return stageError(stage+" solve", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return stageError(stage+" verification", err)
	}
	return nil
}

// solveOneProfile solves and verifies s and returns its single valid profile.
func solveOneProfile(ctx context.Context, s *sketch.Sketch, stage string) (*sketch.Profile, error) {
	if err := solve(ctx, s, stage); err != nil {
		return nil, err
	}
	profiles := s.Profiles()
	if len(profiles) != 1 || !profiles[0].Valid {
		return nil, fmt.Errorf("%s: %d profiles, expected 1 valid profile", stage, len(profiles))
	}
	return profiles[0], nil
}

// buildGearProfile draws the unfilleted outline of the whole gear and returns its root contacts,
// right then left for each tooth in ascending order.
func buildGearProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, []point, error) {
	return buildGearProfileTwisted(ctx, world, plane, p, d, 0)
}

// buildGearProfileTwisted is buildGearProfile with every tooth turned by an extra twist radians.
func buildGearProfileTwisted(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	if d.base < d.root {
		return buildEmbeddedOutline(ctx, world, plane, p, d, twist)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, stageError("create gear sketch", err)
	}
	center := s.Origin()
	var roots []point
	var firstRightRoot, previousLeftRoot *sketch.Point
	for k := range p.Teeth {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash,
			p.Samples, toothAngle(p, k)+twist)
		last := p.Samples - 1
		rightPoints := make([]*sketch.Point, p.Samples)
		leftPoints := make([]*sketch.Point, p.Samples)
		for i, q := range right {
			rightPoints[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
		}
		for i, q := range left {
			if i == last {
				leftPoints[i] = sketchcheck.DimensionArcEnd(s, q.x, q.y)
				continue
			}
			leftPoints[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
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
			return nil, nil, nil, stageError(fmt.Sprintf("tooth %d right flank spline", k), err)
		}
		s.CreateArc(center, rightPoints[last], leftPoints[last])
		if _, err := s.CreateFitSpline(leftPoints...); err != nil {
			return nil, nil, nil, stageError(fmt.Sprintf("tooth %d left flank spline", k), err)
		}
		s.CreateLine(leftPoints[0], leftRoot)
		previousLeftRoot = leftRoot
	}
	s.CreateArc(center, previousLeftRoot, firstRightRoot)
	profile, err := solveOneProfile(ctx, s, "gear outline")
	if err != nil {
		return nil, nil, nil, err
	}
	if len(profile.Outer) != 6*p.Teeth {
		return nil, nil, nil, fmt.Errorf("gear outline: %d boundary curves, expected %d", len(profile.Outer), 6*p.Teeth)
	}
	return s, profile, roots, nil
}

// buildEmbeddedOutline draws the whole outline when the flanks cross the root circle.
func buildEmbeddedOutline(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, stageError("create embedded gear sketch", err)
	}
	center := s.Origin()
	type flankID struct {
		slot  int
		tooth int
	}
	flanks := map[*sketch.FitSpline]flankID{}
	for k := range p.Teeth {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash,
			p.Samples, toothAngle(p, k)+twist)
		last := p.Samples - 1
		rightPoints := make([]*sketch.Point, p.Samples)
		leftPoints := make([]*sketch.Point, p.Samples)
		for i, q := range right {
			rightPoints[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
		}
		for i, q := range left {
			if i == last {
				leftPoints[i] = sketchcheck.DimensionArcEnd(s, q.x, q.y)
				continue
			}
			leftPoints[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
		}
		rightSpline, err := s.CreateFitSpline(rightPoints...)
		if err != nil {
			return nil, nil, nil, stageError(fmt.Sprintf("tooth %d right flank spline", k), err)
		}
		s.CreateArc(center, rightPoints[last], leftPoints[last])
		leftSpline, err := s.CreateFitSpline(leftPoints...)
		if err != nil {
			return nil, nil, nil, stageError(fmt.Sprintf("tooth %d left flank spline", k), err)
		}
		flanks[rightSpline] = flankID{slot: 2 * k, tooth: k}
		flanks[leftSpline] = flankID{slot: 2*k + 1, tooth: k}
	}
	circle := s.CreateCircle(center, d.root)
	s.AddConstraint(sketch.NewRadius(circle, d.root))
	if err := solve(ctx, s, "embedded gear outline"); err != nil {
		return nil, nil, nil, err
	}
	regions := s.Profiles()
	if len(regions) == 0 {
		return nil, nil, nil, fmt.Errorf("embedded gear outline: no regions")
	}
	indices := make([]int, len(regions))
	for i, region := range regions {
		if !region.Valid {
			return nil, nil, nil, fmt.Errorf("embedded gear outline: region %d of %d is invalid", i, len(regions))
		}
		indices[i] = i
	}
	profile, err := s.UnionProfiles(indices...)
	if err != nil {
		return nil, nil, nil, stageError("embedded gear outline union", err)
	}
	if !profile.Valid || len(profile.Holes) != 0 {
		return nil, nil, nil, fmt.Errorf("embedded gear outline: union valid=%t with %d holes, expected a valid hole-free region",
			profile.Valid, len(profile.Holes))
	}
	// The union splits a root arc that runs over the root circle's seam.
	splits := 0
	for i, edge := range profile.Outer {
		previous := profile.Outer[(i+len(profile.Outer)-1)%len(profile.Outer)]
		current, ok := edge.Entity.(*sketch.Circle)
		before, okBefore := previous.Entity.(*sketch.Circle)
		if ok && okBefore && current == before {
			splits++
		}
	}
	if want := 4*p.Teeth + splits; len(profile.Outer) != want {
		return nil, nil, nil, fmt.Errorf("embedded gear outline: %d boundary curves, expected %d", len(profile.Outer), want)
	}
	roots := make([]point, 2*p.Teeth)
	filled := make([]bool, 2*p.Teeth)
	for _, edge := range profile.Outer {
		spline, ok := edge.Entity.(*sketch.FitSpline)
		if !ok {
			continue
		}
		id, known := flanks[spline]
		if !known {
			return nil, nil, nil, fmt.Errorf("embedded gear outline: unknown flank edge")
		}
		if !edge.Partial || !edge.TExact {
			return nil, nil, nil, fmt.Errorf("embedded gear outline: tooth %d flank trim is not certified", id.tooth)
		}
		if filled[id.slot] {
			return nil, nil, nil, fmt.Errorf("embedded gear outline: tooth %d has a duplicate flank edge", id.tooth)
		}
		x, y := spline.Eval(edge.TStart)
		if off := math.Abs(math.Hypot(x, y) - d.root); off > 1e-8 {
			return nil, nil, nil, fmt.Errorf("embedded gear outline: tooth %d root contact is %v off the root circle", id.tooth, off)
		}
		roots[id.slot] = point{x, y}
		filled[id.slot] = true
	}
	for slot, ok := range filled {
		if !ok {
			return nil, nil, nil, fmt.Errorf("embedded gear outline: tooth %d is missing a root contact", slot/2)
		}
	}
	return s, profile, roots, nil
}

// closingRadius returns the radius of the arc that closes an embedded tooth.
func closingRadius(p Params, d dimensions) (float64, error) {
	beta := flankRotation(d.pitch, d.base, float64(p.Teeth), d.backlash)
	half := func(r float64) float64 {
		in := involutePoint(d.base, r)
		q := rotate(in.x, -in.y, beta)
		return math.Atan2(q.y, q.x)
	}
	limit := math.Pi / float64(p.Teeth)
	if half(d.base) < limit {
		return d.base, nil
	}
	if h := half(d.root); h >= limit {
		return 0, fmt.Errorf("adjacent teeth meet at the root circle (half angle %v, limit %v)", h, limit)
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

// buildEmbeddedTooth draws the natural tooth whose flanks cross the root circle.
func buildEmbeddedTooth(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, error) {
	rc, err := closingRadius(p, d)
	if err != nil {
		return nil, nil, stageError("embedded tooth closing radius", err)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, stageError("create embedded tooth sketch", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, rc, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
	center := s.Origin()
	last := p.Samples - 1
	rightPoints := make([]*sketch.Point, p.Samples)
	leftPoints := make([]*sketch.Point, p.Samples)
	for i, q := range right {
		rightPoints[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	for i, q := range left {
		if i == 0 || i == last {
			leftPoints[i] = sketchcheck.DimensionArcEnd(s, q.x, q.y)
			continue
		}
		leftPoints[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
	}
	if _, err := s.CreateFitSpline(rightPoints...); err != nil {
		return nil, nil, stageError("embedded tooth right flank spline", err)
	}
	s.CreateArc(center, rightPoints[last], leftPoints[last])
	if _, err := s.CreateFitSpline(leftPoints...); err != nil {
		return nil, nil, stageError("embedded tooth left flank spline", err)
	}
	s.CreateArc(center, rightPoints[0], leftPoints[0])
	profile, err := solveOneProfile(ctx, s, "embedded tooth")
	if err != nil {
		return nil, nil, err
	}
	if len(profile.Outer) != 4 {
		return nil, nil, fmt.Errorf("embedded tooth: %d outer curves, expected 4", len(profile.Outer))
	}
	return s, profile, nil
}

// BuildProfile draws the unfilleted outline of the whole gear on plane and returns the solved,
// verified sketch and profile.
func BuildProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params) (*sketch.Sketch, *sketch.Profile, error) {
	if ctx == nil || world == nil || plane == nil {
		return nil, nil, fmt.Errorf("gear profile: context, world and plane must not be nil")
	}
	if err := validate(p); err != nil {
		return nil, nil, stageError("gear profile", err)
	}
	s, profile, _, err := buildGearProfile(ctx, world, plane, p, derive(p))
	if err != nil {
		return nil, nil, stageError("gear profile", err)
	}
	return s, profile, nil
}

// BuildTwistedProfile is BuildProfile with every tooth turned by twist radians in sketch
// coordinates. It also returns the root contacts: the right then the left contact of each tooth,
// in ascending tooth order.
func BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, twist float64) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	return Variant{}.BuildTwistedProfile(ctx, world, plane, p, twist)
}

// derive evaluates the dimensions with the variant's extra parameters applied.
func (v Variant) derive(p Params) (dimensions, error) {
	doc := decad.New()
	if err := defineParameters(doc.Params(), p); err != nil {
		return dimensions{}, err
	}
	if v.Define != nil {
		if err := v.Define(doc.Params()); err != nil {
			return dimensions{}, stageError("variant parameters", err)
		}
	}
	return readDimensions(doc)
}

// BuildTwistedProfile is the package BuildTwistedProfile with the variant's parameters applied.
func (v Variant) BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, twist float64) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	if ctx == nil || world == nil || plane == nil {
		return nil, nil, nil, fmt.Errorf("gear profile: context, world and plane must not be nil")
	}
	if err := validate(p); err != nil {
		return nil, nil, nil, stageError("gear profile", err)
	}
	if !finite(twist) {
		return nil, nil, nil, fmt.Errorf("gear profile: twist %v must be finite", twist)
	}
	d, err := v.derive(p)
	if err != nil {
		return nil, nil, nil, stageError("gear profile", err)
	}
	s, profile, roots, err := buildGearProfileTwisted(ctx, world, plane, p, d, twist)
	if err != nil {
		return nil, nil, nil, stageError("gear profile", err)
	}
	return s, profile, pairs(roots), nil
}

// Build adds one spur gear body to doc and returns it.
func Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	return Variant{}.Build(ctx, doc, p)
}

// Build adds one gear of this variant to doc and returns it.
func (v Variant) Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	if ctx == nil || doc == nil {
		return nil, fmt.Errorf("build gear: context and document must not be nil")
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

// assemble builds the tooth and root disc, joins them and applies the finishing features.
func (v Variant) assemble(ctx context.Context, r *run) (*decad.Body, error) {
	tooth, err := v.tooth(ctx, r)
	if err != nil {
		return nil, stageError("tooth", err)
	}
	s, err := r.world.CreateSketch(r.lower)
	if err != nil {
		return nil, stageError("create root disc sketch", err)
	}
	circle := s.CreateCircle(s.Origin(), r.d.root)
	radius := sketch.NewRadius(circle, r.d.root)
	s.AddConstraint(radius)
	if err := s.Bind(radius, r.world.Params(), "root_radius"); err != nil {
		return nil, stageError("bind root disc radius", err)
	}
	profile, err := solveOneProfile(ctx, s, "root disc")
	if err != nil {
		return nil, err
	}
	disc, err := decad.Extrude(r.doc, s, profile, r.extent).Do(ctx)
	if err != nil {
		return nil, stageError("extrude root disc", err)
	}
	copies, err := decad.PatternCopies(tooth, decad.CircularPattern{
		Center: r.frame.Origin(), Axis: r.frame.N(), Count: r.teeth,
	}).Do(ctx)
	if err != nil {
		return nil, stageError("pattern teeth", err)
	}
	body, err := decad.Union(append([]*decad.Body{disc, tooth}, copies...)...).Do(ctx)
	if err != nil {
		return nil, stageError("join teeth", err)
	}
	if !body.IsSolid() {
		return nil, fmt.Errorf("join teeth: result is not a solid")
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
			return nil, stageError("bore", err)
		}
	}
	if r.p.CapChamfer > 0 {
		setback, err := r.doc.Param("cap_chamfer")
		if err != nil {
			return nil, stageError("read parameter cap_chamfer", err)
		}
		body, err = chamferCaps(ctx, body, setback)
		if err != nil {
			return nil, err
		}
	}
	if !body.IsSolid() {
		return nil, fmt.Errorf("finished gear is not a solid")
	}
	return body, nil
}

// filletRoots fillets the axial edges of an ordinary gear at the saved root contacts.
func filletRoots(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point,
	radius float64) (*decad.Body, error) {
	return filletRootsValue(ctx, body, frame, roots, units.Millimeters(radius))
}

func filletRootsValue(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point,
	radius units.Value) (*decad.Body, error) {
	axis := frame.N()
	edges, err := decad.Edges(decad.ParallelTo(axis)).SelectEdges(body)
	if err != nil {
		return nil, stageError("select axial edges", err)
	}
	match := func(position r3.Vec) bool {
		for _, root := range roots {
			if toWorld(frame, root).Sub(position).Len() <= 1e-6 {
				return true
			}
		}
		return false
	}
	var corners []r3.Vec
	for _, edge := range edges {
		// Either end may be the one on the lower cap.
		if start := edge.Start().Position().Value; match(start) {
			corners = append(corners, start)
		} else if end := edge.End().Position().Value; match(end) {
			corners = append(corners, end)
		}
	}
	if len(corners) != len(roots) || len(corners) == 0 {
		return nil, fmt.Errorf("root edges: matched %d, expected %d", len(corners), len(roots))
	}
	selection := decad.Edges(decad.ParallelTo(axis), decad.EndpointAt(corners[0]))
	for _, corner := range corners[1:] {
		selection = selection.Or(decad.ParallelTo(axis), decad.EndpointAt(corner))
	}
	result, err := decad.Fillet(body, selection.Exactly(len(corners)), radius).Do(ctx)
	if err != nil {
		return nil, stageError("fillet root edges", err)
	}
	return result, nil
}

// filletEmbedded fillets the concave axial edges of an embedded gear.
func filletEmbedded(ctx context.Context, body *decad.Body, frame r3.Frame, teeth int,
	radius units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.ParallelTo(frame.N()), decad.Concave()).Exactly(2 * teeth)
	result, err := decad.Fillet(body, selection, radius).Do(ctx)
	if err != nil {
		return nil, stageError(fmt.Sprintf("fillet %d embedded root edges", 2*teeth), err)
	}
	return result, nil
}

// buildBoreProfile draws the bore circle margin millimeters below the gear's lower cap.
func buildBoreProfile(ctx context.Context, world *sketch.World, p Params,
	margin float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := defineParameters(world.Params(), p); err != nil {
		return nil, nil, stageError("bore parameters", err)
	}
	f, err := placement(p)
	if err != nil {
		return nil, nil, stageError("bore placement", err)
	}
	// The margin starts the tool below the lower cap so the cut passes through both caps.
	below, err := shifted(f, -margin)
	if err != nil {
		return nil, nil, stageError("bore frame", err)
	}
	plane, err := world.CreatePlaneFromFrame(below)
	if err != nil {
		return nil, nil, stageError("bore plane", err)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, stageError("create bore sketch", err)
	}
	circle := s.CreateCircle(s.Origin(), p.BoreDiameter/2)
	diameter := sketch.NewDiameter(circle, p.BoreDiameter)
	s.AddConstraint(diameter)
	if err := s.Bind(diameter, world.Params(), "bore_diameter"); err != nil {
		return nil, nil, stageError("bind bore diameter", err)
	}
	profile, err := solveOneProfile(ctx, s, "bore")
	if err != nil {
		return nil, nil, err
	}
	return s, profile, nil
}

// cutBore cuts the through-bore using the document's existing parameter table.
func cutBore(ctx context.Context, doc *decad.Document, gear *decad.Body, p Params) (*decad.Body, error) {
	margin, err := doc.Param("tool_margin")
	if err != nil {
		return nil, stageError("read parameter tool_margin", err)
	}
	s, profile, err := buildBoreProfile(ctx, sketch.NewWorld(), p, margin.Base())
	if err != nil {
		return nil, stageError("bore profile", err)
	}
	length, err := doc.Param("bore_tool_length")
	if err != nil {
		return nil, stageError("read parameter bore_tool_length", err)
	}
	tool, err := decad.Extrude(doc, s, profile, decad.Distance{D: length, Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, stageError("extrude bore tool", err)
	}
	result, err := decad.Cut(gear, tool).Do(ctx)
	if err != nil {
		return nil, stageError("cut bore", err)
	}
	return result, nil
}

// CutThroughBore cuts a centered bore of p.BoreDiameter through body, which must span the
// placed gear's thickness.
func CutThroughBore(ctx context.Context, doc *decad.Document, body *decad.Body,
	p Params) (*decad.Body, error) {
	if ctx == nil || doc == nil || body == nil {
		return nil, fmt.Errorf("through bore: context, document and body must not be nil")
	}
	if !(p.BoreDiameter > 0) {
		return nil, fmt.Errorf("through bore: bore_diameter %v must be positive", p.BoreDiameter)
	}
	if err := defineParameters(doc.Params(), p); err != nil {
		return nil, stageError("through bore parameters", err)
	}
	result, err := cutBore(ctx, doc, body, p)
	if err != nil {
		return nil, stageError("through bore", err)
	}
	return result, nil
}

// chamferCaps chamfers both outer cap loops by setback, leaving bore rims sharp.
func chamferCaps(ctx context.Context, gear *decad.Body, setback units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.OuterLoopOf(decad.CapStart(gear))).Or(decad.OuterLoopOf(decad.CapEnd(gear)))
	result, err := decad.Chamfer(gear, selection, setback).Do(ctx)
	if err != nil {
		return nil, stageError("chamfer outer caps", err)
	}
	return result, nil
}

// ChamferOuterCaps chamfers both outer cap loops of gear by distance millimeters.
func ChamferOuterCaps(ctx context.Context, gear *decad.Body,
	distance float64) (*decad.Body, error) {
	if ctx == nil || gear == nil {
		return nil, fmt.Errorf("chamfer outer caps: context and body must not be nil")
	}
	if !finite(distance) || distance <= 0 {
		return nil, fmt.Errorf("chamfer outer caps: distance %v must be positive and finite", distance)
	}
	return chamferCaps(ctx, gear, units.Millimeters(distance))
}
