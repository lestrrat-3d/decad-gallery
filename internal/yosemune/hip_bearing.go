package yosemune

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// HipShoulderTool builds the cut from the pitched seat through the horizontal ramp.
// Measure outboard from the seat break along the hip axis and depth up from
// the underside in the normal section. The caller trims the outboard end to
// the eaves crossing. The context and document must be non-nil.
func HipShoulderTool(ctx context.Context, doc *decad.Document, underside r3.Frame, outboard, depth float64) (
	*decad.Body, *sketch.Sketch, error,
) {
	if ctx == nil || doc == nil {
		return nil, nil, fmt.Errorf("hip shoulder requires a context and document")
	}
	if !(outboard >= 0) || math.IsInf(outboard, 0) {
		return nil, nil, fmt.Errorf("hip shoulder outboard run must be nonnegative and finite")
	}
	if !(depth > 0) || math.IsInf(depth, 0) {
		return nil, nil, fmt.Errorf("hip shoulder depth must be positive and finite")
	}
	frame, err := r3.NewFrame(underside.Origin().Add(underside.U().Scale(HipHalfWidth+1)),
		underside.N(), underside.V())
	if err != nil {
		return nil, nil, fmt.Errorf("place hip shoulder tool: %w", err)
	}
	sk, err := SectionSketch(frame)
	if err != nil {
		return nil, nil, fmt.Errorf("create hip shoulder sketch: %w", err)
	}
	rampEnd := 2 * math.Sqrt2 * (depth + 1)
	bottomLeft := sk.CreatePoint(-outboard-1, -1)
	bottomRight := sk.CreatePoint(rampEnd, -1)
	topRight := sk.CreatePoint(0, depth)
	topLeft := sk.CreatePoint(-outboard-1, depth)
	bottom := sk.CreateLine(bottomLeft, bottomRight)
	sk.CreateLine(bottomRight, topRight)
	top := sk.CreateLine(topRight, topLeft)
	left := sk.CreateLine(topLeft, bottomLeft)
	sk.AddConstraint(
		sketch.NewHorizontalDistance(sk.Origin(), bottomLeft, -outboard-1),
		sketch.NewVerticalDistance(sk.Origin(), bottomLeft, -1),
		sketch.NewHorizontal(bottom),
		sketch.NewHorizontal(top),
		sketch.NewVertical(left),
		sketch.NewHorizontalDistance(sk.Origin(), topRight, 0),
		sketch.NewHorizontalDistance(topRight, bottomRight, rampEnd),
		sketch.NewVerticalDistance(bottomLeft, topLeft, depth+1),
	)
	cutter, err := ExtrudeSection(ctx, doc, sk, 2*(HipHalfWidth+1))
	if err != nil {
		return nil, nil, fmt.Errorf("build hip shoulder tool: %w", err)
	}
	return cutter, sk, nil
}

// CutHipBearing clears the hip strip above the pitched seat in an eaves beam.
// Gap widens the strip on either side. The caller sets the height of the seat
// in the supplied frame. The context, document and body must be non-nil.
func CutHipBearing(ctx context.Context, doc *decad.Document, body *decad.Body, seat r3.Frame, gap float64) (
	*decad.Body, *sketch.Sketch, error,
) {
	if ctx == nil || doc == nil || body == nil {
		return nil, nil, fmt.Errorf("hip bearing requires a context, document and host")
	}
	if !(gap >= TightGap) || math.IsInf(gap, 0) {
		return nil, nil, fmt.Errorf("hip bearing gap must be finite and at least %.2f mm", TightGap)
	}
	box, err := body.Bounds()
	if err != nil {
		return nil, nil, fmt.Errorf("measure hip seat host: %w", err)
	}
	reach := box.Max.Sub(box.Min).Len() + box.Min.Sub(seat.Origin()).Len() + 1
	frame, err := r3.NewFrame(seat.Origin().Sub(seat.N().Scale(reach)), seat.U(), seat.V())
	if err != nil {
		return nil, nil, fmt.Errorf("place hip seat tool: %w", err)
	}
	tool, sk, err := RectangularPrism(ctx, doc, frame, -HipHalfWidth-gap, 0, 2*(HipHalfWidth+gap), reach, 2*reach)
	if err != nil {
		return nil, nil, fmt.Errorf("build hip seat tool: %w", err)
	}
	out, err := decad.Cut(body, tool).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("cut the hip bearing plane: %w", err)
	}
	return out, sk, nil
}
