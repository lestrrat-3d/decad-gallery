package nandgate

import (
	"context"
	"math"

	"github.com/lestrrat-3d/decad"
)

// The rounds at the roots of posts and pins stop runAngle short of lying flat on the host, then run straight and tangent
// to it.
const runAngle = 10 * math.Pi / 180

// A band pin holds one end of a rubber band on a base. It is a round pin with a flat head, and a blade below it that is
// pressed into a slot in the base. The blade is long in the direction the band pulls, and thin across it, so that the
// base keeps 2 mm of wall beside the slot where the wall is narrow. The pin prints standing on its head.
const (
	bandPinR    = 2.0 // the shaft the band runs round
	bandPinHead = 3.0
	bandPinFoot = 2.7                          // the shoulder that stands on the base
	bandPinLow  = 0.2 + bandPinFoot - bandPinR // the straight shaft's lower end, above the shoulder's underside
	bandPinHigh = 4.0                          // and its upper end: two bands of 1.1 lie on it one above the other
	bandPinTop  = bandPinHigh + 1.4

	bladeX    = 2.5 // half the blade along the band's pull
	bladeY    = 0.9 // and across it
	bladeDeep = 4.95
	pressGap  = 0.05 // the press fit, on every side
	bladeGrow = 0.0  // added to the blade alone, on every side: it tightens a loose pin without a new base
	bladeSlot = bladeDeep + 2*pressGap
)

// BandPin builds one band pin with its shoulder at z = 0 and its axis at the origin.
func BandPin(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	body, err := turned{"pin", 0, 0, []step{line(0, 0), line(bandPinFoot, 0), line(bandPinFoot, 0.2), line(bandPinR, bandPinLow), line(bandPinR, bandPinHigh),
		line(bandPinHead, bandPinHigh+1), line(bandPinHead, bandPinTop), line(0, bandPinTop)}}.body(ctx, doc)
	if err != nil {
		return nil, err
	}
	return shape{name: "blade", from: -bladeDeep, to: 0.15, outlines: allRounded(blade(0, 0, bladeGrow))}.join(ctx, doc, body)
}

// blade is the outline of a band pin's blade at (x, y), or of its slot when grown by the fit.
func blade(x, y, by float64) []vertex {
	o := box(x-bladeX-by, y-bladeY-by, x+bladeX+by, y+bladeY+by)
	for i := range o {
		o[i].r = bladeY - 0.1
	}
	return o
}

// bandSlots is the cut that takes a band pin's blade at each place, in a base whose face is at height top.
func bandSlots(top float64, at ...vertex) shape {
	var outlines [][]step
	for _, p := range at {
		outlines = append(outlines, rounded(blade(p.x, p.y, pressGap)))
	}
	return shape{name: "band pin slots", from: top - bladeSlot, to: top + 1, outlines: outlines}
}
