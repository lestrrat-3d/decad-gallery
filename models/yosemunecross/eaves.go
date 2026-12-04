// Package yosemunecross builds the timber hip-roof corner with a decorative nose beam.
package yosemunecross

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/yosemune"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

const (
	beamOutboard = 180
	noseOutboard = 180
	housingInset = 15
	tongueRun    = 30
	tongueNeck   = 30
	tongueSpread = 7.5 / tongueRun
	mortiseHalfX = 40
	mortiseHalfY = 15
)

type eavesParams struct {
	beamAInboard, beamBInboard, tongueHeight, postMortiseDepth, clearance float64
}

func (p eavesParams) validate() error {
	for _, value := range []float64{p.beamAInboard, p.beamBInboard, p.tongueHeight, p.postMortiseDepth, p.clearance} {
		if !(value > 0) || math.IsInf(value, 0) {
			return fmt.Errorf("eaves dimensions and clearance must be positive and finite")
		}
	}
	if p.clearance < yosemune.TightGap || p.clearance >= 1 {
		return fmt.Errorf("fit clearance must be at least %.2f mm and below 1 mm", yosemune.TightGap)
	}
	if p.beamAInboard <= yosemune.BeamHalfWidth+p.clearance ||
		p.beamBInboard <= yosemune.BeamHalfWidth+p.clearance ||
		p.tongueHeight+p.clearance >= yosemune.BeamDepth-p.postMortiseDepth {
		return fmt.Errorf("eaves cutoffs must clear the crossing and the two joint depths must leave sound stock")
	}
	return nil
}

type builder struct {
	ctx      context.Context
	doc      *decad.Document
	sketches []*sketch.Sketch
}

type eaves struct {
	beamA, beamB, nose *decad.Body
}

func (b *builder) buildEaves(p eavesParams) (eaves, error) {
	if err := p.validate(); err != nil {
		return eaves{}, err
	}
	const half = yosemune.BeamHalfWidth
	const depth = yosemune.BeamDepth
	beamA, err := b.box(-beamOutboard, -half, 0, beamOutboard+p.beamAInboard, 2*half, depth)
	if err != nil {
		return eaves{}, fmt.Errorf("beam A stock: %w", err)
	}
	for _, y := range []float64{-half - 1, half - housingInset} {
		tool, err := b.box(-half-p.clearance, y, -1, 2*(half+p.clearance), housingInset+1, depth+2)
		if err != nil {
			return eaves{}, fmt.Errorf("beam A housing tool: %w", err)
		}
		beamA, err = decad.Cut(beamA, tool).Do(b.ctx)
		if err != nil {
			return eaves{}, fmt.Errorf("beam A housing: %w", err)
		}
	}

	mortise, err := b.box(-mortiseHalfX, -mortiseHalfY, -1, 2*mortiseHalfX, 2*mortiseHalfY, p.postMortiseDepth+1)
	if err != nil {
		return eaves{}, fmt.Errorf("beam A underside tool: %w", err)
	}
	beamA, err = decad.Cut(beamA, mortise).Do(b.ctx)
	if err != nil {
		return eaves{}, fmt.Errorf("beam A underside mortise: %w", err)
	}

	shoulder := half - housingInset + p.clearance
	bodies := make([]*decad.Body, 0, 2)
	for _, sign := range []float64{1, -1} {
		y0, y1 := shoulder, p.beamBInboard
		if sign < 0 {
			y0, y1 = -noseOutboard, -shoulder
		}
		host, err := b.box(-half, y0, 0, 2*half, y1-y0, depth)
		if err != nil {
			return eaves{}, fmt.Errorf("crossing arm stock on Y side %g: %w", sign, err)
		}
		tongue, err := b.dovetail(sign*shoulder, sign, -1, tongueRun, depth-p.tongueHeight, depth, 0)
		if err != nil {
			return eaves{}, fmt.Errorf("crossing arm tongue on Y side %g: %w", sign, err)
		}
		host, err = decad.Union(host, tongue).Do(b.ctx)
		if err != nil {
			return eaves{}, fmt.Errorf("add crossing arm tongue on Y side %g: %w", sign, err)
		}
		bodies = append(bodies, host)
		socket, err := b.dovetail(sign*shoulder, sign, -housingInset-1, tongueRun+p.clearance,
			depth-p.tongueHeight-p.clearance, depth+1, p.clearance*math.Hypot(1, tongueSpread))
		if err != nil {
			return eaves{}, fmt.Errorf("beam A socket tool on Y side %g: %w", sign, err)
		}
		beamA, err = decad.Cut(beamA, socket).Do(b.ctx)
		if err != nil {
			return eaves{}, fmt.Errorf("beam A dovetail socket on Y side %g: %w", sign, err)
		}
	}
	return eaves{beamA: beamA, beamB: bodies[0], nose: bodies[1]}, nil
}

func (b *builder) box(x, y, z, width, run, height float64) (*decad.Body, error) {
	frame, err := r3.NewFrame(r3.Vec{X: x, Y: y, Z: z}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	if err != nil {
		return nil, err
	}
	return b.prism(frame, 0, 0, width, run, height)
}

func (b *builder) prism(frame r3.Frame, x, y, width, run, height float64) (*decad.Body, error) {
	body, sk, err := yosemune.RectangularPrism(b.ctx, b.doc, frame, x, y, width, run, height)
	if err != nil {
		return nil, err
	}
	b.sketches = append(b.sketches, sk)
	return body, nil
}

func (b *builder) dovetail(y, sign, start, stop, bottom, top, sideClearance float64) (*decad.Body, error) {
	frame, err := r3.NewFrame(r3.Vec{Y: y, Z: bottom}, r3.Vec{X: -sign}, r3.Vec{Y: -sign})
	if err != nil {
		return nil, err
	}
	sk, err := yosemune.SectionSketch(frame)
	if err != nil {
		return nil, err
	}
	neck := tongueNeck/2 + start*tongueSpread + sideClearance
	tip := tongueNeck/2 + stop*tongueSpread + sideClearance
	leftNear := sk.CreatePoint(-neck, start)
	rightNear := sk.CreatePoint(neck, start)
	rightFar := sk.CreatePoint(tip, stop)
	leftFar := sk.CreatePoint(-tip, stop)
	near := sk.CreateLine(leftNear, rightNear)
	sk.CreateLine(rightNear, rightFar)
	far := sk.CreateLine(rightFar, leftFar)
	sk.CreateLine(leftFar, leftNear)
	sk.AddConstraint(
		sketch.NewHorizontalDistance(sk.Origin(), leftNear, -neck),
		sketch.NewVerticalDistance(sk.Origin(), leftNear, start),
		sketch.NewHorizontal(near),
		sketch.NewHorizontal(far),
		sketch.NewHorizontalDistance(leftNear, rightNear, 2*neck),
		sketch.NewVerticalDistance(rightNear, rightFar, stop-start),
		sketch.NewHorizontalDistance(rightNear, rightFar, tip-neck),
		sketch.NewHorizontalDistance(leftFar, leftNear, tip-neck),
	)
	body, err := yosemune.ExtrudeSection(b.ctx, b.doc, sk, top-bottom)
	if err != nil {
		return nil, err
	}
	b.sketches = append(b.sketches, sk)
	return body, nil
}
