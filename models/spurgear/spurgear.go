// Package spurgear builds cylindrical gears with straight involute teeth. Lengths
// are in millimeters and angles in radians.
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

// Params describes one spur gear. No zero field selects a default, except a nil
// Placement; start from DefaultParams.
type Params struct {
	// Module is the tooth module in millimeters.
	Module float64
	// Teeth is the tooth count.
	Teeth int
	// PressureAngle is the pressure angle in radians.
	PressureAngle float64
	// Thickness is the axial thickness in millimeters.
	Thickness float64
	// Samples is the number of spline fit points on each flank.
	Samples int
	// BoreDiameter is the centered through-bore diameter in millimeters. Zero
	// leaves the gear without a bore.
	BoreDiameter float64
	// CapChamfer is the equal-distance setback of the outer cap edges in
	// millimeters. Zero leaves them sharp.
	CapChamfer float64
	// Backlash is the circumferential tooth thinning at the pitch circle in
	// millimeters. Zero keeps the full half-pitch tooth; a negative value
	// thickens it.
	Backlash float64
	// Placement is the reference frame: its origin is the gear center on the
	// lower cap, its U axis passes through tooth zero and its normal is the gear
	// axis. Nil selects the world XY frame at the origin.
	Placement *r3.Frame
}

// DefaultParams returns a module 1 gear with 17 teeth, a 20 degree pressure
// angle, 10 mm thickness, 0.05 mm backlash, no bore and no chamfer.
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

// RejectPlacement returns an error naming model when Placement is set. Models
// that reuse Params without placement support call it.
func (p Params) RejectPlacement(model string) error {
	if p.Placement != nil {
		return fmt.Errorf("%s does not support Placement", model)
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

func validate(p Params) error {
	// Finiteness comes first because NaN passes every ordered comparison.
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
		return fmt.Errorf("pressure_angle %v must be between 0 and pi/2", p.PressureAngle)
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
		return fmt.Errorf("invalid placement %v: not a valid frame", *p.Placement)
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

// DefineParameters writes the gear parameter table of p into t without
// validating p.
func DefineParameters(t *param.Table, p Params) error {
	return defineParameters(t, p)
}

func readDimensions(doc *decad.Document) (dimensions, error) {
	var d dimensions
	for _, field := range []struct {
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
		v, err := doc.Param(field.name)
		if err != nil {
			return dimensions{}, fmt.Errorf("read parameter %s: %w", field.name, err)
		}
		*field.dst = v.Base()
	}
	return d, nil
}

// solveAndVerify solves s and requires it to be fully constrained.
func solveAndVerify(ctx context.Context, s *sketch.Sketch) error {
	if _, err := s.Solve(ctx); err != nil {
		return fmt.Errorf("solve sketch: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return fmt.Errorf("verify sketch: %w", err)
	}
	return nil
}

// singleProfile returns the only region of a solved sketch.
func singleProfile(s *sketch.Sketch) (*sketch.Profile, error) {
	profiles := s.Profiles()
	if len(profiles) != 1 {
		return nil, fmt.Errorf("got %d profiles, want 1", len(profiles))
	}
	if !profiles[0].Valid {
		return nil, fmt.Errorf("got an invalid profile, want a valid one")
	}
	return profiles[0], nil
}

func checkProfileArgs(ctx context.Context, world *sketch.World, plane *sketch.Plane) error {
	switch {
	case ctx == nil:
		return fmt.Errorf("context is nil")
	case world == nil:
		return fmt.Errorf("sketch world is nil")
	case plane == nil:
		return fmt.Errorf("sketch plane is nil")
	}
	return nil
}

// buildGearProfile draws the unfilleted outline of the whole gear and returns
// the right and left root contact of each tooth in ascending tooth order.
func buildGearProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions,
) (*sketch.Sketch, *sketch.Profile, []point, error) {
	return buildGearProfileTwisted(ctx, world, plane, p, d, 0)
}

// buildGearProfileTwisted is buildGearProfile with every tooth turned by an
// extra twist radians about the sketch origin.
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
	roots := make([]point, 0, 2*p.Teeth)
	var firstRightRoot, previousLeftRoot *sketch.Point
	for k := range p.Teeth {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash,
			p.Samples, toothAngle(p, k)+twist)
		pts := createToothPoints(s, d, left, right)
		roots = append(roots, rootContact(right[0], d), rootContact(left[0], d))
		if k == 0 {
			firstRightRoot = pts.rightRoot
		} else {
			s.CreateArc(s.Origin(), previousLeftRoot, pts.rightRoot)
		}
		if err := drawToothCurves(s, pts); err != nil {
			return nil, nil, nil, fmt.Errorf("gear outline tooth %d: %w", k, err)
		}
		previousLeftRoot = pts.leftRoot
	}
	s.CreateArc(s.Origin(), previousLeftRoot, firstRightRoot)
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, nil, fmt.Errorf("gear outline: %w", err)
	}
	profile, err := singleProfile(s)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("gear outline: %w", err)
	}
	if want := 6 * p.Teeth; len(profile.Outer) != want {
		return nil, nil, nil, fmt.Errorf("gear outline: got %d boundary curves, want %d", len(profile.Outer), want)
	}
	return s, profile, roots, nil
}

// buildEmbeddedProfile draws the outline of a gear whose flanks cross the root
// circle, as the union of the flanked regions and the root disc.
func buildEmbeddedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, twist float64,
) (*sketch.Sketch, *sketch.Profile, []point, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("embedded outline sketch: %w", err)
	}
	// Each spline maps to its contact slot, so the contacts do not depend on the
	// order in which the profile walks its boundary.
	slots := make(map[*sketch.FitSpline]int, 2*p.Teeth)
	for k := range p.Teeth {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash,
			p.Samples, toothAngle(p, k)+twist)
		rightPoints := make([]*sketch.Point, len(right))
		for i, pt := range right {
			rightPoints[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
		}
		leftPoints := make([]*sketch.Point, len(left))
		for i, pt := range left {
			if i == len(left)-1 {
				leftPoints[i] = sketchcheck.DimensionArcEnd(s, pt.x, pt.y)
				continue
			}
			leftPoints[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
		}
		rightSpline, err := s.CreateFitSpline(rightPoints...)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("embedded outline tooth %d right flank spline: %w", k, err)
		}
		s.CreateArc(s.Origin(), rightPoints[len(rightPoints)-1], leftPoints[len(leftPoints)-1])
		leftSpline, err := s.CreateFitSpline(leftPoints...)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("embedded outline tooth %d left flank spline: %w", k, err)
		}
		slots[rightSpline] = 2 * k
		slots[leftSpline] = 2*k + 1
	}
	circle := s.CreateCircle(s.Origin(), d.root)
	s.AddConstraint(sketch.NewRadius(circle, d.root))
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, nil, fmt.Errorf("embedded outline: %w", err)
	}
	regions := s.Profiles()
	if len(regions) == 0 {
		return nil, nil, nil, fmt.Errorf("embedded outline: got 0 regions, want at least 1")
	}
	indices := make([]int, len(regions))
	for i, region := range regions {
		if !region.Valid {
			return nil, nil, nil, fmt.Errorf("embedded outline: region %d of %d is invalid", i, len(regions))
		}
		indices[i] = i
	}
	profile, err := s.UnionProfiles(indices...)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("embedded outline union: %w", err)
	}
	if !profile.Valid || len(profile.Holes) != 0 {
		return nil, nil, nil, fmt.Errorf("embedded outline union: got valid=%t with %d holes, want valid with 0 holes",
			profile.Valid, len(profile.Holes))
	}
	// A root arc over the circle's seam arrives as two boundary curves.
	seams := 0
	for i, edge := range profile.Outer {
		previous := profile.Outer[(i+len(profile.Outer)-1)%len(profile.Outer)]
		if c, ok := edge.Entity.(*sketch.Circle); ok {
			if other, ok := previous.Entity.(*sketch.Circle); ok && other == c {
				seams++
			}
		}
	}
	if want := 4*p.Teeth + seams; len(profile.Outer) != want {
		return nil, nil, nil, fmt.Errorf("embedded outline: got %d boundary curves, want %d", len(profile.Outer), want)
	}
	contacts := make([]point, 2*p.Teeth)
	filled := make([]bool, 2*p.Teeth)
	count := 0
	for _, edge := range profile.Outer {
		flank, ok := edge.Entity.(*sketch.FitSpline)
		if !ok {
			continue
		}
		slot, known := slots[flank]
		if !known {
			return nil, nil, nil, fmt.Errorf("embedded outline: boundary spline is not a tooth flank")
		}
		if filled[slot] {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d has a repeated flank edge", slot/2)
		}
		if !edge.Partial || !edge.TExact {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d trim is not certified (partial=%t, exact=%t)",
				slot/2, edge.Partial, edge.TExact)
		}
		x, y := flank.Eval(edge.TStart)
		if radius := math.Hypot(x, y); math.Abs(radius-d.root) > 1e-8 {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d root contact radius %v, want %v",
				slot/2, radius, d.root)
		}
		contacts[slot] = point{x, y}
		filled[slot] = true
		count++
	}
	if count != len(contacts) {
		return nil, nil, nil, fmt.Errorf("embedded outline: got %d root contacts, want %d", count, len(contacts))
	}
	return s, profile, contacts, nil
}

// closingRadius returns the radius of the arc that closes an embedded tooth. It
// is the base radius when neighbouring flanks stay apart there, and otherwise
// lies inside the root disc above the radius where they meet.
func closingRadius(p Params, d dimensions) (float64, error) {
	teeth := float64(p.Teeth)
	halfAngle := func(r float64) float64 {
		pt := leftFlankPoint(d.pitch, d.base, r, teeth, d.backlash)
		return math.Atan2(pt.y, pt.x)
	}
	limit := math.Pi / teeth
	if halfAngle(d.base) < limit {
		return d.base, nil
	}
	if h := halfAngle(d.root); h >= limit {
		return 0, fmt.Errorf("adjacent teeth still meet at the root circle: half angle %v, limit %v", h, limit)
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
	return (hi + d.root) / 2, nil
}

// buildEmbeddedTooth draws the four-curve section of tooth zero for a gear whose
// flanks cross the root circle.
func buildEmbeddedTooth(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions,
) (*sketch.Sketch, *sketch.Profile, error) {
	rc, err := closingRadius(p, d)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth closing radius: %w", err)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, rc, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
	rightPoints := make([]*sketch.Point, len(right))
	for i, pt := range right {
		rightPoints[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
	}
	leftPoints := make([]*sketch.Point, len(left))
	for i, pt := range left {
		if i == 0 || i == len(left)-1 {
			leftPoints[i] = sketchcheck.DimensionArcEnd(s, pt.x, pt.y)
			continue
		}
		leftPoints[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
	}
	last := len(rightPoints) - 1
	if _, err := s.CreateFitSpline(rightPoints...); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth right flank spline: %w", err)
	}
	s.CreateArc(s.Origin(), rightPoints[last], leftPoints[last])
	if _, err := s.CreateFitSpline(leftPoints...); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth left flank spline: %w", err)
	}
	s.CreateArc(s.Origin(), rightPoints[0], leftPoints[0])
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: %w", err)
	}
	profile, err := singleProfile(s)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: %w", err)
	}
	if len(profile.Outer) != 4 {
		return nil, nil, fmt.Errorf("embedded tooth: got %d outer curves, want 4", len(profile.Outer))
	}
	return s, profile, nil
}

// BuildProfile draws the unfilleted outline of the whole gear on plane and
// returns the solved and verified sketch with its profile. The outline is
// centered on the sketch origin.
func BuildProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params,
) (*sketch.Sketch, *sketch.Profile, error) {
	if err := checkProfileArgs(ctx, world, plane); err != nil {
		return nil, nil, fmt.Errorf("build profile: %w", err)
	}
	if err := validate(p); err != nil {
		return nil, nil, fmt.Errorf("build profile: %w", err)
	}
	s, profile, _, err := buildGearProfile(ctx, world, plane, p, derive(p))
	if err != nil {
		return nil, nil, fmt.Errorf("build profile: %w", err)
	}
	return s, profile, nil
}

// BuildTwistedProfile is BuildProfile with every tooth turned by an extra twist
// radians about the sketch origin. It also returns the root contacts as {x, y}
// sketch coordinates in millimeters: the right and then the left contact of each
// tooth, in ascending tooth order.
func BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, twist float64,
) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	return Variant{}.BuildTwistedProfile(ctx, world, plane, p, twist)
}

// BuildTwistedProfile is the package BuildTwistedProfile with the dimensions
// changed by the variant's Define hook. It uses no other hook.
func (v Variant) BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, twist float64,
) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	if err := checkProfileArgs(ctx, world, plane); err != nil {
		return nil, nil, nil, fmt.Errorf("build twisted profile: %w", err)
	}
	if err := validate(p); err != nil {
		return nil, nil, nil, fmt.Errorf("build twisted profile: %w", err)
	}
	if !finite(twist) {
		return nil, nil, nil, fmt.Errorf("build twisted profile: twist %v must be finite", twist)
	}
	d, err := v.derive(p)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("build twisted profile: %w", err)
	}
	s, profile, roots, err := buildGearProfileTwisted(ctx, world, plane, p, d, twist)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("build twisted profile: %w", err)
	}
	return s, profile, pairs(roots), nil
}

// derive evaluates the dimensions with the variant's own definitions applied.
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

// Build adds one spur gear to doc and returns its solid body.
func Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	return Variant{}.Build(ctx, doc, p)
}

// Build adds one gear of this variant to doc and returns its solid body.
func (v Variant) Build(ctx context.Context, doc *decad.Document,
	p Params,
) (*decad.Body, error) {
	if ctx == nil {
		return nil, fmt.Errorf("build gear: context is nil")
	}
	if doc == nil {
		return nil, fmt.Errorf("build gear: document is nil")
	}
	if v.LocalBuild {
		return v.buildLocal(ctx, doc, p)
	}
	r, err := v.begin(ctx, doc, p)
	if err != nil {
		return nil, fmt.Errorf("build gear: %w", err)
	}
	return v.assemble(ctx, r)
}

// assemble builds the tooth and root disc, joins the patterned teeth to the disc
// and applies the finishing features.
func (v Variant) assemble(ctx context.Context, r *run) (*decad.Body, error) {
	tooth, err := v.tooth(ctx, r)
	if err != nil {
		return nil, fmt.Errorf("tooth: %w", err)
	}
	s, err := r.world.CreateSketch(r.lower)
	if err != nil {
		return nil, fmt.Errorf("root disc sketch: %w", err)
	}
	circle := s.CreateCircle(s.Origin(), r.d.root)
	radius := sketch.NewRadius(circle, r.d.root)
	s.AddConstraint(radius)
	if err := s.Bind(radius, r.world.Params(), "root_radius"); err != nil {
		return nil, fmt.Errorf("bind root_radius: %w", err)
	}
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, fmt.Errorf("root disc: %w", err)
	}
	profile, err := singleProfile(s)
	if err != nil {
		return nil, fmt.Errorf("root disc: %w", err)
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
		return nil, fmt.Errorf("join teeth: result is not solid, want a solid")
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
			return nil, fmt.Errorf("finish gear: %w", err)
		}
	}
	if !body.IsSolid() {
		return nil, fmt.Errorf("finished gear is not solid, want a solid")
	}
	return body, nil
}

// filletRoots rounds the ordinary gear's root edges with a radius in
// millimeters.
func filletRoots(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point,
	radius float64,
) (*decad.Body, error) {
	return filletRootsValue(ctx, body, frame, roots, units.Millimeters(radius))
}

// filletRootsValue rounds the axial edges that stand on the saved root contacts.
func filletRootsValue(ctx context.Context, body *decad.Body, frame r3.Frame,
	roots []point, radius units.Value,
) (*decad.Body, error) {
	axis := frame.N()
	edges, err := decad.Edges(decad.ParallelTo(axis)).SelectEdges(body)
	if err != nil {
		return nil, fmt.Errorf("select axial edges: %w", err)
	}
	onRoot := func(at r3.Vec) bool {
		for _, root := range roots {
			want := toWorld(frame, root)
			dx, dy, dz := at.X-want.X, at.Y-want.Y, at.Z-want.Z
			if math.Sqrt(dx*dx+dy*dy+dz*dz) <= 1e-6 {
				return true
			}
		}
		return false
	}
	// An axial edge may run in either direction, so test both of its ends.
	corners := make([]r3.Vec, 0, len(roots))
	for _, edge := range edges {
		if at := edge.Start().Position().Value; onRoot(at) {
			corners = append(corners, at)
			continue
		}
		if at := edge.End().Position().Value; onRoot(at) {
			corners = append(corners, at)
		}
	}
	if len(corners) != len(roots) || len(corners) == 0 {
		return nil, fmt.Errorf("match root edges: got %d, want %d", len(corners), len(roots))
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

// filletEmbedded rounds the concave axial edges of an embedded gear.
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

// buildBoreProfile draws the bore circle on a plane margin millimeters below the
// gear's lower cap.
func buildBoreProfile(ctx context.Context, world *sketch.World, p Params,
	margin float64,
) (*sketch.Sketch, *sketch.Profile, error) {
	if err := defineParameters(world.Params(), p); err != nil {
		return nil, nil, fmt.Errorf("bore parameters: %w", err)
	}
	f, err := placement(p)
	if err != nil {
		return nil, nil, fmt.Errorf("bore placement: %w", err)
	}
	// The tool starts below the lower cap so that it cuts through both caps.
	below, err := shifted(f, -margin)
	if err != nil {
		return nil, nil, fmt.Errorf("bore frame: %w", err)
	}
	plane, err := world.CreatePlaneFromFrame(below)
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
		return nil, nil, fmt.Errorf("bind bore_diameter: %w", err)
	}
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("bore profile: %w", err)
	}
	profile, err := singleProfile(s)
	if err != nil {
		return nil, nil, fmt.Errorf("bore profile: %w", err)
	}
	return s, profile, nil
}

// cutBore cuts the bore using the document's existing parameter table.
func cutBore(ctx context.Context, doc *decad.Document, gear *decad.Body, p Params) (*decad.Body, error) {
	margin, err := doc.Param("tool_margin")
	if err != nil {
		return nil, fmt.Errorf("read parameter tool_margin: %w", err)
	}
	s, profile, err := buildBoreProfile(ctx, sketch.NewWorld(), p, margin.Base())
	if err != nil {
		return nil, fmt.Errorf("bore tool profile: %w", err)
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

// CutThroughBore cuts a centered through-bore of p.BoreDiameter millimeters from
// a body that spans the gear thickness. It writes the gear parameter table of p
// into doc.
func CutThroughBore(ctx context.Context, doc *decad.Document, body *decad.Body,
	p Params,
) (*decad.Body, error) {
	switch {
	case ctx == nil:
		return nil, fmt.Errorf("cut through bore: context is nil")
	case doc == nil:
		return nil, fmt.Errorf("cut through bore: document is nil")
	case body == nil:
		return nil, fmt.Errorf("cut through bore: body is nil")
	case !(p.BoreDiameter > 0):
		return nil, fmt.Errorf("cut through bore: bore_diameter %v must be positive", p.BoreDiameter)
	}
	if err := defineParameters(doc.Params(), p); err != nil {
		return nil, fmt.Errorf("cut through bore parameters: %w", err)
	}
	cut, err := cutBore(ctx, doc, body, p)
	if err != nil {
		return nil, fmt.Errorf("cut through bore: %w", err)
	}
	return cut, nil
}

// chamferCaps chamfers the outer loop of both caps, leaving bore rims sharp.
func chamferCaps(ctx context.Context, gear *decad.Body, setback units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.OuterLoopOf(decad.CapStart(gear))).Or(
		decad.OuterLoopOf(decad.CapEnd(gear)))
	body, err := decad.Chamfer(gear, selection, setback).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("chamfer outer caps: %w", err)
	}
	return body, nil
}

// ChamferOuterCaps chamfers the outer loop of both caps of gear by distance
// millimeters.
func ChamferOuterCaps(ctx context.Context, gear *decad.Body,
	distance float64,
) (*decad.Body, error) {
	switch {
	case ctx == nil:
		return nil, fmt.Errorf("chamfer outer caps: context is nil")
	case gear == nil:
		return nil, fmt.Errorf("chamfer outer caps: body is nil")
	case distance <= 0 || !finite(distance):
		return nil, fmt.Errorf("chamfer outer caps: distance %v must be positive and finite", distance)
	}
	return chamferCaps(ctx, gear, units.Millimeters(distance))
}
