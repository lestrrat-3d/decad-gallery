package nandgate

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
)

const (
	shuttleH     = 5.0
	shuttleWiden = 0.5 // added at -Y, under the roots of the band posts
	shuttleSlot  = 2.0 // the slot's floor
)

// Shuttle builds the slider under the lever's long arm, drawn about the carriage's stop lug: the slot the lever's pin
// drives, two band posts, and a +X face that pushes the lug.
func Shuttle(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	body, err := prism(ctx, doc, 0, shuttleH,
		[]vertex{{-25, -8 - shuttleWiden, 1}, {-4, -8 - shuttleWiden, 1}, {-4, 8, 1}, {-25, 8, 1}})
	if err != nil {
		return nil, fmt.Errorf("block: %w", err)
	}
	// The lever's pin moves toward +Y as the lever turns, so the slot runs on past the pin's rest.
	slot, err := prism(ctx, doc, shuttleSlot, shuttleH+1, rounded(slotX-pinR-gap, -2.6, slotX+pinR+gap, 4.6))
	if err != nil {
		return nil, fmt.Errorf("slot tool: %w", err)
	}
	if body, err = cut(ctx, body, slot); err != nil {
		return nil, fmt.Errorf("slot: %w", err)
	}
	for _, p := range []post{{"P1", -20, -5.95, shuttleH, gap}, {"P3", -8, 5.5, shuttleH, gap}} {
		stud, err := p.body(ctx, doc)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p.name, err)
		}
		if body, err = union(ctx, body, stud); err != nil {
			return nil, fmt.Errorf("%s union: %w", p.name, err)
		}
	}
	return body, nil
}
