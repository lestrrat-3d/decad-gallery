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
// The caller trims its outboard end to the shape of the eaves crossing.
func HipShoulderTool(ctx context.Context, doc *decad.Document, underside r3.Frame, outboard, depth float64) (
	*decad.Body, *sketch.Sketch, error,
) {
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
func CutHipBearing(ctx context.Context, doc *decad.Document, body *decad.Body, seat r3.Frame, gap float64) (
	*decad.Body, *sketch.Sketch, error,
) {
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
