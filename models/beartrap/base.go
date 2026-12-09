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

// The base is one printed part: the plate, four posts that carry the printed jaw pins, and two lugs that carry the
// printed loop pin. Following the owner's base, the lugs hug the loop's barrel, the plate is open under the barrel
// between them, a recess about the hinge lets the spring swing with the loop, and two grooves carry its leg.
const (
	plateX, plateY = 248.0, 64.0  // long enough that the lugs' roots end on the plate
	postW, postT   = 5.0, 16.0    // post size along X and Y, the owner's
	lugX0, lugX1   = 105.0, 120.0 // the lugs' X span, the barrel's diameter, so each lug's top is an R7.5 round
	lugY0, lugY1   = 10.0, 20.0   // |Y| of each lug's inner and outer faces
	rootR          = 2.0          // round where every post and lug meets the plate

	// recessR is the radius about the hinge of the recess between the lugs, the owner's 18.042 mm.
	recessR = 18.042
	// grooveX0, grooveX1 is the leg grooves' X span; each is 1 mm wide, centred at |Y| = grooveY.
	grooveX0, grooveX1 = 91.285, 98.6
	grooveDepth        = 2.0
	// cutRound rounds the inside corners the recess, the opening and the grooves leave in each layer.
	cutRound = 0.5
	// recessRound rounds the recess's rims. The owner's are R0.5, but the rims slope, so a horizontal section, the way
	// the base prints, crosses an R0.5 round as a curve sharper than 0.5 mm. R1 keeps every section's round at 0.5 mm
	// or more.
	recessRound = 1.0
)

// grooveFloor is the height of the leg grooves' floors.
const grooveFloor = plateT - grooveDepth

// postXs are the -X faces of the four posts.
var postXs = [4]float64{-77.75, -55.25, 50.25, 72.75}

// upright blocks stand from Z = 4, inside the plate, so each joins it with overlap.
const blockFoot = 4.0

// BuildBase builds the base with its jaw pin bores, loop pin bores, the open recess between the lugs and the spring's
// leg grooves.
func BuildBase(ctx context.Context, doc *decad.Document) *decad.Body {
	// The build order follows what Decad builds: the lugs on the plain plate, then the posts, then the plate's chamfer,
	// then the cuts. Built later, the lugs' R1 rounds come out as mesh faces that no root fillet can follow.
	base := box(ctx, doc, r3.Vec{X: -plateX / 2, Y: -plateY / 2}, r3.Vec{X: plateX / 2, Y: plateY / 2, Z: plateT}, "plate")
	// Each lug is joined first. Its two outer vertical edges then take the R1 round as tangent chains that run on over
	// the R7.5 top, and its outer root the R2 round. The inner side stays sharp: the recess cuts it flush.
	for _, y := range []float64{lugY1, -lugY0} {
		lug := extrudeSketch(ctx, doc, lugSketch(y, blockFoot), 0, lugY1-lugY0, "lug")
		base = mustPair(decad.Union(base, lug).Do(ctx))
		outerY := math.Copysign(lugY1, y)
		edges := decad.Edges(decad.ParallelTo(r3.Vec{Z: 1}), decad.EndpointAt(r3.Vec{X: lugX0, Y: outerY, Z: plateT})).
			Or(decad.ParallelTo(r3.Vec{Z: 1}), decad.EndpointAt(r3.Vec{X: lugX1, Y: outerY, Z: plateT}))
		base = mustPair(decad.Fillet(base, edges.Exactly(2), units.Millimeters(1)).TangentChain().Do(ctx))
		root := decad.Edges(decad.Concave(), decad.ParallelTo(r3.Vec{X: 1}), decad.EndpointAt(r3.Vec{X: lugX0 + 1, Y: outerY, Z: plateT}))
		base = mustPair(decad.Fillet(base, root.Exactly(1), units.Millimeters(rootR)).TangentChain().Do(ctx))
	}
	// Each post is the owner's: 16 mm wide, straight sides up to the jaw pivot and an R8 round top about it. It joins
	// the base the way the lugs do: its two R1 edge chains run up each side and over the top, then its root takes R2.
	for _, x := range postXs {
		post := extrudeSketch(ctx, doc, postSketch(x), 0, postW, "post")
		base = mustPair(decad.Union(base, post).Do(ctx))
		edges := decad.Edges(decad.ParallelTo(r3.Vec{Z: 1}), decad.EndpointAt(r3.Vec{X: x, Y: postT / 2, Z: plateT})).
			Or(decad.ParallelTo(r3.Vec{Z: 1}), decad.EndpointAt(r3.Vec{X: x + postW, Y: postT / 2, Z: plateT}))
		base = mustPair(decad.Fillet(base, edges.Exactly(2), units.Millimeters(1)).TangentChain().Do(ctx))
		root := decad.Edges(decad.Concave(), decad.ParallelTo(r3.Vec{X: 1}), decad.EndpointAt(r3.Vec{X: x + 1, Y: -postT / 2, Z: plateT}))
		base = mustPair(decad.Fillet(base, root.Exactly(1), units.Millimeters(rootR)).TangentChain().Do(ctx))
	}
	base, _, err := edgefinish.Chamfer(ctx, base, r3.Vec{Z: 1}, []float64{0, plateT}, edgefinish.Outer, .5)
	if err != nil {
		panic(fmt.Errorf("finish base edges: %w", err))
	}
	bore := rod(ctx, doc, r3.Vec{X: -plateX/2 - 1, Z: PivotZ}, r3.Vec{X: 1}, plateX+2, jawBoreR, "jaw pin bore")
	base = mustPair(decad.Cut(base, bore).Do(ctx))
	for _, tool := range jawKeywayTools(ctx, doc) {
		base = mustPair(decad.Cut(base, tool).Do(ctx))
	}
	bore = rod(ctx, doc, r3.Vec{X: LoopHinge.X, Y: -lugY1 - 1, Z: LoopHinge.Z}, r3.Vec{Y: 1}, 2*lugY1+2,
		loopPinBoreR, "loop pin bore")
	base = mustPair(decad.Cut(base, bore).Do(ctx))
	base = mustPair(decad.Cut(base, loopKeywayTool(ctx, doc)).Do(ctx))
	for _, sg := range []float64{-1, 1} {
		base = mustPair(decad.Cut(base, grooveTool(ctx, doc, sg*grooveY)).Do(ctx))
	}
	base = mustPair(decad.Cut(base, recessTool(ctx, doc)).Do(ctx))
	return verified(ctx, base, "base")
}

// recessTool is what the base loses between the lugs: everything within recessR of the hinge, where the spring and
// the loop's barrel swing, and the whole plate under the barrel from the lugs' -X faces on. Its edges are rounded so
// the inside corners it leaves are too.
func recessTool(ctx context.Context, doc *decad.Document) *decad.Body {
	tool := extrudeSketch(ctx, doc, recessSketch(), 0, 2*lugY0, "spring recess")
	ends := decad.Edges(decad.ParallelTo(r3.Vec{X: 1})).Or(decad.ParallelTo(r3.Vec{Z: 1})).Or(decad.Circular())
	return mustPair(decad.Fillet(tool, ends.Exactly(8), units.Millimeters(recessRound)).Do(ctx))
}

// recessSketch draws the recess tool's outline in (X, Z) on the plane Y = lugY0, its normal along -Y: the R18.042 circle
// about the hinge merged with the opening under the barrel, from the lugs' -X faces past the plate's end and below
// its underside.
func recessSketch() *sketch.Sketch {
	s := newSketch(r3.Vec{Y: lugY0}, r3.Vec{X: 1}, r3.Vec{Z: 1})
	o := s.Origin()
	hx, hz := LoopHinge.X, LoopHinge.Z
	end, low := plateX/2+1, -1.0
	onCircle := func(x float64) float64 { return hz - math.Sqrt(recessR*recessR-(x-hx)*(x-hx)) }
	a, b := s.CreatePoint(lugX0, onCircle(lugX0)), s.CreatePoint(lugX0, low)
	c, d := s.CreatePoint(end, low), s.CreatePoint(end, onCircle(end))
	center := s.CreatePoint(hx, hz)
	ab, bc, cd := s.CreateLine(a, b), s.CreateLine(b, c), s.CreateLine(c, d)
	arc := s.CreateArc(center, d, a)
	s.AddConstraint(sketch.NewVertical(ab), sketch.NewHorizontal(bc), sketch.NewVertical(cd), sketch.NewRadius(arc, recessR),
		sketch.NewHorizontalDistance(o, center, hx), sketch.NewVerticalDistance(o, center, hz),
		sketch.NewHorizontalDistance(o, b, lugX0), sketch.NewVerticalDistance(o, b, low), sketch.NewHorizontalDistance(o, c, end))
	return s
}

// grooveTool is one leg groove centred at Y = y: a 1 mm slot with round ends from grooveX0 to grooveX1, from the
// groove floor up through the plate's top.
func grooveTool(ctx context.Context, doc *decad.Document, y float64) *decad.Body {
	return extrudeSketch(ctx, doc, grooveSketch(y), 0, plateT+1-grooveFloor, "leg groove")
}

// grooveSketch draws one leg groove's slot on the groove floor, centred at Y = y.
func grooveSketch(y float64) *sketch.Sketch {
	s := newSketch(r3.Vec{Z: grooveFloor}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	o := s.Origin()
	r := cutRound
	x0, x1 := grooveX0+r, grooveX1+1 // the +X end runs on into the recess, open as the owner's
	c0, c1 := s.CreatePoint(x0, y), s.CreatePoint(x1, y)
	a, b := s.CreatePoint(x0, y-r), s.CreatePoint(x1, y-r)
	c, d := s.CreatePoint(x1, y+r), s.CreatePoint(x0, y+r)
	low, high := s.CreateLine(a, b), s.CreateLine(c, d)
	end1, end0 := s.CreateArc(c1, b, c), s.CreateArc(c0, d, a)
	s.AddConstraint(sketch.NewTangent(low, end1),
		sketch.NewTangent(high, end1), sketch.NewTangent(high, end0), sketch.NewTangent(low, end0),
		sketch.NewRadius(end0, r), sketch.NewRadius(end1, r),
		sketch.NewHorizontalDistance(o, c0, x0), sketch.NewVerticalDistance(o, c0, y),
		sketch.NewHorizontalDistance(o, c1, x1), sketch.NewVerticalDistance(o, c1, y))
	return s
}

// postSketch draws a post in (Y, Z) on the plane X = x, its normal along +X: straight sides from blockFoot up to the
// jaw pivot and an R8 round about the pivot over the top, reaching Z = 40.
func postSketch(x float64) *sketch.Sketch {
	s := newSketch(r3.Vec{X: x}, r3.Vec{Y: 1}, r3.Vec{Z: 1})
	o := s.Origin()
	h := postT / 2
	p1, p2 := s.CreatePoint(-h, blockFoot), s.CreatePoint(h, blockFoot)
	p3, p4 := s.CreatePoint(h, PivotZ), s.CreatePoint(-h, PivotZ)
	center := s.CreatePoint(0, PivotZ)
	bottom, right := s.CreateLine(p1, p2), s.CreateLine(p2, p3)
	top := s.CreateArc(center, p3, p4)
	left := s.CreateLine(p4, p1)
	s.AddConstraint(sketch.NewHorizontal(bottom), sketch.NewVertical(right), sketch.NewVertical(left),
		sketch.NewTangent(right, top), sketch.NewTangent(left, top), sketch.NewRadius(top, h),
		sketch.NewHorizontalDistance(o, center, 0), sketch.NewVerticalDistance(o, center, PivotZ),
		sketch.NewVerticalDistance(o, p1, blockFoot))
	return s
}

// lugSketch draws a lug in (X, Z) on the plane Y = y, its normal along -Y: straight sides from foot rising to the
// hinge height and an R7.5 round about the hinge over the top.
func lugSketch(y, foot float64) *sketch.Sketch {
	s := newSketch(r3.Vec{Y: y}, r3.Vec{X: 1}, r3.Vec{Z: 1})
	o := s.Origin()
	hx, hz := LoopHinge.X, LoopHinge.Z
	p1, p2 := s.CreatePoint(lugX0, foot), s.CreatePoint(lugX1, foot)
	p3, p4 := s.CreatePoint(lugX1, hz), s.CreatePoint(lugX0, hz)
	center := s.CreatePoint(hx, hz)
	bottom, right := s.CreateLine(p1, p2), s.CreateLine(p2, p3)
	top := s.CreateArc(center, p3, p4)
	left := s.CreateLine(p4, p1)
	s.AddConstraint(sketch.NewHorizontal(bottom), sketch.NewVertical(right), sketch.NewVertical(left),
		sketch.NewTangent(right, top), sketch.NewTangent(left, top), sketch.NewRadius(top, (lugX1-lugX0)/2),
		sketch.NewHorizontalDistance(o, center, hx), sketch.NewVerticalDistance(o, center, hz),
		sketch.NewVerticalDistance(o, p1, foot))
	return s
}
