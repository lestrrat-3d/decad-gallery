package yosemunetwist

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/yosemune"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

type hipParams struct {
	depth       float64
	backingDrop float64
	outboard    float64
	inboard     float64
	rafterDrop  float64
}

type frameWithHip struct {
	frameMembers
	hip          *decad.Body
	hipUnderside r3.Frame
}

func (b *builder) buildFrameWithHip(lap lapParams, p hipParams) (frameWithHip, error) {
	var result frameWithHip
	stock := yosemune.HipStock{
		Depth: p.depth, BackingDrop: p.backingDrop,
		Outboard: p.outboard, Inboard: p.inboard,
	}
	if err := stock.Validate(); err != nil {
		return result, fmt.Errorf("validate hip stock: %w", err)
	}
	if !(p.rafterDrop > 0 && p.rafterDrop < 60-45/math.Sqrt2) ||
		math.IsInf(p.rafterDrop, 0) || math.IsNaN(p.rafterDrop) {
		return result, fmt.Errorf("rafter drop must be finite and in (0, %g), got %g", 60-45/math.Sqrt2, p.rafterDrop)
	}
	q := p.depth - p.backingDrop - 55*math.Sqrt(10)/3
	if !(q > 0) || math.IsInf(q, 0) || math.IsNaN(q) {
		return result, fmt.Errorf("hip bearing depth Q must be positive and finite, got %g", q)
	}

	frame, err := b.buildFrame(lap)
	if err != nil {
		return result, fmt.Errorf("build crossing frame: %w", err)
	}
	result.frameMembers = frame
	clearance := lap.clearance
	c := -60 + 2*p.rafterDrop + 45/math.Sqrt2
	seat, err := yosemune.HipFrame(r3.Vec{X: c, Y: c, Z: 160})
	if err != nil {
		return result, fmt.Errorf("place hip seat: %w", err)
	}
	for _, host := range []*decad.Body{frame.beamA, frame.beamB} {
		cut, sketch, err := yosemune.CutHipBearing(b.ctx, b.doc, host, seat, clearance)
		if err != nil {
			return result, fmt.Errorf("cut hip bearing: %w", err)
		}
		b.sketches = append(b.sketches, sketch)
		if host == frame.beamA {
			result.beamA = cut
		} else {
			result.beamB = cut
		}
	}
	// Keep the post and all uncut beam details from the shared frame fixture.
	result.cornerPost = frame.cornerPost

	v := seat.V()
	undersideOrigin := seat.Origin().Add(v.Scale(clearance/v.Z - q))
	underside, err := yosemune.HipFrame(undersideOrigin)
	if err != nil {
		return result, fmt.Errorf("place hip underside: %w", err)
	}
	hip, hipSketch, err := yosemune.BuildHipStock(b.ctx, b.doc, stock, undersideOrigin)
	if err != nil {
		return result, fmt.Errorf("build hip stock: %w", err)
	}
	b.sketches = append(b.sketches, hipSketch)
	shoulders, shoulderSketch, err := yosemune.HipShoulderTool(
		b.ctx, b.doc, underside, p.outboard, q,
	)
	if err != nil {
		return result, fmt.Errorf("build hip shoulder tool: %w", err)
	}
	b.sketches = append(b.sketches, shoulderSketch)
	span := p.outboard + p.inboard + p.depth + 160
	outer, err := b.box(-span, -span, -span,
		span-60-clearance, span-60-clearance, 2*span)
	if err != nil {
		return result, fmt.Errorf("build outer shoulder region: %w", err)
	}
	inner, err := b.box(60+clearance, 60+clearance, -span, span, span, 2*span)
	if err != nil {
		return result, fmt.Errorf("build inner shoulder region: %w", err)
	}
	shoulders, err = decad.Cut(shoulders, outer).Do(b.ctx)
	if err != nil {
		return result, fmt.Errorf("remove outer shoulder region: %w", err)
	}
	shoulders, err = decad.Cut(shoulders, inner).Do(b.ctx)
	if err != nil {
		return result, fmt.Errorf("remove inner shoulder region: %w", err)
	}
	hip, err = decad.Cut(hip, shoulders).Do(b.ctx)
	if err != nil {
		return result, fmt.Errorf("cut hip shoulders: %w", err)
	}

	// The vertical post opening has one fit gap on all four sides.
	postPassageFrame, err := r3.NewFrame(
		r3.Vec{X: -15 - clearance, Y: -15 - clearance, Z: -span},
		r3.Vec{X: 1}, r3.Vec{Y: 1},
	)
	if err != nil {
		return result, fmt.Errorf("place corner-post passage: %w", err)
	}
	passage, err := b.prism(postPassageFrame, 0, 0, 30+2*clearance, 30+2*clearance, 2*span)
	if err != nil {
		return result, fmt.Errorf("build corner-post passage: %w", err)
	}
	hip, err = decad.Cut(hip, passage).Do(b.ctx)
	if err != nil {
		return result, fmt.Errorf("cut corner-post passage: %w", err)
	}

	// Trim the post crown to the two backed flank planes through the same point, pulled in by the clearance.
	// One tool removes both flanks: the two planes meet on the post's side face, so a second Cut would pass through
	// the corner the first one left there, which Decad cannot decide.
	ridge := undersideOrigin.Add(v.Scale(p.depth - clearance*math.Sqrt(10)/3))
	cutter, err := b.crownCutter(ridge, seat, span)
	if err != nil {
		return result, fmt.Errorf("build post crown cutter: %w", err)
	}
	post, err := decad.Cut(result.cornerPost, cutter).Do(b.ctx)
	if err != nil {
		return result, fmt.Errorf("trim post crown: %w", err)
	}
	result.cornerPost = post
	result.hip = hip
	result.hipUnderside = underside
	return result, nil
}

// crownCutter is the space above the two crown flanks, which fall 1 in 3 to either side of the ridge along seat's N.
// It reaches span to either side of the ridge, above it and along it.
func (b *builder) crownCutter(ridge r3.Vec, seat r3.Frame, span float64) (*decad.Body, error) {
	frame, err := r3.NewFrame(ridge.Sub(seat.N().Scale(span)), seat.U(), seat.V())
	if err != nil {
		return nil, fmt.Errorf("place post crown cutter: %w", err)
	}
	section, err := yosemune.SectionSketch(frame)
	if err != nil {
		return nil, err
	}
	corners := [][2]float64{{-span, -span / 3}, {0, 0}, {span, -span / 3}, {span, span}, {-span, span}}
	points := make([]*sketch.Point, len(corners))
	for i, c := range corners {
		points[i] = section.CreatePoint(c[0], c[1])
		section.AddConstraint(
			sketch.NewHorizontalDistance(section.Origin(), points[i], c[0]),
			sketch.NewVerticalDistance(section.Origin(), points[i], c[1]),
		)
	}
	for i := range points {
		section.CreateLine(points[i], points[(i+1)%len(points)])
	}
	b.sketches = append(b.sketches, section)
	return yosemune.ExtrudeSection(b.ctx, b.doc, section, 2*span)
}
