// Package spurgear builds straight involute gears and their planar sections.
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

// Params defines a spur gear and where to build it.
type Params struct {
	// Module is the tooth module in millimeters.
	Module float64
	// Teeth is the tooth count.
	Teeth int
	// PressureAngle is the pressure angle in radians.
	PressureAngle float64
	// Thickness is the axial thickness in millimeters.
	Thickness float64
	// Samples is the number of spline fit points per flank.
	Samples int
	// BoreDiameter is the through-bore diameter in millimeters. Zero omits the bore.
	BoreDiameter float64
	// CapChamfer is the outer cap setback in millimeters. Zero omits the chamfer.
	CapChamfer float64
	// Backlash is the pitch-circle thinning in millimeters. Negative values thicken the teeth.
	Backlash float64
	// Placement sets the gear center and lower cap plane. Nil selects the world XY frame.
	Placement *r3.Frame
}

// DefaultParams returns the standard 17-tooth gear parameters.
func DefaultParams() Params {
	return Params{Module: 1, Teeth: 17, PressureAngle: 20 * math.Pi / 180, Thickness: 10, Samples: 15, Backlash: 0.05}
}

// RejectPlacement returns an error naming model when a placement was supplied.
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
	if !finite(p.Backlash) {
		return fmt.Errorf("backlash %v must be finite", p.Backlash)
	}
	switch {
	case p.Module <= 0:
		return fmt.Errorf("module %v must be positive", p.Module)
	case p.Thickness <= 0:
		return fmt.Errorf("thickness %v must be positive", p.Thickness)
	case p.Teeth < 3:
		return fmt.Errorf("teeth %d must be at least 3", p.Teeth)
	case p.Samples < 3:
		return fmt.Errorf("samples %d must be at least 3", p.Samples)
	case p.PressureAngle <= 0 || p.PressureAngle >= math.Pi/2:
		return fmt.Errorf("pressure_angle %v must be between 0 and pi/2, exclusive", p.PressureAngle)
	case p.BoreDiameter < 0:
		return fmt.Errorf("bore_diameter %v must be nonnegative", p.BoreDiameter)
	case p.CapChamfer < 0:
		return fmt.Errorf("cap_chamfer %v must be nonnegative", p.CapChamfer)
	case math.Abs(p.Backlash) > p.Module/2:
		return fmt.Errorf("backlash %v must be within ±%v", p.Backlash, p.Module/2)
	case p.Placement != nil && !p.Placement.IsValid():
		return fmt.Errorf("placement %+v must be a valid frame", *p.Placement)
	}
	d := derive(p)
	switch {
	case d.root <= 0:
		return fmt.Errorf("root_radius %v must be positive", d.root)
	case d.base <= 0:
		return fmt.Errorf("base_radius %v must be positive", d.base)
	case d.tip <= d.base:
		return fmt.Errorf("tip_radius %v must exceed base_radius %v", d.tip, d.base)
	case p.BoreDiameter >= 2*d.root:
		return fmt.Errorf("bore_diameter %v must be below root diameter %v", p.BoreDiameter, 2*d.root)
	case !finite(d.fillet):
		return fmt.Errorf("fillet_radius %v must be finite", d.fillet)
	}
	return nil
}

// DefineParameters records p and the derived gear expressions in t.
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
	for _, entry := range []struct {
		name string
		dest *float64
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
			return dimensions{}, fmt.Errorf("read %s: %w", entry.name, err)
		}
		*entry.dest = value.Base()
	}
	return d, nil
}

// Build adds a finished spur gear to doc and returns its solid body.
func Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	return Variant{}.Build(ctx, doc, p)
}

// Build adds a finished spur gear to doc using the configured variant.
func (v Variant) Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	if ctx == nil {
		return nil, fmt.Errorf("build requires a context")
	}
	if doc == nil {
		return nil, fmt.Errorf("build requires a document")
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
	s, profile, err := buildRootDisc(ctx, r.world, r.lower, r.d)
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
		return nil, fmt.Errorf("pattern tooth zero: %w", err)
	}
	body, err := decad.Union(append([]*decad.Body{disc, tooth}, copies...)...).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("join root disc and teeth: %w", err)
	}
	if !body.IsSolid() {
		return nil, fmt.Errorf("joined spur gear is not solid")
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
		return nil, fmt.Errorf("finished spur gear is not solid")
	}
	return body, nil
}

func buildRootDisc(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	d dimensions) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create root disc sketch: %w", err)
	}
	circle := s.CreateCircle(s.Origin(), d.root)
	radius := sketch.NewRadius(circle, d.root)
	s.AddConstraint(radius)
	if err := s.Bind(radius, world.Params(), "root_radius"); err != nil {
		return nil, nil, fmt.Errorf("bind root disc root_radius: %w", err)
	}
	profile, err := singleProfile(ctx, s, "root disc", 1)
	if err != nil {
		return nil, nil, err
	}
	return s, profile, nil
}

func validateProfileInputs(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params) error {
	if ctx == nil {
		return fmt.Errorf("profile requires a context")
	}
	if world == nil {
		return fmt.Errorf("profile requires a sketch world")
	}
	if plane == nil {
		return fmt.Errorf("profile requires a sketch plane")
	}
	return validate(p)
}

// BuildProfile returns the solved, verified unfilleted gear outline on plane.
func BuildProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params) (*sketch.Sketch, *sketch.Profile, error) {
	if err := validateProfileInputs(ctx, world, plane, p); err != nil {
		return nil, nil, err
	}
	s, profile, _, err := buildGearProfile(ctx, world, plane, p, derive(p))
	return s, profile, err
}

// BuildTwistedProfile returns the solved, verified unfilleted gear outline,
// rotated in sketch coordinates by twist radians. Its root contacts are
// returned right then left for each tooth in ascending tooth order.
func BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, twist float64) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	if err := validateProfileInputs(ctx, world, plane, p); err != nil {
		return nil, nil, nil, err
	}
	if !finite(twist) {
		return nil, nil, nil, fmt.Errorf("twist %v must be finite", twist)
	}
	s, profile, contacts, err := buildGearProfileTwisted(ctx, world, plane, p, derive(p), twist)
	if err != nil {
		return nil, nil, nil, err
	}
	return s, profile, coordinatePairs(contacts), nil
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
		return nil, nil, nil, fmt.Errorf("create ordinary outline sketch: %w", err)
	}
	var firstRight, previousLeft *sketch.Point
	contacts := make([]point, 0, 2*p.Teeth)
	for k := range p.Teeth {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, toothAngle(p, k)+twist)
		lp, rp := dimensionFlanks(s, left, right, false)
		leftRoot, rightRoot := rootContact(left[0], d), rootContact(right[0], d)
		lr, rr := dimensionRoots(s, leftRoot, rightRoot)
		contacts = append(contacts, rightRoot, leftRoot)
		if k == 0 {
			firstRight = rr
		} else {
			s.CreateArc(s.Origin(), previousLeft, rr)
		}
		s.CreateLine(rr, rp[0])
		if _, _, err := createFlanks(s, lp, rp, k); err != nil {
			return nil, nil, nil, err
		}
		s.CreateLine(lp[0], lr)
		previousLeft = lr
	}
	s.CreateArc(s.Origin(), previousLeft, firstRight)
	profile, err := singleProfile(ctx, s, "ordinary outline", 6*p.Teeth)
	if err != nil {
		return nil, nil, nil, err
	}
	return s, profile, contacts, nil
}

func buildEmbeddedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("create embedded outline sketch: %w", err)
	}
	slots := make(map[*sketch.FitSpline]int, 2*p.Teeth)
	for k := range p.Teeth {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, toothAngle(p, k)+twist)
		lp, rp := dimensionFlanks(s, left, right, false)
		lf, rf, err := createFlanks(s, lp, rp, k)
		if err != nil {
			return nil, nil, nil, err
		}
		slots[rf], slots[lf] = 2*k, 2*k+1
	}
	circle := s.CreateCircle(s.Origin(), d.root)
	s.AddConstraint(sketch.NewRadius(circle, d.root))
	if err := solveSketch(ctx, s, "embedded outline"); err != nil {
		return nil, nil, nil, err
	}
	regions := s.Profiles()
	if len(regions) == 0 {
		return nil, nil, nil, fmt.Errorf("embedded outline has 0 regions, expected at least 1")
	}
	indices := make([]int, len(regions))
	for i, region := range regions {
		if !region.Valid {
			return nil, nil, nil, fmt.Errorf("embedded outline region %d is invalid", i)
		}
		indices[i] = i
	}
	profile, err := s.UnionProfiles(indices...)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("union embedded outline regions: %w", err)
	}
	if err := checkProfile(profile, "embedded outline", 4*p.Teeth); err != nil {
		return nil, nil, nil, err
	}
	contacts, err := embeddedContacts(profile, slots, d.root)
	if err != nil {
		return nil, nil, nil, err
	}
	return s, profile, contacts, nil
}

func embeddedContacts(profile *sketch.Profile, slots map[*sketch.FitSpline]int, radius float64) ([]point, error) {
	contacts := make([]point, len(slots))
	filled := make([]bool, len(slots))
	for _, edge := range profile.Outer {
		flank, ok := edge.Entity.(*sketch.FitSpline)
		if !ok {
			continue
		}
		// Match the original spline to recover tooth and side independently of loop traversal.
		slot, ok := slots[flank]
		if !ok {
			return nil, fmt.Errorf("embedded outline has an unknown flank")
		}
		if filled[slot] {
			return nil, fmt.Errorf("embedded outline tooth %d flank %d has a duplicate trim", slot/2, slot%2)
		}
		if !edge.Partial || !edge.TExact {
			return nil, fmt.Errorf("embedded outline tooth %d flank %d has no certified trim", slot/2, slot%2)
		}
		x, y := flank.Eval(edge.TStart)
		if actual := math.Hypot(x, y); math.Abs(actual-radius) > 1e-8 {
			return nil, fmt.Errorf("embedded outline tooth %d flank %d contacts radius %v, expected %v", slot/2, slot%2, actual, radius)
		}
		contacts[slot] = point{x, y}
		filled[slot] = true
	}
	for slot, exists := range filled {
		if !exists {
			return nil, fmt.Errorf("embedded outline tooth %d flank %d is missing its root contact", slot/2, slot%2)
		}
	}
	return contacts, nil
}

func solveSketch(ctx context.Context, s *sketch.Sketch, stage string) error {
	if _, err := s.Solve(ctx); err != nil {
		return fmt.Errorf("solve %s sketch: %w", stage, err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return fmt.Errorf("verify %s sketch: %w", stage, err)
	}
	return nil
}

func singleProfile(ctx context.Context, s *sketch.Sketch, stage string, curves int) (*sketch.Profile, error) {
	if err := solveSketch(ctx, s, stage); err != nil {
		return nil, err
	}
	profiles := s.Profiles()
	if len(profiles) != 1 {
		return nil, fmt.Errorf("%s has %d profiles, expected 1", stage, len(profiles))
	}
	profile := profiles[0]
	if err := checkProfile(profile, stage, curves); err != nil {
		return nil, err
	}
	return profile, nil
}

func checkProfile(profile *sketch.Profile, stage string, curves int) error {
	if !profile.Valid {
		return fmt.Errorf("%s profile is invalid", stage)
	}
	if len(profile.Holes) != 0 {
		return fmt.Errorf("%s profile has %d holes, expected 0", stage, len(profile.Holes))
	}
	if len(profile.Outer) != curves {
		return fmt.Errorf("%s profile has %d outer curves, expected %d", stage, len(profile.Outer), curves)
	}
	return nil
}

func filletRoots(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point,
	radius float64) (*decad.Body, error) {
	return filletRootsValue(ctx, body, frame, roots, units.Millimeters(radius))
}

func filletRootsValue(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point,
	radius units.Value) (*decad.Body, error) {
	axis := frame.N()
	edges, err := decad.Edges(decad.ParallelTo(axis)).SelectEdges(body)
	if err != nil {
		return nil, fmt.Errorf("select axial edges: %w", err)
	}
	worldRoots := make([]r3.Vec, len(roots))
	for i, root := range roots {
		worldRoots[i] = toWorld(frame, root)
	}
	matchesRoot := func(endpoint r3.Vec) bool {
		for _, root := range worldRoots {
			if endpoint.Sub(root).Len() <= 1e-6 {
				return true
			}
		}
		return false
	}
	corners := make([]r3.Vec, 0, len(roots))
	for _, edge := range edges {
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
		return nil, fmt.Errorf("matched %d axial root edges, expected %d", len(corners), len(roots))
	}
	if len(corners) == 0 {
		return nil, fmt.Errorf("matched 0 axial root edges, expected at least 1")
	}
	selection := decad.Edges(decad.ParallelTo(axis), decad.EndpointAt(corners[0]))
	for _, corner := range corners[1:] {
		selection = selection.Or(decad.ParallelTo(axis), decad.EndpointAt(corner))
	}
	result, err := decad.Fillet(body, selection.Exactly(len(corners)), radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("fillet ordinary root edges: %w", err)
	}
	return result, nil
}

func filletEmbedded(ctx context.Context, body *decad.Body, frame r3.Frame, teeth int,
	radius units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.ParallelTo(frame.N()), decad.Concave()).Exactly(2 * teeth)
	result, err := decad.Fillet(body, selection, radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("fillet embedded root edges: %w", err)
	}
	return result, nil
}

// CutThroughBore cuts the centered bore from a body spanning the axial thickness
// in p. Its diameter and thickness are in millimeters.
func CutThroughBore(ctx context.Context, doc *decad.Document, body *decad.Body,
	p Params) (*decad.Body, error) {
	if ctx == nil || doc == nil || body == nil {
		return nil, fmt.Errorf("cut through-bore requires a context, document, and body")
	}
	if !finite(p.BoreDiameter) || p.BoreDiameter <= 0 {
		return nil, fmt.Errorf("bore_diameter %v must be finite and positive", p.BoreDiameter)
	}
	if err := defineParameters(doc.Params(), p); err != nil {
		return nil, fmt.Errorf("define through-bore parameters: %w", err)
	}
	return cutBore(ctx, doc, body, p)
}

func cutBore(ctx context.Context, doc *decad.Document, gear *decad.Body, p Params) (*decad.Body, error) {
	margin, err := doc.Param("tool_margin")
	if err != nil {
		return nil, fmt.Errorf("read tool_margin: %w", err)
	}
	length, err := doc.Param("bore_tool_length")
	if err != nil {
		return nil, fmt.Errorf("read bore_tool_length: %w", err)
	}
	s, profile, err := buildBoreProfile(ctx, sketch.NewWorld(), p, margin.Base())
	if err != nil {
		return nil, err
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
	margin float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := defineParameters(world.Params(), p); err != nil {
		return nil, nil, fmt.Errorf("define bore sketch parameters: %w", err)
	}
	frame, err := placement(p)
	if err != nil {
		return nil, nil, fmt.Errorf("resolve bore placement: %w", err)
	}
	// Start below the lower cap so the tool crosses both cap planes.
	frame, err = shifted(frame, -margin)
	if err != nil {
		return nil, nil, fmt.Errorf("shift bore tool frame: %w", err)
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
	profile, err := singleProfile(ctx, s, "bore tool", 1)
	if err != nil {
		return nil, nil, err
	}
	return s, profile, nil
}

// ChamferOuterCaps chamfers the outer loop of each cap by distance millimeters.
func ChamferOuterCaps(ctx context.Context, gear *decad.Body, distance float64) (*decad.Body, error) {
	if ctx == nil || gear == nil {
		return nil, fmt.Errorf("chamfer outer caps requires a context and body")
	}
	if !finite(distance) || distance <= 0 {
		return nil, fmt.Errorf("chamfer distance %v must be finite and positive", distance)
	}
	return chamferCaps(ctx, gear, units.Millimeters(distance))
}

func chamferCaps(ctx context.Context, gear *decad.Body, setback units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.OuterLoopOf(decad.CapStart(gear))).Or(
		decad.OuterLoopOf(decad.CapEnd(gear)))
	body, err := decad.Chamfer(gear, selection, setback).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("chamfer outer caps: %w", err)
	}
	return body, nil
}
