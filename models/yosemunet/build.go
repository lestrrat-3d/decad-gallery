// Package yosemunet builds the timber hip-roof corner with a T-shaped joint.
package yosemunet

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
	tenonDepth   = 115
	tenonStep    = 15
	tenonLeft    = -15
	wedgeLength  = 60
	wedgeInsert  = 20

	beamHalfWidth   = yosemune.BeamHalfWidth
	beamDepth       = yosemune.BeamDepth
	hipHalfWidth    = yosemune.HipHalfWidth
	rafterHalfWidth = yosemune.RafterHalfWidth
	rafterDepth     = yosemune.RafterDepth
	tightGap        = yosemune.TightGap
)

// Params contains the gallery's stock cutoffs, joinery layout inputs, and fit, in millimeters.
// The stock widths, pitches, and dimensioned portions of the joints are fixed by the source.
type Params struct {
	BeamALength, BeamBInboard             float64
	HipDepth, HipBackingDrop              float64
	HipOutboard, HipInboard               float64
	EndRafterOutboard, SideRafterOutboard float64
	SideRafterStation, CommonRafterDrop   float64
	WedgeLength, WedgeInsertion           float64
	BeamHousingInset, PostMortiseDepth    float64
	FitClearance                          float64
}

// DefaultParams returns dimensions for the gallery demonstrator where the book leaves an input open.
func DefaultParams() Params {
	return Params{
		BeamALength: 230, BeamBInboard: 230,
		HipDepth: 90, HipBackingDrop: 6, HipOutboard: 290, HipInboard: 240,
		EndRafterOutboard: 185, SideRafterOutboard: 125,
		SideRafterStation: -beamHalfWidth + hipHalfWidth*math.Sqrt2 + rafterHalfWidth,
		WedgeLength:       wedgeLength, WedgeInsertion: wedgeInsert,
		CommonRafterDrop: 20, BeamHousingInset: 15, PostMortiseDepth: 40, FitClearance: .25,
	}
}

// Assembly contains the timbers in their assembled positions.
type Assembly struct {
	BeamA, BeamB, Hip, EndRafter, SideRafter *decad.Body
	Wedge                                    *decad.Body
	Sketches                                 []*sketch.Sketch
}

type builder struct {
	ctx      context.Context
	doc      *decad.Document
	sketches []*sketch.Sketch
}

type seatLayout struct {
	along, across, up     r3.Vec
	seatOrigin, underside r3.Vec
	depth, c, d, e        float64
}

func layoutSeat(p Params) seatLayout {
	along := r3.Vec{X: 2.0 / 3, Y: 2.0 / 3, Z: 1.0 / 3}
	across := r3.Vec{X: -math.Sqrt2 / 2, Y: math.Sqrt2 / 2}
	up := along.Cross(across)
	depth := p.HipDepth - p.HipBackingDrop - rafterDepth*math.Sqrt(10)/3
	center := -beamHalfWidth + 2*p.CommonRafterDrop + hipHalfWidth/math.Sqrt2
	seatOrigin := r3.Vec{X: center, Y: center, Z: beamDepth}
	// The same translation lifts the horizontal ramp by the caller's gap.
	underside := seatOrigin.Add(up.Scale(p.FitClearance/up.Z - depth))
	d := 3 * p.CommonRafterDrop
	e := d + 3*hipHalfWidth/math.Sqrt2
	return seatLayout{along, across, up, seatOrigin, underside, depth, 3 * depth, d, e}
}

func (p Params) validate(seat seatLayout) error {
	for _, value := range []float64{
		p.BeamALength, p.BeamBInboard, p.HipDepth, p.HipBackingDrop, p.HipOutboard, p.HipInboard,
		p.EndRafterOutboard, p.SideRafterOutboard, p.SideRafterStation, p.CommonRafterDrop,
		p.BeamHousingInset, p.PostMortiseDepth, p.FitClearance, p.WedgeLength, p.WedgeInsertion,
	} {
		if !(value > 0) || math.IsInf(value, 0) {
			return fmt.Errorf("all stock, layout and clearance inputs must be positive and finite")
		}
	}
	if p.FitClearance < tightGap || p.FitClearance >= 1 {
		return fmt.Errorf("fit clearance must be at least %.2f mm and below 1 mm", tightGap)
	}
	if p.CommonRafterDrop >= beamHalfWidth-hipHalfWidth/math.Sqrt2 {
		return fmt.Errorf("common rafter drop leaves no room for both hip sides at the top layout lines")
	}
	if p.BeamHousingInset <= p.FitClearance || p.BeamHousingInset >= tenonDepth/2 ||
		p.PostMortiseDepth+p.FitClearance >= beamDepth/2-tenonStep {
		return fmt.Errorf("crossing housing or post mortise reaches outside its available stock")
	}
	if p.BeamALength <= p.BeamHousingInset {
		return fmt.Errorf("beam A stock must extend past beam B's inner face")
	}
	if p.SideRafterStation < -beamHalfWidth+hipHalfWidth*math.Sqrt2+rafterHalfWidth ||
		p.SideRafterStation+rafterHalfWidth >= p.BeamBInboard {
		return fmt.Errorf("the side rafter station must lie between the hip band and the inboard end of beam B")
	}
	if seat.depth <= 0 || p.HipOutboard <= seat.e+p.BeamHousingInset ||
		p.HipInboard <= seat.c ||
		p.EndRafterOutboard*2/math.Sqrt(5) <= beamOutboard-beamHalfWidth {
		return fmt.Errorf("hip or end rafter stock does not cover its seat")
	}
	tipY := p.tenonTip()
	wedgeTip := -beamHalfWidth + p.WedgeInsertion
	if wedgeTip-p.WedgeLength >= min(-beamHalfWidth, tipY)-p.FitClearance ||
		wedgeTip <= max(-beamHalfWidth, tipY)+p.FitClearance ||
		wedgeTip+p.FitClearance >= tipY+tenonDepth-tenonStep {
		return fmt.Errorf("the wedge must cross the outside face and fit within the narrow tenon")
	}
	if tipY < -beamHalfWidth {
		// The uncut outboard hip is lowest over the outer tenon tip within its strip.
		// Include the clearance beside the hip because the nearest point can lie on its edge.
		y := math.Max(tipY, tenonLeft-(hipHalfWidth+p.FitClearance)*math.Sqrt2)
		tip := r3.Vec{X: tenonLeft, Y: y, Z: beamDepth/2 + tenonStep}
		if tip.Sub(seat.underside).Dot(seat.up) > -p.FitClearance {
			return fmt.Errorf("hip stock is too deep to clear the protruding tenon")
		}
	}
	for _, station := range []float64{0, p.SideRafterStation} {
		// Swapping X and Y leaves the projection onto the hip's axis unchanged.
		// The lower outboard and upper inboard vertices bound the whole head.
		widthSide := (hipHalfWidth + p.FitClearance) * math.Sqrt2
		for _, point := range []struct{ width, depth float64 }{{-rafterHalfWidth, 0}, {rafterHalfWidth, rafterDepth}} {
			x := station + point.width
			y := x - widthSide
			z := beamDepth - p.CommonRafterDrop + (y+beamHalfWidth)/2 + math.Sqrt(5)*point.depth/2
			offset := r3.NewVec(x, y, z).Sub(seat.underside)
			if offset.X+offset.Y < -4*p.HipOutboard/3 || offset.Dot(seat.along) > p.HipInboard {
				return fmt.Errorf("hip stock must cover the rafter head at station %g mm", station)
			}
		}
	}
	return yosemune.HipStock{
		Depth: p.HipDepth, BackingDrop: p.HipBackingDrop, Outboard: p.HipOutboard, Inboard: p.HipInboard,
	}.Validate()
}

// Build constructs the T-shaped corner. The context and document must be non-nil.
func Build(ctx context.Context, doc *decad.Document, p Params) (*Assembly, error) {
	if ctx == nil || doc == nil {
		return nil, fmt.Errorf("yosemune: context and document are required")
	}
	seat := layoutSeat(p)
	if err := p.validate(seat); err != nil {
		return nil, fmt.Errorf("yosemune: %w", err)
	}
	b := builder{ctx: ctx, doc: doc}
	a, err := b.beamA(p)
	if err != nil {
		return nil, fmt.Errorf("beam A: %w", err)
	}
	a, wedge, err := b.fitWedge(a, p)
	if err != nil {
		return nil, fmt.Errorf("beam A wedge: %w", err)
	}
	through, err := b.beamB(p)
	if err != nil {
		return nil, fmt.Errorf("beam B: %w", err)
	}
	a, err = b.cutHipSeat(a, seat, p.FitClearance)
	if err != nil {
		return nil, fmt.Errorf("beam A hip seat: %w", err)
	}
	through, err = b.cutBeamBRoofSeats(through, p, seat)
	if err != nil {
		return nil, fmt.Errorf("beam B roof seats: %w", err)
	}
	hip, err := b.hip(p, seat)
	if err != nil {
		return nil, fmt.Errorf("hip: %w", err)
	}
	end, endSketches, err := yosemune.BuildJackRafter(ctx, doc,
		yosemune.JackRafter{Drop: p.CommonRafterDrop, Outboard: p.EndRafterOutboard, Clearance: p.FitClearance, RisesX: true})
	if err != nil {
		return nil, fmt.Errorf("end rafter: %w", err)
	}
	side, sideSketches, err := yosemune.BuildJackRafter(ctx, doc, yosemune.JackRafter{
		Station: p.SideRafterStation, Drop: p.CommonRafterDrop, Outboard: p.SideRafterOutboard, Clearance: p.FitClearance,
	})
	if err != nil {
		return nil, fmt.Errorf("side rafter: %w", err)
	}
	for _, group := range []struct {
		name   string
		bodies []*decad.Body
	}{
		{"Eaves Beams", []*decad.Body{a, through}},
		{"Locking Wedge", []*decad.Body{wedge}},
		{"Hip Rafter", []*decad.Body{hip}},
		{"Jack Rafters", []*decad.Body{end, side}},
	} {
		container, err := doc.Root().ChildNamed(group.name)
		if err != nil {
			return nil, err
		}
		for _, part := range group.bodies {
			if err := container.AddBody(part); err != nil {
				return nil, fmt.Errorf("place %s body: %w", group.name, err)
			}
		}
	}
	b.sketches = append(b.sketches, endSketches...)
	b.sketches = append(b.sketches, sideSketches...)
	return &Assembly{
		BeamA: a, BeamB: through, Hip: hip, EndRafter: end, SideRafter: side, Wedge: wedge, Sketches: b.sketches,
	}, nil
}

func (b *builder) prism(frame r3.Frame, x, y, width, height, distance float64) (*decad.Body, error) {
	body, sk, err := yosemune.RectangularPrism(b.ctx, b.doc, frame, x, y, width, height, distance)
	if err != nil {
		return nil, err
	}
	b.sketches = append(b.sketches, sk)
	return body, nil
}

func (b *builder) box(x, y, z, width, run, height float64) (*decad.Body, error) {
	frame, err := r3.NewFrame(r3.Vec{X: x, Y: y, Z: z}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	if err != nil {
		return nil, err
	}
	return b.prism(frame, 0, 0, width, run, height)
}
