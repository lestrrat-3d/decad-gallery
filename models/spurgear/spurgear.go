// Package spurgear builds parametric straight involute gears.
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

// Params specifies the geometry and placement of one spur gear.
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
	// Backlash is tooth thinning at the pitch circle in millimeters. Positive
	// values thin the teeth, negative values thicken them, and zero gives half-pitch thickness.
	Backlash float64
	// Placement defines the lower cap plane and centers tooth zero on its U axis.
	// Nil uses the world XY plane at the origin, with the gear extending along +Z.
	Placement *r3.Frame
}

// DefaultParams returns a 17-tooth gear with module 1 mm and 0.05 mm backlash.
func DefaultParams() Params {
	return Params{Module: 1, Teeth: 17, PressureAngle: 20 * math.Pi / 180, Thickness: 10, Samples: 15, Backlash: 0.05}
}

// RejectPlacement returns an error when p requests a placement that model does not support.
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

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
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
		return fmt.Errorf("pressure_angle %v must be between 0 and pi/2 radians", p.PressureAngle)
	case p.BoreDiameter < 0:
		return fmt.Errorf("bore_diameter %v must be nonnegative", p.BoreDiameter)
	case p.CapChamfer < 0:
		return fmt.Errorf("cap_chamfer %v must be nonnegative", p.CapChamfer)
	case math.Abs(p.Backlash) > p.Module/2:
		return fmt.Errorf("backlash %v must be within ±%v", p.Backlash, p.Module/2)
	case p.Placement != nil && !p.Placement.IsValid():
		return fmt.Errorf("placement %v must be a valid frame", *p.Placement)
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
		return fmt.Errorf("bore_diameter %v must be below the root diameter %v", p.BoreDiameter, 2*d.root)
	case !finite(d.fillet):
		return fmt.Errorf("fillet_radius %v must be finite", d.fillet)
	}
	return nil
}

// DefineParameters records the gear inputs and derived expressions in t.
func DefineParameters(t *param.Table, p Params) error {
	return defineParameters(t, p)
}

func defineParameters(t *param.Table, p Params) error {
	if err := t.SetValue("module", units.Millimeters(p.Module)); err != nil {
		return fmt.Errorf("set module: %w", err)
	}
	if err := t.SetNumber("teeth", float64(p.Teeth)); err != nil {
		return fmt.Errorf("set teeth: %w", err)
	}
	if err := t.SetValue("pressure_angle", units.Radians(p.PressureAngle)); err != nil {
		return fmt.Errorf("set pressure_angle: %w", err)
	}
	if err := t.SetValue("thickness", units.Millimeters(p.Thickness)); err != nil {
		return fmt.Errorf("set thickness: %w", err)
	}
	if err := t.SetNumber("samples", float64(p.Samples)); err != nil {
		return fmt.Errorf("set samples: %w", err)
	}
	if err := t.SetValue("bore_diameter", units.Millimeters(p.BoreDiameter)); err != nil {
		return fmt.Errorf("set bore_diameter: %w", err)
	}
	if err := t.SetValue("cap_chamfer", units.Millimeters(p.CapChamfer)); err != nil {
		return fmt.Errorf("set cap_chamfer: %w", err)
	}
	if err := t.SetValue("backlash", units.Millimeters(p.Backlash)); err != nil {
		return fmt.Errorf("set backlash: %w", err)
	}
	if err := t.SetExpr("tool_margin", "1", units.Millimeter); err != nil {
		return fmt.Errorf("set tool_margin: %w", err)
	}
	if err := t.SetExpr("pitch_radius", "module * teeth / 2", units.Millimeter); err != nil {
		return fmt.Errorf("set pitch_radius: %w", err)
	}
	if err := t.SetExpr("base_radius", "pitch_radius * cos(pressure_angle)", units.Millimeter); err != nil {
		return fmt.Errorf("set base_radius: %w", err)
	}
	if err := t.SetExpr("root_radius", "(module * teeth - 2.5 * module) / 2", units.Millimeter); err != nil {
		return fmt.Errorf("set root_radius: %w", err)
	}
	if err := t.SetExpr("tip_radius", "(module * teeth + 2 * module) / 2", units.Millimeter); err != nil {
		return fmt.Errorf("set tip_radius: %w", err)
	}
	if err := t.SetExpr("involute_angle", "tan(pressure_angle) - deg(pressure_angle) * pi / 180", units.One); err != nil {
		return fmt.Errorf("set involute_angle: %w", err)
	}
	if err := t.SetExpr("fillet_radius", "0.9 * root_radius * (pi / teeth - 2 * involute_angle) / 2", units.Millimeter); err != nil {
		return fmt.Errorf("set fillet_radius: %w", err)
	}
	if err := t.SetExpr("bore_tool_length", "thickness + 2 * tool_margin", units.Millimeter); err != nil {
		return fmt.Errorf("set bore_tool_length: %w", err)
	}
	return nil
}

func readDimensions(doc *decad.Document) (dimensions, error) {
	var d dimensions
	for _, entry := range []struct {
		name  string
		value *float64
	}{
		{"pitch_radius", &d.pitch}, {"base_radius", &d.base}, {"root_radius", &d.root},
		{"tip_radius", &d.tip}, {"fillet_radius", &d.fillet}, {"backlash", &d.backlash},
	} {
		value, err := doc.Param(entry.name)
		if err != nil {
			return dimensions{}, fmt.Errorf("read %s: %w", entry.name, err)
		}
		*entry.value = value.Base()
	}
	return d, nil
}

// Build builds one solid spur gear in doc. The context and document must be nonnil.
func Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	return Variant{}.Build(ctx, doc, p)
}

// Build builds one solid spur gear using the variant's construction options.
// The context and document must be nonnil.
func (v Variant) Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	if ctx == nil {
		return nil, fmt.Errorf("context must be nonnil")
	}
	if doc == nil {
		return nil, fmt.Errorf("document must be nonnil")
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
		return nil, fmt.Errorf("build tooth 0: %w", err)
	}
	disc, err := extrudeRootDisc(ctx, r)
	if err != nil {
		return nil, err
	}
	copies, err := decad.PatternCopies(tooth, decad.CircularPattern{
		Center: r.frame.Origin(),
		Axis:   r.frame.N(),
		Count:  r.teeth,
	}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("pattern tooth: %w", err)
	}
	body, err := decad.Union(append([]*decad.Body{disc, tooth}, copies...)...).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("join root disc and teeth: %w", err)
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
		return nil, fmt.Errorf("finished gear is not solid")
	}
	return body, nil
}

func extrudeRootDisc(ctx context.Context, r *run) (*decad.Body, error) {
	s, profile, err := buildRootDiscProfile(ctx, r.world, r.lower, r.d)
	if err != nil {
		return nil, err
	}
	disc, err := decad.Extrude(r.doc, s, profile, r.extent).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("extrude root disc: %w", err)
	}
	return disc, nil
}

func buildRootDiscProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	d dimensions) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create root disc sketch: %w", err)
	}
	circle := s.CreateCircle(s.Origin(), d.root)
	radius := sketch.NewRadius(circle, d.root)
	s.AddConstraint(radius)
	if err := s.Bind(radius, world.Params(), "root_radius"); err != nil {
		return nil, nil, fmt.Errorf("bind root_radius: %w", err)
	}
	profile, err := singleProfile(ctx, s, 1)
	if err != nil {
		return nil, nil, fmt.Errorf("root disc profile: %w", err)
	}
	return s, profile, nil
}

// BuildProfile returns the solved and verified unfilleted gear outline on plane.
func BuildProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params) (*sketch.Sketch, *sketch.Profile, error) {
	if err := checkProfileInputs(ctx, world, plane, p); err != nil {
		return nil, nil, err
	}
	s, profile, _, err := buildGearProfile(ctx, world, plane, p, derive(p))
	return s, profile, err
}

// BuildTwistedProfile returns the solved and verified gear outline rotated by
// twist radians about the sketch origin. It returns each tooth's right and left
// root contacts in ascending tooth order, in sketch coordinates in millimeters.
func BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params,
	twist float64) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	if err := checkProfileInputs(ctx, world, plane, p); err != nil {
		return nil, nil, nil, err
	}
	if !finite(twist) {
		return nil, nil, nil, fmt.Errorf("twist %v must be finite", twist)
	}
	s, profile, contacts, err := buildGearProfileTwisted(ctx, world, plane, p, derive(p), twist)
	if err != nil {
		return nil, nil, nil, err
	}
	return s, profile, pointPairs(contacts), nil
}

func checkProfileInputs(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params) error {
	switch {
	case ctx == nil:
		return fmt.Errorf("context must be nonnil")
	case world == nil:
		return fmt.Errorf("world must be nonnil")
	case plane == nil:
		return fmt.Errorf("plane must be nonnil")
	}
	return validate(p)
}

func buildGearProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params,
	d dimensions) (*sketch.Sketch, *sketch.Profile, []point, error) {
	return buildGearProfileTwisted(ctx, world, plane, p, d, 0)
}

func buildGearProfileTwisted(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params,
	d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("create gear outline sketch: %w", err)
	}
	if d.base < d.root {
		profile, contacts, err := embeddedOutline(ctx, s, p, d, twist)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("embedded gear outline: %w", err)
		}
		return s, profile, contacts, nil
	}

	var firstRightRoot, previousLeftRoot *sketch.Point
	contacts := make([]point, 0, 2*p.Teeth)
	for k := range p.Teeth {
		tooth := dimensionOrdinaryTooth(s, p, d, toothAngle(p, k)+twist)
		contacts = append(contacts, tooth.rightContact, tooth.leftContact)
		if k == 0 {
			firstRightRoot = tooth.rightRoot
		} else {
			s.CreateArc(s.Origin(), previousLeftRoot, tooth.rightRoot)
		}
		if err := tooth.draw(s); err != nil {
			return nil, nil, nil, fmt.Errorf("draw tooth %d: %w", k, err)
		}
		previousLeftRoot = tooth.leftRoot
	}
	s.CreateArc(s.Origin(), previousLeftRoot, firstRightRoot)
	profile, err := singleProfile(ctx, s, 6*p.Teeth)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("ordinary gear outline: %w", err)
	}
	return s, profile, contacts, nil
}

func embeddedOutline(ctx context.Context, s *sketch.Sketch, p Params, d dimensions,
	twist float64) (*sketch.Profile, []point, error) {
	slots := make(map[*sketch.FitSpline]int, 2*p.Teeth)
	for k := range p.Teeth {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, toothAngle(p, k)+twist)
		l, r := dimensionFlanks(s, left, right, false)
		leftSpline, rightSpline, err := drawFlanks(s, l, r)
		if err != nil {
			return nil, nil, fmt.Errorf("draw tooth %d: %w", k, err)
		}
		slots[rightSpline], slots[leftSpline] = 2*k, 2*k+1
	}
	circle := s.CreateCircle(s.Origin(), d.root)
	s.AddConstraint(sketch.NewRadius(circle, d.root))
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, nil, err
	}
	regions := s.Profiles()
	if len(regions) == 0 {
		return nil, nil, fmt.Errorf("found 0 sketch regions, want at least 1")
	}
	indices := make([]int, len(regions))
	for i, region := range regions {
		if !region.Valid {
			return nil, nil, fmt.Errorf("sketch region %d is invalid", i)
		}
		indices[i] = i
	}
	profile, err := s.UnionProfiles(indices...)
	if err != nil {
		return nil, nil, fmt.Errorf("union sketch regions: %w", err)
	}
	if err := checkBoundary(profile, 4*p.Teeth); err != nil {
		return nil, nil, err
	}

	// Use spline identity to preserve tooth and flank order across the union.
	contacts := make([]point, 2*p.Teeth)
	for _, edge := range profile.Outer {
		spline, ok := edge.Entity.(*sketch.FitSpline)
		if !ok {
			continue
		}
		slot, ok := slots[spline]
		if !ok {
			return nil, nil, fmt.Errorf("unknown or duplicate fit spline on union boundary")
		}
		if !edge.Partial || !edge.TExact {
			return nil, nil, fmt.Errorf("tooth %d flank %d root trim is not certified", slot/2, slot%2)
		}
		x, y := spline.Eval(edge.TStart)
		if radius := math.Hypot(x, y); math.Abs(radius-d.root) > 1e-8 {
			return nil, nil, fmt.Errorf("tooth %d flank %d root trim radius %v, want %v", slot/2, slot%2, radius, d.root)
		}
		contacts[slot] = point{x, y}
		delete(slots, spline)
	}
	if len(slots) != 0 {
		return nil, nil, fmt.Errorf("found %d trimmed root contacts, want %d", len(contacts)-len(slots), len(contacts))
	}
	return profile, contacts, nil
}

func solveAndVerify(ctx context.Context, s *sketch.Sketch) error {
	if _, err := s.Solve(ctx); err != nil {
		return fmt.Errorf("solve sketch: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return fmt.Errorf("verify sketch: %w", err)
	}
	return nil
}

func singleProfile(ctx context.Context, s *sketch.Sketch, curves int) (*sketch.Profile, error) {
	if err := solveAndVerify(ctx, s); err != nil {
		return nil, err
	}
	profiles := s.Profiles()
	if len(profiles) != 1 {
		return nil, fmt.Errorf("found %d sketch profiles, want 1", len(profiles))
	}
	if err := checkBoundary(profiles[0], curves); err != nil {
		return nil, err
	}
	return profiles[0], nil
}

func checkBoundary(profile *sketch.Profile, curves int) error {
	if !profile.Valid {
		return fmt.Errorf("sketch profile is invalid")
	}
	if len(profile.Holes) != 0 {
		return fmt.Errorf("sketch profile has %d holes, want 0", len(profile.Holes))
	}
	if len(profile.Outer) != curves {
		return fmt.Errorf("sketch profile has %d outer curves, want %d", len(profile.Outer), curves)
	}
	return nil
}

func filletRoots(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point, radius float64) (*decad.Body, error) {
	return filletRootsValue(ctx, body, frame, roots, units.Millimeters(radius))
}

func filletRootsValue(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point,
	radius units.Value) (*decad.Body, error) {
	axis := frame.N()
	axial, err := decad.Edges(decad.ParallelTo(axis)).SelectEdges(body)
	if err != nil {
		return nil, fmt.Errorf("select axial edges: %w", err)
	}
	worldRoots := make([]r3.Vec, len(roots))
	for i, root := range roots {
		worldRoots[i] = toWorld(frame, root)
	}
	atRoot := func(endpoint r3.Vec) bool {
		for _, root := range worldRoots {
			if endpoint.Sub(root).Len() <= 1e-6 {
				return true
			}
		}
		return false
	}
	corners := make([]r3.Vec, 0, len(roots))
	for _, edge := range axial {
		start, end := edge.Start().Position().Value, edge.End().Position().Value
		if atRoot(start) {
			corners = append(corners, start)
		} else if atRoot(end) {
			corners = append(corners, end)
		}
	}
	if len(corners) != len(roots) {
		return nil, fmt.Errorf("matched %d root edges, want %d", len(corners), len(roots))
	}
	if len(corners) == 0 {
		return nil, fmt.Errorf("matched 0 root edges, want at least 1")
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

// CutThroughBore cuts a centered bore through the gear over p.Thickness millimeters.
// The context, document, and body must be nonnil and the bore diameter positive.
func CutThroughBore(ctx context.Context, doc *decad.Document, body *decad.Body, p Params) (*decad.Body, error) {
	switch {
	case ctx == nil:
		return nil, fmt.Errorf("context must be nonnil")
	case doc == nil:
		return nil, fmt.Errorf("document must be nonnil")
	case body == nil:
		return nil, fmt.Errorf("body must be nonnil")
	case !finite(p.BoreDiameter) || p.BoreDiameter <= 0:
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
	result, err := decad.Cut(gear, tool).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("cut through-bore: %w", err)
	}
	return result, nil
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
	// Start the tool below the lower cap so it extends beyond both caps.
	frame, err = shifted(frame, -margin)
	if err != nil {
		return nil, nil, fmt.Errorf("shift bore frame: %w", err)
	}
	plane, err := world.CreatePlaneFromFrame(frame)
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
	profile, err := singleProfile(ctx, s, 1)
	if err != nil {
		return nil, nil, fmt.Errorf("bore profile: %w", err)
	}
	return s, profile, nil
}

// ChamferOuterCaps applies an equal setback in millimeters to both outer cap
// loops, preserving any inner bore loops. The context and body must be nonnil.
func ChamferOuterCaps(ctx context.Context, gear *decad.Body, distance float64) (*decad.Body, error) {
	switch {
	case ctx == nil:
		return nil, fmt.Errorf("context must be nonnil")
	case gear == nil:
		return nil, fmt.Errorf("body must be nonnil")
	case !finite(distance) || distance <= 0:
		return nil, fmt.Errorf("chamfer distance %v must be finite and positive", distance)
	}
	return chamferCaps(ctx, gear, units.Millimeters(distance))
}

func chamferCaps(ctx context.Context, gear *decad.Body, setback units.Value) (*decad.Body, error) {
	selection := decad.Edges(decad.OuterLoopOf(decad.CapStart(gear))).Or(decad.OuterLoopOf(decad.CapEnd(gear)))
	result, err := decad.Chamfer(gear, selection, setback).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("chamfer outer caps: %w", err)
	}
	return result, nil
}
