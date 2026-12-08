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

// The base is one printed part: the plate, four posts that carry the steel jaw pins, and two lugs that carry the
// steel loop pin.
const (
	plateX, plateY = 248.0, 64.0 // long enough that the lugs' roots end on the plate
	postW, postT   = 5.0, 20.0   // post size along X and Y
	postTop        = 40.0
	lugX0, lugX1   = 106.0, 119.0
	lugY0, lugY1   = 22.5, 27.5 // |Y| of each lug's inner and outer faces
	lugTop         = 27.5
	rootR          = 2.0 // round where every post and lug meets the plate
)

// postXs are the -X faces of the four posts.
var postXs = [4]float64{-77.75, -55.25, 50.25, 72.75}

// upright blocks stand from Z = 4, inside the plate, so each joins it with overlap.
const blockFoot = 4.0

// BuildBase builds the base with its jaw pin bores, loop pin bores and the two spring seats.
func BuildBase(ctx context.Context, doc *decad.Document) *decad.Body {
	// The trigger's pieces join the bare plate first: a root round on a body that already carries the posts' root
	// rounds turns the join faceted, and decad rounds no faceted body.
	parts := []*decad.Body{addTriggerParts(ctx, doc, extrudeSketch(ctx, doc, plateSketch(), 0, plateT, "plate"))}
	upright := func(lo, hi r3.Vec, name string) *decad.Body {
		b := box(ctx, doc, lo, hi, name)
		b = mustPair(decad.Fillet(b, decad.Edges(decad.ParallelTo(r3.Vec{Z: 1})).Exactly(4), units.Millimeters(1)).Do(ctx))
		parts = append(parts, b)
		return b
	}
	for _, x := range postXs {
		post := upright(r3.Vec{X: x, Y: -postT / 2, Z: blockFoot}, r3.Vec{X: x + postW, Y: postT / 2, Z: postTop}, "post")
		// The post's 20 x 36 mm faces are large, so its top rim, one tangent run, takes the 0.5 mm edge chamfer.
		rim := decad.Edges(decad.ParallelTo(r3.Vec{Y: 1}), decad.EndpointAt(r3.Vec{X: x, Y: 1 - postT/2, Z: postTop}))
		parts[len(parts)-1] = mustPair(decad.Chamfer(post, rim.Exactly(1), units.Millimeters(.5)).TangentChain().Do(ctx))
	}
	upright(r3.Vec{X: lugX0, Y: lugY0, Z: blockFoot}, r3.Vec{X: lugX1, Y: lugY1, Z: lugTop}, "lug")
	upright(r3.Vec{X: lugX0, Y: -lugY1, Z: blockFoot}, r3.Vec{X: lugX1, Y: -lugY0, Z: lugTop}, "lug")
	base := mustPair(decad.Union(parts...).Do(ctx))
	// Each post's and lug's root is one tangent loop of four lines and four arcs; the corner point where one line
	// meets an arc names two of its edges.
	roots := decad.Edges(decad.Concave(), decad.EndpointAt(r3.Vec{X: postXs[0], Y: 1 - postT/2, Z: plateT}))
	for _, x := range postXs[1:] {
		roots = roots.Or(decad.Concave(), decad.EndpointAt(r3.Vec{X: x, Y: 1 - postT/2, Z: plateT}))
	}
	for _, y := range []float64{lugY0 + 1, -lugY1 + 1} {
		roots = roots.Or(decad.Concave(), decad.EndpointAt(r3.Vec{X: lugX0, Y: y, Z: plateT}))
	}
	base = mustPair(decad.Fillet(base, roots.Exactly(12), units.Millimeters(rootR)).TangentChain().Do(ctx))
	// The plate's outline takes the edge chamfer last, so no chamfer face meets a root round.
	base, _, err := edgefinish.Chamfer(ctx, base, r3.Vec{Z: 1}, []float64{0, plateT}, edgefinish.Outer, .5)
	if err != nil {
		panic(fmt.Errorf("finish base edges: %w", err))
	}
	base = cutTriggerSeats(ctx, doc, base)
	bore := rod(ctx, doc, r3.Vec{X: -plateX/2 - 1, Z: PivotZ}, r3.Vec{X: 1}, plateX+2, jawPinR+pressFit, "jaw pin bore")
	base = mustPair(decad.Cut(base, bore).Do(ctx))
	bore = rod(ctx, doc, r3.Vec{X: LoopHinge.X, Y: -lugY1 - 1, Z: LoopHinge.Z}, r3.Vec{Y: 1}, 2*lugY1+2,
		loopPinR+pressFit, "loop pin bore")
	base = mustPair(decad.Cut(base, bore).Do(ctx))
	for side := range 2 {
		base = mustPair(decad.Cut(base, springSeat(ctx, doc, side)).Do(ctx))
	}
	return verified(ctx, base, "base")
}

// springSeat is the bore side's outer spring leg sits in: along the leg's axis, from 0.3 mm past its tip to above
// the plate. The coil winds a little as the loop turns, so the seat follows the leg halfway through the stroke.
func springSeat(ctx context.Context, doc *decad.Document, side int) *decad.Body {
	tip, dir := outerLegAxis(side, ClosedAngle()/2)
	start := tip.Add(dir.Scale(.3))
	length := (plateT + 2 - start.Z) / -dir.Z
	return legRod(ctx, doc, start, dir.Scale(-1), length, wireD/2+seatFit, "spring seat")
}

// outerLegAxis returns side's outer leg tip and its outward direction with the loop at th.
func outerLegAxis(side int, th float64) (r3.Vec, r3.Vec) {
	b := outerLegAngle() * math.Pi / 180
	frac := springTurn(th)
	lead := coilPitch() / (2 * math.Pi * coilR)
	sg := 1.0
	if side == 0 {
		sg = -1
	}
	y := sg * (coilY0 + wireD/2 + (coilTurns+frac)*coilPitch())
	start := r3.Vec{X: LoopHinge.X + coilR*math.Cos(b), Y: y, Z: LoopHinge.Z + coilR*math.Sin(b)}
	dir, _ := r3.Vec{X: -math.Sin(b), Y: sg * lead, Z: math.Cos(b)}.Normalize()
	return start.Add(dir.Scale(outerLegLength())), dir
}

// plateSketch draws the plate's outline on Z = 0: the 248 x 64 rectangle with the tab under the pan cheeks running
// past its +Y edge to Y = tabY1, joined to it by R2 rounds.
func plateSketch() *sketch.Sketch {
	s := newSketch(r3.Vec{}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	o, p := s.Origin(), s.CreatePoint
	hx, hy := plateX/2, plateY/2
	a, b, c := p(-hx, -hy), p(hx, -hy), p(hx, hy)
	d1, d2, c1 := p(tabX1+rootR, hy), p(tabX1, hy+rootR), p(tabX1+rootR, hy+rootR)
	e, f := p(tabX1, tabY1), p(tabX0, tabY1)
	g1, g2, c2 := p(tabX0, hy+rootR), p(tabX0-rootR, hy), p(tabX0-rootR, hy+rootR)
	h := p(-hx, hy)
	ab, bc, cd := s.CreateLine(a, b), s.CreateLine(b, c), s.CreateLine(c, d1)
	r1 := s.CreateArc(c1, d2, d1)
	de, ef, fg := s.CreateLine(d2, e), s.CreateLine(e, f), s.CreateLine(f, g1)
	r2 := s.CreateArc(c2, g2, g1)
	gh, ha := s.CreateLine(g2, h), s.CreateLine(h, a)
	s.AddConstraint(
		sketch.NewHorizontal(ab), sketch.NewVertical(bc), sketch.NewHorizontal(cd), sketch.NewVertical(de),
		sketch.NewHorizontal(ef), sketch.NewVertical(fg), sketch.NewHorizontal(gh), sketch.NewVertical(ha),
		sketch.NewTangent(cd, r1), sketch.NewTangent(de, r1), sketch.NewTangent(fg, r2), sketch.NewTangent(gh, r2),
		sketch.NewRadius(r1, rootR), sketch.NewRadius(r2, rootR),
		sketch.NewHorizontalDistance(o, a, -hx), sketch.NewVerticalDistance(o, a, -hy),
		sketch.NewHorizontalDistance(o, b, hx), sketch.NewVerticalDistance(o, c, hy), sketch.NewVerticalDistance(o, h, hy),
		sketch.NewHorizontalDistance(o, e, tabX1), sketch.NewVerticalDistance(o, e, tabY1),
		sketch.NewHorizontalDistance(o, f, tabX0))
	return s
}
