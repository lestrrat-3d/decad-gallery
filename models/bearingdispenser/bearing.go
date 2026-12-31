package bearingdispenser

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/fastenertool"
	"github.com/lestrrat-3d/r3"
)

// BearingBody builds one bought bearing as a plain ring, its axis along Z and its lower face at Z 0. It is for
// display and fit checks; it is not a part to print.
func BearingBody(ctx context.Context, doc *decad.Document, b Bearing) (*decad.Body, error) {
	frame, err := r3.NewFrame(r3.Vec{}, r3.Vec{Z: 1}, r3.Vec{X: 1})
	if err != nil {
		return nil, err
	}
	body, _, err := fastenertool.RoundedRevolve(ctx, doc, frame,
		[][2]float64{{0, b.Bore / 2}, {0, b.OD / 2}, {b.Width, b.OD / 2}, {b.Width, b.Bore / 2}})
	if err != nil {
		return nil, fmt.Errorf("bearingdispenser: bearing: %w", err)
	}
	return body, nil
}
