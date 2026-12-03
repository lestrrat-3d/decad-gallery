package yosemunet

import (
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/yosemune"
)

func (b *builder) hip(p Params, seat seatLayout) (*decad.Body, error) {
	stock, stockSketch, err := yosemune.BuildHipStock(b.ctx, b.doc, yosemune.HipStock{
		Depth: p.HipDepth, BackingDrop: p.HipBackingDrop, Outboard: p.HipOutboard, Inboard: p.HipInboard,
	}, seat.underside)
	if err != nil {
		return nil, err
	}
	b.sketches = append(b.sketches, stockSketch)
	frame, err := yosemune.HipFrame(seat.underside)
	if err != nil {
		return nil, err
	}
	cutter, sk, err := yosemune.HipShoulderTool(b.ctx, b.doc, frame, p.HipOutboard, seat.depth)
	if err != nil {
		return nil, err
	}
	b.sketches = append(b.sketches, sk)
	reach := 2 * (p.HipOutboard + p.HipInboard + p.HipDepth)
	limit, err := b.box(-reach, -beamHalfWidth-p.FitClearance, -reach, 2*reach, reach, 2*reach)
	if err != nil {
		return nil, fmt.Errorf("build hip shoulder stop: %w", err)
	}
	// Past both inboard beam faces the hip has no bearing to clear.
	inner := beamHalfWidth + p.FitClearance
	openCorner, err := b.box(inner, inner, -reach-1, reach, reach, 2*reach+2)
	if err != nil {
		return nil, fmt.Errorf("build hip ramp stop: %w", err)
	}
	limits, err := decad.Cut(limit, openCorner).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("bound the hip ramp at the inner eaves faces: %w", err)
	}
	tool, err := decad.Intersect(cutter, limits).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("stop hip relief at the eaves faces: %w", err)
	}
	hip, err := decad.Cut(stock, tool).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("cut hip shoulder and ramp: %w", err)
	}
	return hip, nil
}
