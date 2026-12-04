// Package yosemunetwist builds the crossed eaves and stepped post of the twisted hip-roof corner.
package yosemunetwist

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
	beamBOutboard = 180
	postWidth     = 105
	postWide      = 80
	postTip       = 30
)

type lapParams struct {
	beamAOutboard, beamAInboard, beamBInboard float64
	postBelow, postAbove, clearance           float64
}

type builder struct {
	ctx      context.Context
	doc      *decad.Document
	sketches []*sketch.Sketch
}

type frameMembers struct {
	beamA, beamB, cornerPost *decad.Body
}

func (p lapParams) validate() error {
	for _, value := range []float64{p.beamAOutboard, p.beamAInboard, p.beamBInboard, p.postBelow, p.postAbove, p.clearance} {
		if !(value > 0) || math.IsInf(value, 0) {
			return fmt.Errorf("beam and post stock inputs must be positive and finite")
		}
	}
	if p.clearance < yosemune.TightGap || p.clearance >= 1 {
		return fmt.Errorf("lap clearance must be at least %.2f mm and below 1 mm", yosemune.TightGap)
	}
	shoulder := yosemune.BeamHalfWidth + p.clearance
	if p.beamAOutboard <= shoulder || p.beamAInboard <= shoulder || p.beamBInboard <= shoulder {
		return fmt.Errorf("eaves stock must extend beyond each lap shoulder")
	}
	return nil
}

func (b *builder) crossedBeams(p lapParams) (*decad.Body, *decad.Body, error) {
	const half, depth = yosemune.BeamHalfWidth, yosemune.BeamDepth
	a, err := b.box(-half, -p.beamAOutboard, 0, 2*half, p.beamAOutboard+p.beamAInboard, depth)
	if err != nil {
		return nil, nil, fmt.Errorf("beam A stock: %w", err)
	}
	c, err := b.box(-beamBOutboard, -half, 0, beamBOutboard+p.beamBInboard, 2*half, depth)
	if err != nil {
		return nil, nil, fmt.Errorf("beam B stock: %w", err)
	}
	opening := half + p.clearance
	aWindow, err := b.box(-half-1, -opening, -1, 2*half+2, 2*opening, depth+2)
	if err != nil {
		return nil, nil, fmt.Errorf("beam A lap window: %w", err)
	}
	a, err = b.cutLap(a, aWindow, true, -p.clearance/2)
	if err != nil {
		return nil, nil, fmt.Errorf("beam A half-lap: %w", err)
	}
	bWindow, err := b.box(-opening, -half-1, -1, 2*opening, 2*half+2, depth+2)
	if err != nil {
		return nil, nil, fmt.Errorf("beam B lap window: %w", err)
	}
	c, err = b.cutLap(c, bWindow, false, p.clearance/2)
	if err != nil {
		return nil, nil, fmt.Errorf("beam B half-lap: %w", err)
	}
	return a, c, nil
}

func (b *builder) buildFrame(p lapParams) (frameMembers, error) {
	if err := p.validate(); err != nil {
		return frameMembers{}, err
	}
	a, c, err := b.crossedBeams(p)
	if err != nil {
		return frameMembers{}, err
	}
	const depth = yosemune.BeamDepth
	for _, cut := range []struct {
		host                 **decad.Body
		name                 string
		halfRun, bottom, top float64
	}{
		{&a, "beam A", postWide / 2.0, -1, depth + 1},
		{&c, "beam B", postTip / 2.0, -1, depth + 1},
	} {
		halfWidth, halfRun := postTip/2.0+p.clearance, cut.halfRun+p.clearance
		tool, err := b.box(-halfWidth, -halfRun, cut.bottom, 2*halfWidth, 2*halfRun, cut.top-cut.bottom)
		if err != nil {
			return frameMembers{}, fmt.Errorf("%s post socket tool: %w", cut.name, err)
		}
		*cut.host, err = decad.Cut(*cut.host, tool).Do(b.ctx)
		if err != nil {
			return frameMembers{}, fmt.Errorf("%s post socket: %w", cut.name, err)
		}
	}
	stem, err := b.box(-postWidth/2.0, -postWidth/2.0, -p.postBelow-p.clearance, postWidth, postWidth, p.postBelow)
	if err != nil {
		return frameMembers{}, fmt.Errorf("corner post stock: %w", err)
	}
	start := -p.clearance - 1
	wide, err := b.box(-postTip/2.0, -postWide/2.0, start, postTip, postWide, depth-start)
	if err != nil {
		return frameMembers{}, fmt.Errorf("corner post wide tenon: %w", err)
	}
	cut, err := b.lapTool(true, -p.clearance/2)
	if err != nil {
		return frameMembers{}, err
	}
	wide, err = decad.Cut(wide, cut).Do(b.ctx)
	if err != nil {
		return frameMembers{}, fmt.Errorf("trim wide stage to the lap plane: %w", err)
	}
	tip, err := b.box(-postTip/2.0, -postTip/2.0, start, postTip, postTip, depth+p.postAbove-start)
	if err != nil {
		return frameMembers{}, fmt.Errorf("corner post narrow tenon: %w", err)
	}
	post, err := decad.Union(stem, wide, tip).Do(b.ctx)
	if err != nil {
		return frameMembers{}, fmt.Errorf("join corner post and stepped tenon: %w", err)
	}
	return frameMembers{beamA: a, beamB: c, cornerPost: post}, nil
}

func (b *builder) cutLap(body, window *decad.Body, above bool, offset float64) (*decad.Body, error) {
	plane, err := b.lapTool(above, offset)
	if err != nil {
		return nil, err
	}
	tool, err := decad.Intersect(window, plane).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("limit cut to the lap: %w", err)
	}
	return decad.Cut(body, tool).Do(b.ctx)
}

func (b *builder) lapTool(above bool, offset float64) (*decad.Body, error) {
	normal := r3.Vec{X: -.25, Y: -.25, Z: 1}.Scale(math.Sqrt(8.0 / 9))
	point := r3.Vec{Z: yosemune.BeamDepth / 2}.Add(normal.Scale(offset))
	u := r3.Vec{X: 1, Y: -1}
	v := normal.Cross(u)
	if !above {
		v = v.Scale(-1)
	}
	frame, err := r3.NewFrame(point, u, v)
	if err != nil {
		return nil, fmt.Errorf("place lap plane: %w", err)
	}
	const reach = 4 * yosemune.BeamDepth
	return b.prism(frame, -reach, -reach, 2*reach, 2*reach, reach)
}

func (b *builder) box(x, y, z, width, length, height float64) (*decad.Body, error) {
	frame, err := r3.NewFrame(r3.Vec{X: x, Y: y, Z: z}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	if err != nil {
		return nil, err
	}
	return b.prism(frame, 0, 0, width, length, height)
}

func (b *builder) prism(frame r3.Frame, x, y, width, length, height float64) (*decad.Body, error) {
	body, sk, err := yosemune.RectangularPrism(b.ctx, b.doc, frame, x, y, width, length, height)
	if err != nil {
		return nil, err
	}
	b.sketches = append(b.sketches, sk)
	return body, nil
}
