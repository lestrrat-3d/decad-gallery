// Package spurgear builds a cylindrical gear with straight involute teeth.
//
// All lengths are in millimeters and all angles in radians. The gear is
// anchored by one r3.Frame: its origin is the reference point on the gear axis,
// its U and V axes span the reference plane that carries the lower cap, and
// its normal U x V is the axis direction. The upper cap lies Thickness above
// the lower cap along the normal. Tooth zero is centered on U. A nil
// Params.Placement selects the world frame, so the axis is world +Z and the
// caps lie at z=0 and z=Thickness.
//
// The gear is one root disc plus one tooth repeated Teeth times by a circular
// pattern and joined in one union. When the base circle lies inside the root
// circle (an embedded gear) the tooth flanks cross the root circle and the
// union trims them. Root fillets, a through-bore and outer-cap chamfers are
// applied to the joined solid in that order. The package also exposes the
// planar whole-gear outline, a twisted outline, a single ordinary tooth
// section and the raw involute flank samples so that lofted gear models can
// share the construction.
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

// Params are the spur gear inputs. Lengths are in millimeters and angles in
// radians. Zero fields are not default requests: start from DefaultParams.
// A nil Placement is the one exception and selects the world frame.
type Params struct {
	// Module is the tooth module in millimeters.
	Module float64
	// Teeth is the tooth count, at least 3.
	Teeth int
	// PressureAngle is the pressure angle in radians, strictly between 0 and pi/2.
	PressureAngle float64
	// Thickness is the axial thickness in millimeters.
	Thickness float64
	// Samples is the number of fit points per flank, at least 3.
	Samples int
	// BoreDiameter is the diameter in millimeters of the centered through-bore.
	// Zero omits the bore.
	BoreDiameter float64
	// CapChamfer is the equal-distance setback in millimeters of the outer cap
	// loops. Zero omits the chamfer.
	CapChamfer float64
	// Backlash is the circumferential tooth thinning in millimeters at the
	// pitch circle. Zero keeps the full half-pitch tooth, a positive value
	// thins the tooth and a negative value thickens it. Its magnitude is at
	// most Module/2.
	Backlash float64
	// Placement is the reference point and plane of the gear. Nil selects the
	// world XY frame at the origin.
	Placement *r3.Frame
}

// DefaultParams returns the default gear: module 1 mm, 17 teeth, a 20 degree
// pressure angle, 10 mm thick, 15 samples per flank, no bore, no chamfer, a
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

// RejectPlacement returns an error naming model when p has a Placement. Gear
// models that reuse Params without placement support call it so a placement
// is never silently ignored.
func (p Params) RejectPlacement(model string) error {
	if p.Placement != nil {
		return fmt.Errorf("%s does not support Placement", model)
	}
	return nil
}

// placement returns the placement frame of p, or the world XY frame at the
// origin when none is set.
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

// toWorld maps a frame-local coordinate pair to its world position.
func toWorld(f r3.Frame, xy point) r3.Vec {
	return f.Origin().Add(f.U().Scale(xy.x)).Add(f.V().Scale(xy.y))
}

// validate applies the input checks and limits shared by Build and the
// profile builders. Finiteness is checked first for every field that feeds a
// range comparison, because a NaN passes every <= and < test.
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
	if p.PressureAngle <= 0 || p.PressureAngle >= math.Pi/2 {
		return fmt.Errorf("pressure_angle %v must be greater than 0 and less than pi/2", p.PressureAngle)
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
		return fmt.Errorf("backlash %v must not exceed module/2 = %v in magnitude", p.Backlash, p.Module/2)
	}
	if p.Placement != nil && !p.Placement.IsValid() {
		return fmt.Errorf("placement %v is not a valid frame", *p.Placement)
	}
	d := derive(p)
	if d == (dimensions{}) {
		return fmt.Errorf("derived dimensions for module %v, teeth %d and pressure_angle %v could not be evaluated",
			p.Module, p.Teeth, p.PressureAngle)
	}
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
		return fmt.Errorf("bore_diameter %v must be less than twice root_radius %v", p.BoreDiameter, d.root)
	}
	if math.IsNaN(d.fillet) || math.IsInf(d.fillet, 0) {
		return fmt.Errorf("fillet_radius %v must be finite", d.fillet)
	}
	return nil
}

// Build builds the gear into doc and returns its solid body.
func Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	return Variant{}.Build(ctx, doc, p)
}

// Build builds the gear into doc and returns its solid body. A local build
// constructs the gear at the world origin and places the finished body;
// otherwise the gear is built directly on the placement frame.
func (v Variant) Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	if ctx == nil {
		return nil, errors.New("build spur gear: nil context")
	}
	if doc == nil {
		return nil, errors.New("build spur gear: nil document")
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

// assemble builds tooth zero, the root disc, the pattern and join, then the
// root fillet, bore and cap chamfer, all on the prepared run. The document's
// parameter table is used as it stands so variant expressions stay intact.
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
	body, err := decad.Union(append([]*decad.Body{disc, tooth}, copies...)...).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("join disc and teeth: %w", err)
	}
	if !body.IsSolid() {
		return nil, errors.New("join disc and teeth: result is not a solid")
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
			return nil, fmt.Errorf("read parameter cap_chamfer: %w", err)
		}
		body, err = chamferCaps(ctx, body, setback)
		if err != nil {
			return nil, fmt.Errorf("cap chamfer: %w", err)
		}
	}
	if !body.IsSolid() {
		return nil, errors.New("finished gear is not a solid")
	}
	return body, nil
}

// buildRootDisc extrudes the root-circle disc on the lower plane through the
// gear thickness. The circle radius is bound to the root_radius parameter.
func buildRootDisc(ctx context.Context, r *run) (*decad.Body, error) {
	s, err := r.world.CreateSketch(r.lower)
	if err != nil {
		return nil, fmt.Errorf("root disc: create sketch: %w", err)
	}
	circle := s.CreateCircle(s.Origin(), r.d.root)
	radius := sketch.NewRadius(circle, r.d.root)
	s.AddConstraint(radius)
	if err := s.Bind(radius, r.world.Params(), "root_radius"); err != nil {
		return nil, fmt.Errorf("root disc: bind radius: %w", err)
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
		return nil, fmt.Errorf("root disc: extrude: %w", err)
	}
	return disc, nil
}

// solveAndVerify solves s and requires it to be fully constrained with no
// redundant constraints or conflicts and a passing verification report.
func solveAndVerify(ctx context.Context, s *sketch.Sketch) error {
	if _, err := s.Solve(ctx); err != nil {
		return fmt.Errorf("solve sketch: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return fmt.Errorf("verify sketch: %w", err)
	}
	return nil
}

// singleProfile returns the one valid profile of the solved sketch s.
func singleProfile(s *sketch.Sketch) (*sketch.Profile, error) {
	profiles := s.Profiles()
	if len(profiles) != 1 {
		return nil, fmt.Errorf("sketch has %d profiles, expected 1", len(profiles))
	}
	if !profiles[0].Valid {
		return nil, errors.New("sketch profile is not valid")
	}
	return profiles[0], nil
}

// BuildProfile draws the unfilleted outline of the whole gear on plane and
// returns the solved, verified sketch and its profile. It serves both the
// ordinary and the embedded branch. The sketch origin is the gear center.
func BuildProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params) (*sketch.Sketch, *sketch.Profile, error) {
	if err := profileGuards(ctx, world, plane, p); err != nil {
		return nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	s, profile, _, err := buildGearProfile(ctx, world, plane, p, derive(p))
	if err != nil {
		return nil, nil, err
	}
	return s, profile, nil
}

// BuildTwistedProfile draws the whole-gear outline with every tooth turned by
// an extra twist radians counter-clockwise about the sketch origin, in sketch
// coordinates rather than by turning the plane. It also returns the 2N root
// contacts as [x, y] millimeter pairs in sketch coordinates: the right root
// then the left root of each tooth, in ascending tooth order. A twist of zero
// gives the outline of BuildProfile. In the embedded branch the contacts are
// the trimmed root-circle points of the flank splines.
func BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, twist float64) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	if err := profileGuards(ctx, world, plane, p); err != nil {
		return nil, nil, nil, fmt.Errorf("twisted gear profile: %w", err)
	}
	if math.IsNaN(twist) || math.IsInf(twist, 0) {
		return nil, nil, nil, fmt.Errorf("twisted gear profile: twist %v must be finite", twist)
	}
	s, profile, roots, err := buildGearProfileTwisted(ctx, world, plane, p, derive(p), twist)
	if err != nil {
		return nil, nil, nil, err
	}
	contacts := make([][2]float64, len(roots))
	for i, root := range roots {
		contacts[i] = [2]float64{root.x, root.y}
	}
	return s, profile, contacts, nil
}

// profileGuards checks the arguments shared by the two profile APIs.
func profileGuards(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params) error {
	if ctx == nil {
		return errors.New("nil context")
	}
	if world == nil {
		return errors.New("nil world")
	}
	if plane == nil {
		return errors.New("nil plane")
	}
	if err := validate(p); err != nil {
		return fmt.Errorf("validate: %w", err)
	}
	return nil
}

// DefineParameters writes the spur gear parameter table of p into t so a
// model that builds its gears without Build still records them. It does not
// validate p.
func DefineParameters(t *param.Table, p Params) error {
	return defineParameters(t, p)
}

// buildGearProfile draws the untwisted whole-gear outline.
func buildGearProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, []point, error) {
	return buildGearProfileTwisted(ctx, world, plane, p, d, 0)
}

// buildGearProfileTwisted draws the whole-gear outline with each tooth at
// angle toothAngle(p, k) + twist, dispatching on the base and root radii.
func buildGearProfileTwisted(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	if d.base < d.root {
		return buildEmbeddedOutline(ctx, world, plane, p, d, twist)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("gear outline: create sketch: %w", err)
	}
	center := s.Origin()
	roots := make([]point, 0, 2*p.Teeth)
	var firstRightRoot, lastLeftRoot *sketch.Point
	for k := 0; k < p.Teeth; k++ {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash,
			p.Samples, toothAngle(p, k)+twist)
		rightPoints, leftPoints := addFlankPoints(s, right, left)
		rightRoot, leftRoot := addRootPoints(s, right[0], left[0], d)
		roots = append(roots, rootContact(right[0], d), rootContact(left[0], d))
		if k == 0 {
			firstRightRoot = rightRoot
		} else {
			s.CreateArc(center, lastLeftRoot, rightRoot)
		}
		if err := drawTooth(s, center, k, rightRoot, rightPoints, leftPoints, leftRoot); err != nil {
			return nil, nil, nil, fmt.Errorf("gear outline: %w", err)
		}
		lastLeftRoot = leftRoot
	}
	s.CreateArc(center, lastLeftRoot, firstRightRoot)
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, nil, fmt.Errorf("gear outline: %w", err)
	}
	profile, err := singleProfile(s)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("gear outline: %w", err)
	}
	if want := 6 * p.Teeth; len(profile.Outer) != want {
		return nil, nil, nil, fmt.Errorf("gear outline: profile has %d boundary curves, expected %d",
			len(profile.Outer), want)
	}
	return s, profile, roots, nil
}

// flankSlot names one flank spline of the embedded outline.
type flankSlot struct {
	tooth int
	left  bool
}

// buildEmbeddedOutline draws the whole-gear outline of an embedded gear: every
// tooth's two full flank splines and tip arc plus one root circle, with all
// bounded regions united into one hole-free profile. The root contacts are the
// certified native trim points of each flank at the root circle, indexed
// 2*tooth for the right flank and 2*tooth+1 for the left.
func buildEmbeddedOutline(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("embedded outline: create sketch: %w", err)
	}
	center := s.Origin()
	slots := make(map[*sketch.FitSpline]flankSlot, 2*p.Teeth)
	for k := 0; k < p.Teeth; k++ {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash,
			p.Samples, toothAngle(p, k)+twist)
		rightPoints, leftPoints := addFlankPoints(s, right, left)
		rightSpline, err := s.CreateFitSpline(rightPoints...)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d: right flank spline: %w", k, err)
		}
		last := p.Samples - 1
		s.CreateArc(center, rightPoints[last], leftPoints[last])
		leftSpline, err := s.CreateFitSpline(leftPoints...)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d: left flank spline: %w", k, err)
		}
		slots[rightSpline] = flankSlot{tooth: k}
		slots[leftSpline] = flankSlot{tooth: k, left: true}
	}
	circle := s.CreateCircle(center, d.root)
	s.AddConstraint(sketch.NewRadius(circle, d.root))
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, nil, fmt.Errorf("embedded outline: %w", err)
	}
	profiles := s.Profiles()
	if len(profiles) == 0 {
		return nil, nil, nil, errors.New("embedded outline: sketch has no bounded region")
	}
	indices := make([]int, len(profiles))
	for i, region := range profiles {
		if !region.Valid {
			return nil, nil, nil, fmt.Errorf("embedded outline: region %d is not valid", i)
		}
		indices[i] = i
	}
	profile, err := s.UnionProfiles(indices...)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("embedded outline: union regions: %w", err)
	}
	if !profile.Valid {
		return nil, nil, nil, errors.New("embedded outline: united profile is not valid")
	}
	if len(profile.Holes) != 0 {
		return nil, nil, nil, fmt.Errorf("embedded outline: united profile has %d holes", len(profile.Holes))
	}
	if want := 4 * p.Teeth; len(profile.Outer) != want {
		return nil, nil, nil, fmt.Errorf("embedded outline: profile has %d boundary curves, expected %d",
			len(profile.Outer), want)
	}
	contacts := make([]point, 2*p.Teeth)
	filled := make([]bool, 2*p.Teeth)
	for _, edge := range profile.Outer {
		spline, ok := edge.Entity.(*sketch.FitSpline)
		if !ok {
			continue
		}
		slot, known := slots[spline]
		if !known {
			return nil, nil, nil, errors.New("embedded outline: boundary spline matches no flank")
		}
		index := 2 * slot.tooth
		if slot.left {
			index++
		}
		if !edge.Partial || !edge.TExact {
			return nil, nil, nil, fmt.Errorf(
				"embedded outline: tooth %d: root trim of the flank spline is not certified", slot.tooth)
		}
		if filled[index] {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d: duplicate flank edge", slot.tooth)
		}
		// The trim parameter is native to the spline: evaluate the spline
		// there rather than rebuilding the intersection from polyline points.
		x, y := spline.Eval(edge.TStart)
		if math.Abs(math.Hypot(x, y)-d.root) > 1e-8 {
			return nil, nil, nil, fmt.Errorf(
				"embedded outline: tooth %d: trim contact radius %v differs from root_radius %v",
				slot.tooth, math.Hypot(x, y), d.root)
		}
		contacts[index] = point{x, y}
		filled[index] = true
	}
	for i, ok := range filled {
		if !ok {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d: missing root contact", i/2)
		}
	}
	return s, profile, contacts, nil
}

// closingRadius returns the radius Rc at which an embedded tooth section is
// closed by an arc about the gear axis. Adjacent teeth stay apart at radius r
// only while flankAngle(r) < pi/teeth; flankAngle falls as r grows.
func closingRadius(p Params, d dimensions) (float64, error) {
	teeth := float64(p.Teeth)
	limit := math.Pi / teeth
	half := func(r float64) float64 {
		return flankAngle(d.pitch, d.base, teeth, d.backlash, r)
	}
	if half(d.base) < limit {
		return d.base, nil
	}
	if half(d.root) >= limit {
		return 0, fmt.Errorf("no closing radius: flank half-angle %v at root circle radius %v is not below pi/teeth = %v",
			half(d.root), d.root, limit)
	}
	lo, hi := d.base, d.root
	for i := 0; i < 200; i++ {
		mid := (lo + hi) / 2
		if half(mid) > limit {
			lo = mid
		} else {
			hi = mid
		}
	}
	// hi is the end where neighbouring flanks stay apart; stay strictly
	// inside the root disc by closing halfway to the root circle.
	return (hi + d.root) / 2, nil
}

// buildEmbeddedTooth draws one natural tooth of an embedded gear: the right
// flank spline from the closing radius to the tip, the tip arc, the left flank
// spline back, and the closing arc about the gear axis. The flanks cross the
// root circle; the union with the root disc trims them.
func buildEmbeddedTooth(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, error) {
	closing, err := closingRadius(p, d)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: closing radius: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, closing, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: create sketch: %w", err)
	}
	center := s.Origin()
	rightPoints := make([]*sketch.Point, len(right))
	leftPoints := make([]*sketch.Point, len(left))
	for i, pt := range right {
		rightPoints[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
	}
	for i, pt := range left {
		if i == 0 || i == len(left)-1 {
			leftPoints[i] = sketchcheck.DimensionArcEnd(s, pt.x, pt.y)
			continue
		}
		leftPoints[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
	}
	last := len(rightPoints) - 1
	if _, err := s.CreateFitSpline(rightPoints...); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: right flank spline: %w", err)
	}
	s.CreateArc(center, rightPoints[last], leftPoints[last])
	if _, err := s.CreateFitSpline(leftPoints...); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: left flank spline: %w", err)
	}
	s.CreateArc(center, rightPoints[0], leftPoints[0])
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: %w", err)
	}
	profile, err := singleProfile(s)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: %w", err)
	}
	if len(profile.Outer) != 4 {
		return nil, nil, fmt.Errorf("embedded tooth: profile has %d outer curves, expected 4", len(profile.Outer))
	}
	return s, profile, nil
}

// filletRoots fillets the ordinary root edges that start or end on the saved
// root contacts. It wraps radius, in millimeters, as a length.
func filletRoots(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point,
	radius float64) (*decad.Body, error) {
	return filletRootsValue(ctx, body, frame, roots, units.Millimeters(radius))
}

// filletRootsValue fillets exactly the axial edges of body that have an
// endpoint on one of the saved lower-cap root contacts, expressed in the
// frame's local coordinates. Selecting every axial edge would also pick the
// flank joints.
func filletRootsValue(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point,
	radius units.Value) (*decad.Body, error) {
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
	const tolerance = 1e-6
	near := func(pos r3.Vec) bool {
		for _, target := range targets {
			if pos.Sub(target).Len() <= tolerance {
				return true
			}
		}
		return false
	}
	// Decad does not fix which cap an edge starts on, so test both ends. After
	// the join a corner vertex holds either the line's recorded end or the
	// circle fragment's computed end, which differ by rounding.
	var corners []r3.Vec
	for _, edge := range edges {
		if start := edge.Start().Position().Value; near(start) {
			corners = append(corners, start)
		} else if end := edge.End().Position().Value; near(end) {
			corners = append(corners, end)
		}
	}
	if len(corners) != len(roots) {
		return nil, fmt.Errorf("fillet roots: matched %d root edges, expected %d", len(corners), len(roots))
	}
	selection := decad.Edges(decad.ParallelTo(axis), decad.EndpointAt(corners[0]))
	for _, corner := range corners[1:] {
		selection = selection.Or(decad.ParallelTo(axis), decad.EndpointAt(corner))
	}
	filleted, err := decad.Fillet(body, selection.Exactly(len(corners)), radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("fillet roots: %w", err)
	}
	return filleted, nil
}

// filletEmbedded fillets the 2*teeth concave axial edges of an embedded gear.
func filletEmbedded(ctx context.Context, body *decad.Body, frame r3.Frame, teeth int,
	radius units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.ParallelTo(frame.N()), decad.Concave()).Exactly(2 * teeth)
	filleted, err := decad.Fillet(body, selection, radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("fillet embedded roots: %w", err)
	}
	return filleted, nil
}

// CutThroughBore cuts a centered through-bore of diameter p.BoreDiameter,
// in millimeters, from body, which must span the gear from its lower cap
// through its thickness. It defines the standard spur parameters on doc first,
// so a document that has not defined the table can be passed. Nil arguments
// and a diameter that is not positive are rejected before doc is touched.
func CutThroughBore(ctx context.Context, doc *decad.Document, body *decad.Body,
	p Params) (*decad.Body, error) {
	if ctx == nil {
		return nil, errors.New("cut through bore: nil context")
	}
	if doc == nil {
		return nil, errors.New("cut through bore: nil document")
	}
	if body == nil {
		return nil, errors.New("cut through bore: nil body")
	}
	if !(p.BoreDiameter > 0) || math.IsInf(p.BoreDiameter, 0) {
		return nil, fmt.Errorf("cut through bore: bore_diameter %v must be positive and finite", p.BoreDiameter)
	}
	if err := defineParameters(doc.Params(), p); err != nil {
		return nil, fmt.Errorf("cut through bore: define parameters: %w", err)
	}
	return cutBore(ctx, doc, body, p)
}

// cutBore extrudes a centered circular tool across the gear and cuts it. It
// reads the existing parameter table and does not redefine it, so variant
// expressions stay intact.
func cutBore(ctx context.Context, doc *decad.Document, gear *decad.Body, p Params) (*decad.Body, error) {
	margin, err := doc.Param("tool_margin")
	if err != nil {
		return nil, fmt.Errorf("read parameter tool_margin: %w", err)
	}
	world := sketch.NewWorld()
	s, profile, err := buildBoreProfile(ctx, world, p, margin.Base())
	if err != nil {
		return nil, err
	}
	length, err := doc.Param("bore_tool_length")
	if err != nil {
		return nil, fmt.Errorf("read parameter bore_tool_length: %w", err)
	}
	tool, err := decad.Extrude(doc, s, profile, decad.Distance{D: length, Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("bore tool: extrude: %w", err)
	}
	cut, err := decad.Cut(gear, tool).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("bore tool: cut: %w", err)
	}
	return cut, nil
}

// buildBoreProfile draws the bore circle on a plane margin millimeters below
// the gear's lower cap, along the placement normal, so the extruded tool spans
// the placed gear. The circle diameter is bound to bore_diameter.
func buildBoreProfile(ctx context.Context, world *sketch.World, p Params,
	margin float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := defineParameters(world.Params(), p); err != nil {
		return nil, nil, fmt.Errorf("bore profile: define parameters: %w", err)
	}
	frame, err := placement(p)
	if err != nil {
		return nil, nil, fmt.Errorf("bore profile: placement: %w", err)
	}
	below, err := shifted(frame, -margin)
	if err != nil {
		return nil, nil, fmt.Errorf("bore profile: shift placement: %w", err)
	}
	plane, err := world.CreatePlaneFromFrame(below)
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
		return nil, nil, fmt.Errorf("bore profile: bind diameter: %w", err)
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

// ChamferOuterCaps bevels both outer cap loops of gear by distance
// millimeters. Bore rims are not part of the outer loops and stay sharp. The
// context and body must be non-nil and distance positive and finite.
func ChamferOuterCaps(ctx context.Context, gear *decad.Body, distance float64) (*decad.Body, error) {
	if ctx == nil {
		return nil, errors.New("chamfer outer caps: nil context")
	}
	if gear == nil {
		return nil, errors.New("chamfer outer caps: nil body")
	}
	if !(distance > 0) || math.IsInf(distance, 0) {
		return nil, fmt.Errorf("chamfer outer caps: distance %v must be positive and finite", distance)
	}
	return chamferCaps(ctx, gear, units.Millimeters(distance))
}

// chamferCaps bevels the outer loops of both cap faces of gear with the given
// setback. It checks no arguments; its callers do.
func chamferCaps(ctx context.Context, gear *decad.Body, setback units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.OuterLoopOf(decad.CapStart(gear))).Or(
		decad.OuterLoopOf(decad.CapEnd(gear)))
	chamfered, err := decad.Chamfer(gear, selection, setback).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("chamfer outer caps: %w", err)
	}
	return chamfered, nil
}
