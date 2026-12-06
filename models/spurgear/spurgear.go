// Package spurgear builds straight involute gears and reusable tooth and gear profiles.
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

// Params defines the dimensions and placement of a straight involute gear.
type Params struct {
	// Module is the tooth module in millimeters.
	Module float64
	// Teeth is the number of teeth.
	Teeth int
	// PressureAngle is the pressure angle in radians.
	PressureAngle float64
	// Thickness is the axial thickness in millimeters.
	Thickness float64
	// Samples is the number of fit points on each flank.
	Samples int
	// BoreDiameter is the through-bore diameter in millimeters. Zero omits the bore.
	BoreDiameter float64
	// CapChamfer is the outer cap setback in millimeters. Zero omits the chamfers.
	CapChamfer float64
	// Backlash thins the tooth by this many millimeters at the pitch circle.
	// Zero preserves half-pitch thickness and a negative value thickens the tooth.
	Backlash float64
	// Placement sets the lower cap plane and tooth-zero direction. Nil uses the
	// world XY plane at the origin, with tooth zero on +X and the axis along +Z.
	Placement *r3.Frame
}

// DefaultParams returns the standard 17-tooth gear parameters.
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

// RejectPlacement reports a placement supplied to a model that cannot use it.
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
	for _, scalar := range []struct {
		name  string
		value float64
	}{
		{"module", p.Module},
		{"thickness", p.Thickness},
		{"pressure_angle", p.PressureAngle},
		{"bore_diameter", p.BoreDiameter},
		{"cap_chamfer", p.CapChamfer},
	} {
		if !finite(scalar.value) {
			return fmt.Errorf("%s %v must be finite", scalar.name, scalar.value)
		}
	}
	if !finite(p.Backlash) {
		return fmt.Errorf("backlash %v must be finite", p.Backlash)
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
		return fmt.Errorf("pressure_angle %v must be between 0 and pi/2 radians, exclusive", p.PressureAngle)
	}
	if p.BoreDiameter < 0 {
		return fmt.Errorf("bore_diameter %v must be nonnegative", p.BoreDiameter)
	}
	if p.CapChamfer < 0 {
		return fmt.Errorf("cap_chamfer %v must be nonnegative", p.CapChamfer)
	}
	if limit := p.Module / 2; math.Abs(p.Backlash) > limit {
		return fmt.Errorf("backlash %v must be between %v and %v", p.Backlash, -limit, limit)
	}
	if p.Placement != nil && !p.Placement.IsValid() {
		return fmt.Errorf("placement %v must be a valid frame", *p.Placement)
	}

	d := derive(p)
	if d.root <= 0 {
		return fmt.Errorf("root_radius %v must be positive", d.root)
	}
	if d.base <= 0 {
		return fmt.Errorf("base_radius %v must be positive", d.base)
	}
	if d.tip <= d.base {
		return fmt.Errorf("tip_radius %v must exceed base_radius %v", d.tip, d.base)
	}
	if limit := 2 * d.root; p.BoreDiameter >= limit {
		return fmt.Errorf("bore_diameter %v must be below the root diameter %v", p.BoreDiameter, limit)
	}
	if !finite(d.fillet) {
		return fmt.Errorf("fillet_radius %v must be finite", d.fillet)
	}
	return nil
}

// DefineParameters sets the gear parameters and dimension expressions on t.
func DefineParameters(t *param.Table, p Params) error {
	return defineParameters(t, p)
}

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
		value, err := doc.Param(field.name)
		if err != nil {
			return dimensions{}, fmt.Errorf("read %s: %w", field.name, err)
		}
		*field.dst = value.Base()
	}
	return d, nil
}

// Build constructs and finishes one straight involute gear in doc.
func Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	return Variant{}.Build(ctx, doc, p)
}

// Build constructs a gear in doc using the variant's tooth and finishing options.
func (v Variant) Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	if ctx == nil || doc == nil {
		return nil, fmt.Errorf("build requires a context and document")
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

func (v Variant) assemble(ctx context.Context, r *run) (*decad.Body, error) {
	tooth, err := v.tooth(ctx, r)
	if err != nil {
		return nil, fmt.Errorf("build tooth zero: %w", err)
	}
	s, profile, err := buildRootDiscProfile(ctx, r.world, r.lower, r.d.root)
	if err != nil {
		return nil, err
	}
	disc, err := decad.Extrude(r.doc, s, profile, r.extent).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("extrude root disc: %w", err)
	}
	copies, err := decad.PatternCopies(tooth, decad.CircularPattern{
		Center: r.frame.Origin(), Axis: r.frame.N(), Count: r.teeth,
	}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("pattern tooth: %w", err)
	}
	body, err := decad.Union(append([]*decad.Body{disc, tooth}, copies...)...).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("join root disc and teeth: %w", err)
	}
	if !body.IsSolid() {
		return nil, fmt.Errorf("joined root disc and teeth must form a solid")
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
			return nil, err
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
		return nil, fmt.Errorf("finished gear must be a solid")
	}
	return body, nil
}

func buildRootDiscProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	radius float64,
) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create root disc sketch: %w", err)
	}
	circle := s.CreateCircle(s.Origin(), radius)
	dimension := sketch.NewRadius(circle, radius)
	s.AddConstraint(dimension)
	if err := s.Bind(dimension, world.Params(), "root_radius"); err != nil {
		return nil, nil, fmt.Errorf("bind root_radius: %w", err)
	}
	profile, err := oneProfile(ctx, s, 1)
	if err != nil {
		return nil, nil, fmt.Errorf("root disc: %w", err)
	}
	return s, profile, nil
}

func solveSketch(ctx context.Context, s *sketch.Sketch) error {
	if _, err := s.Solve(ctx); err != nil {
		return fmt.Errorf("solve sketch: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return fmt.Errorf("verify sketch: %w", err)
	}
	return nil
}

func oneProfile(ctx context.Context, s *sketch.Sketch, curves int) (*sketch.Profile, error) {
	if err := solveSketch(ctx, s); err != nil {
		return nil, err
	}
	profiles := s.Profiles()
	if len(profiles) != 1 {
		return nil, fmt.Errorf("profile count %d, want 1", len(profiles))
	}
	profile := profiles[0]
	if err := checkOutline(profile, curves); err != nil {
		return nil, err
	}
	return profile, nil
}

func checkOutline(profile *sketch.Profile, curves int) error {
	if !profile.Valid {
		return fmt.Errorf("profile is invalid")
	}
	if len(profile.Holes) != 0 {
		return fmt.Errorf("profile hole count %d, want 0", len(profile.Holes))
	}
	if len(profile.Outer) != curves {
		return fmt.Errorf("profile outer curve count %d, want %d", len(profile.Outer), curves)
	}
	return nil
}

func validateProfileInputs(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params) error {
	if ctx == nil || world == nil || plane == nil {
		return fmt.Errorf("profile requires a context, world and plane")
	}
	return validate(p)
}

// BuildProfile draws the unfilleted whole-gear outline on plane and returns
// the solved, verified sketch and its profile.
func BuildProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params,
) (*sketch.Sketch, *sketch.Profile, error) {
	if err := validateProfileInputs(ctx, world, plane, p); err != nil {
		return nil, nil, err
	}
	s, profile, _, err := buildGearProfile(ctx, world, plane, p, derive(p))
	return s, profile, err
}

// BuildTwistedProfile draws the unfilleted outline on plane with each tooth
// turned by twist radians about the sketch origin. It returns the solved,
// verified sketch, its profile and the root contacts in sketch coordinates
// in millimeters, with the right then left contact for each tooth in index order.
func BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, twist float64,
) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	if err := validateProfileInputs(ctx, world, plane, p); err != nil {
		return nil, nil, nil, err
	}
	if !finite(twist) {
		return nil, nil, nil, fmt.Errorf("twist %v must be finite", twist)
	}
	s, profile, roots, err := buildGearProfileTwisted(ctx, world, plane, p, derive(p), twist)
	if err != nil {
		return nil, nil, nil, err
	}
	return s, profile, coordinates(roots), nil
}

func buildGearProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions,
) (*sketch.Sketch, *sketch.Profile, []point, error) {
	return buildGearProfileTwisted(ctx, world, plane, p, d, 0)
}

func buildGearProfileTwisted(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, twist float64,
) (*sketch.Sketch, *sketch.Profile, []point, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("create whole-gear sketch: %w", err)
	}
	if d.base < d.root {
		profile, roots, err := embeddedOutline(ctx, s, p, d, twist)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("embedded whole-gear profile: %w", err)
		}
		return s, profile, roots, nil
	}
	profile, roots, err := ordinaryOutline(ctx, s, p, d, twist)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("ordinary whole-gear profile: %w", err)
	}
	return s, profile, roots, nil
}

func ordinaryOutline(ctx context.Context, s *sketch.Sketch, p Params, d dimensions,
	twist float64,
) (*sketch.Profile, []point, error) {
	roots := make([]point, 0, 2*p.Teeth)
	var firstRight, previousLeft *sketch.Point
	for k := range p.Teeth {
		angle := toothAngle(p, k) + twist
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
		lp, rp := dimensionFlankPoints(s, left, right, false)
		leftRoot, rightRoot := rootContact(left[0], d), rootContact(right[0], d)
		lr := sketchcheck.DimensionArcEnd(s, leftRoot.x, leftRoot.y)
		rr := sketchcheck.DimensionPoint(s, rightRoot.x, rightRoot.y)
		roots = append(roots, rightRoot, leftRoot)
		if k == 0 {
			firstRight = rr
		} else {
			s.CreateArc(s.Origin(), previousLeft, rr)
		}
		if err := drawOrdinaryTooth(s, lp, rp, lr, rr); err != nil {
			return nil, nil, fmt.Errorf("tooth %d: %w", k, err)
		}
		previousLeft = lr
	}
	s.CreateArc(s.Origin(), previousLeft, firstRight)
	profile, err := oneProfile(ctx, s, 6*p.Teeth)
	if err != nil {
		return nil, nil, err
	}
	return profile, roots, nil
}

func embeddedOutline(ctx context.Context, s *sketch.Sketch, p Params, d dimensions,
	twist float64,
) (*sketch.Profile, []point, error) {
	slots := make(map[*sketch.FitSpline]int, 2*p.Teeth)
	for k := range p.Teeth {
		angle := toothAngle(p, k) + twist
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
		lp, rp := dimensionFlankPoints(s, left, right, false)
		lf, rf, err := drawFlanks(s, lp, rp)
		if err != nil {
			return nil, nil, fmt.Errorf("tooth %d: %w", k, err)
		}
		slots[rf], slots[lf] = 2*k, 2*k+1
	}
	circle := s.CreateCircle(s.Origin(), d.root)
	s.AddConstraint(sketch.NewRadius(circle, d.root))
	if err := solveSketch(ctx, s); err != nil {
		return nil, nil, err
	}
	profiles := s.Profiles()
	if len(profiles) == 0 {
		return nil, nil, fmt.Errorf("bounded region count 0, want at least 1")
	}
	indices := make([]int, len(profiles))
	for i, profile := range profiles {
		if !profile.Valid {
			return nil, nil, fmt.Errorf("bounded region %d is invalid", i)
		}
		indices[i] = i
	}
	profile, err := s.UnionProfiles(indices...)
	if err != nil {
		return nil, nil, fmt.Errorf("union bounded regions: %w", err)
	}
	if err := checkOutline(profile, 4*p.Teeth); err != nil {
		return nil, nil, err
	}

	// The spline identity places each certified root trim in tooth order,
	// regardless of where the outline traversal starts.
	roots := make([]point, 2*p.Teeth)
	for _, edge := range profile.Outer {
		flank, ok := edge.Entity.(*sketch.FitSpline)
		if !ok {
			continue
		}
		slot, ok := slots[flank]
		if !ok {
			return nil, nil, fmt.Errorf("unknown or duplicate flank on embedded outline")
		}
		if !edge.Partial || !edge.TExact {
			return nil, nil, fmt.Errorf("tooth %d flank %d has no certified root trim", slot/2, slot%2)
		}
		x, y := flank.Eval(edge.TStart)
		if radius := math.Hypot(x, y); math.Abs(radius-d.root) > 1e-8 {
			return nil, nil, fmt.Errorf("tooth %d flank %d trim radius %v, want %v", slot/2, slot%2, radius, d.root)
		}
		roots[slot] = point{x, y}
		delete(slots, flank)
	}
	if len(slots) != 0 {
		return nil, nil, fmt.Errorf("trimmed flank count %d, want %d", len(roots)-len(slots), len(roots))
	}
	return profile, roots, nil
}

func filletRoots(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point,
	radius float64,
) (*decad.Body, error) {
	return filletRootsValue(ctx, body, frame, roots, units.Millimeters(radius))
}

func filletRootsValue(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point,
	radius units.Value,
) (*decad.Body, error) {
	if len(roots) == 0 {
		return nil, fmt.Errorf("root contact count 0, want at least 1")
	}
	axis := frame.N()
	axial, err := decad.Edges(decad.ParallelTo(axis)).SelectEdges(body)
	if err != nil {
		return nil, fmt.Errorf("select axial edges: %w", err)
	}
	worldRoots := make([]r3.Vec, len(roots))
	for i, root := range roots {
		worldRoots[i] = toWorld(frame, root)
	}
	matchesRoot := func(p r3.Vec) bool {
		for _, root := range worldRoots {
			delta := p.Sub(root)
			if delta.Dot(delta) <= 1e-12 {
				return true
			}
		}
		return false
	}

	corners := make([]r3.Vec, 0, len(roots))
	for _, edge := range axial {
		start := edge.Start().Position().Value
		if matchesRoot(start) {
			corners = append(corners, start)
			continue
		}
		end := edge.End().Position().Value
		if matchesRoot(end) {
			corners = append(corners, end)
		}
	}
	if len(corners) != len(roots) {
		return nil, fmt.Errorf("matched root edge count %d, want %d", len(corners), len(roots))
	}
	selection := decad.Edges(decad.ParallelTo(axis), decad.EndpointAt(corners[0]))
	for _, corner := range corners[1:] {
		selection = selection.Or(decad.ParallelTo(axis), decad.EndpointAt(corner))
	}
	gear, err := decad.Fillet(body, selection.Exactly(len(corners)), radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("fillet ordinary root edges: %w", err)
	}
	return gear, nil
}

func filletEmbedded(ctx context.Context, body *decad.Body, frame r3.Frame, teeth int,
	radius units.Value,
) (*decad.Body, error) {
	selection := decad.Edges(decad.ParallelTo(frame.N()), decad.Concave()).Exactly(2 * teeth)
	gear, err := decad.Fillet(body, selection, radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("fillet embedded root edges: %w", err)
	}
	return gear, nil
}

// CutThroughBore cuts a centered through-bore into body using the positive
// diameter, thickness, and optional placement in p. Lengths are in millimeters.
func CutThroughBore(ctx context.Context, doc *decad.Document, body *decad.Body, p Params) (*decad.Body, error) {
	if ctx == nil || doc == nil || body == nil {
		return nil, fmt.Errorf("through-bore requires a context, document and body")
	}
	if !finite(p.BoreDiameter) || p.BoreDiameter <= 0 {
		return nil, fmt.Errorf("bore_diameter %v must be finite and positive", p.BoreDiameter)
	}
	if err := defineParameters(doc.Params(), p); err != nil {
		return nil, fmt.Errorf("define bore parameters: %w", err)
	}
	return cutBore(ctx, doc, body, p)
}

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
	body, err := decad.Cut(gear, tool).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("cut through-bore: %w", err)
	}
	return body, nil
}

func buildBoreProfile(ctx context.Context, world *sketch.World, p Params,
	margin float64,
) (*sketch.Sketch, *sketch.Profile, error) {
	if err := defineParameters(world.Params(), p); err != nil {
		return nil, nil, fmt.Errorf("define bore sketch parameters: %w", err)
	}
	frame, err := placement(p)
	if err != nil {
		return nil, nil, fmt.Errorf("resolve bore placement: %w", err)
	}
	// Start below the lower cap so the tool extends beyond both caps.
	frame, err = shifted(frame, -margin)
	if err != nil {
		return nil, nil, fmt.Errorf("shift bore frame: %w", err)
	}
	plane, err := world.CreatePlaneFromFrame(frame)
	if err != nil {
		return nil, nil, fmt.Errorf("create bore tool plane: %w", err)
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create bore tool sketch: %w", err)
	}
	circle := s.CreateCircle(s.Origin(), p.BoreDiameter/2)
	diameter := sketch.NewDiameter(circle, p.BoreDiameter)
	s.AddConstraint(diameter)
	if err := s.Bind(diameter, world.Params(), "bore_diameter"); err != nil {
		return nil, nil, fmt.Errorf("bind bore_diameter: %w", err)
	}
	profile, err := oneProfile(ctx, s, 1)
	if err != nil {
		return nil, nil, fmt.Errorf("bore tool: %w", err)
	}
	return s, profile, nil
}

// ChamferOuterCaps cuts an equal setback in millimeters around the outer loop
// of each cap. The cap references must identify both loops.
func ChamferOuterCaps(ctx context.Context, gear *decad.Body, distance float64) (*decad.Body, error) {
	if ctx == nil || gear == nil {
		return nil, fmt.Errorf("cap chamfer requires a context and body")
	}
	if !finite(distance) || distance <= 0 {
		return nil, fmt.Errorf("cap_chamfer %v must be finite and positive", distance)
	}
	return chamferCaps(ctx, gear, units.Millimeters(distance))
}

func chamferCaps(ctx context.Context, gear *decad.Body, setback units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.OuterLoopOf(decad.CapStart(gear))).Or(decad.OuterLoopOf(decad.CapEnd(gear)))
	body, err := decad.Chamfer(gear, selection, setback).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("chamfer outer caps: %w", err)
	}
	return body, nil
}
