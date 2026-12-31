package bearingdispenser

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

// backSlotTop is how far up the back slot runs.
const backSlotTop = 80.0

// lane is the outline of one lane: an octagon with flats square to X and Y, opened to the front by a slot.
func lane(x float64, d Dimensions) []edge {
	h := d.LaneWidth / 2
	c := h * math.Tan(math.Pi/8)
	slot := d.LaneWidth / 4
	// The slot's sides meet the octagon on its front diagonals.
	join := -(h + c - slot)
	front := d.Front - 1
	return polygon(point{x - c, h}, point{x - h, c}, point{x - h, -c}, point{x - slot, join}, point{x - slot, front},
		point{x + slot, front}, point{x + slot, join}, point{x + h, -c}, point{x + h, c}, point{x + c, h})
}

// Sizes of the back slot and of the wall plate that fills it, as half widths about Mid.
const (
	chamberHalf = 16.0  // the slot's wide inner chamber
	mouthHalf   = 13.25 // the slot's mouth
	rebateHalf  = 18.45 // the rail rebates run from here past the body's sides
)

// backSlot is what the wall adapter slides into: a T-shaped slot for its tongue and a rebate down each back edge for
// its rails.
func backSlot(d Dimensions) [][]edge {
	// The back chamfers run on past the back face, so no corner of the tool lies on it. They start 0.55, not 0.5, in
	// front of it: at 0.5 the back face's own 0.5 chamfer passes exactly through two slot corners, which decad cannot
	// verify yet (hq decad plan, row 887). Put them back at 0.5 once decad can.
	y0, y1, end := d.Chamber, d.Chamber+3.7, d.Back+1
	tee := rounded(corner{Mid - chamberHalf, y0, 1}, corner{Mid + chamberHalf, y0, 1}, corner{Mid + chamberHalf, y1, 1},
		corner{Mid + mouthHalf + 0.5, y1, 0},
		corner{Mid + mouthHalf, y1 + 0.5, 0}, corner{Mid + mouthHalf, d.Back - 0.55, 0}, corner{Mid + mouthHalf + 1, d.Back + 0.5, 0},
		corner{Mid + mouthHalf + 1, end, 0}, corner{Mid - mouthHalf - 1, end, 0},
		corner{Mid - mouthHalf - 1, d.Back + 0.5, 0}, corner{Mid - mouthHalf, d.Back - 0.55, 0},
		corner{Mid - mouthHalf, y1 + 0.5, 0},
		corner{Mid - mouthHalf - 0.5, y1, 0}, corner{Mid - chamberHalf, y1, 1})
	out := [][]edge{tee}
	for _, side := range []float64{-1, 1} {
		at := func(u, y, r float64) corner { return corner{Mid + side*u, y, r} }
		const past = 30.0
		out = append(out, rounded(at(rebateHalf, y0, 1), at(past, y0, 0), at(past, end, 0),
			at(rebateHalf-1, end, 0), at(rebateHalf-1, d.Back+0.5, 0), at(rebateHalf, d.Back-0.55, 0)))
	}
	return out
}

// leverSlot is the region at floor level the two levers swing in, with a post left at each outer front corner to
// stop a lever at the end of its stroke and a wall left between the lanes.
func leverSlot(d Dimensions) []edge {
	half := d.LaneWidth/2 + 0.1
	sin, cos := math.Sincos(swing)
	stop := func(x float64) float64 { return d.PivotY + (d.HandleY+(x-PivotX)*sin)/cos }
	out := d.Outer + 1
	front, rear, bay, wall := d.Front-1, d.PivotY+9.55, d.PivotY+11.7, d.PivotY-5.2
	// The post's inner tip is blunted with a flat 0.8 long.
	tipLow, tipOut := stop(-half)-1.153, stop(-half)-0.876
	mirror := func(x float64) float64 { return Pitch - x }
	return rounded(
		corner{-half, front, 0}, corner{-half, tipLow, 0}, corner{-half - 0.75, tipOut, 0}, corner{-out, stop(-out), 0},
		corner{-out, rear, 0}, corner{Mid - 16, rear, 0}, corner{Mid - 16, bay, 1},
		corner{Mid + 16, bay, 1}, corner{Mid + 16, rear, 0}, corner{mirror(-out), rear, 0},
		corner{mirror(-out), stop(-out), 0}, corner{mirror(-half - 0.75), tipOut, 0}, corner{mirror(-half), tipLow, 0},
		corner{mirror(-half), front, 0}, corner{mirror(half), front, 0}, corner{mirror(half), wall, 0},
		corner{half, wall, 0}, corner{half, front, 0})
}

// body builds the lanes' housing from Z 0 to top. It prints upside down, so every pocket opens toward the floor.
func (b *builder) body(d Dimensions, top float64) (*decad.Body, error) {
	x0, x1 := -d.Outer, Pitch+d.Outer
	body, err := b.prism(0, top, rounded(corner{x0, d.Front, 2}, corner{x1, d.Front, 2}, corner{x1, d.Back - 1, 0},
		corner{x1 - 1, d.Back, 0}, corner{x0 + 1, d.Back, 0}, corner{x0, d.Back - 1, 0}))
	if err != nil {
		return nil, fmt.Errorf("body outline: %w", err)
	}
	// The outlet's back corners are cut at 45 degrees, so it meets the lane's side without a square step.
	mouth := func(x, front float64) []edge {
		h, back := d.LaneWidth/2+0.05, 0.2*d.LaneWidth
		return polygon(point{x - h, front}, point{x + h, front}, point{x + h, back - 0.2}, point{x + h - 0.2, back},
			point{x - h + 0.2, back}, point{x - h, back - 0.2})
	}
	tools := []tool{
		{"left lane", -1, top + 1, lane(0, d)},
		{"right lane", -1, top + 1, lane(Pitch, d)},
		{"left outlet", -1, d.LipZ, mouth(0, d.Front-1)},
		{"right outlet", -1.5, d.LipZ, mouth(Pitch, d.Front-1.5)},
		{"lever slot", -2, SlotHeight, leverSlot(d)},
		{"band recess", SlotHeight - 0.1, 5, bandBay(d)},
	}
	for i, edges := range backSlot(d) {
		// Each piece starts at its own depth, so no two cuts share a face.
		tools = append(tools, tool{"back slot", -2.5 - 0.1*float64(i), math.Min(backSlotTop, top+1), edges})
	}
	for _, x := range pivots() {
		// The nut slides in from the back slot; its sides stop it turning. The two thin steps under it print
		// the slot's roof as short bridges.
		tools = append(tools,
			tool{"nut slot", 6, 8, rounded(corner{x - 2.2, d.PivotY - 2.51, 1}, corner{x + 2.2, d.PivotY - 2.51, 1},
				corner{x + 2.2, d.Chamber + 1, 0}, corner{x - 2.2, d.Chamber + 1, 0})},
			tool{"nut bridge", 5.6, 6.1, bridge(x, d.PivotY, 2.1, bridgeSlot)},
			tool{"nut bridge square", 5.2, 5.7,
				bridge(x, d.PivotY, bridgeSquare, bridgeSquare)})
	}
	return b.cutPrisms(body, tools...)
}

// pivots are the X positions of the two lever pivots.
func pivots() [2]float64 { return [2]float64{PivotX, Pitch - PivotX} }

// bandBay is the closed bay behind the lanes where the rubber band runs, in the floor and the body. Its outer ends
// reach further forward, where the band lies at the end of a lever's stroke.
func bandBay(d Dimensions) []edge {
	const half, clear, r = 14.5, 3.2, 0.8
	front, outer, rear := d.PivotY+3.7, d.PivotY+2, d.PivotY+10
	left, right := PivotX-clear, Pitch-PivotX+clear
	return rounded(corner{Mid - half, outer, r}, corner{left, outer, r}, corner{left, front, r},
		corner{right, front, r}, corner{right, outer, r}, corner{Mid + half, outer, r},
		corner{Mid + half, rear, 1}, corner{Mid - half, rear, 1})
}

// bridge is one layer of a pocket's bridge about (x, y), its corners rounded.
func bridge(x, y, hx, hy float64) []edge {
	const r = 0.3
	return rounded(corner{x - hx, y - hy, r}, corner{x + hx, y - hy, r}, corner{x + hx, y + hy, r},
		corner{x - hx, y + hy, r})
}
