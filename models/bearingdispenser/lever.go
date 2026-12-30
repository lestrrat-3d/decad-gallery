package bearingdispenser

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/fastenertool"
	"github.com/lestrrat-3d/r3"
)

const (
	leverZ         = (SlotHeight - LeverThickness) / 2
	leverBore      = 2.8
	leverBoreChamf = 0.7
)

// leverOutline is the left lever at rest, relative to its pivot: a hub, the round nose that pushes the bearing, the
// handle that sticks out of the dispenser's side, and behind the pivot the tail the rubber band hooks on.
func leverOutline(d Dimensions) []edge {
	const (
		noseX, noseY    = -7.283, 3.350
		hub, neck       = 4.8, 1.0
		handleRear      = 9.35
		endRound, blend = 2.5, 1.5
		tail, tailX     = 1.75, 4.25
	)
	hf, l := d.HandleY, d.LeverEnd
	degrees := func(x, y float64) float64 { return math.Atan2(y, x) * 180 / math.Pi }
	// The fillet between hub and nose touches both: it lies hub+neck from the pivot and noseRadius+neck from the nose.
	span := math.Hypot(noseX, noseY)
	ra, rb := hub+neck, noseRadius+neck
	along := (ra*ra - rb*rb + span*span) / (2 * span)
	off := math.Sqrt(ra*ra - along*along)
	ux, uy := noseX/span, noseY/span
	nx, ny := along*ux-off*uy, along*uy+off*ux
	// The tail's inner root touches the hub.
	tailY := math.Sqrt((hub+tail)*(hub+tail) - tailX*tailX)
	// The fillet from the nose to the handle's front edge touches both.
	reach, rise := noseRadius+blend, noseY+blend-hf
	fx := noseX - math.Sqrt(reach*reach-rise*rise)
	fy := hf - blend
	b := degrees(fx-noseX, fy-noseY)
	turn := math.Atan2(handleRear-4.8, -4.2+8)
	tailRound := -4.2 + 0.8*math.Tan(turn/2)
	return []edge{
		arc(0, 0, hub, degrees(tailX, tailY), true),
		arc(nx, ny, neck, degrees(-nx, -ny), false),
		arc(noseX, noseY, noseRadius, degrees(nx-noseX, ny-noseY), true),
		arc(fx, fy, blend, b+180, false),
		line(fx, hf),
		arc(-l+endRound, hf+endRound, endRound, 270, true),
		line(-l, hf+endRound),
		arc(-l+endRound, handleRear-endRound, endRound, 180, true),
		line(-l+endRound, handleRear),
		line(-8, handleRear),
		// A 0.8 round at (-4.2, 4.8), where the tail's root turns about 50 degrees.
		arc(tailRound, 4.8+0.8, 0.8, 270-turn*180/math.Pi, false),
		line(tailRound, 4.8),
		arc(-2.75, 6.55, tail, 270, false),
		line(-1, 6.55),
		arc(-1.6, 8.8, 0.6, 0, false),
		line(-1.6, 9.4),
		arc(-2.2, 10.2, 0.8, 270, true),
		line(-2.2, 11),
		arc(1.5, 10, 1, 90, true),
		line(2.5, 10),
		arc(tailX, tailY, tail, 180, false),
	}
}

// lever builds the left lever in its place. The right lever is the same part turned over.
func (b *builder) lever(d Dimensions) (*decad.Body, error) {
	edges := leverOutline(d)
	for i := range edges {
		edges[i].at.x, edges[i].at.y = edges[i].at.x+PivotX, edges[i].at.y+d.PivotY
		if edges[i].arc {
			edges[i].c.x, edges[i].c.y = edges[i].c.x+PivotX, edges[i].c.y+d.PivotY
		}
	}
	lever, err := b.prism(leverZ, leverZ+LeverThickness, edges)
	if err != nil {
		return nil, fmt.Errorf("lever outline: %w", err)
	}
	frame, err := r3.NewFrame(r3.Vec{X: PivotX, Y: d.PivotY}, r3.Vec{Z: 1}, r3.Vec{X: 1})
	if err != nil {
		return nil, err
	}
	// Both ends of the bore are chamfered to clear the collar's foot, whichever way up the lever goes.
	near, far := leverZ+leverBoreChamf, leverZ+LeverThickness-leverBoreChamf
	const over = 0.5
	wide := leverBore + leverBoreChamf + over
	bore, s, err := fastenertool.RoundedRevolve(b.ctx, b.doc, frame, [][2]float64{{leverZ - over, 0},
		{leverZ - over, wide}, {near, leverBore}, {far, leverBore}, {leverZ + LeverThickness + over, wide},
		{leverZ + LeverThickness + over, 0}})
	if err != nil {
		return nil, fmt.Errorf("lever bore: %w", err)
	}
	b.sketches = append(b.sketches, s)
	out, err := decad.Cut(lever, bore).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("cut lever bore: %w", err)
	}
	return out, nil
}
