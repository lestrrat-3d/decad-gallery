package nandgate

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
	"github.com/lestrrat-3d/r3"
)

// edgeCut is the chamfer on the edges of large faces.
const edgeCut = 0.5

// chamfered cuts the outer edges of the body's large faces at the given heights.
func chamfered(ctx context.Context, body *decad.Body, heights ...float64) (*decad.Body, error) {
	out, _, err := edgefinish.Chamfer(ctx, body, r3.Vec{Z: 1}, heights, edgefinish.Outer, edgeCut)
	if err != nil {
		return nil, fmt.Errorf("edges: %w", err)
	}
	return out, nil
}

// chamferedSides cuts the plate's two long sides at both faces. Its ends stay sharp, where it meets the next plate.
func chamferedSides(ctx context.Context, plate *decad.Body) (*decad.Body, error) {
	short := func(e *decad.Edge) bool {
		a, b := e.Start().Position().Value, e.End().Position().Value
		return math.Abs(a.Y-b.Y) > 1e-6 || math.Abs(a.X-b.X) < 100
	}
	out, _, err := edgefinish.ChamferExcept(ctx, plate, r3.Vec{Z: 1}, []float64{-plateT, 0}, edgefinish.Outer, short, edgeCut)
	if err != nil {
		return nil, fmt.Errorf("plate edges: %w", err)
	}
	return out, nil
}
