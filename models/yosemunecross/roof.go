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

// Params specifies the free stock lengths and joinery dimensions in millimeters.
type Params struct {
	BeamAInboard, BeamBInboard             float64
	DovetailDepth, PostMortiseDepth        float64
	HipDepth, HipBackingDrop               float64
	HipOutboard, HipInboard                float64
	EndRafterOutboard, SideRafterOutboard  float64
	BeamARafterStation, BeamBRafterStation float64
	CommonRafterDrop, FitClearance         float64
}

// DefaultParams places the demonstrator's eight timber members.
func DefaultParams() Params {
	return Params{
		BeamAInboard: 290, BeamBInboard: 270, DovetailDepth: 78, PostMortiseDepth: 40,
		HipDepth: 98, HipBackingDrop: 9, HipOutboard: 340, HipInboard: 390,
		EndRafterOutboard: 185, SideRafterOutboard: 85, BeamARafterStation: 175, BeamBRafterStation: 165,
		CommonRafterDrop: 20, FitClearance: .25,
	}
}

// Assembly holds the eight timbers in their assembled positions.
type Assembly struct {
	BeamA, BeamB, Nose, Hip *decad.Body
	// Rafters holds the beam A end, nose end, beam A side and beam B side rafters in order.
	Rafters  [4]*decad.Body
	Sketches []*sketch.Sketch
}

func (p Params) validateRoof(stock yosemune.HipStock, seatDepth float64) error {
	if err := stock.Validate(); err != nil {
		return err
	}
	for _, v := range []float64{
		p.EndRafterOutboard, p.SideRafterOutboard, p.BeamARafterStation, p.BeamBRafterStation, p.CommonRafterDrop,
	} {
		if !(v > 0) || math.IsInf(v, 0) {
			return fmt.Errorf("roof stations and lengths must be positive and finite")
		}
	}
	if p.EndRafterOutboard*2/math.Sqrt(5) <= beamOutboard-yosemune.BeamHalfWidth {
		return fmt.Errorf("end rafter stock must reach the beam A and nose cutoffs")
	}
	if p.CommonRafterDrop >= yosemune.BeamHalfWidth-yosemune.HipHalfWidth/math.Sqrt2 ||
		!(seatDepth > 0) || p.HipInboard <= 3*seatDepth {
		return fmt.Errorf("roof stock must cover the hip seat and ramp")
	}
	for _, check := range []struct{ station, end float64 }{
		{p.BeamARafterStation, p.BeamAInboard},
		{p.BeamBRafterStation, p.BeamBInboard},
	} {
		if check.station-yosemune.RafterHalfWidth <= yosemune.BeamHalfWidth ||
			check.station+yosemune.RafterHalfWidth >= check.end {
			return fmt.Errorf("rafter station %g must keep its seat between the crossing and the cutoff", check.station)
		}
	}
	return nil
}

// Build constructs the cross-shaped corner. The context and document must be non-nil.
func Build(ctx context.Context, doc *decad.Document, p Params) (*Assembly, error) {
	if ctx == nil || doc == nil {
		return nil, fmt.Errorf("yosemune: context and document are required")
	}
	stock := yosemune.HipStock{
		Depth: p.HipDepth, BackingDrop: p.HipBackingDrop, Outboard: p.HipOutboard, Inboard: p.HipInboard,
	}
	seatDepth := p.HipDepth - p.HipBackingDrop - yosemune.RafterDepth*math.Sqrt(10)/3
	if err := p.validateRoof(stock, seatDepth); err != nil {
		return nil, err
	}
	ref := -yosemune.BeamHalfWidth + 2*p.CommonRafterDrop + yosemune.HipHalfWidth/math.Sqrt2
	seat, err := yosemune.HipFrame(r3.Vec{X: ref, Y: ref, Z: yosemune.BeamDepth})
	if err != nil {
		return nil, err
	}
	if err := p.validateRafterHeads(stock, seat, seatDepth); err != nil {
		return nil, err
	}
	b := builder{ctx: ctx, doc: doc}
	e, err := b.buildEaves(eavesParams{p.BeamAInboard, p.BeamBInboard, p.DovetailDepth, p.PostMortiseDepth, p.FitClearance})
	if err != nil {
		return nil, err
	}
	for _, cut := range []struct {
		body    **decad.Body
		bearing yosemune.RafterBearing
	}{
		{&e.beamA, yosemune.RafterBearing{RisesX: true, Height: yosemune.RafterDepth, HalfWidth: yosemune.BeamHalfWidth + 1}},
		{&e.nose, yosemune.RafterBearing{Height: yosemune.RafterDepth, HalfWidth: yosemune.BeamHalfWidth + 1}},
		{&e.beamA, yosemune.RafterBearing{RisesX: true, HalfWidth: yosemune.RafterHalfWidth + p.FitClearance}},
		{&e.nose, yosemune.RafterBearing{HalfWidth: yosemune.RafterHalfWidth + p.FitClearance}},
		{&e.beamA, yosemune.RafterBearing{HalfWidth: yosemune.RafterHalfWidth + p.FitClearance}},
		{&e.beamA, yosemune.RafterBearing{Station: p.BeamARafterStation, HalfWidth: yosemune.RafterHalfWidth + p.FitClearance}},
		{&e.beamB, yosemune.RafterBearing{
			RisesX: true, Station: p.BeamBRafterStation, HalfWidth: yosemune.RafterHalfWidth + p.FitClearance,
		}},
	} {
		cut.bearing.Drop = p.CommonRafterDrop
		if cut.bearing.Height == 0 {
			cut.bearing.Clearance = p.FitClearance
		}
		out, sk, err := yosemune.CutRafterBearing(ctx, doc, *cut.body, cut.bearing)
		if err != nil {
			return nil, fmt.Errorf("cut rafter bearing: %w", err)
		}
		b.sketches = append(b.sketches, sk)
		*cut.body = out
	}
	for _, beam := range []**decad.Body{&e.beamA, &e.beamB, &e.nose} {
		out, sk, err := yosemune.CutHipBearing(ctx, doc, *beam, seat, p.FitClearance)
		if err != nil {
			return nil, err
		}
		b.sketches = append(b.sketches, sk)
		*beam = out
	}
	hip, err := b.hip(stock, seat, seatDepth, p.FitClearance)
	if err != nil {
		return nil, err
	}
	model := &Assembly{BeamA: e.beamA, BeamB: e.beamB, Nose: e.nose, Hip: hip}
	for i, rafter := range []yosemune.JackRafter{
		{RisesX: true, Outboard: p.EndRafterOutboard}, {Outboard: p.EndRafterOutboard},
		{Station: p.BeamARafterStation, Outboard: p.SideRafterOutboard},
		{RisesX: true, Station: p.BeamBRafterStation, Outboard: p.SideRafterOutboard},
	} {
		rafter.Drop, rafter.Clearance = p.CommonRafterDrop, p.FitClearance
		part, sketches, err := yosemune.BuildJackRafter(ctx, doc, rafter)
		if err != nil {
			return nil, fmt.Errorf("jack rafter %d: %w", i+1, err)
		}
		model.Rafters[i] = part
		b.sketches = append(b.sketches, sketches...)
	}
	model.Sketches = b.sketches
	for _, group := range []struct {
		name  string
		parts []*decad.Body
	}{
		{"Eaves Beams", []*decad.Body{e.beamA, e.beamB, e.nose}},
		{"Hip Rafter", []*decad.Body{hip}},
		{"Jack Rafters", model.Rafters[:]},
	} {
		container, err := doc.Root().ChildNamed(group.name)
		if err != nil {
			return nil, err
		}
		for _, part := range group.parts {
			if err := container.AddBody(part); err != nil {
				return nil, fmt.Errorf("place %s body: %w", group.name, err)
			}
		}
	}
	return model, nil
}

func (p Params) validateRafterHeads(stock yosemune.HipStock, seat r3.Frame, seatDepth float64) error {
	underside := seat.Origin().Add(seat.V().Scale(p.FitClearance - seatDepth))
	ridge := hipNoseRidge(seat, underside, stock)
	sideDistance := (yosemune.HipHalfWidth + p.FitClearance) * math.Sqrt2
	for _, station := range []float64{0, p.BeamARafterStation, p.BeamBRafterStation} {
		// Each coordinate increases across the head and from its underside to its crown.
		// Swapping X and Y gives the same limits on the other side of the hip.
		for _, point := range []struct{ width, depth float64 }{
			{-yosemune.RafterHalfWidth, 0}, {yosemune.RafterHalfWidth, yosemune.RafterDepth},
		} {
			x := station + point.width
			y := x - sideDistance
			z := yosemune.BeamDepth - p.CommonRafterDrop + (y+yosemune.BeamHalfWidth)/2 + math.Sqrt(5)*point.depth/2
			vertex := r3.Vec{X: x, Y: y, Z: z}
			if vertex.Sub(underside).Dot(seat.N()) > p.HipInboard || 2*(y-ridge.Y)+z-ridge.Z < 0 {
				return fmt.Errorf("hip stock must cover the rafter head at station %g mm", station)
			}
		}
	}
	return nil
}

func hipNoseRidge(frame r3.Frame, underside r3.Vec, stock yosemune.HipStock) r3.Vec {
	return underside.Sub(frame.N().Scale(stock.Outboard)).
		Add(frame.V().Scale(stock.Depth + yosemune.HipHalfWidth/3 - stock.BackingDrop))
}

func (b *builder) hip(stock yosemune.HipStock, seat r3.Frame, seatDepth, gap float64) (*decad.Body, error) {
	origin := seat.Origin().Add(seat.V().Scale(gap - seatDepth))
	underside, err := yosemune.HipFrame(origin)
	if err != nil {
		return nil, err
	}
	// Leave stock outside the nose layout so the two fascia planes define the end.
	ridge := hipNoseRidge(underside, origin, stock)
	stock.Outboard += stock.Depth
	hip, sk, err := yosemune.BuildHipStock(b.ctx, b.doc, stock, origin)
	if err != nil {
		return nil, fmt.Errorf("hip stock: %w", err)
	}
	b.sketches = append(b.sketches, sk)
	shoulder, sk, err := yosemune.HipShoulderTool(b.ctx, b.doc, underside, stock.Outboard, seatDepth)
	if err != nil {
		return nil, err
	}
	b.sketches = append(b.sketches, sk)
	reach := 2 * (stock.Outboard + stock.Inboard + stock.Depth)
	outer := -yosemune.BeamHalfWidth - gap
	quadrant, err := b.box(-reach, -reach, -reach, reach+outer, reach+outer, 2*reach)
	if err != nil {
		return nil, fmt.Errorf("make outboard quadrant for hip shoulder: %w", err)
	}
	shoulder, err = decad.Cut(shoulder, quadrant).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("limit hip shoulder to the eaves crossing: %w", err)
	}
	hip, err = decad.Cut(hip, shoulder).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("cut hip shoulder: %w", err)
	}
	for _, axes := range []struct{ along, across r3.Vec }{
		{r3.Vec{X: 2, Z: 1}, r3.Vec{Y: 1}}, {r3.Vec{Y: 2, Z: 1}, r3.Vec{X: -1}},
	} {
		frame, err := r3.NewFrame(ridge, axes.across, axes.across.Cross(axes.along))
		if err != nil {
			return nil, fmt.Errorf("place fascia plane: %w", err)
		}
		outside, err := b.prism(frame, -reach, -reach, 2*reach, 2*reach, reach)
		if err != nil {
			return nil, fmt.Errorf("build fascia tool: %w", err)
		}
		hip, err = decad.Cut(hip, outside).Do(b.ctx)
		if err != nil {
			return nil, fmt.Errorf("cut hip nose at fascia: %w", err)
		}
	}
	return hip, nil
}
