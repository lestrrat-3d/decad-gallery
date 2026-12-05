// Command assembly-proto renders a scratch assembly. It is not gallery model code.
package main

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/decad-gallery/internal/meshgap"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/decad-gallery/models/torsionspring"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/solidlens"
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
	springs := mustChild(root, "Springs")
	pins := mustChild(root, "Pivot Pins")

	base := buildSocketBase(ctx, doc)
	check(bases.AddBody(base))
	postBodies := make([]*decad.Body, 0, 8)
	for _, x := range []float64{-22, 22} {
		for _, y := range []float64{-100.5, -67.5, 67.5, 100.5} {
			post := buildSocketPost(ctx, doc)
			move := mustTranslation(r3.Vec{X: x, Y: y})
			if y == -67.5 || y == 100.5 { move, _ = mustRotation(r3.Vec{Z:1},180).Then(move) }
			post = mustTransform(ctx, post, move)
			check(posts.AddBody(post))
			postBodies = append(postBodies, post)
		}
	}

	right := mustTranslation(r3.Vec{X: 22, Z: 13.5})
	leftTurn := mustRotation(r3.Vec{Z: 1}, 180)
	leftShift := mustTranslation(r3.Vec{X: -22, Z: 13.5})
	left, err := leftTurn.Then(leftShift)
	check(err)
	rightJaw := mustTransform(ctx, buildExactJaw(ctx, doc), right)
	check(jaws.AddBody(rightJaw))
	leftJaw := mustTransform(ctx, buildExactJaw(ctx, doc), left)
	check(jaws.AddBody(leftJaw))
	pinBodies := make([]*decad.Body,0,4)
	for _,x := range []float64{-22,22} { for _,y := range []float64{-101.5,66.5} {
		pin := buildPin(ctx,doc,x,y)
		check(pins.AddBody(pin)); pinBodies=append(pinBodies,pin)
	} }

	springParams := torsionspring.Params{
		WireDiameter: 0.6, OuterDiameter: 12, BodyTurns: 6,
		LowerLegLength: 8, UpperLegLength: 8,
		LegAngleDegrees: 64, LeftHand: true,
	}
	springModel, err := torsionspring.Build(ctx, doc, springParams)
	check(err)
	end := springModel.Path.End()
	phase := -math.Atan2(end.Y,end.X)
	springFrame, err := r3.NewFrame(r3.Vec{X: 22, Y: 92.35, Z: 17}, r3.Vec{X: math.Cos(phase), Z: math.Sin(phase)}, r3.Vec{X: -math.Sin(phase), Z: math.Cos(phase)})
	check(err)
	springPose, err := r3.FromFrame(springFrame)
	check(err)
	spring := mustTransform(ctx, springModel.Body, springPose)
	check(springs.AddBody(spring))
	otherSpringModel, err := torsionspring.Build(ctx, doc, springParams); check(err)
	otherPose, err := springPose.Then(mustRotation(r3.Vec{Z:1},180)); check(err)
	otherSpring := mustTransform(ctx, otherSpringModel.Body, otherPose); check(springs.AddBody(otherSpring))

	if err := doc.VerifyContainers().Err(); err != nil {
		panic(fmt.Errorf("verify document containers: %w", err))
	}
	fitMesh := func(body *decad.Body) meshgap.Mesh { m:=mustMesh(ctx,body); g,e:=meshgap.New(m.Vertices(),m.Triangles(),m.Bound().Base()); check(e); return g }
	hosts:=[]*decad.Body{base,rightJaw,leftJaw}; hosts=append(hosts,postBodies...)
	for i,pin:=range pinBodies { pm:=fitMesh(pin); for j,host:=range hosts {hm:=fitMesh(host); d,ok,e:=pm.Exceeds(hm,.35); check(e); if !ok {panic(fmt.Sprintf("pin %d host %d fails regular clearance, bound %g",i,j,d))} } }
	fmt.Println("all four pins clear base, jaws and posts by Regular fit")
	for i,springBody:=range []*decad.Body{spring,otherSpring} { sm:=fitMesh(springBody); for j,host:=range hosts {hm:=fitMesh(host); d,ok,e:=sm.Exceeds(hm,.2); check(e); if !ok {fmt.Printf("spring %d close to host %d: bound %g\n",i,j,d)} } }

	models := []solidlens.Model{
		{Mesh: mustMesh(ctx, rightJaw), Material: solidlens.Matte(soliddark())},
		{Mesh: mustMesh(ctx, leftJaw), Material: solidlens.Matte(soliddark())},
	}
	models = append(models, solidlens.Model{Mesh: mustMesh(ctx, base), Material: solidlens.Matte(solidlens.RGB(.63, .64, .67))})
	for _, body := range postBodies {
		models = append(models, solidlens.Model{Mesh: mustMesh(ctx, body), Material: solidlens.Matte(solidlens.RGB(.55, .57, .61))})
	}
	for _, body := range pinBodies { models=append(models,solidlens.Model{Mesh:mustMesh(ctx,body),Material:solidlens.Matte(solidlens.RGB(.3,.3,.32))}) }
	models = append(models, solidlens.Model{Mesh: mustMesh(ctx, spring), Material: solidlens.Matte(solidlens.RGB(.34, .36, .39))})
	models = append(models, solidlens.Model{Mesh: mustMesh(ctx, otherSpring), Material: solidlens.Matte(solidlens.RGB(.34, .36, .39))})
	camera := solidlens.Camera{
		Position: solidlens.Vec{X: 230, Y: -300, Z: 275},
		Target:   solidlens.Vec{Z: 12}, Up: solidlens.Vec{Z: 1}, FOV: 35,
	}
	scene := renderkit.Scene(renderkit.FitCamera(camera, models, 16.0/9, .08), models)
	check(renderkit.RenderPNG(ctx, ".tmp/assembly-proto.png", scene, 1600, 900))
	fmt.Println("exploratory open-pose assembly rendered; spring retention, latch, stops and motion checks are absent")
}

func buildPin(ctx context.Context, doc *decad.Document, x,y float64) *decad.Body {
	w:=sketch.NewWorld(); f,err:=r3.NewFrame(r3.Vec{X:x,Y:y,Z:17},r3.Vec{X:1},r3.Vec{Z:-1}); check(err)
	p,err:=w.CreatePlaneFromFrame(f); check(err); s,err:=w.CreateSketch(p); check(err)
	c:=s.CreateCircle(s.Origin(),1); s.AddConstraint(sketch.NewRadius(c,1)); _,err=s.Solve(ctx); check(err)
	check(sketchcheck.VerifyFullyConstrained(ctx,s))
	b,err:=decad.Extrude(doc,s,s.Profiles()[0],decad.Distance{D:units.Millimeters(35),Dir:decad.Along}).Do(ctx); check(err); return b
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
	if _, err := s.Solve(ctx); err != nil {
		panic(fmt.Errorf("solve support socket base: %w", err))
	}
	check(sketchcheck.VerifyFullyConstrained(ctx, s))
	var profile *sketch.Profile
	for _, candidate := range s.Profiles() {
		if candidate.Valid && len(candidate.Holes) == 8 {
			profile = candidate
		}
	}
	if profile == nil {
		panic("support socket base: no profile with eight sockets")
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

func soliddark() solidlens.Color { return solidlens.RGB(.25, .46, .75) }
