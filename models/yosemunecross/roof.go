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

const noseBearingStep = 8

// Params specifies the free stock lengths and joinery dimensions in millimeters.
type Params struct {
	BeamAInboard, BeamBInboard             float64
	DovetailDepth, PostMortiseDepth        float64
	HipDepth, HipBackingDrop               float64
	HipOutboard, HipInboard                float64
	EndRafterOutboard, SideRafterOutboard  float64
	BeamARafterStation, BeamBRafterStation float64
	RafterHousingDepth                     float64
	CommonRafterDrop, FitClearance         float64
}

// DefaultParams places the demonstrator's six timber members.
func DefaultParams() Params {
	return Params{
		BeamAInboard: 240, BeamBInboard: 275, DovetailDepth: 78, PostMortiseDepth: 40,
		HipDepth: 96.5, HipBackingDrop: 12.5, HipOutboard: 340, HipInboard: 390,
		EndRafterOutboard: 210, SideRafterOutboard: 160, BeamARafterStation: 175, BeamBRafterStation: 165,
		RafterHousingDepth: 12,
		CommonRafterDrop:   20, FitClearance: .25,
	}
}

// Assembly holds the six timbers in their assembled positions.
type Assembly struct {
	BeamA, BeamB, Nose, Hip *decad.Body
	// Rafters holds the beam A and beam B jack rafters in order.
	Rafters  [2]*decad.Body
	Sketches []*sketch.Sketch
}

func (p Params) validateRoof(stock yosemune.HipStock, seatDepth float64) error {
	if err := stock.Validate(); err != nil {
		return err
	}
	for _, v := range []float64{
		p.EndRafterOutboard, p.SideRafterOutboard, p.BeamARafterStation, p.BeamBRafterStation, p.CommonRafterDrop,
		p.RafterHousingDepth,
	} {
		if !(v > 0) || math.IsInf(v, 0) {
			return fmt.Errorf("roof stations and lengths must be positive and finite")
		}
	}
	if p.EndRafterOutboard*2/math.Sqrt(5) <= beamOutboard-yosemune.BeamHalfWidth {
		return fmt.Errorf("beam end projections must reach beyond the beam A and nose cutoffs")
	}
	if p.RafterHousingDepth <= p.FitClearance || p.RafterHousingDepth >= 3*p.HipBackingDrop {
		return fmt.Errorf("rafter housing depth must exceed the fit and stop at the hip backing")
	}
	if p.CommonRafterDrop >= yosemune.BeamHalfWidth-yosemune.HipHalfWidth/math.Sqrt2 ||
		seatDepth <= noseBearingStep || p.HipInboard <= 3*seatDepth {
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

func (p Params) validateEavesSeats(seat r3.Frame) error {
	center := seat.Origin().X
	mortiseRoof := yosemune.BeamDepth + (-mortiseHalfX-mortiseHalfY-2*center)/4
	if p.PostMortiseDepth+p.FitClearance >= mortiseRoof {
		return fmt.Errorf("post mortise must stop below beam A's hip bearing")
	}

	// The nose's low-X neck corner at the shoulder is the lowest point of its tongue's upper face.
	heelX := -tongueNeck / 2.0
	heelY := -(yosemune.BeamHalfWidth - housingInset + p.FitClearance)
	noseTongueTop := yosemune.BeamDepth + (heelX+heelY-2*center)/4 - noseBearingStep/seat.V().Z
	if yosemune.BeamDepth-p.DovetailDepth+p.FitClearance >= noseTongueTop {
		return fmt.Errorf("dovetail depth must leave a full neck below the nose bearing")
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
	if err := p.validateEavesSeats(seat); err != nil {
		return nil, err
	}
	if err := p.validateHipCoverage(stock, seat, seatDepth); err != nil {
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
	e.beamA, err = b.extendEavesEnd(e.beamA, p, true)
	if err != nil {
		return nil, fmt.Errorf("beam A end projection: %w", err)
	}
	e.nose, err = b.extendEavesEnd(e.nose, p, false)
	if err != nil {
		return nil, fmt.Errorf("nose beam end projection: %w", err)
	}
	noseSeat, err := yosemune.HipFrame(seat.Origin().Sub(seat.V().Scale(noseBearingStep)))
	if err != nil {
		return nil, err
	}
	for _, bearing := range []struct {
		beam **decad.Body
		seat r3.Frame
	}{{&e.beamA, seat}, {&e.beamB, seat}, {&e.nose, noseSeat}} {
		out, sk, err := yosemune.CutHipBearing(ctx, doc, *bearing.beam, bearing.seat, p.FitClearance)
		if err != nil {
			return nil, err
		}
		b.sketches = append(b.sketches, sk)
		*bearing.beam = out
	}
	hip, err := b.hip(stock, seat, seatDepth, p.FitClearance)
	if err != nil {
		return nil, err
	}
	model := &Assembly{BeamA: e.beamA, BeamB: e.beamB, Nose: e.nose}
	for i, rafter := range []yosemune.JackRafter{
		{Station: p.BeamARafterStation, Outboard: p.SideRafterOutboard},
		{RisesX: true, Station: p.BeamBRafterStation, Outboard: p.SideRafterOutboard},
	} {
		rafter.Drop, rafter.Clearance = p.CommonRafterDrop, p.FitClearance
		part, err := b.fitRafter(rafter, p.RafterHousingDepth)
		if err != nil {
			return nil, fmt.Errorf("jack rafter %d: %w", i+1, err)
		}
		model.Rafters[i] = part
		hip, err = b.cutHipRafterHousing(hip, rafter, p.RafterHousingDepth)
		if err != nil {
			return nil, fmt.Errorf("hip housing for jack rafter %d: %w", i+1, err)
		}
	}
	model.Hip = hip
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

func (p Params) validateHipCoverage(stock yosemune.HipStock, seat r3.Frame, seatDepth float64) error {
	underside := seat.Origin().Add(seat.V().Scale(p.FitClearance/seat.V().Z - seatDepth))
	ridge := hipNoseRidge(seat, underside, stock)
	gap := p.FitClearance
	// At the cheek, the lower corner of the outer shoulder is the first point the fascia can clip.
	edge := underside.Add(seat.U().Scale(yosemune.HipHalfWidth))
	shoulderStation := (-yosemune.BeamHalfWidth - gap - edge.Y) / seat.N().Y
	shoulder := edge.Add(seat.N().Scale(shoulderStation))
	if 2*(shoulder.X-ridge.X)+shoulder.Z-ridge.Z <= gap*math.Sqrt(5) {
		return fmt.Errorf("hip outboard stock must cover the outer bearing shoulder")
	}
	sideDistance := (yosemune.HipHalfWidth - p.RafterHousingDepth) * math.Sqrt2
	for _, station := range []float64{p.BeamARafterStation, p.BeamBRafterStation} {
		// Each coordinate increases across the head and from its underside to its crown.
		// Swapping X and Y gives the same limits on the other side of the hip.
		for _, point := range []struct{ width, depth float64 }{
			{-yosemune.RafterHalfWidth - gap, -gap},
			{yosemune.RafterHalfWidth + gap, yosemune.RafterDepth + gap},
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
	origin := seat.Origin().Add(seat.V().Scale(gap/seat.V().Z - seatDepth))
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
	// The inside beam faces terminate the horizontal ramp in a V.
	inner := yosemune.BeamHalfWidth + gap
	openCorner, err := b.box(inner, inner, -reach, reach, reach, 2*reach)
	if err != nil {
		return nil, fmt.Errorf("make inboard quadrant for hip shoulder: %w", err)
	}
	shoulder, err = decad.Cut(shoulder, openCorner).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("stop hip shoulder at the inner beam faces: %w", err)
	}
	shoulder, err = b.stepHipShoulder(shoulder, underside, seatDepth, gap, reach)
	if err != nil {
		return nil, fmt.Errorf("form the lower nose bearing on the hip: %w", err)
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

func (b *builder) stepHipShoulder(tool *decad.Body, frame r3.Frame, seatDepth, gap, reach float64) (*decad.Body, error) {
	start := frame.Origin().Sub(frame.N().Scale(reach))
	sliceFrame, err := r3.NewFrame(start, frame.U(), frame.V())
	if err != nil {
		return nil, err
	}
	// The strip removes the top of the shoulder tool wherever the nose will support the hip.
	slice, err := b.prism(sliceFrame, -reach, seatDepth-noseBearingStep, 2*reach, reach, 2*reach)
	if err != nil {
		return nil, err
	}
	half := yosemune.BeamHalfWidth - gap
	noseShoulder := yosemune.BeamHalfWidth - housingInset + 2*gap
	zone, err := b.box(-half, -reach, -reach, 2*half, reach-noseShoulder, 2*reach)
	if err != nil {
		return nil, err
	}
	ledge, err := decad.Intersect(slice, zone).Do(b.ctx)
	if err != nil {
		return nil, err
	}
	return decad.Cut(tool, ledge).Do(b.ctx)
}
