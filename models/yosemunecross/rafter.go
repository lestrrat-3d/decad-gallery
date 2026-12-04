package yosemunecross

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/yosemune"
	"github.com/lestrrat-3d/r3"
)

func rafterFrame(r yosemune.JackRafter) (r3.Frame, error) {
	ref := r3.Vec{X: r.Station, Y: -yosemune.BeamHalfWidth, Z: yosemune.BeamDepth - r.Drop}
	along := r3.Vec{Y: 2 / math.Sqrt(5), Z: 1 / math.Sqrt(5)}
	across := r3.Vec{X: -1}
	if r.RisesX {
		ref.X, ref.Y = ref.Y, ref.X
		along.X, along.Y = along.Y, along.X
		across = r3.Vec{Y: 1}
	}
	return r3.NewFrame(ref, across, along.Cross(across))
}

func (b *builder) extendEavesEnd(beam *decad.Body, p Params, risesX bool) (*decad.Body, error) {
	const (
		projectionDepth = 35
		noseTipStep     = 10
		rootOverlap     = 12
	)
	roof, err := rafterFrame(yosemune.JackRafter{RisesX: risesX, Drop: p.CommonRafterDrop})
	if err != nil {
		return nil, err
	}
	start := roof.Origin().Sub(roof.N().Scale(p.EndRafterOutboard))
	frame, err := r3.NewFrame(start, roof.U(), roof.V())
	if err != nil {
		return nil, err
	}
	top := float64(yosemune.RafterDepth)
	if !risesX {
		top -= noseTipStep
	}
	blank, err := b.prism(frame, -yosemune.RafterHalfWidth, top-projectionDepth,
		2*yosemune.RafterHalfWidth, projectionDepth, p.EndRafterOutboard)
	if err != nil {
		return nil, fmt.Errorf("build end stock: %w", err)
	}
	// Stop inside the solid timber near the cutoff, below the flat beam top.
	reach := p.EndRafterOutboard + beamOutboard + yosemune.BeamDepth
	x, y := -float64(yosemune.BeamHalfWidth), -reach
	width, run := 2.0*yosemune.BeamHalfWidth, reach-noseOutboard+rootOverlap
	if risesX {
		x, y = y, x
		width, run = reach-beamOutboard+rootOverlap, width
	}
	limit, err := b.box(x, y, -reach, width, run, reach+yosemune.BeamDepth)
	if err != nil {
		return nil, fmt.Errorf("build end stock limit: %w", err)
	}
	projection, err := decad.Intersect(blank, limit).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("limit end stock to the beam tip: %w", err)
	}
	return decad.Union(beam, projection).Do(b.ctx)
}

func (b *builder) fitRafter(r yosemune.JackRafter, depth float64) (*decad.Body, error) {
	frame, err := rafterFrame(r)
	if err != nil {
		return nil, err
	}
	advance := depth * math.Sqrt(5) / math.Sqrt2
	r.Outboard += advance
	body, sketches, err := yosemune.BuildJackRafter(b.ctx, b.doc, r)
	if err != nil {
		return nil, err
	}
	b.sketches = append(b.sketches, sketches...)
	move, err := r3.Translation(frame.N().Scale(advance))
	if err != nil {
		return nil, err
	}
	return decad.Transform(body, move).Do(b.ctx)
}

func (b *builder) cutHipRafterHousing(hip *decad.Body, r yosemune.JackRafter, depth float64) (*decad.Body, error) {
	frame, err := rafterFrame(r)
	if err != nil {
		return nil, fmt.Errorf("frame jack rafter: %w", err)
	}
	reach, err := roofToolReach(hip, frame)
	if err != nil {
		return nil, fmt.Errorf("measure hip tool reach: %w", err)
	}
	// Bound the strip by the hip reach plus clearance so no sliver remains above the housing.
	tool, err := b.rafterStrip(frame, reach, yosemune.RafterHalfWidth+r.Clearance, -r.Clearance,
		reach+r.Clearance)
	if err != nil {
		return nil, fmt.Errorf("build rafter housing tool: %w", err)
	}
	outward := hipCheekOutward(r.RisesX)
	cheek, err := b.cheekHalfSpace(outward, yosemune.HipHalfWidth-depth, reach)
	if err != nil {
		return nil, fmt.Errorf("build cheek stop: %w", err)
	}
	tool, err = decad.Intersect(tool, cheek).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("limit rafter housing tool at cheek: %w", err)
	}
	cut, err := decad.Cut(hip, tool).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("cut rafter housing: %w", err)
	}
	return cut, nil
}

func roofToolReach(body *decad.Body, frame r3.Frame) (float64, error) {
	bounds, err := body.Bounds()
	if err != nil {
		return 0, err
	}
	return bounds.Max.Sub(bounds.Min).Len() + bounds.Min.Sub(frame.Origin()).Len() + 1, nil
}

func (b *builder) rafterStrip(frame r3.Frame, reach, halfWidth, bottom, height float64) (*decad.Body, error) {
	start := frame.Origin().Sub(frame.N().Scale(reach))
	startFrame, err := r3.NewFrame(start, frame.U(), frame.V())
	if err != nil {
		return nil, err
	}
	return b.prism(startFrame, -halfWidth, bottom, 2*halfWidth, height, 2*reach)
}

func hipCheekOutward(risesX bool) r3.Vec {
	n := r3.Vec{X: 1 / math.Sqrt2, Y: -1 / math.Sqrt2}
	if risesX {
		return n.Scale(-1)
	}
	return n
}

func (b *builder) cheekHalfSpace(normal r3.Vec, offset, reach float64) (*decad.Body, error) {
	wall := normal.Scale(offset)
	wall.Z = -reach
	frame, err := r3.NewFrame(wall, normal.Cross(r3.Vec{Z: 1}), normal)
	if err != nil {
		return nil, err
	}
	return b.prism(frame, -reach, 0, 2*reach, reach, 2*reach)
}
