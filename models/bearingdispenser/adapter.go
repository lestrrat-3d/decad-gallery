package bearingdispenser

import (
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/features/hsw"
	"github.com/lestrrat-3d/r3"
)

// Half widths of the wall plate about Mid.
const (
	tongueHead = 15.65
	tongueNeck = 12.9
	railInner  = 18.8
	plateHalf  = 22.6
)

// adapter builds the wall plate: a tongue the dispenser slides down onto, a rail down each side, and honeycomb wall
// knobs on its back. It prints with tongue and rails on the bed; the plate bridges the 5.9 between them.
func (b *builder) adapter(d Dimensions) (*decad.Body, []hsw.Point, error) {
	const bottom, top = -floorThickness, backSlotTop - 0.2
	const c, edgeC = 0.5, 0.3
	y0, y1, plate := d.Chamber+bearingPlay, d.Chamber+3.35, d.Back+bearingPlay
	back := plate + 3
	// The outline runs along the bed face, then up the right side, across the wall face and down the left.
	var corners []corner
	right := []corner{
		{tongueHead - c, y0, 0}, {tongueHead, y0 + c, 0}, {tongueHead, y1 - c, 0}, {tongueHead - c, y1, 0},
		{tongueNeck, y1, 0.5}, {tongueNeck, plate - c, 0}, {tongueNeck + c, plate, 0}, {railInner - c, plate, 0},
		{railInner, plate - c, 0}, {railInner, y0 + c, 0}, {railInner + c, y0, 0}, {plateHalf - c, y0, 0},
		{plateHalf, y0 + c, 0}, {plateHalf, back - edgeC, 0}, {plateHalf - edgeC, back, 0},
	}
	for i := len(right) - 1; i >= 0; i-- {
		q := right[i]
		corners = append(corners, corner{Mid - q.x, q.y, q.r})
	}
	// Mirrored, the left half runs from the wall face round to the bed face; the right half follows.
	for _, q := range right {
		corners = append(corners, corner{Mid + q.x, q.y, q.r})
	}
	outline, err := b.flat(rounded(corners...))
	if err != nil {
		return nil, nil, fmt.Errorf("adapter outline: %w", err)
	}
	body, err := b.extrude(outline, 0, top, -bottom)
	if err != nil {
		return nil, nil, fmt.Errorf("extrude adapter: %w", err)
	}
	frame, err := r3.NewFrame(r3.Vec{X: Mid, Y: back, Z: (bottom + top) / 2}, r3.Vec{X: -1}, r3.Vec{Z: 1})
	if err != nil {
		return nil, nil, err
	}
	// Margin above 0.35 leaves room for one column only; Count makes that an error.
	knobs, err := hsw.Apply(b.ctx, b.doc, hsw.Params{Outline: hsw.Rect(2*plateHalf, top-bottom), Margin: 0.3,
		Count: 4, Drop: []int{3, 4}}, frame, body)
	if err != nil {
		return nil, nil, fmt.Errorf("adapter knobs: %w", err)
	}
	b.sketches = append(b.sketches, knobs.Sketches...)
	return knobs.Host, knobs.Centres, nil
}
