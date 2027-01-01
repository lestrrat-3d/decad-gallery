package bearingdispenser

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
)

const (
	leverZ         = (SlotHeight - LeverThickness) / 2
	leverBore      = 2.8
	leverBoreChamf = 0.7
	// noseX and noseY are the centre of the nose that pushes the bearing, from the pivot.
	noseX, noseY = -7.283, 3.350
	handleRear   = 9.35
)

func degrees(x, y float64) float64 { return math.Atan2(y, x) * 180 / math.Pi }

// leverOutline is the left lever at rest, relative to its pivot: a hub, the round nose with the bump that pushes the
// bearing, the handle that sticks out of the dispenser's side, and behind the pivot the tail that holds the rubber band.
func leverOutline(d Dimensions) []edge {
	const (
		hub, neck = 4.8, 1.0
		endRound  = 2.5
	)
	hf, l := d.HandleY, d.LeverEnd
	// The fillet between hub and nose touches both: it lies hub+neck from the pivot and noseRadius+neck from the nose.
	span := math.Hypot(noseX, noseY)
	ra, rb := hub+neck, noseRadius+neck
	along := (ra*ra - rb*rb + span*span) / (2 * span)
	off := math.Sqrt(ra*ra - along*along)
	ux, uy := noseX/span, noseY/span
	nx, ny := along*ux-off*uy, along*uy+off*ux
	// The tail's inner root touches the hub.
	const tail, tailX = 1.75, 4.25
	tailY := math.Sqrt((hub+tail)*(hub+tail) - tailX*tailX)
	out := []edge{
		arc(0, 0, hub, degrees(tailX, tailY), true),
		arc(nx, ny, neck, degrees(-nx, -ny), false),
		arc(noseX, noseY, noseRadius, degrees(nx-noseX, ny-noseY), true),
	}
	out = append(out, noseFront(hf, d.LeverBump)...)
	out = append(out,
		arc(-l+endRound, hf+endRound, endRound, 270, true),
		line(-l, hf+endRound),
		arc(-l+endRound, handleRear-endRound, endRound, 180, true),
		line(-l+endRound, handleRear))
	out = append(out, bandSlot()...)
	return append(out, line(2.5, 10), arc(tailX, tailY, tail, 180, false))
}

// noseFront runs from the end of the nose's arc to the handle's front edge at y = hf. The bump is a second round that
// stands bump beyond the nose, straight ahead at the end of the stroke, with a flat flank back to the nose. A fillet
// joins it to the handle. A higher bump is narrower: its radius is such that it always turns the same way off the nose,
// so the fillet meets the bump at every height.
func noseFront(hf, bump float64) []edge {
	const blend, narrowing = 1.5, 1.25
	radius := noseRadius - narrowing*bump
	ahead := 1.5*math.Pi - swing // the way the bump points
	sin, cos := math.Sincos(ahead)
	reach := noseRadius + bump - radius
	cx, cy := noseX+reach*cos, noseY+reach*sin
	y := hf - blend
	x := cx - math.Sqrt((radius+blend)*(radius+blend)-(y-cy)*(y-cy))
	var out []edge
	if bump > 0 {
		flank := (ahead + math.Acos(narrowing/(1+narrowing))) * 180 / math.Pi
		out = append(out, edge{at: arc(noseX, noseY, noseRadius, flank, true).at}, arc(cx, cy, radius, flank, true))
	}
	return append(out, arc(x, y, blend, degrees(cx-x, cy-y), false), line(x, hf))
}

// bandSlot is the tail's outline from the handle's rear edge to the tail's inner side: a narrow mouth that leads into
// a slanted, round-ended slot where the rubber band sits, then the tail's own corners.
func bandSlot() []edge {
	const end, endX, endY = 0.75, -3.25, 8.25 // the slot's round end
	side := end / math.Sqrt2
	var (
		handle = corner{-8, handleRear, 1}
		root   = corner{-5.484, 4.956, 0.5}
		far    = corner{endX + side, endY - side, 0}
		near   = corner{endX - side, endY + side, 0}
		tip    = corner{-5.890, 6.671, 0.2}
		mouth  = corner{-7.554, 9.576, 0.5}
		back   = corner{-6.299, 11, 1.32}
		inside = corner{2.5, 11, 1}
	)
	out := roundCorner(corner{-20, handleRear, 0}, handle, root)
	out = append(out, roundCorner(handle, root, far)...)
	out = append(out, arc(endX, endY, end, -45, false), line(near.x, near.y))
	out = append(out, roundCorner(near, tip, mouth)...)
	out = append(out, roundCorner(tip, mouth, back)...)
	out = append(out, roundCorner(mouth, back, inside)...)
	return append(out, roundCorner(back, inside, corner{2.5, 5, 0})[:1]...)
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
	outline, err := b.flat(leverZ, edges)
	if err != nil {
		return nil, fmt.Errorf("lever outline: %w", err)
	}
	lever, err := b.extrude(outline, LeverThickness, 0)
	if err != nil {
		return nil, fmt.Errorf("extrude lever: %w", err)
	}
	// Both ends of the bore are chamfered to clear the collar's foot, whichever way up the lever goes.
	near, far := leverZ+leverBoreChamf, leverZ+LeverThickness-leverBoreChamf
	const over = 0.5
	wide := leverBore + leverBoreChamf + over
	pivot := r3.Vec{X: PivotX, Y: d.PivotY}
	bore, err := b.draw(pivot, r3.Vec{Z: 1}, r3.Vec{X: 1}, polygon(point{leverZ - over, 0}, point{leverZ - over, wide},
		point{near, leverBore}, point{far, leverBore}, point{leverZ + LeverThickness + over, wide},
		point{leverZ + LeverThickness + over, 0}))
	if err != nil {
		return nil, fmt.Errorf("lever bore: %w", err)
	}
	if lever, err = decad.CutRevolve(lever, bore.sketch, bore.profiles,
		decad.ConstructionAxis{Origin: pivot, Dir: r3.Vec{Z: 1}}, decad.FullRevolution{}).Do(b.ctx); err != nil {
		return nil, fmt.Errorf("cut lever bore: %w", err)
	}
	return lever, nil
}
