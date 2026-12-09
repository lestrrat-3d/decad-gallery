package beartrap

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// The loop follows the owner's reference loop: a flat closed frame round both jaws, a tongue toward the hinge and a
// barrel on the loop pin. Option B moves the window's long inner faces 1.5 mm out, to |Y| = 17.
const (
	cornerX    = 80.043 // X of the centers of the frame's R15 corners beside the tongue
	tongueHalf = 9.5    // the tongue's half width
	tongueEnd  = 101.0  // the frame outline's +X end, inside the tongue
	barrelR    = 7.5    // the hinge barrel's radius
	cornerFill = 1.0    // round where each R15 corner meets the tongue's side
	pocketTop  = 15.68  // roof of the pocket under the tongue
	pocketX0   = 91.285 // -X end of that pocket
	pocketHalf = 5.15   // its half width
)

// frameSketch draws the frame's outer outline and its window on the frame's underside.
func frameSketch() *sketch.Sketch {
	s := newSketch(r3.Vec{Z: frameBot}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	o := s.Origin()
	p := s.CreatePoint
	// Outer outline, counterclockwise from the -Y long side. Each R15 corner ends in a 1 mm round into the tongue's
	// side, so no section leaves a sharp inside corner there.
	fx := cornerX + math.Sqrt(16*16-(tongueHalf+cornerFill-5.5)*(tongueHalf+cornerFill-5.5))
	touch := func(sg float64) (float64, float64) { // where the round meets the R15 corner
		cx, cy := cornerX, sg*5.5
		dx, dy := fx-cx, sg*(tongueHalf+cornerFill)-cy
		return cx + dx*15/16, cy + dy*15/16
	}
	t1x, t1y := touch(-1)
	t2x, t2y := touch(1)
	a, b := p(42.25, -20.5), p(cornerX, -20.5)
	c1, cA, f1, cB := p(cornerX, -5.5), p(t1x, t1y), p(fx, -tongueHalf-cornerFill), p(fx, -tongueHalf)
	d, e := p(tongueEnd, -tongueHalf), p(tongueEnd, tongueHalf)
	fB, f2, fA, c2 := p(fx, tongueHalf), p(fx, tongueHalf+cornerFill), p(t2x, t2y), p(cornerX, 5.5)
	g, h := p(cornerX, 20.5), p(42.25, 20.5)
	c3, i, j, c4 := p(42.25, 13.5), p(35.25, 13.5), p(35.25, -13.5), p(42.25, -13.5)
	ab := s.CreateLine(a, b)
	r1 := s.CreateArc(c1, b, cA)
	k1 := s.CreateArc(f1, cB, cA)
	cd, de, ef := s.CreateLine(cB, d), s.CreateLine(d, e), s.CreateLine(e, fB)
	k2 := s.CreateArc(f2, fA, fB)
	r2 := s.CreateArc(c2, fA, g)
	gh := s.CreateLine(g, h)
	r3a := s.CreateArc(c3, h, i)
	ij := s.CreateLine(i, j)
	r4 := s.CreateArc(c4, j, a)
	s.AddConstraint(
		sketch.NewHorizontal(ab), sketch.NewHorizontal(cd), sketch.NewVertical(de), sketch.NewHorizontal(ef),
		sketch.NewHorizontal(gh), sketch.NewVertical(ij),
		sketch.NewTangent(ab, r1), sketch.NewTangent(gh, r2), sketch.NewTangent(gh, r3a), sketch.NewTangent(ij, r3a),
		sketch.NewTangent(ij, r4), sketch.NewTangent(ab, r4),
		sketch.NewTangentCircles(r1, k1, false), sketch.NewTangent(cd, k1),
		sketch.NewTangentCircles(r2, k2, false), sketch.NewTangent(ef, k2),
		sketch.NewRadius(r1, 15), sketch.NewRadius(r2, 15), sketch.NewRadius(r3a, 7), sketch.NewRadius(r4, 7),
		sketch.NewRadius(k1, cornerFill), sketch.NewRadius(k2, cornerFill),
		sketch.NewHorizontalDistance(o, d, tongueEnd), sketch.NewVerticalDistance(o, d, -tongueHalf),
		sketch.NewVerticalDistance(o, e, tongueHalf),
		sketch.NewHorizontalDistance(o, c1, cornerX), sketch.NewVerticalDistance(o, c1, -5.5),
		sketch.NewHorizontalDistance(o, c2, cornerX), sketch.NewVerticalDistance(o, c2, 5.5),
		sketch.NewHorizontalDistance(o, i, 35.25))

	// Window, counterclockwise from the -Y long face: R10 ends toward the tongue, R2 corners at the -X end.
	w := windowHalf
	q1, q2 := p(windowX1, -7), p(windowX1, 7)
	w1, w2, w3, w4 := p(windowX0, -w), p(windowX1, -w), p(windowX1+10, -7), p(windowX1+10, 7)
	w5, w6, w7, w8 := p(windowX1, w), p(windowX0, w), p(windowX0-2, w-2), p(windowX0-2, -w+2)
	q3, q4 := p(windowX0, w-2), p(windowX0, -w+2)
	l1 := s.CreateLine(w1, w2)
	a1 := s.CreateArc(q1, w2, w3)
	l2 := s.CreateLine(w3, w4)
	a2 := s.CreateArc(q2, w4, w5)
	l3 := s.CreateLine(w5, w6)
	a3 := s.CreateArc(q3, w6, w7)
	l4 := s.CreateLine(w7, w8)
	a4 := s.CreateArc(q4, w8, w1)
	s.AddConstraint(
		sketch.NewHorizontal(l1), sketch.NewVertical(l2), sketch.NewHorizontal(l3), sketch.NewVertical(l4),
		sketch.NewTangent(l1, a1), sketch.NewTangent(l2, a1), sketch.NewTangent(l2, a2), sketch.NewTangent(l3, a2),
		sketch.NewTangent(l3, a3), sketch.NewTangent(l4, a3), sketch.NewTangent(l4, a4), sketch.NewTangent(l1, a4),
		sketch.NewRadius(a1, 10), sketch.NewRadius(a2, 10), sketch.NewRadius(a3, 2), sketch.NewRadius(a4, 2),
		sketch.NewHorizontalDistance(o, w3, windowX1+10), sketch.NewHorizontalDistance(o, w7, windowX0-2),
		sketch.NewVerticalDistance(o, w1, -w), sketch.NewVerticalDistance(o, w5, w))
	return s
}

// tongueSketch draws the tongue and hinge barrel in (X, Z) on the plane Y = 9.5, its normal along -Y: the tongue's
// faces continue the frame's, and 45 degree flanks run tangent into the R7.5 barrel about the hinge. It starts 1 mm
// inside the frame outline's +X end, clear of the chamfered 1 mm rounds: started at X = 90 over them, its union with
// the frame came back faceted with a 0.45 mm mesh bound.
func tongueSketch() *sketch.Sketch {
	s := newSketch(r3.Vec{Y: tongueHalf}, r3.Vec{X: 1}, r3.Vec{Z: 1})
	o := s.Origin()
	hx, hz := LoopHinge.X, LoopHinge.Z
	q := barrelR / math.Sqrt2
	t1, t2 := s.CreatePoint(tongueEnd-1, frameBot), s.CreatePoint(hx+q-(hz-q-frameBot), frameBot)
	t3, t4 := s.CreatePoint(hx+q, hz-q), s.CreatePoint(hx-q, hz+q)
	t5, t6 := s.CreatePoint(hx-q-(hz+q-frameTop), frameTop), s.CreatePoint(tongueEnd-1, frameTop)
	center := s.CreatePoint(hx, hz)
	bottom, low := s.CreateLine(t1, t2), s.CreateLine(t2, t3)
	barrel := s.CreateArc(center, t3, t4)
	high, top, end := s.CreateLine(t4, t5), s.CreateLine(t5, t6), s.CreateLine(t6, t1)
	s.AddConstraint(sketch.NewHorizontal(bottom), sketch.NewHorizontal(top), sketch.NewVertical(end),
		sketch.NewTangent(low, barrel), sketch.NewTangent(high, barrel), sketch.NewAngle(bottom, low, 45),
		sketch.NewAngle(top, high, 45), sketch.NewRadius(barrel, barrelR),
		sketch.NewHorizontalDistance(o, center, hx), sketch.NewVerticalDistance(o, center, hz),
		sketch.NewVerticalDistance(o, t1, frameBot), sketch.NewVerticalDistance(o, t6, frameTop),
		sketch.NewHorizontalDistance(o, t1, tongueEnd-1))
	return s
}

// BuildLoop builds the loop in the set pose: the frame with 0.5 mm chamfers round its top and bottom faces, the
// tongue and barrel, the bore on the printed loop pin, and the owner's pocket under the tongue.
func BuildLoop(ctx context.Context, doc *decad.Document) *decad.Body {
	frame := extrudeSketch(ctx, doc, frameSketch(), 1, frameTop-frameBot, "loop frame")
	frame, _, err := edgefinish.Chamfer(ctx, frame, r3.Vec{Z: 1}, []float64{frameBot, frameTop},
		edgefinish.Long(edgefinish.All), frameChamfer)
	if err != nil {
		panic(fmt.Errorf("finish loop frame edges: %w", err))
	}
	tongue := extrudeSketch(ctx, doc, tongueSketch(), 0, 2*tongueHalf, "loop tongue")
	loop := mustPair(decad.Union(frame, tongue).Do(ctx))
	bore := rod(ctx, doc, r3.Vec{X: LoopHinge.X, Y: -30, Z: LoopHinge.Z}, r3.Vec{Y: 1}, 60, loopBoreR, "loop bore")
	loop = mustPair(decad.Cut(loop, bore).Do(ctx))
	pocket := box(ctx, doc, r3.Vec{X: pocketX0, Y: -pocketHalf, Z: frameBot - 1},
		r3.Vec{X: LoopHinge.X, Y: pocketHalf, Z: pocketTop}, "loop pocket")
	pocket = mustPair(decad.Fillet(pocket, decad.Edges(decad.ParallelTo(r3.Vec{Z: 1})).Exactly(4),
		units.Millimeters(1)).Do(ctx))
	loop = mustPair(decad.Cut(loop, pocket).Do(ctx))
	return verified(ctx, loop, "loop")
}
