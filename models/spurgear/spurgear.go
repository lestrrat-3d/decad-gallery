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

// Params defines spur gear dimensions in millimeters and radians.
type Params struct {
	// Module is the tooth module in millimeters.
	Module float64
	// Teeth is the integer tooth count.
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
	// Backlash is circumferential thinning in millimeters; negative values thicken teeth.
	Backlash float64
	// Placement sets the reference origin and plane; nil selects world XY at the origin.
	Placement *r3.Frame
}

// DefaultParams returns the default 17-tooth spur gear dimensions.
func DefaultParams() Params {
	return Params{Module: 1, Teeth: 17, PressureAngle: 20 * math.Pi / 180, Thickness: 10, Samples: 15, BoreDiameter: 0, CapChamfer: 0, Backlash: 0.05}
}

// placement returns the supplied frame or the world XY frame.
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
		if math.IsNaN(input.value) || math.IsInf(input.value, 0) {
			return fmt.Errorf("%s %v must be finite", input.name, input.value)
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
	if math.IsNaN(p.Backlash) || math.IsInf(p.Backlash, 0) || math.Abs(p.Backlash) > p.Module/2 {
		return fmt.Errorf("backlash %v must be finite with absolute value at most module/2 (%v)", p.Backlash, p.Module/2)
	}
	if p.Placement != nil && !p.Placement.IsValid() {
		return fmt.Errorf("placement is invalid")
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
	if p.BoreDiameter >= 2*d.root {
		return fmt.Errorf("bore_diameter %v must be less than root diameter %v", p.BoreDiameter, 2*d.root)
	}
	if math.IsNaN(d.fillet) || math.IsInf(d.fillet, 0) {
		return fmt.Errorf("fillet_radius %v must be finite", d.fillet)
	}
	return nil
}

func defineParameters(t *param.Table, p Params) error {
	if err := t.SetValue("module", units.Millimeters(p.Module)); err != nil {
		return fmt.Errorf("set parameter module: %w", err)
	}
	if err := t.SetNumber("teeth", float64(p.Teeth)); err != nil {
		return fmt.Errorf("set parameter teeth: %w", err)
	}
	if err := t.SetValue("pressure_angle", units.Radians(p.PressureAngle)); err != nil {
		return fmt.Errorf("set parameter pressure_angle: %w", err)
	}
	if err := t.SetValue("thickness", units.Millimeters(p.Thickness)); err != nil {
		return fmt.Errorf("set parameter thickness: %w", err)
	}
	if err := t.SetNumber("samples", float64(p.Samples)); err != nil {
		return fmt.Errorf("set parameter samples: %w", err)
	}
	if err := t.SetValue("bore_diameter", units.Millimeters(p.BoreDiameter)); err != nil {
		return fmt.Errorf("set parameter bore_diameter: %w", err)
	}
	if err := t.SetValue("cap_chamfer", units.Millimeters(p.CapChamfer)); err != nil {
		return fmt.Errorf("set parameter cap_chamfer: %w", err)
	}
	if err := t.SetValue("backlash", units.Millimeters(p.Backlash)); err != nil {
		return fmt.Errorf("set parameter backlash: %w", err)
	}
	if err := t.SetExpr("tool_margin", "1", units.Millimeter); err != nil {
		return fmt.Errorf("set parameter tool_margin: %w", err)
	}
	if err := t.SetExpr("pitch_radius", "module * teeth / 2", units.Millimeter); err != nil {
		return fmt.Errorf("set parameter pitch_radius: %w", err)
	}
	if err := t.SetExpr("base_radius", "pitch_radius * cos(pressure_angle)", units.Millimeter); err != nil {
		return fmt.Errorf("set parameter base_radius: %w", err)
	}
	if err := t.SetExpr("root_radius", "(module * teeth - 2.5 * module) / 2", units.Millimeter); err != nil {
		return fmt.Errorf("set parameter root_radius: %w", err)
	}
	if err := t.SetExpr("tip_radius", "(module * teeth + 2 * module) / 2", units.Millimeter); err != nil {
		return fmt.Errorf("set parameter tip_radius: %w", err)
	}
	if err := t.SetExpr("involute_angle", "tan(pressure_angle) - deg(pressure_angle) * pi / 180", units.One); err != nil {
		return fmt.Errorf("set parameter involute_angle: %w", err)
	}
	if err := t.SetExpr("fillet_radius", "0.9 * root_radius * (pi / teeth - 2 * involute_angle) / 2", units.Millimeter); err != nil {
		return fmt.Errorf("set parameter fillet_radius: %w", err)
	}
	if err := t.SetExpr("bore_tool_length", "thickness + 2 * tool_margin", units.Millimeter); err != nil {
		return fmt.Errorf("set parameter bore_tool_length: %w", err)
	}
	return nil
}

// DefineParameters writes the parameter table without validating p.
func DefineParameters(t *param.Table, p Params) error { return defineParameters(t, p) }

func readDimensions(doc *decad.Document) (dimensions, error) {
	var d dimensions
	for _, v := range []struct {
		name string
		dst  *float64
	}{{"pitch_radius", &d.pitch}, {"base_radius", &d.base}, {"root_radius", &d.root}, {"tip_radius", &d.tip}, {"fillet_radius", &d.fillet}, {"backlash", &d.backlash}} {
		x, err := doc.Param(v.name)
		if err != nil {
			return dimensions{}, fmt.Errorf("read parameter %s: %w", v.name, err)
		}
		*v.dst = x.Base()
	}
	return d, nil
}
func derive(p Params) dimensions {
	d := decad.New()
	if defineParameters(d.Params(), p) != nil {
		return dimensions{}
	}
	v, e := readDimensions(d)
	if e != nil {
		return dimensions{}
	}
	return v
}
func filletRadius(_ Params, d dimensions) float64 { return d.fillet }

// BuildProfile returns the verified unfilleted whole-gear sketch and profile.
func BuildProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params) (*sketch.Sketch, *sketch.Profile, error) {
	if ctx == nil {
		return nil, nil, fmt.Errorf("context must not be nil")
	}
	if world == nil {
		return nil, nil, fmt.Errorf("world must not be nil")
	}
	if plane == nil {
		return nil, nil, fmt.Errorf("plane must not be nil")
	}
	if err := validate(p); err != nil {
		return nil, nil, err
	}
	s, pr, _, e := buildGearProfile(ctx, world, plane, p, derive(p))
	return s, pr, e
}

// BuildTwistedProfile returns a verified outline with every tooth rotated by twist radians.
// Contacts are sketch coordinates ordered right then left for each tooth in ascending tooth index.
func BuildTwistedProfile(ctx context.Context, world *sketch.World, plane *sketch.Plane, p Params, twist float64) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	if ctx == nil {
		return nil, nil, nil, fmt.Errorf("context must not be nil")
	}
	if world == nil {
		return nil, nil, nil, fmt.Errorf("world must not be nil")
	}
	if plane == nil {
		return nil, nil, nil, fmt.Errorf("plane must not be nil")
	}
	if err := validate(p); err != nil {
		return nil, nil, nil, err
	}
	if math.IsNaN(twist) || math.IsInf(twist, 0) {
		return nil, nil, nil, fmt.Errorf("twist %v must be finite", twist)
	}
	s, pr, roots, e := buildGearProfileTwisted(ctx, world, plane, p, derive(p), twist)
	out := make([][2]float64, len(roots))
	for i, v := range roots {
		out[i] = [2]float64{v.x, v.y}
	}
	return s, pr, out, e
}
func buildGearProfile(ctx context.Context, w *sketch.World, pl *sketch.Plane, p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, []point, error) {
	return buildGearProfileTwisted(ctx, w, pl, p, d, 0)
}
func buildGearProfileTwisted(ctx context.Context, w *sketch.World, pl *sketch.Plane, p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	if d.base < d.root {
		return buildEmbeddedOutline(ctx, w, pl, p, d, twist)
	}
	s, err := w.CreateSketch(pl)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("create gear outline sketch: %w", err)
	}
	roots := make([]point, 0, 2*p.Teeth)
	var firstRight, lastLeft *sketch.Point
	for k := 0; k < p.Teeth; k++ {
		angle := toothAngle(p, k) + twist
		l, r := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
		rp := make([]*sketch.Point, len(r))
		lp := make([]*sketch.Point, len(l))
		for i, v := range r {
			rp[i] = sketchcheck.DimensionPoint(s, v.x, v.y)
		}
		for i, v := range l {
			if i == len(l)-1 {
				lp[i] = sketchcheck.DimensionArcEnd(s, v.x, v.y)
			} else {
				lp[i] = sketchcheck.DimensionPoint(s, v.x, v.y)
			}
		}
		rr := rootContact(r[0], d)
		lr := rootContact(l[0], d)
		rroot := sketchcheck.DimensionPoint(s, rr.x, rr.y)
		lroot := sketchcheck.DimensionArcEnd(s, lr.x, lr.y)
		if k > 0 {
			s.CreateArc(s.Origin(), lastLeft, rroot)
		} else {
			firstRight = rroot
		}
		s.CreateLine(rroot, rp[0])
		if _, err = s.CreateFitSpline(rp...); err != nil {
			return nil, nil, nil, fmt.Errorf("tooth %d right spline: %w", k, err)
		}
		s.CreateArc(s.Origin(), rp[len(rp)-1], lp[len(lp)-1])
		if _, err = s.CreateFitSpline(lp...); err != nil {
			return nil, nil, nil, fmt.Errorf("tooth %d left spline: %w", k, err)
		}
		s.CreateLine(lp[0], lroot)
		lastLeft = lroot
		roots = append(roots, rr, lr)
	}
	s.CreateArc(s.Origin(), lastLeft, firstRight)
	return solveProfile(ctx, s, 6*p.Teeth, roots)
}
func solveProfile(ctx context.Context, s *sketch.Sketch, count int, roots []point) (*sketch.Sketch, *sketch.Profile, []point, error) {
	if _, e := s.Solve(ctx); e != nil {
		return nil, nil, nil, fmt.Errorf("solve outline: %w", e)
	}
	if e := sketchcheck.VerifyFullyConstrained(ctx, s); e != nil {
		return nil, nil, nil, fmt.Errorf("verify outline: %w", e)
	}
	ps := s.Profiles()
	if len(ps) != 1 || !ps[0].Valid {
		return nil, nil, nil, fmt.Errorf("outline has %d profiles, expected one valid profile", len(ps))
	}
	if len(ps[0].Outer) != count {
		return nil, nil, nil, fmt.Errorf("outline has %d curves, expected %d", len(ps[0].Outer), count)
	}
	return s, ps[0], roots, nil
}

func buildEmbeddedOutline(ctx context.Context, w *sketch.World, pl *sketch.Plane, p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	s, e := w.CreateSketch(pl)
	if e != nil {
		return nil, nil, nil, fmt.Errorf("create embedded outline sketch: %w", e)
	}
	type flankRef struct {
		tooth  int
		side   int
		spline *sketch.FitSpline
	}
	refs := make([]flankRef, 0, 2*p.Teeth)
	for k := 0; k < p.Teeth; k++ {
		l, r := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, toothAngle(p, k)+twist)
		rp := make([]*sketch.Point, len(r))
		lp := make([]*sketch.Point, len(l))
		for i, v := range r {
			rp[i] = sketchcheck.DimensionPoint(s, v.x, v.y)
		}
		for i, v := range l {
			if i == len(l)-1 {
				lp[i] = sketchcheck.DimensionArcEnd(s, v.x, v.y)
			} else {
				lp[i] = sketchcheck.DimensionPoint(s, v.x, v.y)
			}
		}
		rs, e := s.CreateFitSpline(rp...)
		if e != nil {
			return nil, nil, nil, fmt.Errorf("tooth %d right spline: %w", k, e)
		}
		s.CreateArc(s.Origin(), rp[len(rp)-1], lp[len(lp)-1])
		ls, e := s.CreateFitSpline(lp...)
		if e != nil {
			return nil, nil, nil, fmt.Errorf("tooth %d left spline: %w", k, e)
		}
		refs = append(refs, flankRef{k, 0, rs}, flankRef{k, 1, ls})
	}
	c := s.CreateCircle(s.Origin(), d.root)
	s.AddConstraint(sketch.NewRadius(c, d.root))
	if _, e = s.Solve(ctx); e != nil {
		return nil, nil, nil, fmt.Errorf("solve embedded outline: %w", e)
	}
	if e = sketchcheck.VerifyFullyConstrained(ctx, s); e != nil {
		return nil, nil, nil, fmt.Errorf("verify embedded outline: %w", e)
	}
	regions := s.Profiles()
	if len(regions) == 0 {
		return nil, nil, nil, fmt.Errorf("embedded outline has no regions")
	}
	indices := make([]int, len(regions))
	for i, pr := range regions {
		if !pr.Valid {
			return nil, nil, nil, fmt.Errorf("embedded outline region %d is invalid", i)
		}
		indices[i] = i
	}
	pr, e := s.UnionProfiles(indices...)
	if e != nil {
		return nil, nil, nil, fmt.Errorf("union embedded outline regions: %w", e)
	}
	if !pr.Valid || len(pr.Holes) != 0 {
		return nil, nil, nil, fmt.Errorf("embedded union profile invalid or has holes")
	}
	if len(pr.Outer) != 4*p.Teeth {
		return nil, nil, nil, fmt.Errorf("embedded outline has %d curves, expected %d", len(pr.Outer), 4*p.Teeth)
	}
	contacts := make([]point, 2*p.Teeth)
	filled := make([]bool, len(contacts))
	for _, edge := range pr.Outer {
		sp, ok := edge.Entity.(*sketch.FitSpline)
		if !ok {
			continue
		}
		idx := -1
		tooth := -1
		for _, ref := range refs {
			if ref.spline == sp {
				idx = 2*ref.tooth + ref.side
				tooth = ref.tooth
				break
			}
		}
		if !edge.Partial || !edge.TExact {
			return nil, nil, nil, fmt.Errorf("tooth %d embedded spline trim is not certified", tooth)
		}
		if idx < 0 || filled[idx] {
			return nil, nil, nil, fmt.Errorf("embedded profile has unknown or duplicate spline edge")
		}
		// The spline's native exact start parameter gives the true root contact;
		// chord intersections and Polyline endpoints are only approximations.
		x, y := sp.Eval(edge.TStart)
		contacts[idx] = point{x, y}
		filled[idx] = true
	}
	for i, ok := range filled {
		if !ok {
			return nil, nil, nil, fmt.Errorf("embedded profile is missing root contact %d", i)
		}
		if math.Abs(math.Hypot(contacts[i].x, contacts[i].y)-d.root) > 1e-8 {
			return nil, nil, nil, fmt.Errorf("embedded root contact %d is off root circle", i)
		}
	}
	return s, pr, contacts, nil
}

func buildEmbeddedTooth(ctx context.Context, w *sketch.World, pl *sketch.Plane, p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, error) {
	delta := d.backlash / (2 * d.pitch)
	pitchPoint := involute(d.base, d.pitch)
	pitchPoint.y = -pitchPoint.y
	beta := math.Pi/(2*float64(p.Teeth)) - delta - math.Atan2(pitchPoint.y, pitchPoint.x)
	half := func(radius float64) float64 {
		q := involute(d.base, radius)
		q.y = -q.y
		q = rotate(q.x, q.y, beta)
		return math.Abs(math.Atan2(q.y, q.x))
	}
	limit := math.Pi / float64(p.Teeth)
	rc := d.base
	if half(d.base) >= limit {
		if half(d.root) >= limit {
			return nil, nil, fmt.Errorf("no closing radius exists inside root circle")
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
		rc = (hi + d.root) / 2
	}
	left, right := sampleFlanks(d.pitch, d.base, rc, d.tip, float64(p.Teeth), d.backlash, p.Samples, 0)
	s, e := w.CreateSketch(pl)
	if e != nil {
		return nil, nil, fmt.Errorf("create embedded tooth sketch: %w", e)
	}
	rp := make([]*sketch.Point, len(right))
	lp := make([]*sketch.Point, len(left))
	for i, v := range right {
		rp[i] = sketchcheck.DimensionPoint(s, v.x, v.y)
	}
	for i, v := range left {
		if i == 0 || i == len(left)-1 {
			lp[i] = sketchcheck.DimensionArcEnd(s, v.x, v.y)
		} else {
			lp[i] = sketchcheck.DimensionPoint(s, v.x, v.y)
		}
	}
	if _, e = s.CreateFitSpline(rp...); e != nil {
		return nil, nil, fmt.Errorf("create embedded right spline: %w", e)
	}
	s.CreateArc(s.Origin(), rp[len(rp)-1], lp[len(lp)-1])
	if _, e = s.CreateFitSpline(lp...); e != nil {
		return nil, nil, fmt.Errorf("create embedded left spline: %w", e)
	}
	s.CreateArc(s.Origin(), rp[0], lp[0])
	if _, e = s.Solve(ctx); e != nil {
		return nil, nil, fmt.Errorf("solve embedded tooth: %w", e)
	}
	if e = sketchcheck.VerifyFullyConstrained(ctx, s); e != nil {
		return nil, nil, fmt.Errorf("verify embedded tooth: %w", e)
	}
	ps := s.Profiles()
	if len(ps) != 1 || !ps[0].Valid {
		return nil, nil, fmt.Errorf("embedded tooth profile count %d, expected one valid profile", len(ps))
	}
	if len(ps[0].Outer) != 4 {
		return nil, nil, fmt.Errorf("embedded tooth profile has %d curves, expected 4", len(ps[0].Outer))
	}
	return s, ps[0], nil
}

// RejectPlacement reports placement use by a model that cannot honor it.
func (p Params) RejectPlacement(model string) error {
	if p.Placement != nil {
		return fmt.Errorf("%s does not support Placement", model)
	}
	return nil
}

// Build constructs a parametric spur gear body.
func Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	return (Variant{}).Build(ctx, doc, p)
}

// Build constructs this variant's gear body.
func (v Variant) Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	if ctx == nil {
		return nil, fmt.Errorf("context must not be nil")
	}
	if doc == nil {
		return nil, fmt.Errorf("document must not be nil")
	}
	if v.LocalBuild {
		return v.buildLocal(ctx, doc, p)
	}
	r, e := v.begin(ctx, doc, p)
	if e != nil {
		return nil, e
	}
	return v.assemble(ctx, r)
}

// CutThroughBore cuts a centered through-bore from a gear body.
func CutThroughBore(ctx context.Context, doc *decad.Document, body *decad.Body, p Params) (*decad.Body, error) {
	if ctx == nil || doc == nil || body == nil {
		return nil, fmt.Errorf("context, document, and body must not be nil")
	}
	if !(p.BoreDiameter > 0) {
		return nil, fmt.Errorf("bore_diameter %v must be positive", p.BoreDiameter)
	}
	if e := defineParameters(doc.Params(), p); e != nil {
		return nil, fmt.Errorf("define bore parameters: %w", e)
	}
	return cutBore(ctx, doc, body, p)
}
func cutBore(ctx context.Context, doc *decad.Document, gear *decad.Body, p Params) (*decad.Body, error) {
	m, e := doc.Param("tool_margin")
	if e != nil {
		return nil, fmt.Errorf("read tool_margin: %w", e)
	}
	w := sketch.NewWorld()
	s, pr, e := buildBoreProfile(ctx, w, p, m.Base())
	if e != nil {
		return nil, e
	}
	length, e := doc.Param("bore_tool_length")
	if e != nil {
		return nil, fmt.Errorf("read bore_tool_length: %w", e)
	}
	tool, e := decad.Extrude(doc, s, pr, decad.Distance{D: length, Dir: decad.Along}).Do(ctx)
	if e != nil {
		return nil, fmt.Errorf("extrude bore tool: %w", e)
	}
	out, e := decad.Cut(gear, tool).Do(ctx)
	if e != nil {
		return nil, fmt.Errorf("cut bore: %w", e)
	}
	return out, nil
}
func buildBoreProfile(ctx context.Context, w *sketch.World, p Params, margin float64) (*sketch.Sketch, *sketch.Profile, error) {
	if e := defineParameters(w.Params(), p); e != nil {
		return nil, nil, fmt.Errorf("define bore parameters: %w", e)
	}
	f, e := placement(p)
	if e != nil {
		return nil, nil, fmt.Errorf("resolve placement: %w", e)
	}
	// Start the tool below the lower cap by the parameterized margin so it cuts through.
	f, e = shifted(f, -margin)
	if e != nil {
		return nil, nil, fmt.Errorf("offset bore plane: %w", e)
	}
	pl, e := w.CreatePlaneFromFrame(f)
	if e != nil {
		return nil, nil, fmt.Errorf("create bore plane: %w", e)
	}
	s, e := w.CreateSketch(pl)
	if e != nil {
		return nil, nil, fmt.Errorf("create bore sketch: %w", e)
	}
	c := s.CreateCircle(s.Origin(), p.BoreDiameter/2)
	d := sketch.NewDiameter(c, p.BoreDiameter)
	s.AddConstraint(d)
	if e = s.Bind(d, w.Params(), "bore_diameter"); e != nil {
		return nil, nil, fmt.Errorf("bind bore diameter: %w", e)
	}
	if _, e = s.Solve(ctx); e != nil {
		return nil, nil, fmt.Errorf("solve bore sketch: %w", e)
	}
	if e = sketchcheck.VerifyFullyConstrained(ctx, s); e != nil {
		return nil, nil, fmt.Errorf("verify bore sketch: %w", e)
	}
	ps := s.Profiles()
	if len(ps) != 1 || !ps[0].Valid {
		return nil, nil, fmt.Errorf("bore profile count %d, expected one valid profile", len(ps))
	}
	return s, ps[0], nil
}

// ChamferOuterCaps chamfers both outer cap loops by distance millimeters.
func ChamferOuterCaps(ctx context.Context, gear *decad.Body, distance float64) (*decad.Body, error) {
	if ctx == nil || gear == nil {
		return nil, fmt.Errorf("context and gear must not be nil")
	}
	if distance <= 0 || math.IsNaN(distance) || math.IsInf(distance, 0) {
		return nil, fmt.Errorf("distance %v must be positive and finite", distance)
	}
	return chamferCaps(ctx, gear, units.Millimeters(distance))
}
func chamferCaps(ctx context.Context, gear *decad.Body, setback units.Value) (*decad.Body, error) {
	sel := decad.Edges(decad.OuterLoopOf(decad.CapStart(gear))).Or(decad.OuterLoopOf(decad.CapEnd(gear)))
	b, e := decad.Chamfer(gear, sel, setback).Do(ctx)
	if e != nil {
		return nil, fmt.Errorf("chamfer outer caps: %w", e)
	}
	return b, nil
}

func (v Variant) assemble(ctx context.Context, r *run) (*decad.Body, error) {
	tooth, e := v.tooth(ctx, r)
	if e != nil {
		return nil, fmt.Errorf("build tooth zero: %w", e)
	}
	s, e := r.world.CreateSketch(r.lower)
	if e != nil {
		return nil, fmt.Errorf("create root disc sketch: %w", e)
	}
	c := s.CreateCircle(s.Origin(), r.d.root)
	radius := sketch.NewRadius(c, r.d.root)
	s.AddConstraint(radius)
	if e = s.Bind(radius, r.world.Params(), "root_radius"); e != nil {
		return nil, fmt.Errorf("bind root radius: %w", e)
	}
	if _, e = s.Solve(ctx); e != nil {
		return nil, fmt.Errorf("solve root disc sketch: %w", e)
	}
	if e = sketchcheck.VerifyFullyConstrained(ctx, s); e != nil {
		return nil, fmt.Errorf("verify root disc sketch: %w", e)
	}
	ps := s.Profiles()
	if len(ps) != 1 || !ps[0].Valid {
		return nil, fmt.Errorf("root disc profile count %d, expected one valid profile", len(ps))
	}
	disc, e := decad.Extrude(r.doc, s, ps[0], r.extent).Do(ctx)
	if e != nil {
		return nil, fmt.Errorf("extrude root disc: %w", e)
	}
	copies, e := decad.PatternCopies(tooth, decad.CircularPattern{Center: r.frame.Origin(), Axis: r.frame.N(), Count: r.teeth}).Do(ctx)
	if e != nil {
		return nil, fmt.Errorf("pattern tooth: %w", e)
	}
	bodies := append([]*decad.Body{disc, tooth}, copies...)
	body, e := decad.Union(bodies...).Do(ctx)
	if e != nil {
		return nil, fmt.Errorf("join root disc and teeth: %w", e)
	}
	if !body.IsSolid() {
		return nil, fmt.Errorf("joined gear is not solid")
	}
	if v.RootFillet != nil {
		body, e = v.RootFillet(ctx, r.doc, body, r.frame)
	} else if r.d.fillet > 0 {
		body, e = filletSpurRoots(ctx, r.doc, body, r, r.d.base < r.d.root)
	}
	if e != nil {
		return nil, fmt.Errorf("root fillet: %w", e)
	}
	if r.p.BoreDiameter > 0 {
		body, e = cutBore(ctx, r.doc, body, r.p)
		if e != nil {
			return nil, fmt.Errorf("cut bore: %w", e)
		}
	}
	if r.p.CapChamfer > 0 {
		d, e := r.doc.Param("cap_chamfer")
		if e != nil {
			return nil, fmt.Errorf("read cap_chamfer: %w", e)
		}
		body, e = chamferCaps(ctx, body, d)
		if e != nil {
			return nil, fmt.Errorf("chamfer caps: %w", e)
		}
	}
	if !body.IsSolid() {
		return nil, fmt.Errorf("finished gear is not solid")
	}
	return body, nil
}

func filletRoots(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point, radius float64) (*decad.Body, error) {
	return filletRootsValue(ctx, body, frame, roots, units.Millimeters(radius))
}
func filletRootsValue(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point, radius units.Value) (*decad.Body, error) {
	axis := frame.N()
	edges, e := decad.Edges(decad.ParallelTo(axis)).SelectEdges(body)
	if e != nil {
		return nil, fmt.Errorf("select axial root candidates: %w", e)
	}
	corners := make([]r3.Vec, 0, len(roots))
	for _, edge := range edges {
		for _, v := range []*decad.Vertex{edge.Start(), edge.End()} {
			pos := v.Position().Value
			for _, root := range roots {
				target := toWorld(frame, root)
				if pos.Sub(target).Len() < 1e-6 {
					corners = append(corners, pos)
					break
				}
			}
		}
	}
	if len(corners) != len(roots) {
		return nil, fmt.Errorf("matched %d root edges, expected %d", len(corners), len(roots))
	}
	if len(corners) == 0 {
		return nil, fmt.Errorf("no root corners to fillet")
	}
	sel := decad.Edges(decad.ParallelTo(axis), decad.EndpointAt(corners[0]))
	for _, corner := range corners[1:] {
		sel = sel.Or(decad.ParallelTo(axis), decad.EndpointAt(corner))
	}
	out, e := decad.Fillet(body, sel.Exactly(len(corners)), radius).Do(ctx)
	if e != nil {
		return nil, fmt.Errorf("fillet matched root edges: %w", e)
	}
	return out, nil
}
func filletEmbedded(ctx context.Context, body *decad.Body, frame r3.Frame, teeth int, radius units.Value) (*decad.Body, error) {
	out, e := decad.Fillet(body, decad.Edges(decad.ParallelTo(frame.N()), decad.Concave()).Exactly(2*teeth), radius).Do(ctx)
	if e != nil {
		return nil, fmt.Errorf("fillet embedded root edges: %w", e)
	}
	return out, nil
}
