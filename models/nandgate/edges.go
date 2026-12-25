package nandgate

import (
	"context"
	"errors"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
	"github.com/lestrrat-3d/r3"
)

// edgeCut is the chamfer on the edges of large faces.
const edgeCut = 0.5

// chamfered cuts the outer edges of the body's large faces at the given heights.
func chamfered(ctx context.Context, body *decad.Body, heights ...float64) (*decad.Body, error) {
	out, _, err := edgefinish.Chamfer(ctx, body, r3.Vec{Z: 1}, heights, edgefinish.Outer, edgeCut)
	if errors.Is(err, edgefinish.ErrNoEdge) {
		return body, nil // its faces are small
	}
	if err != nil {
		return nil, fmt.Errorf("edges: %w", err)
	}
	return out, nil
}
