// Package spurgear builds straight involute spur gears with Decad. Lengths are
// in millimeters and angles are in radians.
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

// Params describes one spur gear. Start from DefaultParams; zero fields are not
// replaced by defaults, except that a nil Placement selects the world frame.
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
	// BoreDiameter is the diameter in millimeters of the centered through-bore.
	// Zero omits the bore.
	BoreDiameter float64
	// CapChamfer is the equal-distance setback in millimeters of the outer cap
	// chamfer. Zero omits the chamfer.
	CapChamfer float64
	// Backlash is the circumferential tooth thinning in millimeters at the pitch
	// circle. A positive value thins the tooth, zero keeps the full half-pitch
	// tooth and a negative value thickens it.
	Backlash float64
	// Placement gives the reference point (its origin) and the reference plane
	// of the gear; the gear axis runs along its normal. Nil selects the world XY
	// frame at the origin.
	Placement *r3.Frame
}

// DefaultParams returns a module 1, 17 tooth gear, 10 mm thick, without bore or
// chamfer, with 0.05 mm backlash.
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

// RejectPlacement returns an error naming model when p has a Placement. Models
// that reuse Params without placement support call it.
func (p Params) RejectPlacement(model string) error {
	if p.Placement != nil {
		return fmt.Errorf("%s does not support Placement", model)
	}
	return nil
}

// Build adds one spur gear to doc and returns its solid body.
func Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	return Variant{}.Build(ctx, doc, p)
}

// Build adds one gear of this variant to doc and returns its solid body.
func (v Variant) Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	if ctx == nil {
		return nil, errors.New("build: context is nil")
	}
	if doc == nil {
		return nil, errors.New("build: document is nil")
	}
	if v.LocalBuild {
		return v.buildLocal(ctx, doc, p)
	}
	r, err := v.begin(ctx, doc, p)
	if err != nil {
		return nil, fmt.Errorf("build: %w", err)
	}
	return v.assemble(ctx, r)
}

// assemble joins the root disc and the patterned tooth, then finishes the gear.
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
		return nil, fmt.Errorf("root disc radius binding: %w", err)
	}
	if err := solveSketch(ctx, s); err != nil {
		return nil, fmt.Errorf("root disc: %w", err)
	}
	profile, err := onlyProfile(s)
	if err != nil {
		return nil, fmt.Errorf("root disc: %w", err)
	}
	disc, err := decad.Extrude(r.doc, s, profile, r.extent).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("root disc extrusion: %w", err)
	}

	copies, err := decad.PatternCopies(tooth, decad.CircularPattern{
		Center: r.frame.Origin(),
		Axis:   r.frame.N(),
		Count:  r.teeth,
	}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("tooth pattern: %w", err)
	}
	body, err := decad.Union(append([]*decad.Body{disc, tooth}, copies...)...).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("tooth join: %w", err)
	}
	if !body.IsSolid() {
		return nil, errors.New("tooth join: result is not solid")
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
		return nil, errors.New("final gear: result is not solid")
	}
	return body, nil
}

// validate applies the input checks and limits to p.
func validate(p Params) error {
	// NaN passes every ordered comparison, so finiteness is checked first.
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
		return fmt.Errorf("pressure_angle %v must be between 0 and pi/2", p.PressureAngle)
	}
	if p.BoreDiameter < 0 {
		return fmt.Errorf("bore_diameter %v must not be negative", p.BoreDiameter)
	}
	if p.CapChamfer < 0 {
		return fmt.Errorf("cap_chamfer %v must not be negative", p.CapChamfer)
	}
	if !finite(p.Backlash) || math.Abs(p.Backlash) > p.Module/2 {
		return fmt.Errorf("backlash %v must be finite and at most module/2 (%v) in magnitude", p.Backlash, p.Module/2)
	}
	if p.Placement != nil && !p.Placement.IsValid() {
		return fmt.Errorf("placement %v is not a valid frame", *p.Placement)
	}
	d := derive(p)
	if d.root <= 0 {
		return fmt.Errorf("root radius %v must be greater than 0", d.root)
	}
	if d.base <= 0 {
		return fmt.Errorf("base radius %v must be greater than 0", d.base)
	}
	if d.tip <= d.base {
		return fmt.Errorf("tip radius %v must be greater than base radius %v", d.tip, d.base)
	}
	if p.BoreDiameter >= 2*d.root {
		return fmt.Errorf("bore_diameter %v must be less than the root diameter %v", p.BoreDiameter, 2*d.root)
	}
	if !finite(d.fillet) {
		return fmt.Errorf("fillet radius %v must be finite", d.fillet)
	}
	return nil
}

// defineParameters writes the parameter table of p into t.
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

// placement returns the gear's reference frame.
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

// toWorld maps a sketch coordinate of frame f to world space.
func toWorld(f r3.Frame, xy point) r3.Vec {
	return f.Origin().Add(f.U().Scale(xy.x)).Add(f.V().Scale(xy.y))
}

// checkProfileArguments rejects nil arguments of the profile builders.
func checkProfileArguments(ctx context.Context, world *sketch.World, plane *sketch.Plane) error {
	if ctx == nil {
		return errors.New("context is nil")
	}
	if world == nil {
		return errors.New("world is nil")
	}
	if plane == nil {
		return errors.New("plane is nil")
	}
	return nil
}

// solveSketch solves s and requires it to be fully constrained.
func solveSketch(ctx context.Context, s *sketch.Sketch) error {
	if _, err := s.Solve(ctx); err != nil {
		return fmt.Errorf("solve: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return fmt.Errorf("verify: %w", err)
	}
	return nil
}

// onlyProfile returns the single valid region of a solved sketch.
func onlyProfile(s *sketch.Sketch) (*sketch.Profile, error) {
	profiles := s.Profiles()
	if len(profiles) != 1 {
		return nil, fmt.Errorf("got %d profiles, expected 1", len(profiles))
	}
	if !profiles[0].Valid {
		return nil, errors.New("profile is not valid")
	}
	return profiles[0], nil
}

// singleProfile solves s and returns its only region, which must have the given
// number of outer curves.
func singleProfile(ctx context.Context, s *sketch.Sketch, curves int) (*sketch.Profile, error) {
	if err := solveSketch(ctx, s); err != nil {
		return nil, err
	}
	profile, err := onlyProfile(s)
	if err != nil {
		return nil, err
	}
	if len(profile.Outer) != curves {
		return nil, fmt.Errorf("got %d boundary curves, expected %d", len(profile.Outer), curves)
	}
	return profile, nil
}

// BuildProfile draws the unfilleted outline of the whole gear on plane and
// returns the solved, verified sketch with its profile.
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
// by an extra twist radians about the sketch origin. It also returns the 2N root
// contacts in sketch coordinates: the right and then the left contact of each
// tooth, in ascending tooth order.
func BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, twist float64) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	return Variant{}.BuildTwistedProfile(ctx, world, plane, p, twist)
}

// BuildTwistedProfile is the package function of the same name with this
// variant's parameter definitions applied to the dimensions. Its root contacts
// are ordered right then left for each tooth, in ascending tooth order.
func (v Variant) BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, twist float64) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	if err := checkProfileArguments(ctx, world, plane); err != nil {
		return nil, nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	if !finite(twist) {
		return nil, nil, nil, fmt.Errorf("gear profile: twist %v must be finite", twist)
	}
	if err := validate(p); err != nil {
		return nil, nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	// derive already names the gear profile stage in its errors.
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

// derive evaluates the dimensions with the variant's parameter definitions.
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

// buildGearProfile draws the whole outline and returns its root contacts.
func buildGearProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, []point, error) {
	return buildGearProfileTwisted(ctx, world, plane, p, d, 0)
}

// buildGearProfileTwisted draws the whole outline with every tooth turned by
// twist radians.
func buildGearProfileTwisted(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	if d.base < d.root {
		return buildEmbeddedOutline(ctx, world, plane, p, d, twist)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("outline sketch: %w", err)
	}
	roots := make([]point, 0, 2*p.Teeth)
	var firstRight, previousLeft *sketch.Point
	for k := range p.Teeth {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash,
			p.Samples, toothAngle(p, k)+twist)
		tooth := createToothPoints(s, d, left, right)
		roots = append(roots, tooth.rightAt, tooth.leftAt)
		if k == 0 {
			firstRight = tooth.rightRoot
		} else {
			s.CreateArc(s.Origin(), previousLeft, tooth.rightRoot)
		}
		if err := drawToothSides(s, tooth); err != nil {
			return nil, nil, nil, fmt.Errorf("tooth %d: %w", k, err)
		}
		previousLeft = tooth.leftRoot
	}
	s.CreateArc(s.Origin(), previousLeft, firstRight)
	profile, err := singleProfile(ctx, s, 6*p.Teeth)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("outline: %w", err)
	}
	return s, profile, roots, nil
}

// buildEmbeddedOutline draws the whole outline of a gear whose flanks cross the
// root circle.
func buildEmbeddedOutline(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("embedded outline sketch: %w", err)
	}
	// A slot is 2k for the right flank of tooth k and 2k+1 for its left flank.
	// Trimmed edges are matched by spline identity, not by traversal order.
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
		rightFlank, err := s.CreateFitSpline(rightPoints...)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("tooth %d right flank spline: %w", k, err)
		}
		s.CreateArc(s.Origin(), rightPoints[len(rightPoints)-1], leftPoints[len(leftPoints)-1])
		leftFlank, err := s.CreateFitSpline(leftPoints...)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("tooth %d left flank spline: %w", k, err)
		}
		slots[rightFlank] = 2 * k
		slots[leftFlank] = 2*k + 1
	}
	circle := s.CreateCircle(s.Origin(), d.root)
	s.AddConstraint(sketch.NewRadius(circle, d.root))
	if err := solveSketch(ctx, s); err != nil {
		return nil, nil, nil, fmt.Errorf("embedded outline: %w", err)
	}

	regions := s.Profiles()
	if len(regions) == 0 {
		return nil, nil, nil, errors.New("embedded outline: no regions")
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
		return nil, nil, nil, fmt.Errorf("embedded outline union: %w", err)
	}
	if !profile.Valid {
		return nil, nil, nil, errors.New("embedded outline: joined profile is not valid")
	}
	if len(profile.Holes) != 0 {
		return nil, nil, nil, fmt.Errorf("embedded outline: got %d holes, expected 0", len(profile.Holes))
	}
	// The root circle's seam splits an arc that crosses it into two edges.
	seams := 0
	for i, edge := range profile.Outer {
		previous := profile.Outer[(i+len(profile.Outer)-1)%len(profile.Outer)]
		current, ok := edge.Entity.(*sketch.Circle)
		if !ok {
			continue
		}
		if before, ok := previous.Entity.(*sketch.Circle); ok && before == current {
			seams++
		}
	}
	if want := 4*p.Teeth + seams; len(profile.Outer) != want {
		return nil, nil, nil, fmt.Errorf("embedded outline: got %d boundary curves, expected %d", len(profile.Outer), want)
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
			return nil, nil, nil, errors.New("embedded outline: unknown flank edge")
		}
		if !edge.Partial || !edge.TExact {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d flank trim is not certified (partial %t, exact %t)",
				slot/2, edge.Partial, edge.TExact)
		}
		if filled[slot] {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d has a duplicate flank edge", slot/2)
		}
		// The flank runs base to tip, so its trim start is the root contact.
		x, y := flank.Eval(edge.TStart)
		if miss := math.Abs(math.Hypot(x, y) - d.root); !(miss <= 1e-8) {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d root contact misses the root circle by %v", slot/2, miss)
		}
		contacts[slot] = point{x, y}
		filled[slot] = true
	}
	for slot, ok := range filled {
		if !ok {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d is missing a root contact", slot/2)
		}
	}
	return s, profile, contacts, nil
}

// closingRadius returns the radius of the arc that closes an embedded tooth.
func closingRadius(p Params, d dimensions) (float64, error) {
	teeth := float64(p.Teeth)
	beta := flankRotation(d.pitch, d.base, teeth, d.backlash)
	halfAngle := func(r float64) float64 {
		raw := mirroredInvolute(d.base, r)
		flank := rotate(raw.x, raw.y, beta)
		return math.Atan2(flank.y, flank.x)
	}
	limit := math.Pi / teeth
	if halfAngle(d.base) < limit {
		return d.base, nil
	}
	if h := halfAngle(d.root); h >= limit {
		return 0, fmt.Errorf("neighbouring flanks still meet at the root circle (half angle %v, limit %v)", h, limit)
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

// buildEmbeddedTooth draws the four-curve tooth of an embedded gear at angle 0.
func buildEmbeddedTooth(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, error) {
	start, err := closingRadius(p, d)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth closing radius: %w", err)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, start, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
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
	if _, err := s.CreateFitSpline(rightPoints...); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth right flank spline: %w", err)
	}
	s.CreateArc(s.Origin(), rightPoints[len(rightPoints)-1], leftPoints[len(leftPoints)-1])
	if _, err := s.CreateFitSpline(leftPoints...); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth left flank spline: %w", err)
	}
	s.CreateArc(s.Origin(), rightPoints[0], leftPoints[0])
	profile, err := singleProfile(ctx, s, 4)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: %w", err)
	}
	return s, profile, nil
}

// filletRoots fillets the ordinary root edges with a radius in millimeters.
func filletRoots(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point,
	radius float64) (*decad.Body, error) {
	return filletRootsValue(ctx, body, frame, roots, units.Millimeters(radius))
}

// filletRootsValue fillets the axial edges that stand on the saved root contacts.
func filletRootsValue(ctx context.Context, body *decad.Body, frame r3.Frame,
	roots []point, radius units.Value) (*decad.Body, error) {
	axis := frame.N()
	edges, err := decad.Edges(decad.ParallelTo(axis)).SelectEdges(body)
	if err != nil {
		return nil, fmt.Errorf("select axial edges: %w", err)
	}
	atRoot := func(position r3.Vec) bool {
		for _, root := range roots {
			if toWorld(frame, root).Sub(position).Len() <= 1e-6 {
				return true
			}
		}
		return false
	}
	corners := make([]r3.Vec, 0, len(roots))
	for _, edge := range edges {
		// An axial edge may run either way, so both ends are candidates.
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
		return nil, fmt.Errorf("matched %d root edges, expected %d", len(corners), len(roots))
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

// buildBoreProfile draws the bore circle margin millimeters below the gear.
func buildBoreProfile(ctx context.Context, world *sketch.World, p Params,
	margin float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := defineParameters(world.Params(), p); err != nil {
		return nil, nil, fmt.Errorf("bore parameters: %w", err)
	}
	base, err := placement(p)
	if err != nil {
		return nil, nil, fmt.Errorf("bore placement: %w", err)
	}
	// The tool starts below the lower cap so that it cuts through both caps.
	frame, err := shifted(base, -margin)
	if err != nil {
		return nil, nil, fmt.Errorf("bore frame: %w", err)
	}
	plane, err := world.CreatePlaneFromFrame(frame)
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
	if err := solveSketch(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("bore profile: %w", err)
	}
	profile, err := onlyProfile(s)
	if err != nil {
		return nil, nil, fmt.Errorf("bore profile: %w", err)
	}
	return s, profile, nil
}

// cutBore cuts the through-bore using the document's existing parameter table.
func cutBore(ctx context.Context, doc *decad.Document, gear *decad.Body, p Params) (*decad.Body, error) {
	margin, err := doc.Param("tool_margin")
	if err != nil {
		return nil, fmt.Errorf("read parameter tool_margin: %w", err)
	}
	s, profile, err := buildBoreProfile(ctx, sketch.NewWorld(), p, margin.Base())
	if err != nil {
		return nil, fmt.Errorf("bore tool: %w", err)
	}
	length, err := doc.Param("bore_tool_length")
	if err != nil {
		return nil, fmt.Errorf("read parameter bore_tool_length: %w", err)
	}
	tool, err := decad.Extrude(doc, s, profile, decad.Distance{D: length, Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("bore tool extrusion: %w", err)
	}
	body, err := decad.Cut(gear, tool).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("bore cut: %w", err)
	}
	return body, nil
}

// CutThroughBore cuts a centered bore of p.BoreDiameter millimeters through
// body, which must span from the reference plane of p up to p.Thickness. It
// writes the spur parameter table into doc.
func CutThroughBore(ctx context.Context, doc *decad.Document, body *decad.Body,
	p Params) (*decad.Body, error) {
	if ctx == nil {
		return nil, errors.New("through bore: context is nil")
	}
	if doc == nil {
		return nil, errors.New("through bore: document is nil")
	}
	if body == nil {
		return nil, errors.New("through bore: body is nil")
	}
	if !(p.BoreDiameter > 0) {
		return nil, fmt.Errorf("through bore: bore_diameter %v must be greater than 0", p.BoreDiameter)
	}
	if err := defineParameters(doc.Params(), p); err != nil {
		return nil, fmt.Errorf("through bore parameters: %w", err)
	}
	cut, err := cutBore(ctx, doc, body, p)
	if err != nil {
		return nil, fmt.Errorf("through bore: %w", err)
	}
	return cut, nil
}

// chamferCaps chamfers the outer loops of both caps. Bore rims stay sharp.
func chamferCaps(ctx context.Context, gear *decad.Body, setback units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.OuterLoopOf(decad.CapStart(gear))).Or(
		decad.OuterLoopOf(decad.CapEnd(gear)))
	body, err := decad.Chamfer(gear, selection, setback).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("chamfer outer caps: %w", err)
	}
	return body, nil
}

// ChamferOuterCaps chamfers the outer loops of both caps of gear with an equal
// setback of distance millimeters and returns the new body.
func ChamferOuterCaps(ctx context.Context, gear *decad.Body,
	distance float64) (*decad.Body, error) {
	if ctx == nil {
		return nil, errors.New("outer cap chamfer: context is nil")
	}
	if gear == nil {
		return nil, errors.New("outer cap chamfer: body is nil")
	}
	if !finite(distance) || distance <= 0 {
		return nil, fmt.Errorf("outer cap chamfer: distance %v must be finite and greater than 0", distance)
	}
	body, err := chamferCaps(ctx, gear, units.Millimeters(distance))
	if err != nil {
		return nil, fmt.Errorf("outer cap chamfer: %w", err)
	}
	return body, nil
}
