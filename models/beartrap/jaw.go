package beartrap

import (
	"context"
	"fmt"
	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
	"math"
)

type tooth struct {
	c, fm, fp, im, ip, tm, tp *sketch.Point
	arc, low, high            *sketch.Arc
}

func BuildJaw(ctx context.Context, doc *decad.Document) *decad.Body {
	w := sketch.NewWorld()
	s, err := w.CreateSketch(w.XY())
	if err != nil {
		panic(err)
	}
	o := s.Origin()
	topC := s.CreatePoint(0, 80)
	botC := s.CreatePoint(0, -80)
	outB := s.CreatePoint(0, -86)
	outT := s.CreatePoint(0, 86)
	inT := s.CreatePoint(0, 74)
	inB := s.CreatePoint(0, -74)
	outer := s.CreateArc(o, outB, outT)
	s.CreateArc(topC, outT, inT)
	s.CreateArc(botC, inB, outB)
	s.AddConstraint(sketch.NewVerticalPoints(o, topC), sketch.NewVerticalDistance(o, topC, 80),
		sketch.NewVerticalPoints(o, botC), sketch.NewVerticalDistance(o, botC, -80), sketch.NewRadius(outer, 86),
		sketch.NewVerticalPoints(o, outT), sketch.NewVerticalPoints(o, outB), sketch.NewVerticalPoints(o, inT), sketch.NewVerticalPoints(o, inB))
	alpha := math.Acos((71.0*71 + 73*73 - 36) / (2 * 71.0 * 73))
	polar := func(r, a float64) (float64, float64) { return r * math.Cos(a), r * math.Sin(a) }
	teeth := make([]tooth, 0, 6)
	for _, degrees := range []float64{-60, -40, -20, 20, 40, 60} {
		a := degrees * math.Pi / 180
		cx, cy := polar(73, a)
		fmx, fmy := polar(71, a-alpha)
		fpx, fpy := polar(71, a+alpha)
		imx, imy := polar(74, a-alpha)
		ipx, ipy := polar(74, a+alpha)
		t := tooth{c: s.CreatePoint(cx, cy), fm: s.CreatePoint(fmx, fmy), fp: s.CreatePoint(fpx, fpy), im: s.CreatePoint(imx, imy), ip: s.CreatePoint(ipx, ipy), tm: s.CreatePoint((cx+fmx)/2, (cy+fmy)/2), tp: s.CreatePoint((cx+fpx)/2, (cy+fpy)/2)}
		t.low = s.CreateArc(t.fm, t.im, t.tm)
		t.high = s.CreateArc(t.fp, t.tp, t.ip)
		t.arc = s.CreateArc(t.c, t.tp, t.tm)
		s.AddConstraint(sketch.NewHorizontalDistance(o, t.c, cx), sketch.NewVerticalDistance(o, t.c, cy), sketch.NewRadius(t.low, 3), sketch.NewRadius(t.high, 3), sketch.NewRadius(t.arc, 3), sketch.NewTangentCircles(t.low, t.arc, false), sketch.NewTangentCircles(t.high, t.arc, false))
		teeth = append(teeth, t)
	}
	xf := math.Sqrt(71*71 - 7*7.0)
	xr := xf * 74 / 71
	yr := 7.0 * 74 / 71
	fm := s.CreatePoint(xf, -7)
	fp := s.CreatePoint(xf, 7)
	im := s.CreatePoint(xr, -yr)
	ip := s.CreatePoint(xr, yr)
	tm := s.CreatePoint(xf, -4)
	tp := s.CreatePoint(xf, 4)
	lower := s.CreateArc(fm, im, tm)
	upper := s.CreateArc(fp, tp, ip)
	tc := s.CreatePoint(20, 0)
	bc := s.CreatePoint(20, 12)
	cc := s.CreatePoint(27, 7)
	a := s.CreatePoint(20, -4)
	bt := s.CreatePoint(27, 4)
	c := s.CreatePoint(24, 7)
	d := s.CreatePoint(24, 12)
	e := s.CreatePoint(16, 12)
	f := s.CreatePoint(16, 0)
	low := s.CreateLine(a, tm)
	high := s.CreateLine(tp, bt)
	right := s.CreateLine(c, d)
	left := s.CreateLine(e, f)
	cap := s.CreateArc(tc, f, a)
	boss := s.CreateArc(bc, d, e)
	corner := s.CreateArc(cc, c, bt)
	s.AddConstraint(sketch.NewHorizontalPoints(o, tc), sketch.NewHorizontalDistance(o, tc, 20), sketch.NewVerticalPoints(tc, bc), sketch.NewVerticalDistance(tc, bc, 12),
		sketch.NewRadius(lower, 3), sketch.NewRadius(upper, 3), sketch.NewRadius(cap, 4), sketch.NewRadius(boss, 4), sketch.NewRadius(corner, 3),
		sketch.NewHorizontal(low), sketch.NewHorizontal(high), sketch.NewVertical(right), sketch.NewTangent(low, cap),
		sketch.NewTangent(left, cap), sketch.NewTangent(left, boss), sketch.NewTangent(right, boss),
		sketch.NewTangent(low, lower), sketch.NewTangent(high, upper), sketch.NewTangent(high, corner), sketch.NewTangent(right, corner), sketch.NewDistancePointLine(tc, high, 4))
	previous := inB
	for i := range teeth {
		if i == 3 {
			before := s.CreateArc(o, previous, im)
			s.AddConstraint(sketch.NewRadius(before, 74), sketch.NewTangentCircles(teeth[i-1].high, before, true), sketch.NewTangentCircles(lower, before, true))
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
	pre := s.Verify(ctx)
	fmt.Printf("pre solvable=%t residual=%g dof=%d conflicts=%d redundant=%d\n", pre.Solvable, pre.Residual, pre.DOF, len(pre.Conflicts), len(pre.Redundant))
	if _, err = s.Solve(ctx); err != nil {
		panic(err)
	}
	vr := s.Verify(ctx)
	fmt.Printf("status=%v dof=%d redundant=%d conflicts=%d free=%d\n", vr.Status, vr.DOF, len(vr.Redundant), len(vr.Conflicts), len(vr.FreePoints))
	for _, p := range vr.FreePoints {
		fmt.Printf("free %.4f %.4f\n", p.X(), p.Y())
	}
	for _, c := range vr.Redundant {
		fmt.Printf("redundant %T\n", c)
	}
	if err = sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		panic(err)
	}
	b, err := decad.Extrude(doc, s, s.Profiles()[0], decad.Distance{D: units.Millimeters(7), Dir: decad.Along}).Do(ctx)
	if err != nil {
		panic(err)
	}
	hw := sketch.NewWorld()
	hf, err := r3.NewFrame(r3.Vec{Y: -100, Z: 3.5}, r3.Vec{X: 1}, r3.Vec{Z: -1})
	if err != nil {
		panic(err)
	}
	hp, err := hw.CreatePlaneFromFrame(hf)
	if err != nil {
		panic(err)
	}
	hs, err := hw.CreateSketch(hp)
	if err != nil {
		panic(err)
	}
	circle := hs.CreateCircle(hs.Origin(), 1.35)
	hs.AddConstraint(sketch.NewRadius(circle, 1.35))
	if _, err = hs.Solve(ctx); err != nil {
		panic(err)
	}
	if err = sketchcheck.VerifyFullyConstrained(ctx, hs); err != nil {
		panic(err)
	}
	aw := sketch.NewWorld()
	af, err := r3.NewFrame(r3.Vec{Y: 87.5, Z: 3.5}, r3.Vec{X: 1}, r3.Vec{Z: 1})
	if err != nil {
		panic(err)
	}
	ap, err := aw.CreatePlaneFromFrame(af)
	if err != nil {
		panic(err)
	}
	as, err := aw.CreateSketch(ap)
	if err != nil {
		panic(err)
	}
	ao := as.Origin()
	angle := 42 * math.Pi / 180
	length := math.Hypot(5.7, 8)
	ux, uy := math.Cos(angle), math.Sin(angle)
	nx, ny := -uy, ux
	ac := as.CreatePoint(length*ux, length*uy)
	a0 := as.CreatePoint(-2*nx, -2*ny)
	a1 := as.CreatePoint(2*nx, 2*ny)
	b0 := as.CreatePoint(length*ux-2*nx, length*uy-2*ny)
	b1 := as.CreatePoint(length*ux+2*nx, length*uy+2*ny)
	line0 := as.CreateLine(a0, b0)
	far := as.CreateArc(ac, b0, b1)
	line1 := as.CreateLine(b1, a1)
	near := as.CreateArc(ao, a1, a0)
	rp := as.CreatePoint(20, 0)
	ref := as.CreateLine(ao, rp)
	ref.SetConstruction(true)
	ax := as.CreateLine(ao, ac)
	ax.SetConstruction(true)
	as.AddConstraint(sketch.NewHorizontal(ref), sketch.NewDistance(ao, rp, 20), sketch.NewAngle(ref, ax, 42), sketch.NewDistance(ao, ac, length),
		sketch.NewRadius(near, 2), sketch.NewRadius(far, 2), sketch.NewTangent(line0, near), sketch.NewTangent(line1, near), sketch.NewTangent(line0, far), sketch.NewTangent(line1, far))
	if _, err = as.Solve(ctx); err != nil {
		panic(err)
	}
	if err = sketchcheck.VerifyFullyConstrained(ctx, as); err != nil {
		panic(err)
	}
	arm, err := decad.Extrude(doc, as, as.Profiles()[0], decad.Distance{D: units.Millimeters(3), Dir: decad.Along}).Do(ctx)
	if err != nil {
		panic(err)
	}
	b, err = decad.Union(b, arm).Do(ctx)
	if err != nil {
		panic(fmt.Errorf("join jaw spring arm: %w", err))
	}
	b, err = roundArmRoots(ctx, b)
	if err != nil {
		panic(err)
	}
	tool, err := decad.Extrude(doc, hs, hs.Profiles()[0], decad.Distance{D: units.Millimeters(200), Dir: decad.Along}).Do(ctx)
	if err != nil {
		panic(err)
	}
	b, err = decad.Cut(b, tool).Do(ctx)
	if err != nil {
		panic(fmt.Errorf("reopen pivot bore: %w", err))
	}
	_, err = b.Tessellate(ctx, units.Millimeters(.05), decad.WithVerification(decad.VerifyAll))
	if err != nil {
		panic(err)
	}
	findings, err := cornercheck.Check(ctx, b, r3.Vec{Z: 1}, nil)
	if err != nil {
		panic(err)
	}
	fmt.Printf("corner findings: %s\n", cornercheck.Report(findings, 10))
	fmt.Println("rounded jaw: VerifyAll passed; see corner findings above")
	return b
}
