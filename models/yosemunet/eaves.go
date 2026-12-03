package yosemunet

import (
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/yosemune"
)

func (b *builder) beamA(p Params, seat seatLayout) (*decad.Body, error) {
	shoulder := beamHalfWidth - p.BeamHousingInset + p.FitClearance
	const center = beamDepth/2 - tenonStep
	stock, err := b.box(-beamHalfWidth, shoulder, 0, 2*beamHalfWidth, p.BeamALength, beamDepth)
	if err != nil {
		return nil, fmt.Errorf("build stock: %w", err)
	}
	root, err := b.box(-45, shoulder-tenonStep, center, 105, tenonStep+1, 2*tenonStep)
	if err != nil {
		return nil, fmt.Errorf("build the 105 mm tenon shoulder: %w", err)
	}
	tenon, err := b.box(-15, shoulder-tenonDepth, center, 75, tenonDepth-tenonStep+1, 2*tenonStep)
	if err != nil {
		return nil, fmt.Errorf("build the 75 mm tenon: %w", err)
	}
	joined, err := decad.Union(stock, root, tenon).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("join stepped tenon to the stock: %w", err)
	}
	return b.cutHipSeat(joined, seat, p.FitClearance)
}

func (b *builder) beamB(p Params, seat seatLayout) (*decad.Body, error) {
	body, err := b.box(-beamOutboard, -beamHalfWidth, 0,
		beamOutboard+p.BeamBInboard, 2*beamHalfWidth, beamDepth)
	if err != nil {
		return nil, fmt.Errorf("build stock: %w", err)
	}
	gap, inset := p.FitClearance, p.BeamHousingInset
	const center = beamDepth/2 - tenonStep
	for _, cut := range []struct {
		name                     string
		x, y, z, width, run, dep float64
	}{
		{"inside face housing", -beamHalfWidth - gap, beamHalfWidth - inset, -1,
			2 * (beamHalfWidth + gap), inset + 1, beamDepth + 2},
		{"outside face housing", -beamHalfWidth, -beamHalfWidth - 1, -1,
			2 * beamHalfWidth, inset + 1, beamDepth + 2},
		{"tenon socket", -15 - gap, -beamHalfWidth - 1, center - gap,
			75 + 2*gap, 2*beamHalfWidth + 2, 2 * (tenonStep + gap)},
		{"small shoulder recess", -45 - gap, beamHalfWidth - inset - tenonStep, center - gap,
			105 + 2*gap, inset + tenonStep + 1, 2 * (tenonStep + gap)},
		{"underside mortise", -40, -15, -1, 80, 30, p.PostMortiseDepth + 1},
	} {
		tool, err := b.box(cut.x, cut.y, cut.z, cut.width, cut.run, cut.dep)
		if err != nil {
			return nil, fmt.Errorf("build %s cutter: %w", cut.name, err)
		}
		body, err = decad.Cut(body, tool).Do(b.ctx)
		if err != nil {
			return nil, fmt.Errorf("cut %s: %w", cut.name, err)
		}
	}
	const endRafterStation = 0
	body, err = b.cutRafterSeat(body, true, endRafterStation, p.CommonRafterDrop, 0, rafterDepth, beamHalfWidth+1)
	if err != nil {
		return nil, fmt.Errorf("bevel the outboard tip: %w", err)
	}
	body, err = b.cutRafterSeat(body, true, endRafterStation, p.CommonRafterDrop, gap, 0, rafterHalfWidth+gap)
	if err != nil {
		return nil, fmt.Errorf("cut the end rafter seat: %w", err)
	}
	body, err = b.cutRafterSeat(body, false, p.SideRafterStation, p.CommonRafterDrop, gap, 0, rafterHalfWidth+gap)
	if err != nil {
		return nil, fmt.Errorf("cut the side rafter seat: %w", err)
	}
	return b.cutHipSeat(body, seat, gap)
}

func (b *builder) cutRafterSeat(body *decad.Body, risesX bool, station, drop, gap, height, halfWidth float64) (
	*decad.Body, error,
) {
	out, sk, err := yosemune.CutRafterBearing(b.ctx, b.doc, body, yosemune.RafterBearing{
		RisesX: risesX, Station: station, Drop: drop, Clearance: gap, Height: height, HalfWidth: halfWidth,
	})
	if err != nil {
		return nil, err
	}
	b.sketches = append(b.sketches, sk)
	return out, nil
}

func (b *builder) cutHipSeat(body *decad.Body, seat seatLayout, gap float64) (*decad.Body, error) {
	frame, err := yosemune.HipFrame(seat.seatOrigin)
	if err != nil {
		return nil, err
	}
	out, sk, err := yosemune.CutHipBearing(b.ctx, b.doc, body, frame, gap)
	if err != nil {
		return nil, err
	}
	b.sketches = append(b.sketches, sk)
	return out, nil
}
