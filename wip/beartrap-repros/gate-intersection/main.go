// Command assembly-proto renders a scratch assembly. It is not gallery model code.
package main

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
	"github.com/lestrrat-3d/decad-gallery/internal/meshgap"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

type tooth struct {
	c, fm, fp, im, ip, tm, tp *sketch.Point
	arc, low, high            *sketch.Arc
}

func main() {
	ctx := context.Background()
	doc := decad.New()
	root := doc.Root()
	jaws := mustChild(root, "Jaws")
	bases := mustChild(root, "Bases")
	posts := mustChild(root, "Pivot Supports")
	gates := mustChild(root, "Sliding Gates")
	controls := mustChild(root, "Pressure Control")
	stops := mustChild(root, "Hard Stops")
	base := buildSocketBase(ctx, doc)
	addVerified(ctx, bases, "Base", base)
	for _, x := range []float64{-22, 22} {
		for _, y := range []float64{-100.5, -67.5, 67.5, 100.5} {
			p := buildSocketPost(ctx, doc)
			t := mustTranslation(r3.Vec{X: x, Y: y})
			if y == -67.5 || y == 100.5 {
				t, _ = mustRotation(r3.Vec{Z: 1}, 180).Then(t)
			}
			p = mustTransform(ctx, p, t)
			addVerified(ctx, posts, "Post", p)
		}
	}
	for _, pos := range []r3.Vec{{X: 11.5, Y: 14.5}, {X: -11.5, Y: -14.5}} {
		stop := buildHardStop(ctx, doc)
		stop = mustTransform(ctx, stop, mustTranslation(pos))
		addVerified(ctx, stops, "Hard Stop", stop)
	}
	right := mustTranslation(r3.Vec{X: 22, Z: 13.5})
	l, _ := mustRotation(r3.Vec{Z: 1}, 180).Then(mustTranslation(r3.Vec{X: -22, Z: 13.5}))
	rj := mustTransform(ctx, buildExactJaw(ctx, doc), right)
	lj := mustTransform(ctx, buildExactJaw(ctx, doc), l)
	addVerified(ctx, jaws, "Right Jaw", rj)
	addVerified(ctx, jaws, "Left Jaw", lj)
	rg := buildGate(ctx, doc, 1, 0)
	lg := buildGate(ctx, doc, -1, 0)
	addVerified(ctx, gates, "Right Gate", rg)
	addVerified(ctx, gates, "Left Gate", lg)
	plate := buildBox(ctx, doc, 50, 50, 3, r3.Vec{X: -25, Y: -85, Z: 17})
	addVerified(ctx, controls, "Pressure Plate", plate)
	wedge := buildWedge(ctx, doc)
	wedge = mustTransform(ctx, wedge, mustTranslation(r3.Vec{Y: -15}))
	addVerified(ctx, controls, "Under-base Cam", wedge)
	if err := doc.VerifyContainers().Err(); err != nil {
		panic(fmt.Errorf("verify containers: %w", err))
	}
	// Endpoint checks use actual jaw meshes. 0 degrees is captured; 96 degrees is released.
	for _, angle := range []float64{0, 96} {
		rpose := jawPose(ctx, doc, 1, angle)
		lpose := jawPose(ctx, doc, -1, angle)
		for _, pair := range []struct {
			name string
			g, j *decad.Body
		}{{"right", rg, rpose}, {"left", lg, lpose}} {
			gm := meshFor(ctx, pair.g)
			jm := meshFor(ctx, pair.j)
			gap, clear, e := gm.Exceeds(jm, .25)
			check(e)
			fmt.Printf("%s jaw/gate at %g deg: lower-bound gap %.4f mm, >0.25=%v (boundary-distance test only)\n", pair.name, angle, gap, clear)
		}
	}
	// Released static gate positions are included as separate real solids for endpoint checking.
	rr := buildGate(ctx, doc, 1, 12)
	ll := buildGate(ctx, doc, -1, 12)
	rj96 := jawPose(ctx, doc, 1, 96)
	lj96 := jawPose(ctx, doc, -1, 96)
	for _, p := range []struct {
		name string
		g, j *decad.Body
	}{{"right released", rr, rj96}, {"left released", ll, lj96}} {
		gap, clear, e := meshFor(ctx, p.g).Exceeds(meshFor(ctx, p.j), .25)
		check(e)
		fmt.Printf("%s: lower-bound gap %.4f mm, >0.25=%v\n", p.name, gap, clear)
	}
	released := []meshgap.Mesh{meshFor(ctx, rr), meshFor(ctx, ll)}
	openJaw := []*decad.Mesh{mustMesh(ctx, rj), mustMesh(ctx, lj)}
	for step := 0; step <= 0; step++ {
		angle := float64(step) / 4
		for side, m := range openJaw {
			x, deg := 22.0, -angle
			if side == 1 {
				x = -22
				deg = -deg
			}
			t, e := r3.RotationAround(r3.Vec{X: x, Z: 17}, r3.Vec{Y: 1}, units.Degrees(deg))
			check(e)
			v := m.Vertices()
			vv := make([]r3.Vec, len(v))
			for i, p := range v {
				vv[i] = t.Apply(p)
			}
			jm, e := meshgap.New(vv, m.Triangles(), m.Bound().Base())
			check(e)
			d, clear, e := jm.Exceeds(released[side], .35)
			check(e)
			if !clear {
				panic(fmt.Sprintf("released gate %d at %g deg clearance bound %g", side, angle, d))
			}
			fmt.Printf("released gate %d angle %g bound %g\n", side, angle, d)
		}
	}
	caught := jawPose(ctx,doc,1,8); gate := buildGate(ctx,doc,1,0)
	intersection,err := decad.Intersect(caught,gate).Do(ctx); if err!=nil {panic(fmt.Errorf("captured gate at 8 degrees: %w",err))}
	fmt.Printf("captured gate blocks jaw beyond open: overlap solid=%v\n",intersection.IsSolid())
	fmt.Println("Static endpoint geometry only; linkage, guide, reset, and continuous-motion checks remain unresolved")
}
func jawPose(ctx context.Context, doc *decad.Document, side, deg float64) *decad.Body {
	body := buildExactJaw(ctx, doc)
	centered := mustTranslation(r3.Vec{Z: -3.5})
	var t r3.Transform
	if side > 0 {
		t, _ = centered.Then(mustRotation(r3.Vec{Y: 1}, -deg))
		t, _ = t.Then(mustTranslation(r3.Vec{X: 22, Z: 17}))
	} else {
		t, _ = centered.Then(mustRotation(r3.Vec{Z: 1}, 180))
		t, _ = t.Then(mustRotation(r3.Vec{Y: 1}, deg))
		t, _ = t.Then(mustTranslation(r3.Vec{X: -22, Z: 17}))
	}
	return mustTransform(ctx, body, t)
}
func meshFor(ctx context.Context, b *decad.Body) meshgap.Mesh {
	m := mustMesh(ctx, b)
	out, e := meshgap.New(m.Vertices(), m.Triangles(), m.Bound().Base())
	check(e)
	return out
}
func addVerified(ctx context.Context, c *decad.Container, n string, b *decad.Body) {
	_ = n
	check(c.AddBody(b))
	mustMesh(ctx, b)
}
func buildGate(ctx context.Context, doc *decad.Document, side, travel float64) *decad.Body {
	x, y := 35.5, 9.5
	if side < 0 {
		x, y = -37.5, -15.5
	}
	x += side * travel
	foot := buildBox(ctx, doc, 18, 6, 3, r3.Vec{X: x - 8, Y: y, Z: 6})
	wall := buildBox(ctx, doc, 2, 6, 37, r3.Vec{X: x, Y: y, Z: 6})
	gate, e := decad.Union(foot, wall).Do(ctx)
	check(e)
	return gate
}
func buildWedge(ctx context.Context, doc *decad.Document) *decad.Body {
	w := sketch.NewWorld()
	frame, e := r3.NewFrame(r3.Vec{Y: 18}, r3.Vec{X: 1}, r3.Vec{Z: 1})
	check(e)
	plane, e := w.CreatePlaneFromFrame(frame)
	check(e)
	s, e := w.CreateSketch(plane)
	check(e)
	pts := []*sketch.Point{sketchcheck.DimensionPoint(s, -34.25, -3), sketchcheck.DimensionPoint(s, 34.25, -3), sketchcheck.DimensionPoint(s, 46.25, -6), sketchcheck.DimensionPoint(s, -46.25, -6)}
	for i := range pts {
		s.CreateLine(pts[i], pts[(i+1)%4])
	}
	if _, e = s.Solve(ctx); e != nil {
		panic(e)
	}
	check(sketchcheck.VerifyFullyConstrained(ctx, s))
	b, e := decad.Extrude(doc, s, s.Profiles()[0], decad.Distance{D: units.Millimeters(88), Dir: decad.Along}).Do(ctx)
	check(e)
	return b
}
func buildBox(ctx context.Context, doc *decad.Document, wid, lng, h float64, pos r3.Vec) *decad.Body {
	w := sketch.NewWorld()
	s, e := w.CreateSketch(w.XY())
	check(e)
	r := s.CreateRectangle(0, 0, wid, lng)
	s.AddConstraint(sketch.NewCoincident(r.A, s.Origin()), sketch.NewHorizontalDistance(r.A, r.B, wid), sketch.NewVerticalDistance(r.B, r.C, lng))
	if _, e = s.Solve(ctx); e != nil {
		panic(e)
	}
	check(sketchcheck.VerifyFullyConstrained(ctx, s))
	b, e := decad.Extrude(doc, s, s.Profiles()[0], decad.Distance{D: units.Millimeters(h), Dir: decad.Along}).Do(ctx)
	check(e)
	return mustTransform(ctx, b, mustTranslation(pos))
}

func buildPin(ctx context.Context, doc *decad.Document, x, y float64) *decad.Body {
	w := sketch.NewWorld()
	f, err := r3.NewFrame(r3.Vec{X: x, Y: y, Z: 17}, r3.Vec{X: 1}, r3.Vec{Z: -1})
	check(err)
	p, err := w.CreatePlaneFromFrame(f)
	check(err)
	s, err := w.CreateSketch(p)
	check(err)
	c := s.CreateCircle(s.Origin(), 1)
	s.AddConstraint(sketch.NewRadius(c, 1))
	_, err = s.Solve(ctx)
	check(err)
	check(sketchcheck.VerifyFullyConstrained(ctx, s))
	b, err := decad.Extrude(doc, s, s.Profiles()[0], decad.Distance{D: units.Millimeters(35), Dir: decad.Along}).Do(ctx)
	check(err)
	return b
}

func buildExactJaw(ctx context.Context, doc *decad.Document) *decad.Body {
	w := sketch.NewWorld()
	s, err := w.CreateSketch(w.XY())
	check(err)
	o := s.Origin()
	topC, botC := s.CreatePoint(0, 80), s.CreatePoint(0, -80)
	outB, outT := s.CreatePoint(0, -86), s.CreatePoint(0, 86)
	inT, inB := s.CreatePoint(0, 74), s.CreatePoint(0, -74)
	outer := s.CreateArc(o, outB, outT)
	s.CreateArc(topC, outT, inT)
	s.CreateArc(botC, inB, outB)
	s.AddConstraint(
		sketch.NewVerticalPoints(o, topC), sketch.NewVerticalDistance(o, topC, 80),
		sketch.NewVerticalPoints(o, botC), sketch.NewVerticalDistance(o, botC, -80), sketch.NewRadius(outer, 86),
		sketch.NewVerticalPoints(o, outT), sketch.NewVerticalPoints(o, outB),
		sketch.NewVerticalPoints(o, inT), sketch.NewVerticalPoints(o, inB),
	)
	alpha := math.Acos((71.0*71 + 73*73 - 36) / (2 * 71.0 * 73))
	polar := func(radius, angle float64) (float64, float64) {
		return radius * math.Cos(angle), radius * math.Sin(angle)
	}
	teeth := make([]tooth, 0, 6)
	for _, degrees := range []float64{-60, -40, -20, 20, 40, 60} {
		angle := degrees * math.Pi / 180
		cx, cy := polar(73, angle)
		fmx, fmy := polar(71, angle-alpha)
		fpx, fpy := polar(71, angle+alpha)
		imx, imy := polar(74, angle-alpha)
		ipx, ipy := polar(74, angle+alpha)
		t := tooth{
			c: s.CreatePoint(cx, cy), fm: s.CreatePoint(fmx, fmy), fp: s.CreatePoint(fpx, fpy),
			im: s.CreatePoint(imx, imy), ip: s.CreatePoint(ipx, ipy),
			tm: s.CreatePoint((cx+fmx)/2, (cy+fmy)/2), tp: s.CreatePoint((cx+fpx)/2, (cy+fpy)/2),
		}
		t.low = s.CreateArc(t.fm, t.im, t.tm)
		t.high = s.CreateArc(t.fp, t.tp, t.ip)
		t.arc = s.CreateArc(t.c, t.tp, t.tm)
		s.AddConstraint(
			sketch.NewHorizontalDistance(o, t.c, cx), sketch.NewVerticalDistance(o, t.c, cy),
			sketch.NewRadius(t.low, 3), sketch.NewRadius(t.high, 3), sketch.NewRadius(t.arc, 3),
			sketch.NewTangentCircles(t.low, t.arc, false), sketch.NewTangentCircles(t.high, t.arc, false),
		)
		teeth = append(teeth, t)
	}
	xf := math.Sqrt(71*71 - 7*7)
	xr, yr := xf*74/71, 7.0*74/71
	fm, fp := s.CreatePoint(xf, -7), s.CreatePoint(xf, 7)
	im, ip := s.CreatePoint(xr, -yr), s.CreatePoint(xr, yr)
	tm, tp := s.CreatePoint(xf, -4), s.CreatePoint(xf, 4)
	lower, upper := s.CreateArc(fm, im, tm), s.CreateArc(fp, tp, ip)
	tc, bc, cc := s.CreatePoint(20, 0), s.CreatePoint(20, 12), s.CreatePoint(27, 7)
	a, bt := s.CreatePoint(20, -4), s.CreatePoint(27, 4)
	c, d := s.CreatePoint(24, 7), s.CreatePoint(24, 12)
	e, f := s.CreatePoint(16, 12), s.CreatePoint(16, 0)
	low, high := s.CreateLine(a, tm), s.CreateLine(tp, bt)
	right, left := s.CreateLine(c, d), s.CreateLine(e, f)
	cap, boss, corner := s.CreateArc(tc, f, a), s.CreateArc(bc, d, e), s.CreateArc(cc, c, bt)
	s.AddConstraint(
		sketch.NewHorizontalPoints(o, tc), sketch.NewHorizontalDistance(o, tc, 20),
		sketch.NewVerticalPoints(tc, bc), sketch.NewVerticalDistance(tc, bc, 12),
		sketch.NewRadius(lower, 3), sketch.NewRadius(upper, 3), sketch.NewRadius(cap, 4),
		sketch.NewRadius(boss, 4), sketch.NewRadius(corner, 3),
		sketch.NewHorizontal(low), sketch.NewHorizontal(high), sketch.NewVertical(right),
		sketch.NewTangent(low, cap), sketch.NewTangent(left, cap), sketch.NewTangent(left, boss),
		sketch.NewTangent(right, boss), sketch.NewTangent(low, lower), sketch.NewTangent(high, upper),
		sketch.NewTangent(high, corner), sketch.NewTangent(right, corner), sketch.NewDistancePointLine(tc, high, 4),
	)
	previous := inB
	for i := range teeth {
		if i == 3 {
			before := s.CreateArc(o, previous, im)
			s.AddConstraint(sketch.NewRadius(before, 74),
				sketch.NewTangentCircles(teeth[i-1].high, before, true), sketch.NewTangentCircles(lower, before, true))
			previous = ip
		}
		t := teeth[i]
		inner := s.CreateArc(o, previous, t.im)
		s.AddConstraint(sketch.NewTangentCircles(t.low, inner, true))
		if i > 0 {
			s.AddConstraint(sketch.NewRadius(inner, 74))
			if i == 3 {
				s.AddConstraint(sketch.NewTangentCircles(upper, inner, true))
			} else {
				s.AddConstraint(sketch.NewTangentCircles(teeth[i-1].high, inner, true))
			}
		}
		previous = t.ip
	}
	inner := s.CreateArc(o, previous, inT)
	s.AddConstraint(sketch.NewTangentCircles(teeth[len(teeth)-1].high, inner, true))
	if _, err := s.Solve(ctx); err != nil {
		panic(fmt.Errorf("solve exact jaw sketch: %w", err))
	}
	check(sketchcheck.VerifyFullyConstrained(ctx, s))
	body, err := decad.Extrude(doc, s, s.Profiles()[0], decad.Distance{D: units.Millimeters(7), Dir: decad.Along}).Do(ctx)
	check(err)
	body, _, err = edgefinish.Chamfer(ctx, body, r3.Vec{Z: 1}, []float64{0, 7}, edgefinish.Outer, .5)
	check(err)
	holeWorld := sketch.NewWorld()
	holeFrame, err := r3.NewFrame(r3.Vec{Y: -100, Z: 3.5}, r3.Vec{X: 1}, r3.Vec{Z: -1})
	check(err)
	holePlane, err := holeWorld.CreatePlaneFromFrame(holeFrame)
	check(err)
	holeSketch, err := holeWorld.CreateSketch(holePlane)
	check(err)
	circle := holeSketch.CreateCircle(holeSketch.Origin(), 1.5)
	holeSketch.AddConstraint(sketch.NewRadius(circle, 1.5))
	if _, err := holeSketch.Solve(ctx); err != nil {
		panic(fmt.Errorf("solve exact jaw pivot hole: %w", err))
	}
	check(sketchcheck.VerifyFullyConstrained(ctx, holeSketch))
	hole, err := decad.Extrude(doc, holeSketch, holeSketch.Profiles()[0], decad.Distance{D: units.Millimeters(200), Dir: decad.Along}).Do(ctx)
	check(err)
	body, err = decad.Cut(body, hole).Do(ctx)
	check(err)
	return body
}

func buildHardStop(ctx context.Context, doc *decad.Document) *decad.Body {
 w:=sketch.NewWorld(); frame,err:=r3.NewFrame(r3.Vec{},r3.Vec{X:1},r3.Vec{Z:1});check(err)
 plane,err:=w.CreatePlaneFromFrame(frame);check(err);s,err:=w.CreateSketch(plane);check(err)
 a,b,c,d,top,axisTop,center:=s.CreatePoint(0,0),s.CreatePoint(7,0),s.CreatePoint(7,6),s.CreatePoint(5,8),s.CreatePoint(5,44),s.CreatePoint(0,44),s.CreatePoint(7,8)
 bottom:=s.CreateLine(a,b);wall:=s.CreateLine(b,c);arc:=s.CreateArc(center,d,c);post:=s.CreateLine(d,top);upper:=s.CreateLine(top,axisTop);axis:=s.CreateLine(axisTop,a)
 s.AddConstraint(sketch.NewCoincident(s.Origin(),a),sketch.NewHorizontal(bottom),sketch.NewVertical(wall),sketch.NewRadius(arc,2),sketch.NewVertical(post),sketch.NewTangent(post,arc),sketch.NewHorizontal(upper),sketch.NewVertical(axis),sketch.NewHorizontalDistance(s.Origin(),top,5),sketch.NewVerticalDistance(s.Origin(),top,44),sketch.NewVerticalDistance(s.Origin(),c,6),sketch.NewVerticalPoints(center,c))
 if _,err=s.Solve(ctx);err!=nil{panic(fmt.Errorf("solve hard-stop profile: %w",err))};check(sketchcheck.VerifyFullyConstrained(ctx,s))
 body,err:=decad.Revolve(doc,s,s.Profiles()[0],decad.ConstructionAxis{Dir:r3.Vec{Z:1}},decad.FullRevolution{}).Do(ctx);check(err);return body
}

func buildSocketBase(ctx context.Context, doc *decad.Document) *decad.Body {
	w := sketch.NewWorld()
	s, err := w.CreateSketch(w.XY())
	check(err)
	rect := s.CreateRectangle(-60, -110, 60, 110)
	s.AddConstraint(
		sketch.NewHorizontalDistance(s.Origin(), rect.A, -60), sketch.NewVerticalDistance(s.Origin(), rect.A, -110),
		sketch.NewHorizontalDistance(rect.A, rect.B, 120), sketch.NewVerticalDistance(rect.B, rect.C, 220),
	)
	for _, x := range []float64{-22, 22} {
		for _, y := range []float64{-100.5, -67.5, 67.5, 100.5} {
			center := s.CreatePoint(x, y)
			circle := s.CreateCircle(center, 7.05)
			s.AddConstraint(sketch.NewHorizontalDistance(s.Origin(), center, x),
				sketch.NewVerticalDistance(s.Origin(), center, y), sketch.NewRadius(circle, 7.05))
		}
	}
	for _, pos := range [][2]float64{{11.5, 14.5}, {-11.5, -14.5}} {
		center := s.CreatePoint(pos[0], pos[1])
		circle := s.CreateCircle(center, 7.05)
		s.AddConstraint(sketch.NewHorizontalDistance(s.Origin(), center, pos[0]), sketch.NewVerticalDistance(s.Origin(), center, pos[1]), sketch.NewRadius(circle, 7.05))
	}
	actuator := s.CreatePoint(0, -30)
	actuatorHole := s.CreateCircle(actuator, 4.5)
	s.AddConstraint(sketch.NewHorizontalDistance(s.Origin(), actuator, 0), sketch.NewVerticalDistance(s.Origin(), actuator, -30), sketch.NewRadius(actuatorHole, 4.5))
	for _, bounds := range [][4]float64{{33.9, 9.4, 51.1, 14.6}, {-51.1, -14.6, -33.9, -9.4}} {
		r := s.CreateRectangle(bounds[0], bounds[1], bounds[2], bounds[3])
		s.AddConstraint(sketch.NewHorizontalDistance(s.Origin(), r.A, bounds[0]), sketch.NewVerticalDistance(s.Origin(), r.A, bounds[1]), sketch.NewHorizontalDistance(r.A, r.B, bounds[2]-bounds[0]), sketch.NewVerticalDistance(r.B, r.C, bounds[3]-bounds[1]))
	}
	if _, err := s.Solve(ctx); err != nil {
		panic(fmt.Errorf("solve support socket base: %w", err))
	}
	check(sketchcheck.VerifyFullyConstrained(ctx, s))
	var profile *sketch.Profile
	for _, candidate := range s.Profiles() {
		if candidate.Valid && len(candidate.Holes) == 13 {
			profile = candidate
		}
	}
	if profile == nil {
		panic("support socket base: no profile with thirteen openings")
	}
	base, err := decad.Extrude(doc, s, profile, decad.Distance{D: units.Millimeters(6), Dir: decad.Along}).Do(ctx)
	check(err)
	keep := func(loop *decad.Loop, edges []*decad.Edge) bool {
		return edgefinish.Outer(loop, edges) || edgefinish.Long(edgefinish.Inner)(loop, edges)
	}
	base, _, err = edgefinish.Chamfer(ctx, base, r3.Vec{Z: 1}, []float64{0, 6}, keep, .5)
	check(err)
	return base
}

func buildSocketPost(ctx context.Context, doc *decad.Document) *decad.Body {
	w := sketch.NewWorld()
	frame, err := r3.NewFrame(r3.Vec{}, r3.Vec{X: 1}, r3.Vec{Z: 1})
	check(err)
	plane, err := w.CreatePlaneFromFrame(frame)
	check(err)
	s, err := w.CreateSketch(plane)
	check(err)
	a, b, c := s.CreatePoint(0, 0), s.CreatePoint(7, 0), s.CreatePoint(7, 6)
	d, top, axisTop, center := s.CreatePoint(5, 8), s.CreatePoint(5, 21.5), s.CreatePoint(0, 21.5), s.CreatePoint(7, 8)
	bottom, wall := s.CreateLine(a, b), s.CreateLine(b, c)
	arc, post := s.CreateArc(center, d, c), s.CreateLine(d, top)
	upper, axis := s.CreateLine(top, axisTop), s.CreateLine(axisTop, a)
	s.AddConstraint(
		sketch.NewCoincident(s.Origin(), a), sketch.NewHorizontal(bottom), sketch.NewVertical(wall),
		sketch.NewRadius(arc, 2), sketch.NewVertical(post), sketch.NewTangent(post, arc),
		sketch.NewHorizontal(upper), sketch.NewVertical(axis),
		sketch.NewHorizontalDistance(s.Origin(), top, 5), sketch.NewVerticalDistance(s.Origin(), top, 21.5),
		sketch.NewVerticalDistance(s.Origin(), c, 6), sketch.NewVerticalPoints(center, c),
	)
	if _, err := s.Solve(ctx); err != nil {
		panic(fmt.Errorf("solve revolved support sketch: %w", err))
	}
	check(sketchcheck.VerifyFullyConstrained(ctx, s))
	body, err := decad.Revolve(doc, s, s.Profiles()[0], decad.ConstructionAxis{Dir: r3.Vec{Z: 1}}, decad.FullRevolution{}).Do(ctx)
	check(err)
	holeWorld := sketch.NewWorld()
	holeFrame, err := r3.NewFrame(r3.Vec{Y: 5.5, Z: 17}, r3.Vec{X: 1}, r3.Vec{Z: 1})
	check(err)
	holePlane, err := holeWorld.CreatePlaneFromFrame(holeFrame)
	check(err)
	holeSketch, err := holeWorld.CreateSketch(holePlane)
	check(err)
	circle := holeSketch.CreateCircle(holeSketch.Origin(), 1.5)
	holeSketch.AddConstraint(sketch.NewRadius(circle, 1.5))
	if _, err := holeSketch.Solve(ctx); err != nil {
		panic(fmt.Errorf("solve support bore: %w", err))
	}
	check(sketchcheck.VerifyFullyConstrained(ctx, holeSketch))
	tool, err := decad.Extrude(doc, holeSketch, holeSketch.Profiles()[0], decad.Distance{D: units.Millimeters(7.5), Dir: decad.Along}).Do(ctx)
	check(err)
	body, err = decad.Cut(body, tool).Do(ctx)
	check(err)
	return body
}

func mustChild(parent *decad.Container, name string) *decad.Container {
	child, err := parent.NewChild(name)
	check(err)
	return child
}

func mustMesh(ctx context.Context, body *decad.Body) *decad.Mesh {
	mesh, err := body.Tessellate(ctx, units.Millimeters(.05), decad.WithVerification(decad.VerifyAll))
	check(err)
	return mesh
}

func mustTransform(ctx context.Context, body *decad.Body, transform r3.Transform) *decad.Body {
	placed, err := decad.Transform(body, transform).Do(ctx)
	check(err)
	return placed
}

func mustTranslation(v r3.Vec) r3.Transform {
	transform, err := r3.Translation(v)
	check(err)
	return transform
}

func mustRotation(axis r3.Vec, degrees float64) r3.Transform {
	transform, err := r3.Rotation(axis, units.Degrees(degrees))
	check(err)
	return transform
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}
