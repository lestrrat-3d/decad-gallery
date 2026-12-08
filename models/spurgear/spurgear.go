// Package spurgear builds a cylindrical gear with straight involute teeth as a
// Decad solid. Lengths are millimeters and angles are radians.
//
// The gear is one root disc joined with one tooth repeated around the gear
// axis. Every sketch is solved and verified to be fully constrained before its
// profile is used. The gear is anchored by an r3.Frame: its origin is the
// reference point, its U and V axes span the reference plane and its normal is
// U x V. The lower cap lies on the reference plane and the upper cap lies one
// thickness above it along the normal.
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

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
)

// Params holds the inputs of one spur gear. Lengths are in millimeters and
// angles in radians. Zero fields are not defaults; use DefaultParams.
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
	// BoreDiameter is the centered through-bore diameter in millimeters. Zero
	// omits the bore.
	BoreDiameter float64
	// CapChamfer is the equal-distance setback in millimeters of the outer cap
	// edges. Zero omits the chamfer.
	CapChamfer float64
	// Backlash is the circumferential tooth thinning at the pitch circle in
	// millimeters. Zero keeps the full half-pitch tooth and a negative value
	// thickens the tooth.
	Backlash float64
	// Placement is the reference point and plane of the gear. Nil selects the
	// world XY frame at the origin, with U=+X and V=+Y.
	Placement *r3.Frame
}

// DefaultParams returns the default gear: module 1 mm, 17 teeth, 20 degree
// pressure angle, 10 mm thick, 15 samples per flank, no bore, no chamfer and
// 0.05 mm of backlash, with no placement.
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

// RejectPlacement returns an error naming model when p carries a placement.
// Gear models that reuse Params without placement support call it so a
// placement is never silently ignored.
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

// shifted returns f moved by dist millimeters along its normal.
func shifted(f r3.Frame, dist float64) (r3.Frame, error) {
	return r3.NewFrame(f.Origin().Add(f.N().Scale(dist)), f.U(), f.V())
}

// toWorld maps a frame-plane coordinate to world space.
func toWorld(f r3.Frame, xy point) r3.Vec {
	return f.Origin().Add(f.U().Scale(xy.x)).Add(f.V().Scale(xy.y))
}

// validate applies the input checks and limits shared by every public builder.
func validate(p Params) error {
	// A NaN passes every <= and < comparison, so finiteness comes first.
	for _, in := range []struct {
		name  string
		value float64
	}{
		{"module", p.Module},
		{"thickness", p.Thickness},
		{"pressure_angle", p.PressureAngle},
		{"bore_diameter", p.BoreDiameter},
		{"cap_chamfer", p.CapChamfer},
	} {
		if math.IsNaN(in.value) || math.IsInf(in.value, 0) {
			return fmt.Errorf("%s %v must be finite", in.name, in.value)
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
		return fmt.Errorf("bore_diameter %v must be less than twice the root radius %v", p.BoreDiameter, 2*d.root)
	}
	if math.IsNaN(d.fillet) || math.IsInf(d.fillet, 0) {
		return fmt.Errorf("fillet radius %v must be finite", d.fillet)
	}
	return nil
}

// solveVerify solves s and requires it to be fully constrained.
func solveVerify(ctx context.Context, s *sketch.Sketch, stage string) error {
	if _, err := s.Solve(ctx); err != nil {
		return fmt.Errorf("%s: solve: %w", stage, err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return fmt.Errorf("%s: verify: %w", stage, err)
	}
	return nil
}

// singleProfile returns the only profile of s, which must be valid.
func singleProfile(s *sketch.Sketch, stage string) (*sketch.Profile, error) {
	profiles := s.Profiles()
	if len(profiles) != 1 {
		return nil, fmt.Errorf("%s: got %d profiles, want exactly 1", stage, len(profiles))
	}
	if !profiles[0].Valid {
		return nil, fmt.Errorf("%s: profile is not valid", stage)
	}
	return profiles[0], nil
}

// Build builds the gear described by p into doc and returns its solid body. A
// document that already holds bodies accepts the new gear. It delegates to
// Variant.Build with the zero Variant.
func Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	return Variant{}.Build(ctx, doc, p)
}

// Build builds the gear described by p into doc, applying the hooks of v. When
// LocalBuild is set the gear is built at the world frame and then placed.
func (v Variant) Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	if ctx == nil {
		return nil, errors.New("spur gear: nil context")
	}
	if doc == nil {
		return nil, errors.New("spur gear: nil document")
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

// assemble builds the gear of the prepared run: one tooth, the root disc, the
// circular pattern, one join, then the root fillet, bore and cap chamfer. The
// document's parameter table is used as it stands and is never redefined, so
// variant expressions stay intact.
func (v Variant) assemble(ctx context.Context, r *run) (*decad.Body, error) {
	tooth, err := v.tooth(ctx, r)
	if err != nil {
		return nil, fmt.Errorf("tooth: %w", err)
	}

	s, err := r.world.CreateSketch(r.lower)
	if err != nil {
		return nil, fmt.Errorf("root disc: create sketch: %w", err)
	}
	circle := s.CreateCircle(s.Origin(), r.d.root)
	radius := sketch.NewRadius(circle, r.d.root)
	s.AddConstraint(radius)
	// Bind the radius to the table so the disc follows root_radius.
	if err := s.Bind(radius, r.world.Params(), "root_radius"); err != nil {
		return nil, fmt.Errorf("root disc: bind radius: %w", err)
	}
	if err := solveVerify(ctx, s, "root disc"); err != nil {
		return nil, err
	}
	profile, err := singleProfile(s, "root disc")
	if err != nil {
		return nil, err
	}
	disc, err := decad.Extrude(r.doc, s, profile, r.extent).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("root disc: extrude: %w", err)
	}

	copies, err := decad.PatternCopies(tooth, decad.CircularPattern{
		Center: r.frame.Origin(),
		Axis:   r.frame.N(),
		Count:  r.teeth,
	}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("tooth pattern: %w", err)
	}
	// The disc comes first and the tooth before its copies.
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
			return nil, fmt.Errorf("bore: %w", err)
		}
	}
	if r.p.CapChamfer > 0 {
		setback, err := r.doc.Param("cap_chamfer")
		if err != nil {
			return nil, fmt.Errorf("cap chamfer: read parameter cap_chamfer: %w", err)
		}
		body, err = chamferCaps(ctx, body, setback)
		if err != nil {
			return nil, fmt.Errorf("cap chamfer: %w", err)
		}
	}
	if !body.IsSolid() {
		return nil, errors.New("final gear is not a solid")
	}
	return body, nil
}

// DefineParameters writes the parameter table of p into t, so a model that
// builds its gears without Build still records them. It does not validate p.
func DefineParameters(t *param.Table, p Params) error {
	return defineParameters(t, p)
}

// BuildProfile draws the whole unfilleted gear outline on plane and returns the
// solved, fully constrained sketch and its single profile, for both the
// ordinary and the embedded branch. Lengths are millimeters.
func BuildProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params) (*sketch.Sketch, *sketch.Profile, error) {
	if ctx == nil {
		return nil, nil, errors.New("gear profile: nil context")
	}
	if world == nil {
		return nil, nil, errors.New("gear profile: nil world")
	}
	if plane == nil {
		return nil, nil, errors.New("gear profile: nil plane")
	}
	if err := validate(p); err != nil {
		return nil, nil, fmt.Errorf("gear profile: %w", err)
	}
	s, profile, _, err := buildGearProfile(ctx, world, plane, p, derive(p))
	return s, profile, err
}

// BuildTwistedProfile draws the whole unfilleted outline with every tooth
// turned by twist radians about the sketch origin, in sketch coordinates and
// not by turning the plane. It returns the sketch, its profile and the 2N root
// contacts as [x, y] sketch coordinates in millimeters: the right root and then
// the left root of each tooth, in ascending tooth order. A twist of zero is the
// outline of BuildProfile. In the embedded branch the contacts are the trimmed
// flank points on the root circle.
func BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, twist float64) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	if ctx == nil {
		return nil, nil, nil, errors.New("twisted gear profile: nil context")
	}
	if world == nil {
		return nil, nil, nil, errors.New("twisted gear profile: nil world")
	}
	if plane == nil {
		return nil, nil, nil, errors.New("twisted gear profile: nil plane")
	}
	if err := validate(p); err != nil {
		return nil, nil, nil, fmt.Errorf("twisted gear profile: %w", err)
	}
	if math.IsNaN(twist) || math.IsInf(twist, 0) {
		return nil, nil, nil, fmt.Errorf("twisted gear profile: twist %v must be finite", twist)
	}
	s, profile, roots, err := buildGearProfileTwisted(ctx, world, plane, p, derive(p), twist)
	if err != nil {
		return nil, nil, nil, err
	}
	out := make([][2]float64, len(roots))
	for i, r := range roots {
		out[i] = [2]float64{r.x, r.y}
	}
	return s, profile, out, nil
}

// buildGearProfile draws the untwisted whole-gear outline.
func buildGearProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, []point, error) {
	return buildGearProfileTwisted(ctx, world, plane, p, d, 0)
}

// buildGearProfileTwisted draws the whole-gear outline with every tooth turned
// by an extra twist radians, dispatching on the branch.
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
	var firstRight, prevLeft *sketch.Point
	for k := 0; k < p.Teeth; k++ {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash,
			p.Samples, toothAngle(p, k)+twist)
		tooth, err := drawOrdinaryTooth(s, d, k, left, right)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("gear outline: %w", err)
		}
		if k == 0 {
			firstRight = tooth.rightRoot
		} else {
			// The root arc joins the previous left root to this right root.
			s.CreateArc(center, prevLeft, tooth.rightRoot)
		}
		prevLeft = tooth.leftRoot
		roots = append(roots, tooth.rightXY, tooth.leftXY)
	}
	s.CreateArc(center, prevLeft, firstRight)
	if err := solveVerify(ctx, s, "gear outline"); err != nil {
		return nil, nil, nil, err
	}
	profile, err := singleProfile(s, "gear outline")
	if err != nil {
		return nil, nil, nil, err
	}
	if want := 6 * p.Teeth; len(profile.Outer) != want {
		return nil, nil, nil, fmt.Errorf("gear outline: got %d boundary curves, want %d", len(profile.Outer), want)
	}
	return s, profile, roots, nil
}

// buildEmbeddedOutline draws the whole-gear outline of the embedded branch:
// every original flank pair and tip arc plus one full root circle, joined into
// one hole-free region. It returns the exact trimmed root contacts, right then
// left per tooth.
func buildEmbeddedOutline(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("embedded outline: create sketch: %w", err)
	}
	center := s.Origin()
	slots := make(map[*sketch.FitSpline]int, 2*p.Teeth)
	for k := 0; k < p.Teeth; k++ {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash,
			p.Samples, toothAngle(p, k)+twist)
		n := len(right)
		rightPts := make([]*sketch.Point, n)
		leftPts := make([]*sketch.Point, n)
		for i, pt := range right {
			rightPts[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
		}
		for i, pt := range left {
			if i == n-1 {
				leftPts[i] = sketchcheck.DimensionArcEnd(s, pt.x, pt.y)
			} else {
				leftPts[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
			}
		}
		rightSpline, err := s.CreateFitSpline(rightPts...)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d: right flank spline: %w", k, err)
		}
		s.CreateArc(center, rightPts[n-1], leftPts[n-1])
		leftSpline, err := s.CreateFitSpline(leftPts...)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d: left flank spline: %w", k, err)
		}
		slots[rightSpline] = 2 * k
		slots[leftSpline] = 2*k + 1
	}
	circle := s.CreateCircle(center, d.root)
	s.AddConstraint(sketch.NewRadius(circle, d.root))
	if err := solveVerify(ctx, s, "embedded outline"); err != nil {
		return nil, nil, nil, err
	}

	regions := s.Profiles()
	if len(regions) == 0 {
		return nil, nil, nil, errors.New("embedded outline: no bounded region")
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
		return nil, nil, nil, errors.New("embedded outline: union profile is not valid")
	}
	if len(profile.Holes) != 0 {
		return nil, nil, nil, fmt.Errorf("embedded outline: union profile has %d holes", len(profile.Holes))
	}
	if want := 4 * p.Teeth; len(profile.Outer) != want {
		return nil, nil, nil, fmt.Errorf("embedded outline: got %d boundary curves, want %d", len(profile.Outer), want)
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
			return nil, nil, nil, errors.New("embedded outline: boundary spline matches no tooth flank")
		}
		tooth := slot / 2
		if !edge.Partial || !edge.TExact {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d: root trim is not certified", tooth)
		}
		if filled[slot] {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d: duplicate flank edge", tooth)
		}
		// The flank runs base to tip, so the trimmed edge starts at the root
		// circle intersection.
		x, y := spline.Eval(edge.TStart)
		if math.Abs(math.Hypot(x, y)-d.root) > 1e-8 {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d: root contact radius %v differs from root radius %v",
				tooth, math.Hypot(x, y), d.root)
		}
		contacts[slot] = point{x, y}
		filled[slot] = true
	}
	for slot, ok := range filled {
		if !ok {
			return nil, nil, nil, fmt.Errorf("embedded outline: tooth %d: missing root contact", slot/2)
		}
	}
	return s, profile, contacts, nil
}

// embeddedClosingRadius returns the radius Rc of the arc that closes an
// embedded tooth. h(r) is the angle between the tooth axis and the left flank
// at radius r, the same rotated mirrored involute point the sampler uses.
func embeddedClosingRadius(p Params, d dimensions) (float64, error) {
	n := float64(p.Teeth)
	phase := flankPhase(d.pitch, d.base, n, d.backlash)
	h := func(r float64) float64 {
		q := mirroredFlank(d.base, r, phase)
		return math.Atan2(q.y, q.x)
	}
	limit := math.Pi / n
	if h(d.base) < limit {
		return d.base, nil
	}
	if h(d.root) >= limit {
		return 0, fmt.Errorf("neighbouring flanks overlap at the root circle (radius %v): half-angle %v is not below %v",
			d.root, h(d.root), limit)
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
	// hi is the end where neighbouring flanks stay apart; the closing arc lies
	// strictly inside the root disc.
	return (hi + d.root) / 2, nil
}

// buildEmbeddedTooth draws one embedded tooth at angle 0: the right flank from
// the closing radius to the tip, the tip arc, the left flank back, and the
// arc about the gear axis that closes it. The flanks are cut at the root circle
// later by the join.
func buildEmbeddedTooth(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, error) {
	rc, err := embeddedClosingRadius(p, d)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: closing radius: %w", err)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: create sketch: %w", err)
	}
	left, right := sampleFlanks(d.pitch, d.base, rc, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
	n := len(right)
	rightPts := make([]*sketch.Point, n)
	leftPts := make([]*sketch.Point, n)
	for i, pt := range right {
		rightPts[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
	}
	for i, pt := range left {
		if i == 0 || i == n-1 {
			leftPts[i] = sketchcheck.DimensionArcEnd(s, pt.x, pt.y)
		} else {
			leftPts[i] = sketchcheck.DimensionPoint(s, pt.x, pt.y)
		}
	}
	center := s.Origin()
	if _, err := s.CreateFitSpline(rightPts...); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: right flank spline: %w", err)
	}
	s.CreateArc(center, rightPts[n-1], leftPts[n-1])
	if _, err := s.CreateFitSpline(leftPts...); err != nil {
		return nil, nil, fmt.Errorf("embedded tooth: left flank spline: %w", err)
	}
	s.CreateArc(center, rightPts[0], leftPts[0])
	if err := solveVerify(ctx, s, "embedded tooth"); err != nil {
		return nil, nil, err
	}
	profile, err := singleProfile(s, "embedded tooth")
	if err != nil {
		return nil, nil, err
	}
	if len(profile.Outer) != 4 {
		return nil, nil, fmt.Errorf("embedded tooth: got %d boundary curves, want 4", len(profile.Outer))
	}
	return s, profile, nil
}

// filletRoots fillets the ordinary-branch root edges of body with a radius in
// millimeters. See filletRootsValue.
func filletRoots(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point,
	radius float64) (*decad.Body, error) {
	return filletRootsValue(ctx, body, frame, roots, units.Millimeters(radius))
}

// filletRootsValue fillets the axial edges of body whose lower-cap end lies at
// one of the saved root contacts. Selecting every axial edge would also select
// flank joints, so only edges matched to a saved root are used.
func filletRootsValue(ctx context.Context, body *decad.Body, frame r3.Frame,
	roots []point, radius units.Value) (*decad.Body, error) {
	axis := frame.N()
	edges, err := decad.Edges(decad.ParallelTo(axis)).SelectEdges(body)
	if err != nil {
		return nil, fmt.Errorf("select axial edges: %w", err)
	}
	world := make([]r3.Vec, len(roots))
	for i, root := range roots {
		world[i] = toWorld(frame, root)
	}
	matches := func(pos r3.Vec) bool {
		for _, w := range world {
			if pos.Equal(w, 1e-6) {
				return true
			}
		}
		return false
	}
	// Decad does not fix which cap an edge starts on, so test both ends. An
	// axial edge has at most one end on the lower cap.
	var corners []r3.Vec
	for _, e := range edges {
		if pos := e.Start().Position().Value; matches(pos) {
			corners = append(corners, pos)
		} else if pos := e.End().Position().Value; matches(pos) {
			corners = append(corners, pos)
		}
	}
	if len(corners) != len(roots) {
		return nil, fmt.Errorf("match root edges: matched %d edges, want %d", len(corners), len(roots))
	}
	selection := decad.Edges(decad.ParallelTo(axis), decad.EndpointAt(corners[0]))
	for _, c := range corners[1:] {
		selection = selection.Or(decad.ParallelTo(axis), decad.EndpointAt(c))
	}
	out, err := decad.Fillet(body, selection.Exactly(len(corners)), radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("fillet root edges: %w", err)
	}
	return out, nil
}

// filletEmbedded fillets the 2*teeth concave axial edges of the joined
// embedded gear with the given radius.
func filletEmbedded(ctx context.Context, body *decad.Body, frame r3.Frame,
	teeth int, radius units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.ParallelTo(frame.N()), decad.Concave()).Exactly(2 * teeth)
	out, err := decad.Fillet(body, selection, radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("fillet embedded root edges: %w", err)
	}
	return out, nil
}

// buildBoreProfile draws the circular bore tool section, margin millimeters
// below the lower cap along the placement normal, so the tool spans the placed
// gear. It defines the parameter table on world, binds the diameter to
// bore_diameter, and returns the solved, verified sketch and its profile.
func buildBoreProfile(ctx context.Context, world *sketch.World, p Params,
	margin float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := defineParameters(world.Params(), p); err != nil {
		return nil, nil, fmt.Errorf("bore profile: define parameters: %w", err)
	}
	frame, err := placement(p)
	if err != nil {
		return nil, nil, fmt.Errorf("bore profile: placement: %w", err)
	}
	// The shifted frame lies margin below the lower cap; world.XY() would not.
	below, err := shifted(frame, -margin)
	if err != nil {
		return nil, nil, fmt.Errorf("bore profile: shift frame: %w", err)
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
	if err := solveVerify(ctx, s, "bore profile"); err != nil {
		return nil, nil, err
	}
	profile, err := singleProfile(s, "bore profile")
	if err != nil {
		return nil, nil, err
	}
	return s, profile, nil
}

// cutBore cuts the through-bore of p from gear. It uses the document's
// existing parameter table without redefining it.
func cutBore(ctx context.Context, doc *decad.Document, gear *decad.Body, p Params) (*decad.Body, error) {
	margin, err := doc.Param("tool_margin")
	if err != nil {
		return nil, fmt.Errorf("read parameter tool_margin: %w", err)
	}
	s, profile, err := buildBoreProfile(ctx, sketch.NewWorld(), p, margin.Base())
	if err != nil {
		return nil, err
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

// CutThroughBore cuts a centered through-bore of p.BoreDiameter millimeters
// from body, which must span the lower cap (z=0) through p.Thickness along the
// placement normal. It defines the spur parameters on doc first, so a document
// that has not defined them can be used. It rejects a nil context, document or
// body and a bore diameter that is not positive.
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
	out, err := cutBore(ctx, doc, body, p)
	if err != nil {
		return nil, fmt.Errorf("cut through bore: %w", err)
	}
	return out, nil
}

// chamferCaps chamfers the outer loops of both caps of gear by setback. It
// checks no arguments; its callers do. A bore loop never enters the query.
func chamferCaps(ctx context.Context, gear *decad.Body, setback units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.OuterLoopOf(decad.CapStart(gear))).Or(
		decad.OuterLoopOf(decad.CapEnd(gear)))
	out, err := decad.Chamfer(gear, selection, setback).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("chamfer outer caps: %w", err)
	}
	return out, nil
}

// ChamferOuterCaps chamfers the outer loops of the two cap faces of gear by
// distance millimeters. The cap references of gear identify the loops, so a
// bore rim stays sharp. It rejects a nil context or body and a distance that is
// not positive and finite.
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
