package yosemunet

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/yosemune"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

func (p Params) tenonTip() float64 {
	return beamHalfWidth - p.BeamHousingInset + p.FitClearance - tenonDepth
}

func (b *builder) fitWedge(beam *decad.Body, p Params) (*decad.Body, *decad.Body, error) {
	const (
		bottom    = beamDepth/2 - tenonStep
		headLeft  = tenonLeft + 1
		headRight = headLeft + 10
		tipLeft   = tenonLeft + 14
		tipRight  = tipLeft + 2
	)
	tipY := -beamHalfWidth + p.WedgeInsertion
	headY := tipY - p.WedgeLength
	gap := p.FitClearance
	leftSlope := (tipLeft - headLeft) / p.WedgeLength
	rightSlope := (tipRight - headRight) / p.WedgeLength
	leftGap := gap * math.Hypot(1, leftSlope)
	rightGap := gap * math.Hypot(1, rightSlope)
	kerfStart, kerfEnd := p.tenonTip()-1, tipY+gap
	leftStart := headLeft + leftSlope*(kerfStart-headY) - leftGap
	if leftStart <= tenonLeft {
		return nil, nil, fmt.Errorf("wedge kerf must leave a cheek along the low side of the tenon")
	}
	kerf, err := b.wedgePrism(kerfStart, kerfEnd, bottom-1, 2*tenonStep+2,
		leftStart, headRight+rightSlope*(kerfStart-headY)+rightGap,
		tipLeft+leftSlope*gap-leftGap, tipRight+rightSlope*gap+rightGap)
	if err != nil {
		return nil, nil, fmt.Errorf("build tenon kerf tool: %w", err)
	}
	cutBeam, err := decad.Cut(beam, kerf).Do(b.ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("cut tenon kerf: %w", err)
	}
	wedge, err := b.wedgePrism(headY, tipY, bottom+gap, 2*(tenonStep-gap),
		headLeft, headRight, tipLeft, tipRight)
	if err != nil {
		return nil, nil, fmt.Errorf("build wedge: %w", err)
	}
	return cutBeam, wedge, nil
}

func (b *builder) wedgePrism(y0, y1, bottom, height, left0, right0, left1, right1 float64) (*decad.Body, error) {
	frame, err := r3.NewFrame(r3.Vec{Y: y0, Z: bottom}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	if err != nil {
		return nil, err
	}
	sk, err := yosemune.SectionSketch(frame)
	if err != nil {
		return nil, err
	}
	nearLeft := sk.CreatePoint(left0, 0)
	nearRight := sk.CreatePoint(right0, 0)
	farRight := sk.CreatePoint(right1, y1-y0)
	farLeft := sk.CreatePoint(left1, y1-y0)
	near := sk.CreateLine(nearLeft, nearRight)
	sk.CreateLine(nearRight, farRight)
	far := sk.CreateLine(farRight, farLeft)
	sk.CreateLine(farLeft, nearLeft)
	sk.AddConstraint(
		sketch.NewHorizontalDistance(sk.Origin(), nearLeft, left0),
		sketch.NewVerticalDistance(sk.Origin(), nearLeft, 0),
		sketch.NewHorizontal(near),
		sketch.NewHorizontal(far),
		sketch.NewHorizontalDistance(nearLeft, nearRight, right0-left0),
		sketch.NewVerticalDistance(nearRight, farRight, y1-y0),
		sketch.NewHorizontalDistance(nearRight, farRight, right1-right0),
		sketch.NewHorizontalDistance(farLeft, farRight, right1-left1),
	)
	body, err := yosemune.ExtrudeSection(b.ctx, b.doc, sk, height)
	if err != nil {
		return nil, err
	}
	b.sketches = append(b.sketches, sk)
	return body, nil
}
