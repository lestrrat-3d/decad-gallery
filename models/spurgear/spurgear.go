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

// Params holds spur-gear dimensions. Lengths use millimeters and angles use radians.
type Params struct {
	// Module is the tooth module in millimeters.
	Module float64
	// Teeth is the number of teeth.
	Teeth int
	// PressureAngle is the pressure angle in radians.
	PressureAngle float64
	// Thickness is the axial gear thickness in millimeters.
	Thickness float64
	// Samples is the number of fit points on each flank.
	Samples int
	// BoreDiameter is the centered through-bore diameter in millimeters; zero omits the bore.
	BoreDiameter float64
	// CapChamfer is the outer cap setback in millimeters; zero omits the chamfer.
	CapChamfer float64
	// Backlash is circumferential tooth thinning in millimeters; positive opens backlash.
	Backlash float64
	// Placement sets the reference point and gear plane; nil uses the world XY plane at the origin.
	Placement *r3.Frame
}

// DefaultParams returns the documented default gear dimensions.
func DefaultParams() Params {
	return Params{Module: 1, Teeth: 17, PressureAngle: 20 * math.Pi / 180, Thickness: 10, Samples: 15, Backlash: 0.05}
}

func defineParameters(t *param.Table, p Params) error {
	if err := t.SetValue("module", units.Millimeters(p.Module)); err != nil {
		return fmt.Errorf("module: %w", err)
	}
	if err := t.SetNumber("teeth", float64(p.Teeth)); err != nil {
		return fmt.Errorf("teeth: %w", err)
	}
	if err := t.SetValue("pressure_angle", units.Radians(p.PressureAngle)); err != nil {
		return fmt.Errorf("pressure_angle: %w", err)
	}
	if err := t.SetValue("thickness", units.Millimeters(p.Thickness)); err != nil {
		return fmt.Errorf("thickness: %w", err)
	}
	if err := t.SetNumber("samples", float64(p.Samples)); err != nil {
		return fmt.Errorf("samples: %w", err)
	}
	if err := t.SetValue("bore_diameter", units.Millimeters(p.BoreDiameter)); err != nil {
		return fmt.Errorf("bore_diameter: %w", err)
	}
	if err := t.SetValue("cap_chamfer", units.Millimeters(p.CapChamfer)); err != nil {
		return fmt.Errorf("cap_chamfer: %w", err)
	}
	if err := t.SetValue("backlash", units.Millimeters(p.Backlash)); err != nil {
		return fmt.Errorf("backlash: %w", err)
	}
	if err := t.SetExpr("tool_margin", "1", units.Millimeter); err != nil {
		return fmt.Errorf("tool_margin: %w", err)
	}
	if err := t.SetExpr("pitch_radius", "module * teeth / 2", units.Millimeter); err != nil {
		return fmt.Errorf("pitch_radius: %w", err)
	}
	if err := t.SetExpr("base_radius", "pitch_radius * cos(pressure_angle)", units.Millimeter); err != nil {
		return fmt.Errorf("base_radius: %w", err)
	}
	if err := t.SetExpr("root_radius", "(module * teeth - 2.5 * module) / 2", units.Millimeter); err != nil {
		return fmt.Errorf("root_radius: %w", err)
	}
	if err := t.SetExpr("tip_radius", "(module * teeth + 2 * module) / 2", units.Millimeter); err != nil {
		return fmt.Errorf("tip_radius: %w", err)
	}
	if err := t.SetExpr("involute_angle", "tan(pressure_angle) - deg(pressure_angle) * pi / 180", units.One); err != nil {
		return fmt.Errorf("involute_angle: %w", err)
	}
	if err := t.SetExpr("fillet_radius", "0.9 * root_radius * (pi / teeth - 2 * involute_angle) / 2", units.Millimeter); err != nil {
		return fmt.Errorf("fillet_radius: %w", err)
	}
	if err := t.SetExpr("bore_tool_length", "thickness + 2 * tool_margin", units.Millimeter); err != nil {
		return fmt.Errorf("bore_tool_length: %w", err)
	}
	return nil
}

// DefineParameters writes the gear inputs and derived values to a parameter table.
func DefineParameters(t *param.Table, p Params) error { return defineParameters(t, p) }

func readDimensions(doc *decad.Document) (dimensions, error) {
	var d dimensions
	for _, x := range []struct {
		name string
		dst  *float64
	}{{"pitch_radius", &d.pitch}, {"base_radius", &d.base}, {"root_radius", &d.root}, {"tip_radius", &d.tip}, {"fillet_radius", &d.fillet}, {"backlash", &d.backlash}} {
		v, err := doc.Param(x.name)
		if err != nil {
			return dimensions{}, fmt.Errorf("read %s: %w", x.name, err)
		}
		*x.dst = v.Base()
	}
	return d, nil
}

func validate(p Params) error {
	for _, v := range []struct {
		name  string
		value float64
	}{{"module", p.Module}, {"thickness", p.Thickness}, {"pressure_angle", p.PressureAngle}, {"bore_diameter", p.BoreDiameter}, {"cap_chamfer", p.CapChamfer}} {
		if math.IsNaN(v.value) || math.IsInf(v.value, 0) {
			return fmt.Errorf("%s %v must be finite", v.name, v.value)
		}
	}
	if math.IsNaN(p.Backlash) || math.IsInf(p.Backlash, 0) {
		return fmt.Errorf("backlash %v must be finite", p.Backlash)
	}
	if p.Module <= 0 {
		return fmt.Errorf("module %v must be > 0", p.Module)
	}
	if p.Thickness <= 0 {
		return fmt.Errorf("thickness %v must be > 0", p.Thickness)
	}
	if p.Teeth < 3 {
		return fmt.Errorf("teeth %d must be >= 3", p.Teeth)
	}
	if p.Samples < 3 {
		return fmt.Errorf("samples %d must be >= 3", p.Samples)
	}
	if p.PressureAngle <= 0 || p.PressureAngle >= math.Pi/2 {
		return fmt.Errorf("pressure_angle %v must be between 0 and pi/2", p.PressureAngle)
	}
	if p.BoreDiameter < 0 {
		return fmt.Errorf("bore_diameter %v must be >= 0", p.BoreDiameter)
	}
	if p.CapChamfer < 0 {
		return fmt.Errorf("cap_chamfer %v must be >= 0", p.CapChamfer)
	}
	if math.Abs(p.Backlash) > p.Module/2 {
		return fmt.Errorf("backlash %v must have magnitude <= module/2 (%v)", p.Backlash, p.Module/2)
	}
	if p.Placement != nil && !p.Placement.IsValid() {
		return fmt.Errorf("placement is invalid")
	}
	d := derive(p)
	if d.root <= 0 {
		return fmt.Errorf("root_radius %v must be > 0", d.root)
	}
	if d.base <= 0 {
		return fmt.Errorf("base_radius %v must be > 0", d.base)
	}
	if d.tip <= d.base {
		return fmt.Errorf("tip_radius %v must be > base_radius %v", d.tip, d.base)
	}
	if p.BoreDiameter >= 2*d.root {
		return fmt.Errorf("bore_diameter %v must be < root diameter %v", p.BoreDiameter, 2*d.root)
	}
	if math.IsNaN(d.fillet) || math.IsInf(d.fillet, 0) {
		return fmt.Errorf("fillet_radius %v must be finite", d.fillet)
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

func profilePoint(s *sketch.Sketch, p point) *sketch.Point {
	return sketchcheck.DimensionPoint(s, p.x, p.y)
}
func oneProfile(s *sketch.Sketch) (*sketch.Profile, error) {
	ps := s.Profiles()
	if len(ps) != 1 {
		return nil, fmt.Errorf("profile count %d, expected 1", len(ps))
	}
	if !ps[0].Valid {
		return nil, fmt.Errorf("profile is invalid")
	}
	return ps[0], nil
}

func buildGearProfile(ctx context.Context, w *sketch.World, plane *sketch.Plane, p Params, d dimensions) (*sketch.Sketch, *sketch.Profile, []point, error) {
	s, pr, roots, err := buildGearProfileTwisted(ctx, w, plane, p, d, 0)
	return s, pr, roots, err
}

func buildGearProfileTwisted(ctx context.Context, w *sketch.World, plane *sketch.Plane, p Params, d dimensions, twist float64) (*sketch.Sketch, *sketch.Profile, []point, error) {
	s, err := w.CreateSketch(plane)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("create outline sketch: %w", err)
	}
	center := s.Origin()
	roots := make([]point, 0, 2*p.Teeth)
	if d.base >= d.root {
		var firstRight, lastLeft *sketch.Point
		for k := 0; k < p.Teeth; k++ {
			angle := toothAngle(p, k) + twist
			left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
			lp, rp := make([]*sketch.Point, p.Samples), make([]*sketch.Point, p.Samples)
			for i := range left {
				if i == p.Samples-1 {
					lp[i] = sketchcheck.DimensionArcEnd(s, left[i].x, left[i].y)
				} else {
					lp[i] = profilePoint(s, left[i])
				}
				rp[i] = profilePoint(s, right[i])
			}
			lr, rr := rootContact(left[0], d), rootContact(right[0], d)
			leftRoot := sketchcheck.DimensionArcEnd(s, lr.x, lr.y)
			rightRoot := profilePoint(s, rr)
			roots = append(roots, rr, lr)
			if k == 0 {
				firstRight = rightRoot
			} else {
				s.CreateArc(center, lastLeft, rightRoot)
			}
			s.CreateLine(rightRoot, rp[0])
			if _, err = s.CreateFitSpline(rp...); err != nil {
				return nil, nil, nil, fmt.Errorf("tooth %d right spline: %w", k, err)
			}
			s.CreateArc(center, rp[p.Samples-1], lp[p.Samples-1])
			if _, err = s.CreateFitSpline(lp...); err != nil {
				return nil, nil, nil, fmt.Errorf("tooth %d left spline: %w", k, err)
			}
			s.CreateLine(lp[0], leftRoot)
			lastLeft = leftRoot
		}
		s.CreateArc(center, lastLeft, firstRight)
		if _, err = s.Solve(ctx); err != nil {
			return nil, nil, nil, fmt.Errorf("solve outline: %w", err)
		}
		if err = sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
			return nil, nil, nil, fmt.Errorf("verify outline: %w", err)
		}
		pr, err := oneProfile(s)
		if err != nil {
			return nil, nil, nil, err
		}
		if len(pr.Outer) != 6*p.Teeth {
			return nil, nil, nil, fmt.Errorf("outline boundary count %d, expected %d", len(pr.Outer), 6*p.Teeth)
		}
		return s, pr, roots, nil
	}
	type splineRef struct {
		k     int
		right bool
		curve *sketch.FitSpline
	}
	refs := make([]splineRef, 0, 2*p.Teeth)
	for k := 0; k < p.Teeth; k++ {
		left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, toothAngle(p, k)+twist)
		lp, rp := make([]*sketch.Point, p.Samples), make([]*sketch.Point, p.Samples)
		for i := range left {
			if i == p.Samples-1 {
				lp[i] = sketchcheck.DimensionArcEnd(s, left[i].x, left[i].y)
			} else {
				lp[i] = profilePoint(s, left[i])
			}
			rp[i] = profilePoint(s, right[i])
		}
		rs, e := s.CreateFitSpline(rp...)
		if e != nil {
			return nil, nil, nil, fmt.Errorf("tooth %d right spline: %w", k, e)
		}
		s.CreateArc(center, rp[p.Samples-1], lp[p.Samples-1])
		ls, e := s.CreateFitSpline(lp...)
		if e != nil {
			return nil, nil, nil, fmt.Errorf("tooth %d left spline: %w", k, e)
		}
		refs = append(refs, splineRef{k, true, rs}, splineRef{k, false, ls})
	}
	circle := s.CreateCircle(center, d.root)
	s.AddConstraint(sketch.NewRadius(circle, d.root))
	if _, err = s.Solve(ctx); err != nil {
		return nil, nil, nil, fmt.Errorf("solve embedded outline: %w", err)
	}
	if err = sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, nil, nil, fmt.Errorf("verify embedded outline: %w", err)
	}
	regions := s.Profiles()
	if len(regions) == 0 {
		return nil, nil, nil, fmt.Errorf("embedded outline has no regions")
	}
	indices := make([]int, len(regions))
	for i, region := range regions {
		if !region.Valid {
			return nil, nil, nil, fmt.Errorf("embedded outline region %d is invalid", i)
		}
		indices[i] = i
	}
	pr, err := s.UnionProfiles(indices...)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("union embedded regions: %w", err)
	}
	if !pr.Valid || len(pr.Holes) != 0 || len(pr.Outer) != 4*p.Teeth {
		return nil, nil, nil, fmt.Errorf("embedded outline boundary count %d, expected %d, valid %t, holes %d", len(pr.Outer), 4*p.Teeth, pr.Valid, len(pr.Holes))
	}
	contacts := make([]point, 2*p.Teeth)
	filled := make([]bool, 2*p.Teeth)
	for _, edge := range pr.Outer {
		sp, ok := edge.Entity.(*sketch.FitSpline)
		if !ok {
			continue
		}
		if !edge.Partial || !edge.TExact {
			return nil, nil, nil, fmt.Errorf("embedded outline trim is not certified")
		}
		for _, ref := range refs {
			if ref.curve == sp {
				i := 2 * ref.k
				if !ref.right {
					i++
				}
				if filled[i] {
					return nil, nil, nil, fmt.Errorf("duplicate embedded root contact for tooth %d", ref.k)
				}
				x, y := sp.Eval(edge.TStart)
				contacts[i] = point{x, y}
				filled[i] = true
				break
			}
		}
	}
	for i, c := range contacts {
		if !filled[i] {
			return nil, nil, nil, fmt.Errorf("missing embedded root contact %d", i)
		}
		if math.Abs(math.Hypot(c.x, c.y)-d.root) > 1e-8 {
			return nil, nil, nil, fmt.Errorf("embedded root contact %d radius %.12g, expected %.12g", i, math.Hypot(c.x, c.y), d.root)
		}
	}
	return s, pr, contacts, nil
}

// BuildProfile returns the solved, verified, unfilleted outline on plane.
func BuildProfile(ctx context.Context, w *sketch.World, plane *sketch.Plane, p Params) (*sketch.Sketch, *sketch.Profile, error) {
	if ctx == nil || w == nil || plane == nil {
		return nil, nil, fmt.Errorf("context, world, and plane must not be nil")
	}
	if err := validate(p); err != nil {
		return nil, nil, err
	}
	s, pr, _, err := buildGearProfile(ctx, w, plane, p, derive(p))
	return s, pr, err
}

// BuildTwistedProfile returns an outline rotated by twist and its right-then-left root contacts per tooth.
func BuildTwistedProfile(ctx context.Context, w *sketch.World, plane *sketch.Plane, p Params, twist float64) (*sketch.Sketch, *sketch.Profile, [][2]float64, error) {
	if ctx == nil || w == nil || plane == nil {
		return nil, nil, nil, fmt.Errorf("context, world, and plane must not be nil")
	}
	if math.IsNaN(twist) || math.IsInf(twist, 0) {
		return nil, nil, nil, fmt.Errorf("twist %v must be finite", twist)
	}
	if err := validate(p); err != nil {
		return nil, nil, nil, err
	}
	s, pr, pts, err := buildGearProfileTwisted(ctx, w, plane, p, derive(p), twist)
	if err != nil {
		return nil, nil, nil, err
	}
	out := make([][2]float64, len(pts))
	for i, x := range pts {
		out[i] = [2]float64{x.x, x.y}
	}
	return s, pr, out, nil
}

// Build creates a complete spur gear in doc.
func Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	return (Variant{}).Build(ctx, doc, p)
}

// Build constructs a gear using this variant's configured pipeline.
func (v Variant) Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	if ctx == nil || doc == nil {
		return nil, fmt.Errorf("context and document must not be nil")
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
		return nil, fmt.Errorf("build tooth: %w", err)
	}
	discSketch, err := r.world.CreateSketch(r.lower)
	if err != nil {
		return nil, fmt.Errorf("create root disc sketch: %w", err)
	}
	circle := discSketch.CreateCircle(discSketch.Origin(), r.d.root)
	radius := sketch.NewRadius(circle, r.d.root)
	discSketch.AddConstraint(radius)
	if err = discSketch.Bind(radius, r.world.Params(), "root_radius"); err != nil {
		return nil, fmt.Errorf("bind root_radius: %w", err)
	}
	if _, err = discSketch.Solve(ctx); err != nil {
		return nil, fmt.Errorf("solve root disc: %w", err)
	}
	if err = sketchcheck.VerifyFullyConstrained(ctx, discSketch); err != nil {
		return nil, fmt.Errorf("verify root disc: %w", err)
	}
	discProfile, err := oneProfile(discSketch)
	if err != nil {
		return nil, fmt.Errorf("root disc profile: %w", err)
	}
	disc, err := decad.Extrude(r.doc, discSketch, discProfile, r.extent).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("extrude root disc: %w", err)
	}
	copies, err := decad.PatternCopies(tooth, decad.CircularPattern{Center: r.frame.Origin(), Axis: r.frame.N(), Count: r.teeth}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("pattern teeth: %w", err)
	}
	bodies := append([]*decad.Body{disc, tooth}, copies...)
	body, err := decad.Union(bodies...).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("join gear: %w", err)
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
		setback, e := r.doc.Param("cap_chamfer")
		if e != nil {
			return nil, fmt.Errorf("cap_chamfer: %w", e)
		}
		body, err = chamferCaps(ctx, body, setback)
		if err != nil {
			return nil, err
		}
	}
	if !body.IsSolid() {
		return nil, fmt.Errorf("final gear is not solid")
	}
	return body, nil
}

func filletRoots(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point, radius float64) (*decad.Body, error) {
	return filletRootsValue(ctx, body, frame, roots, units.Millimeters(radius))
}
func filletRootsValue(ctx context.Context, body *decad.Body, frame r3.Frame, roots []point, radius units.Value) (*decad.Body, error) {
	axis := frame.N()
	edges, err := decad.Edges(decad.ParallelTo(axis)).SelectEdges(body)
	if err != nil {
		return nil, fmt.Errorf("select axial edges: %w", err)
	}
	corners := make([]r3.Vec, 0, len(roots))
	for _, edge := range edges {
		for _, v := range []*decad.Vertex{edge.Start(), edge.End()} {
			pos := v.Position().Value
			matched := false
			for _, root := range roots {
				q := toWorld(frame, root)
				if q.Sub(pos).Len() < 1e-6 {
					corners = append(corners, pos)
					matched = true
					break
				}
			}
			if matched {
				break
			}
		}
	}
	if len(corners) != len(roots) {
		return nil, fmt.Errorf("matched %d root edges, expected %d", len(corners), len(roots))
	}
	if len(corners) == 0 {
		return nil, fmt.Errorf("no root corners")
	}
	selection := decad.Edges(decad.ParallelTo(axis), decad.EndpointAt(corners[0]))
	for _, corner := range corners[1:] {
		selection = selection.Or(decad.ParallelTo(axis), decad.EndpointAt(corner))
	}
	out, err := decad.Fillet(body, selection.Exactly(len(corners)), radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("fillet roots: %w", err)
	}
	return out, nil
}
func filletEmbedded(ctx context.Context, body *decad.Body, frame r3.Frame, teeth int, radius units.Value) (*decad.Body, error) {
	sel := decad.Edges(decad.ParallelTo(frame.N()), decad.Concave()).Exactly(2 * teeth)
	out, err := decad.Fillet(body, sel, radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("fillet embedded roots: %w", err)
	}
	return out, nil
}
func buildBoreProfile(ctx context.Context, w *sketch.World, p Params, margin float64) (*sketch.Sketch, *sketch.Profile, error) {
	if err := defineParameters(w.Params(), p); err != nil {
		return nil, nil, err
	}
	f, err := placement(p)
	if err != nil {
		return nil, nil, fmt.Errorf("placement: %w", err)
	}
	f, err = shifted(f, -margin)
	if err != nil {
		return nil, nil, fmt.Errorf("shift bore plane: %w", err)
	}
	plane, err := w.CreatePlaneFromFrame(f)
	if err != nil {
		return nil, nil, fmt.Errorf("create bore plane: %w", err)
	}
	s, err := w.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("create bore sketch: %w", err)
	}
	circle := s.CreateCircle(s.Origin(), p.BoreDiameter/2)
	diameter := sketch.NewDiameter(circle, p.BoreDiameter)
	s.AddConstraint(diameter)
	if err = s.Bind(diameter, w.Params(), "bore_diameter"); err != nil {
		return nil, nil, fmt.Errorf("bind bore_diameter: %w", err)
	}
	if _, err = s.Solve(ctx); err != nil {
		return nil, nil, fmt.Errorf("solve bore: %w", err)
	}
	if err = sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("verify bore: %w", err)
	}
	pr, err := oneProfile(s)
	if err != nil {
		return nil, nil, err
	}
	return s, pr, nil
}
func cutBore(ctx context.Context, doc *decad.Document, gear *decad.Body, p Params) (*decad.Body, error) {
	margin, err := doc.Param("tool_margin")
	if err != nil {
		return nil, fmt.Errorf("read tool_margin: %w", err)
	}
	w := sketch.NewWorld()
	s, pr, err := buildBoreProfile(ctx, w, p, margin.Base())
	if err != nil {
		return nil, fmt.Errorf("bore profile: %w", err)
	}
	length, err := doc.Param("bore_tool_length")
	if err != nil {
		return nil, fmt.Errorf("read bore_tool_length: %w", err)
	}
	tool, err := decad.Extrude(doc, s, pr, decad.Distance{D: length, Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("extrude bore tool: %w", err)
	}
	body, err := decad.Cut(gear, tool).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("cut bore: %w", err)
	}
	return body, nil
}

// CutThroughBore cuts a centered through-bore from an assembled gear.
func CutThroughBore(ctx context.Context, doc *decad.Document, body *decad.Body, p Params) (*decad.Body, error) {
	if ctx == nil || doc == nil || body == nil {
		return nil, fmt.Errorf("context, document, and body must not be nil")
	}
	if p.BoreDiameter <= 0 || math.IsNaN(p.BoreDiameter) || math.IsInf(p.BoreDiameter, 0) {
		return nil, fmt.Errorf("bore_diameter %v must be positive and finite", p.BoreDiameter)
	}
	if err := defineParameters(doc.Params(), p); err != nil {
		return nil, err
	}
	return cutBore(ctx, doc, body, p)
}
func chamferCaps(ctx context.Context, gear *decad.Body, setback units.Value) (*decad.Body, error) {
	sel := decad.Edges(decad.OuterLoopOf(decad.CapStart(gear))).Or(decad.OuterLoopOf(decad.CapEnd(gear)))
	body, err := decad.Chamfer(gear, sel, setback).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("chamfer caps: %w", err)
	}
	return body, nil
}

// ChamferOuterCaps chamfers both outer cap loops by a positive millimeter setback.
func ChamferOuterCaps(ctx context.Context, gear *decad.Body, distance float64) (*decad.Body, error) {
	if ctx == nil || gear == nil {
		return nil, fmt.Errorf("context and gear must not be nil")
	}
	if distance <= 0 || math.IsNaN(distance) || math.IsInf(distance, 0) {
		return nil, fmt.Errorf("distance %v must be positive and finite", distance)
	}
	return chamferCaps(ctx, gear, units.Millimeters(distance))
}

// RejectPlacement reports when a model cannot use a placement frame.
func (p Params) RejectPlacement(model string) error {
	if p.Placement != nil {
		return fmt.Errorf("%s does not support Placement", model)
	}
	return nil
}
