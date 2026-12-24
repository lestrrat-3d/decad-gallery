package beartrap

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// The arm is the owner's: a bar in the slot under the base, out past the base's +Y edge to an upright that carries
// the dog, and a clip on the upright's +X side (X 3..5) whose bore holds the dog's axle with 0.5 mm clearance. The
// owner's base is two halves bolted through the arm with M2 bolts; this base is one piece, so the arm's bolt holes are
// left out. A rib on the arm's X = 0 face hooks into a groove in the slot's wall and holds the arm up: the dog pulls
// its axle up and so levers the bar's inner end down. The arm prints on its X = 5 face.
const (
	clipX0    = 3.0   // the clip's X span is clipX0..armX1
	clipR     = 5.0   // the clip's outer round about the dog's pivot
	clipBoreR = 3.0   // the clip's bore: Loose on the dog's axle
	armEdge   = 0.5   // the chamfer round the arm's two large faces
	armTopY   = 100.0 // the -Y edge of the upright's top, where the fired dog comes to rest
	armTop    = 48.22 // the upright's top
)

// armOutline is the owner's arm in (Y, Z) as an open run, which armSketch closes round the clip: the bar from Y -31.3, a
// 45° step up into the upright at Y 100..108, and the upright's top at Z 48.22.
var armOutline = [][2]float64{
	{armTopY, 11.54}, {96.46, armBar}, {-31.3, armBar}, {-31.3, 0}, {99.78, 0}, {108, 8.22}, {108, armTop},
}

// BuildArm builds the owner's arm with its clip, its two large faces chamfered, and the rib that hooks it under the
// base, in place. The arm and the clip are one outline at full width, and a cut then leaves the clip only its own X span:
// joined as two bodies flush at X = 5, their end faces do not stay in one plane and the chamfer there is refused.
func BuildArm(ctx context.Context, doc *decad.Document) *decad.Body {
	arm := extrudeSketch(ctx, doc, armSketch(), 1, armX1-armX0, "arm")
	relief := box(ctx, doc, r3.Vec{X: armX0 - 1, Y: DogPivot[0] - clipR - 1, Z: 25}, r3.Vec{X: clipX0, Y: armTopY, Z: armTop + 1},
		"arm relief")
	arm = mustPair(decad.Cut(arm, relief).Do(ctx))
	// The clip's outer edge at X = 5 stays sharp: its wall round the bore is 2.0 mm, and the chamfer would leave 1.5 mm
	// there. Decad takes a part of a face's outline before a whole one, so the X = 5 face goes first.
	arm, _, err := edgefinish.ChamferExcept(ctx, arm, r3.Vec{X: 1}, []float64{armX1}, edgefinish.Outer, onClip, armEdge)
	if err != nil {
		panic(fmt.Errorf("finish the arm's X = 5 edges: %w", err))
	}
	if arm, _, err = edgefinish.Chamfer(ctx, arm, r3.Vec{X: 1}, []float64{armX0}, edgefinish.Outer, armEdge); err != nil {
		panic(fmt.Errorf("finish the arm's X = 0 edges: %w", err))
	}
	return verified(ctx, mustPair(decad.Union(arm, buildRib(ctx, doc)).Do(ctx)), "arm")
}

// onClip reports whether e lies on the clip's own outline: its underside, its round, or the top edge it shares with the
// upright. Each has an end at -Y of the upright.
func onClip(e *decad.Edge) bool {
	a, b := e.Start().Position().Value, e.End().Position().Value
	return min(a.Y, b.Y) < armTopY-1e-6 && min(a.Z, b.Z) > 25
}

// buildRib builds the arm's rib on its X = 0 face: a flat underside at ribLow, an outer face ribDepth off the arm up
// to ribHigh, and a 45° top back to the face, over Y = ribY0..ribY1 with 45° ends in plan.
func buildRib(ctx context.Context, doc *decad.Document) *decad.Body {
	e := .1
	top := ribHigh + ribDepth
	section := xzPrism(ctx, doc, [][2]float64{
		{armX0 + e, ribLow}, {armX0 - ribDepth, ribLow}, {armX0 - ribDepth, ribHigh}, {armX0, top}, {armX0 + e, top},
	}, ribY0-e, ribY1+e, "rib section")
	plan := xyPrism(ctx, doc, [][2]float64{
		{armX0 + e, ribY0 - e}, {armX0 - ribDepth, ribY0 + ribDepth}, {armX0 - ribDepth, ribY1 - ribDepth}, {armX0 + e, ribY1 + e},
	}, ribLow-e, top+e, "rib plan")
	return mustPair(decad.Intersect(section, plan).Do(ctx))
}

// armSketch draws the arm and its clip as one outline in (Y, Z) on the plane X = armX0, with the clip's bore: armOutline
// up to the upright's top, whose top edge runs on to the R5 round about the dog's pivot, and the clip's 45° underside,
// tangent to the round, back to the upright.
func armSketch() *sketch.Sketch {
	s := newSketch(r3.Vec{X: armX0}, r3.Vec{Y: 1}, r3.Vec{Z: 1})
	o := s.Origin()
	cy, cz := DogPivot[0], DogPivot[1]
	k := clipR / math.Sqrt2
	underZ := cz - k - (armTopY - cy + k) // where the clip's underside meets the upright
	center, top, low := s.CreatePoint(cy, cz), s.CreatePoint(cy, cz+clipR), s.CreatePoint(cy-k, cz-k)
	first := s.CreatePoint(armTopY, underZ)
	at := func(p *sketch.Point, y, z float64) {
		s.AddConstraint(sketch.NewHorizontalDistance(o, p, y), sketch.NewVerticalDistance(o, p, z))
	}
	at(center, cy, cz)
	prev := first
	for _, v := range armOutline {
		p := s.CreatePoint(v[0], v[1])
		s.CreateLine(prev, p)
		at(p, v[0], v[1])
		prev = p
	}
	topLine := s.CreateLine(prev, top)
	round := s.CreateArc(center, top, low)
	under := s.CreateLine(low, first)
	bore := s.CreateCircle(center, clipBoreR)
	s.AddConstraint(sketch.NewRadius(round, clipR), sketch.NewTangent(topLine, round), sketch.NewTangent(under, round))
	at(first, armTopY, underZ)
	s.AddConstraint(sketch.NewRadius(bore, clipBoreR))
	return s
}
