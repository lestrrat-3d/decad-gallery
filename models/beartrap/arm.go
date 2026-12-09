package beartrap

import (
	"context"
	"fmt"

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

// armOutline is the owner's arm in (Y, Z): the bar from Y -31.3, a 45° step up into the upright at Y 100..108, and the
// upright's top at Z 48.22.
var armOutline = [][2]float64{
	{armTopY, 11.54}, {96.46, armBar}, {-31.3, armBar}, {-31.3, 0}, {99.78, 0}, {108, 8.22}, {108, armTop}, {armTopY, armTop},
}

// clipSketch draws the clip in (Y, Z) on the plane X = clipX0: the R5 round about the dog's pivot, its top tangent
// level with the upright's top, its underside a 45° line tangent to the round, both running into the upright, and the
// bore.
func clipSketch() *sketch.Sketch {
	s := newSketch(r3.Vec{X: clipX0}, r3.Vec{Y: 1}, r3.Vec{Z: 1})
	o := s.Origin()
	cy, cz := DogPivot[0], DogPivot[1]
	k := clipR / 1.4142135623730951
	into := 100.5 // inside the upright
	center := s.CreatePoint(cy, cz)
	top := s.CreatePoint(cy, cz+clipR)
	topIn := s.CreatePoint(into, cz+clipR)
	lowIn := s.CreatePoint(into, cz-k-(into-cy+k))
	low := s.CreatePoint(cy-k, cz-k)
	topLine := s.CreateLine(top, topIn)
	inner := s.CreateLine(topIn, lowIn)
	under := s.CreateLine(lowIn, low)
	round := s.CreateArc(center, top, low)
	bore := s.CreateCircle(center, clipBoreR)
	s.AddConstraint(
		sketch.NewHorizontalDistance(o, center, cy), sketch.NewVerticalDistance(o, center, cz), sketch.NewRadius(round, clipR),
		sketch.NewHorizontal(topLine), sketch.NewTangent(topLine, round), sketch.NewVertical(inner),
		sketch.NewHorizontalDistance(o, topIn, into), sketch.NewVerticalDistance(o, lowIn, cz-k-(into-cy+k)),
		sketch.NewTangent(under, round), sketch.NewRadius(bore, clipBoreR),
	)
	return s
}

// BuildArm builds the owner's arm with its clip, its two large faces chamfered, and the rib that hooks it under the
// base, in place.
func BuildArm(ctx context.Context, doc *decad.Document) *decad.Body {
	arm := yzPrism(ctx, doc, armOutline, armX0, armX1, "arm")
	clip := extrudeSketch(ctx, doc, clipSketch(), 1, armX1-clipX0, "arm clip")
	arm = mustPair(decad.Union(arm, clip).Do(ctx))
	arm, _, err := edgefinish.Chamfer(ctx, arm, r3.Vec{X: 1}, []float64{armX0, armX1}, edgefinish.Outer, armEdge)
	if err != nil {
		panic(fmt.Errorf("finish arm edges: %w", err))
	}
	return verified(ctx, mustPair(decad.Union(arm, buildRib(ctx, doc)).Do(ctx)), "arm")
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
