package nandgate

import (
	"context"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

// Band is one fitted rubber band. A band is drawn in the pictures only: it is no part of an assembly.
type Band struct {
	From, To r3.Vec  // the middles of the two shafts it runs round, at the band's height
	Radius   float64 // the radius of the thicker shaft
}

const (
	bandThick = 1.0 // a band's section, as drawn
	bandTall  = 1.0
)

// leverShaft is the lower end of the straight shaft of the lever's band pin. Its upper end is where the pin's root begins.
const leverShaft = bandLow + 0.4 + bandRim - bandPin

// ReturnBand is the return band of the gate ModulePlacements places: from the pin under the lever's free end to the band
// pin on that side.
func ReturnBand(g Gate, out Lane) Band {
	side := -float64(out)
	// The band lies halfway up the height both straight shafts share.
	low := math.Max(wallTop+pressGap+bandPinLow, leverShaft)
	z := (low + math.Min(wallTop+pressGap+bandPinHigh, leverZ-pinRoot)) / 2
	return Band{
		From:   r3.Vec{X: pivotX + armOut*math.Sin(leverTurn(g.Lever)), Y: side * armOut * math.Cos(leverTurn(g.Lever)), Z: z},
		To:     r3.Vec{X: bandX, Y: side * bandY, Z: z},
		Radius: bandPinR,
	}
}

// ButtonBand is the band of the latch LatchPlacements places: from the post under the button to the band pin on its base.
func ButtonBand(l Latch) Band {
	x, y, z := latchLug-nextX, laneA+returnY, anchorTop+pressGap+(bandPinLow+bandPinHigh)/2
	return Band{From: r3.Vec{X: x + returnX + l.Press, Y: y, Z: z}, To: r3.Vec{X: x + anchorX, Y: y, Z: z}, Radius: returnR}
}

// Build builds the band as a loop round both shafts.
func (b Band) Build(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	d := b.To.Sub(b.From)
	loop := func(r float64) []vertex {
		o := box(-r, -r, d.Len()+r, r)
		for i := range o {
			o[i].r = r - 0.05
		}
		return o
	}
	inner := b.Radius + 0.05
	body, err := shape{name: "band", from: -bandTall / 2, to: bandTall / 2, outlines: allRounded(loop(inner + bandThick)),
		holes: allRounded(loop(inner))}.body(ctx, doc)
	if err != nil {
		return nil, err
	}
	return b.place(ctx, body)
}

// place moves a loop drawn along X from the origin to the band's place.
func (b Band) place(ctx context.Context, body *decad.Body) (*decad.Body, error) {
	d := b.To.Sub(b.From)
	turn, err := r3.Rotation(r3.Vec{Z: 1}, units.Radians(math.Atan2(d.Y, d.X)))
	if err != nil {
		return nil, err
	}
	place, err := turn.Then(shiftBy(b.From.X, b.From.Y, b.From.Z))
	if err != nil {
		return nil, err
	}
	return decad.Transform(body, place).Do(ctx)
}
