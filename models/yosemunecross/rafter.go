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
	blank, err := b.prism(frame, -yosemune.RafterHalfWidth, yosemune.RafterDepth-projectionDepth,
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
		return nil, err
	}
	bounds, err := hip.Bounds()
	if err != nil {
		return nil, err
	}
	reach := bounds.Max.Sub(bounds.Min).Len() + bounds.Min.Sub(frame.Origin()).Len() + 1
	start := frame.Origin().Sub(frame.N().Scale(reach))
	startFrame, err := r3.NewFrame(start, frame.U(), frame.V())
	if err != nil {
		return nil, err
	}
	halfWidth := yosemune.RafterHalfWidth + r.Clearance
	strip, err := b.prism(startFrame, -halfWidth, -r.Clearance, 2*halfWidth, reach, 2*reach)
	if err != nil {
		return nil, fmt.Errorf("build housing strip: %w", err)
	}
	outward := r3.Vec{X: 1 / math.Sqrt2, Y: -1 / math.Sqrt2}
	if r.RisesX {
		outward = outward.Scale(-1)
	}
	wall := outward.Scale(yosemune.HipHalfWidth - depth)
	wall.Z = -reach
	limitFrame, err := r3.NewFrame(wall, outward.Cross(r3.Vec{Z: 1}), outward)
	if err != nil {
		return nil, err
	}
	stop, err := b.prism(limitFrame, -reach, 0, 2*reach, reach, 2*reach)
	if err != nil {
		return nil, fmt.Errorf("build housing depth limit: %w", err)
	}
	tool, err := decad.Intersect(strip, stop).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("limit housing depth: %w", err)
	}
	return decad.Cut(hip, tool).Do(b.ctx)
}
