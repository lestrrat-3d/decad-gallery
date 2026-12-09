// Package spurgear builds a cylindrical gear with straight involute teeth as a
// Decad solid, and exposes the pieces that helical, herringbone and bevel
// gears reuse: the whole-gear outline, one tooth section, the involute flank
// sampler, the through-bore cut and the outer-cap chamfer.
//
// Lengths are in millimeters and angles are in radians. The gear is anchored
// by a reference frame (Params.Placement): its origin is the reference point,
// its U and V axes span the reference plane and its normal U x V is the gear
// axis. The lower cap lies on the reference plane and the upper cap lies
// Thickness above it along the normal. Tooth zero is centered on U. Every
// construction is stated in that frame's coordinates.
package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/sketch/param"
	"github.com/lestrrat-3d/units"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
)

// Params describes one spur gear. Zero fields are not defaults: start from
// DefaultParams and override. Lengths are in millimeters and angles are in
// radians.
type Params struct {
	// Module is the tooth module m, in millimeters. It must be positive.
	Module float64
	// Teeth is the tooth count N. It must be at least 3.
	Teeth int
	// PressureAngle is the pressure angle, in radians, strictly between 0
	// and pi/2.
	PressureAngle float64
	// Thickness is the axial thickness h, in millimeters. It must be positive.
	Thickness float64
	// Samples is the number of fit points per flank. It must be at least 3.
	Samples int
	// BoreDiameter is the centered through-bore diameter, in millimeters.
	// Zero omits the bore.
	BoreDiameter float64
	// CapChamfer is the equal-distance setback of the outer cap edges, in
	// millimeters. Zero omits the chamfer.
	CapChamfer float64
	// Backlash is the circumferential thinning of every tooth at the pitch
	// circle, in millimeters. Zero keeps the full half-pitch tooth, a positive
	// value thins the tooth and a negative value thickens it. Its magnitude
	// must not exceed Module/2.
	Backlash float64
	// Placement is the reference point and plane of the gear. Nil selects the
	// world XY frame at the origin, with the gear axis along world +Z.
	Placement *r3.Frame
}

// DefaultParams returns the default gear: module 1 mm, 17 teeth, a 20 degree
// pressure angle (in radians), 10 mm thick, 15 samples per flank, no bore, no
// chamfer, 0.05 mm backlash and the world placement.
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

// RejectPlacement returns an error naming model when p carries a Placement.
// Gear models that reuse Params without placement support call it so a
// placement is never silently ignored.
func (p Params) RejectPlacement(model string) error {
	if p.Placement != nil {
		return fmt.Errorf("%s does not support Placement", model)
	}
	return nil
}

// placement returns the gear's reference frame: the caller's, or the world XY
// frame at the origin when p.Placement is nil.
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

// toWorld maps a point in the frame's U/V plane to world coordinates.
func toWorld(f r3.Frame, xy point) r3.Vec {
	return f.Origin().Add(f.U().Scale(xy.x)).Add(f.V().Scale(xy.y))
}

// validate applies the input checks and limits to p. It names the offending
// parameter, gives its value and states the limit.
func validate(p Params) error {
	// A NaN passes every <= and < comparison, so reject nonfinite values
	// before any range check.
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
		return fmt.Errorf("backlash %v must not exceed half the module %v in magnitude", p.Backlash, p.Module/2)
	}
	if p.Placement != nil && !p.Placement.IsValid() {
		return fmt.Errorf("placement is not a valid frame")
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
		return fmt.Errorf("bore_diameter %v must be less than twice the root radius %v", p.BoreDiameter, d.root)
	}
	if math.IsNaN(d.fillet) || math.IsInf(d.fillet, 0) {
		return fmt.Errorf("root fillet radius %v must be finite", d.fillet)
	}
	return nil
}

// DefineParameters writes the gear's parameter table (inputs and derived
// radii, in millimeters and radians) into t, so a model that builds its gears
// without Build still records them. It does not validate p.
func DefineParameters(t *param.Table, p Params) error {
	return defineParameters(t, p)
}

// Build builds the gear described by p into doc and returns its single solid
// body. It is Variant{}.Build. The document may already hold other bodies;
// the gear is added alongside them.
func Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	return Variant{}.Build(ctx, doc, p)
}

// Build builds the gear described by p into doc using the variant's hooks and
// returns its single solid body. It delegates to the local build when
// LocalBuild is set, and otherwise prepares the run and assembles it in place.
func (v Variant) Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	if ctx == nil {
		return nil, fmt.Errorf("build gear: context must not be nil")
	}
	if doc == nil {
		return nil, fmt.Errorf("build gear: document must not be nil")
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

// assemble builds the gear from the prepared run: tooth zero, the root disc,
// the circular pattern and one join, then the root fillet, the bore and the
// cap chamfer. All per-build state lives in r.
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
		Center: r.frame.Origin(), Axis: r.frame.N(), Count: r.teeth,
	}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("pattern teeth: %w", err)
	}
	// The disc comes first and tooth zero before its copies, in one join.
	body, err := decad.Union(append([]*decad.Body{disc, tooth}, copies...)...).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("join teeth: %w", err)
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
		return nil, fmt.Errorf("gear: final body is not a solid")
	}
	return body, nil
}

// buildRootDisc extrudes the root disc on the lower cap plane through the
// gear thickness. Its radius is bound to the root_radius parameter.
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
	profile, err := solveSingleProfile(ctx, s)
	if err != nil {
		return nil, fmt.Errorf("root disc: %w", err)
	}
	disc, err := decad.Extrude(r.doc, s, profile, r.extent).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("root disc: extrude: %w", err)
	}
	return disc, nil
}

// BuildProfile draws the whole unfilleted outline of the gear described by p
// on plane, for callers that loft between planes. It returns the solved,
// fully constrained sketch and its single valid profile. An ordinary gear
// has 6N boundary curves and an embedded gear 4N or more.
func BuildProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params) (*sketch.Sketch, *sketch.Profile, error) {
	if err := profileGuards(ctx, world, plane); err != nil {
		return nil, nil, err
	}
	if err := validate(p); err != nil {
		return nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	s, profile, _, err := buildGearProfile(ctx, world, plane, p, derive(p))
	return s, profile, err
}

// BuildTwistedProfile draws the whole unfilleted outline of the gear with
// every tooth turned by an extra twist (radians, finite) about the sketch
// origin, in sketch coordinates and not by turning the plane. A twist of zero
// is the outline of BuildProfile. It also returns the 2N root contacts as
// sketch coordinates in millimeters: the right root then the left root of each
// tooth, in ascending tooth order. It is Variant{}.BuildTwistedProfile.
func BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, twist float64) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	return Variant{}.BuildTwistedProfile(ctx, world, plane, p, twist)
}

// BuildTwistedProfile draws the twisted whole-gear outline as the package
// function does, reading the dimensions from a parameter table that also holds
// the variant's own parameters (Define). It uses no other variant hook.
func (v Variant) BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, twist float64) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	if err := profileGuards(ctx, world, plane); err != nil {
		return nil, nil, nil, err
	}
	if err := validate(p); err != nil {
		return nil, nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	if math.IsNaN(twist) || math.IsInf(twist, 0) {
		return nil, nil, nil, fmt.Errorf("gear profile: twist %v must be finite", twist)
	}
	d, err := v.derive(p)
	if err != nil {
		return nil, nil, nil, err
	}
	s, profile, roots, err := buildGearProfileTwisted(ctx, world, plane, p, d, twist)
	if err != nil {
		return nil, nil, nil, err
	}
	return s, profile, pairs(roots), nil
}

// derive reads the dimensions from a scratch document whose table holds the
// spur parameters followed by the variant's own.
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

// profileGuards rejects nil arguments of the profile APIs before any work.
func profileGuards(ctx context.Context, world *sketch.World, plane *sketch.Plane) error {
	if ctx == nil {
		return fmt.Errorf("gear profile: context must not be nil")
	}
	if world == nil {
		return fmt.Errorf("gear profile: sketch world must not be nil")
	}
	if plane == nil {
		return fmt.Errorf("gear profile: sketch plane must not be nil")
	}
	return nil
}

// buildGearProfile draws the untwisted whole-gear outline and returns its
// root contacts.
func buildGearProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, []point, error) {
	return buildGearProfileTwisted(ctx, world, plane, p, d, 0)
}

// buildGearProfileTwisted draws the whole-gear outline with every tooth angle
// raised by twist radians, dispatching on the branch. The returned root
// contacts are the right root then the left root of each tooth in ascending
// tooth order, in sketch coordinates; in the embedded branch they are the
// exact trimmed contacts on the root circle.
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
	var firstRight, previousLeft *sketch.Point
	for k := 0; k < p.Teeth; k++ {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash,
			p.Samples, toothAngle(p, k)+twist)
		tooth, err := drawOrdinaryTooth(s, left, right, d, k)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("gear outline: %w", err)
		}
		roots = append(roots, tooth.rightRootXY, tooth.leftRootXY)
		if k == 0 {
			firstRight = tooth.rightRoot
		} else {
			s.CreateArc(center, previousLeft, tooth.rightRoot)
		}
		previousLeft = tooth.leftRoot
	}
	s.CreateArc(center, previousLeft, firstRight)
	profile, err := solveSingleProfile(ctx, s)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("gear outline: %w", err)
	}
	if want, got := 6*p.Teeth, len(profile.Outer); got != want {
		return nil, nil, nil, fmt.Errorf("gear outline: boundary has %d curves, expected %d", got, want)
	}
	return s, profile, roots, nil
}

// buildEmbeddedOutline draws the whole outline of an embedded gear (base
// circle below the root circle): every original flank spline and tip arc plus
// one root circle, whose bounded regions are united into one outline. The
// flank samples are kept whole; the union trims the splines at the root
// circle and the trim parameters are certified.
func buildEmbeddedOutline(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("embedded outline: create sketch: %w", err)
	}
	center := s.Origin()
	type side struct{ tooth, slot int }
	flanks := make(map[*sketch.FitSpline]side, 2*p.Teeth)
	for k := 0; k < p.Teeth; k++ {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash,
			p.Samples, toothAngle(p, k)+twist)
		last := len(right) - 1
		rightPoints := make([]*sketch.Point, len(right))
		for i, pt := range right {
			rightPoints[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
		}
		leftPoints := make([]*sketch.Point, len(left))
		for i, pt := range left {
			if i == last {
				leftPoints[i] = sketchcheck.DimensionArcEnd(s, pt.x, pt.y)
			} else {
				leftPoints[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
			}
		}
		rightSpline, err := s.CreateFitSpline(rightPoints...)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d right flank spline: %w", k, err)
		}
		s.CreateArc(center, rightPoints[last], leftPoints[last])
		leftSpline, err := s.CreateFitSpline(leftPoints...)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d left flank spline: %w", k, err)
		}
		flanks[rightSpline] = side{k, 2 * k}
		flanks[leftSpline] = side{k, 2*k + 1}
	}
	circle := s.CreateCircle(center, d.root)
	s.AddConstraint(sketch.NewRadius(circle, d.root))
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, nil, fmt.Errorf("embedded outline: %w", err)
	}

	regions := s.Profiles()
	if len(regions) == 0 {
		return nil, nil, nil, fmt.Errorf("embedded outline: sketch has no bounded region")
	}
	indices := make([]int, len(regions))
	for i, region := range regions {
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
		return nil, nil, nil, fmt.Errorf("embedded outline: united profile is not valid")
	}
	if len(profile.Holes) != 0 {
		return nil, nil, nil, fmt.Errorf("embedded outline: united profile has %d holes", len(profile.Holes))
	}
	// A twisted root arc can pass over the root circle's seam, where the union
	// splits it into two boundary curves: count the consecutive circle edges.
	splits := 0
	for i, edge := range profile.Outer {
		prev := profile.Outer[(i+len(profile.Outer)-1)%len(profile.Outer)]
		_, isCircle := edge.Entity.(*sketch.Circle)
		_, prevCircle := prev.Entity.(*sketch.Circle)
		if isCircle && prevCircle {
			splits++
		}
	}
	if want, got := 4*p.Teeth+splits, len(profile.Outer); got != want {
		return nil, nil, nil, fmt.Errorf("embedded outline: boundary has %d curves, expected %d", got, want)
	}

	// The trimmed edge keeps the identity of its flank spline, so match each
	// edge to its tooth and side rather than relying on traversal order. A
	// flank increases in radius, so its root-circle crossing is the start of
	// the edge's natural parameter range.
	contacts := make([]point, 2*p.Teeth)
	filled := make([]bool, 2*p.Teeth)
	for _, edge := range profile.Outer {
		flank, ok := edge.Entity.(*sketch.FitSpline)
		if !ok {
			continue
		}
		owner, known := flanks[flank]
		if !known {
			return nil, nil, nil, fmt.Errorf("embedded outline: boundary spline matches no tooth")
		}
		if !edge.Partial || !edge.TExact {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d flank trim is not certified", owner.tooth)
		}
		if filled[owner.slot] {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d flank appears twice on the boundary",
				owner.tooth)
		}
		x, y := flank.Eval(edge.TStart)
		if math.Abs(math.Hypot(x, y)-d.root) > 1e-8 {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d root contact radius %v differs from root radius %v",
				owner.tooth, math.Hypot(x, y), d.root)
		}
		contacts[owner.slot] = point{x, y}
		filled[owner.slot] = true
	}
	for slot, ok := range filled {
		if !ok {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d has no trimmed root contact", slot/2)
		}
	}
	return s, profile, contacts, nil
}

// closingRadius returns the radius Rc at which an embedded tooth's closing arc
// lies. Let h(r) be the angle between the tooth axis and the left flank at
// radius r. Neighbouring teeth stay apart at r only while h(r) < pi/N. Rc is
// the base radius when that holds there; otherwise it is the midpoint of the
// radius where h falls to pi/N and the root radius.
func closingRadius(p Params, d dimensions) (float64, error) {
	teeth := float64(p.Teeth)
	beta := flankRotation(d.pitch, d.base, teeth, d.backlash)
	h := func(r float64) float64 {
		m := mirroredInvolute(d.base, r)
		l := rotate(m.x, m.y, beta)
		return math.Atan2(l.y, l.x)
	}
	limit := math.Pi / teeth
	if h(d.base) < limit {
		return d.base, nil
	}
	if h(d.root) >= limit {
		return 0, fmt.Errorf("no closing radius: neighbouring teeth overlap at the root circle (radius %v)", d.root)
	}
	lo, hi := d.base, d.root
	for i := 0; i < 200; i++ {
		mid := (lo + hi) / 2
		if h(mid) > limit {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (hi + d.root) / 2, nil
}

// buildEmbeddedTooth draws one tooth of an embedded gear at angle zero on
// plane: the right flank spline from the closing radius to the tip, the tip
// arc, the left flank spline back and the closing arc about the gear axis. It
// returns the solved, verified sketch and its single four-curve profile. The
// join with the root disc cuts the flanks at the root circle.
func buildEmbeddedTooth(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, error) {
	rc, err := closingRadius(p, d)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: %w", err)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: create sketch: %w", err)
	}
	center := s.Origin()
	left, right := sampleFlanks(d.pitch, d.base, rc, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
	last := len(right) - 1
	rightPoints := make([]*sketch.Point, len(right))
	for i, pt := range right {
		rightPoints[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
	}
	leftPoints := make([]*sketch.Point, len(left))
	for i, pt := range left {
		// The first point sits on the closing arc and the last on the tip arc:
		// each leaves its radial coordinate to its arc.
		if i == 0 || i == last {
			leftPoints[i] = sketchcheck.DimensionArcEnd(s, pt.x, pt.y)
		} else {
			leftPoints[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
		}
	}
	if _, err := s.CreateFitSpline(rightPoints...); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: right flank spline: %w", err)
	}
	s.CreateArc(center, rightPoints[last], leftPoints[last])
	if _, err := s.CreateFitSpline(leftPoints...); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: left flank spline: %w", err)
	}
	s.CreateArc(center, rightPoints[0], leftPoints[0])
	profile, err := solveSingleProfile(ctx, s)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: %w", err)
	}
	if got := len(profile.Outer); got != 4 {
		return nil, nil, fmt.Errorf("embedded tooth: boundary has %d curves, expected 4", got)
	}
	return s, profile, nil
}

// filletRoots rounds the 2N ordinary root edges of body with a radius in
// millimeters. roots are the root contacts in the sketch frame of frame.
func filletRoots(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point,
	radius float64) (*decad.Body, error) {
	return filletRootsValue(ctx, body, frame, roots, units.Millimeters(radius))
}

// filletRootsValue rounds the axial edges whose lower-cap endpoint is one of
// roots. Selecting every axial edge would also select the flank joints, so
// only edges matched to a saved root contact are included.
func filletRootsValue(ctx context.Context, body *decad.Body, frame r3.Frame,
	roots []point, radius units.Value) (*decad.Body, error) {
	axis := frame.N()
	edges, err := decad.Edges(decad.ParallelTo(axis)).SelectEdges(body)
	if err != nil {
		return nil, fmt.Errorf("select axial edges: %w", err)
	}
	const tol = 1e-6
	targets := make([]r3.Vec, len(roots))
	for i, root := range roots {
		targets[i] = toWorld(frame, root)
	}
	matches := func(pos r3.Vec) bool {
		for _, target := range targets {
			if pos.Equal(target, tol) {
				return true
			}
		}
		return false
	}
	var corners []r3.Vec
	for _, edge := range edges {
		// Decad does not fix which cap an edge starts on, and the corner
		// vertex holds either the line's end or the circle fragment's end,
		// which differ by rounding. An axial edge has at most one endpoint on
		// the lower cap, so at most one endpoint matches.
		if start := edge.Start().Position().Value; matches(start) {
			corners = append(corners, start)
		} else if end := edge.End().Position().Value; matches(end) {
			corners = append(corners, end)
		}
	}
	if len(corners) != len(roots) {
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

// filletEmbedded rounds the 2N concave axial edges of an embedded gear body
// with the given radius.
func filletEmbedded(ctx context.Context, body *decad.Body, frame r3.Frame,
	teeth int, radius units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.ParallelTo(frame.N()), decad.Concave()).Exactly(2 * teeth)
	filleted, err := decad.Fillet(body, selection, radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("fillet embedded root edges: %w", err)
	}
	return filleted, nil
}

// buildBoreProfile draws the circular bore tool sketch for the gear described
// by p. The sketch lies on a plane margin millimeters below the placement's
// reference plane along its normal, so the extruded tool spans the whole
// gear. The diameter is bound to the bore_diameter parameter, which this
// function defines on the world's table first.
func buildBoreProfile(ctx context.Context, world *sketch.World, p Params,
	margin float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := defineParameters(world.Params(), p); err != nil {
		return nil, nil, fmt.Errorf("bore tool: define parameters: %w", err)
	}
	frame, err := placement(p)
	if err != nil {
		return nil, nil, fmt.Errorf("bore tool: placement: %w", err)
	}
	// The shifted frame is used for the plane even without a placement:
	// world.XY() would not lie margin below the gear.
	below, err := shifted(frame, -margin)
	if err != nil {
		return nil, nil, fmt.Errorf("bore tool: shift placement: %w", err)
	}
	plane, err := world.CreatePlaneFromFrame(below)
	if err != nil {
		return nil, nil, fmt.Errorf("bore tool: create plane: %w", err)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("bore tool: create sketch: %w", err)
	}
	circle := s.CreateCircle(s.Origin(), p.BoreDiameter/2)
	diameter := sketch.NewDiameter(circle, p.BoreDiameter)
	s.AddConstraint(diameter)
	if err := s.Bind(diameter, world.Params(), "bore_diameter"); err != nil {
		return nil, nil, fmt.Errorf("bore tool: bind diameter: %w", err)
	}
	profile, err := solveSingleProfile(ctx, s)
	if err != nil {
		return nil, nil, fmt.Errorf("bore tool: %w", err)
	}
	return s, profile, nil
}

// cutBore cuts the centered through-bore from gear using the parameters
// already defined on doc, so a variant's expressions stay intact. The tool is
// as long as the bore_tool_length parameter and starts tool_margin below the
// lower cap.
func cutBore(ctx context.Context, doc *decad.Document, gear *decad.Body, p Params) (*decad.Body, error) {
	marginValue, err := doc.Param("tool_margin")
	if err != nil {
		return nil, fmt.Errorf("read parameter tool_margin: %w", err)
	}
	s, profile, err := buildBoreProfile(ctx, sketch.NewWorld(), p, marginValue.Base())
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

// CutThroughBore cuts the centered through-bore of p.BoreDiameter (a positive
// diameter in millimeters) from body, which must span the gear's thickness
// from the lower cap. It first defines the spur parameter table on doc, so a
// caller whose document lacks it may use this function. The cutting tool
// starts tool_margin (1 mm) below the lower cap and ends the same distance
// above the upper cap, so the bore passes through the whole gear.
func CutThroughBore(ctx context.Context, doc *decad.Document, body *decad.Body,
	p Params) (*decad.Body, error) {
	if ctx == nil {
		return nil, fmt.Errorf("cut bore: context must not be nil")
	}
	if doc == nil {
		return nil, fmt.Errorf("cut bore: document must not be nil")
	}
	if body == nil {
		return nil, fmt.Errorf("cut bore: body must not be nil")
	}
	if !(p.BoreDiameter > 0) || math.IsInf(p.BoreDiameter, 0) {
		return nil, fmt.Errorf("cut bore: bore_diameter %v must be positive and finite", p.BoreDiameter)
	}
	if err := defineParameters(doc.Params(), p); err != nil {
		return nil, fmt.Errorf("cut bore: define parameters: %w", err)
	}
	cut, err := cutBore(ctx, doc, body, p)
	if err != nil {
		return nil, fmt.Errorf("cut bore: %w", err)
	}
	return cut, nil
}

// chamferCaps chamfers the outer loop of both caps of gear with the given
// setback, and leaves any bore rim sharp. It checks no arguments; its callers
// do.
func chamferCaps(ctx context.Context, gear *decad.Body, setback units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.OuterLoopOf(decad.CapStart(gear))).Or(
		decad.OuterLoopOf(decad.CapEnd(gear)))
	chamfered, err := decad.Chamfer(gear, selection, setback).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("chamfer outer caps: %w", err)
	}
	return chamfered, nil
}

// ChamferOuterCaps chamfers the outer loops of both caps of gear, which must
// be a body whose cap references identify them, by distance millimeters. The
// distance must be positive and finite. A bore rim is left sharp.
func ChamferOuterCaps(ctx context.Context, gear *decad.Body, distance float64) (*decad.Body, error) {
	if ctx == nil {
		return nil, fmt.Errorf("chamfer caps: context must not be nil")
	}
	if gear == nil {
		return nil, fmt.Errorf("chamfer caps: body must not be nil")
	}
	if !(distance > 0) || math.IsInf(distance, 0) {
		return nil, fmt.Errorf("chamfer caps: distance %v must be positive and finite", distance)
	}
	return chamferCaps(ctx, gear, units.Millimeters(distance))
}
