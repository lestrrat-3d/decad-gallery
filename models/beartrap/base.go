package beartrap

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
	"github.com/lestrrat-3d/r3"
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
	plate := box(ctx, doc, r3.Vec{X: -plateX / 2, Y: -plateY / 2}, r3.Vec{X: plateX / 2, Y: plateY / 2, Z: plateT}, "plate")
	plate, _, err := edgefinish.Chamfer(ctx, plate, r3.Vec{Z: 1}, []float64{0, plateT}, edgefinish.Outer, .5)
	if err != nil {
		panic(fmt.Errorf("finish base edges: %w", err))
	}
	parts := []*decad.Body{plate}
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
	base = mustPair(decad.Fillet(base, decad.Edges(decad.Concave()).Exactly(48), units.Millimeters(rootR)).TangentChain().Do(ctx))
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
