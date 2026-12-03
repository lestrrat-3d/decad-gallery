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
	tool, err := decad.Intersect(cutter, limit).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("stop hip shoulder at the outboard eaves face: %w", err)
	}
	hip, err := decad.Cut(stock, tool).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("cut hip shoulder and ramp: %w", err)
	}
	return hip, nil
}
