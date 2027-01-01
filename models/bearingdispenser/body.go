package bearingdispenser

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/m2fastener"
)

const (
	// backSlotTop is how far up the back slot runs.
	backSlotTop = 80.0
	// screwHoleTop is where a screw hole ends, 1 past the screw's tip.
	screwHoleTop = m2fastener.HeadPocketDepth + boltLength - floorThickness + m2fastener.Stock
)

// housingPlan is the one sketch, on the floor's top, of every outline cut from both the body and the floor, and of the
// lanes, which lie clear of them.
type housingPlan struct {
	// shared holds the back slot and the screw holes, which the floor takes in one cut.
	lanes, band, shared, back, holes *drawing
	// squares is a sketch of its own: the square layer of the pocket bridges round each screw hole, in the body and in
	// the floor.
	squares *drawing
}

func (b *builder) plan(d Dimensions) (*housingPlan, error) {
	outlines := both(lanes(), func(x float64) []edge { return lane(x, d) })
	outlines = append(outlines, bandBay(d))
	outlines = append(outlines, backSlot(d)...)
	outlines = append(outlines, both(pivots(), func(x float64) []edge {
		return circle(x, d.PivotY, m2fastener.HoleRadius)
	})...)
	all, err := b.flat(outlines...)
	if err != nil {
		return nil, err
	}
	squares, err := b.flat(both(pivots(), func(x float64) []edge {
		return bridge(x, d.PivotY, bridgeSquare, bridgeSquare)
	})...)
	if err != nil {
		return nil, fmt.Errorf("bridge squares: %w", err)
	}
	return &housingPlan{lanes: all.pick(0, 2), band: all.pick(2, 3), shared: all.pick(3, 8), back: all.pick(3, 6),
		holes: all.pick(6, 8), squares: squares}, nil
}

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
func (b *builder) body(d Dimensions, plan *housingPlan, top float64) (*decad.Body, error) {
	x0, x1 := -d.Outer, Pitch+d.Outer
	outline, err := b.flat(rounded(corner{x0, d.Front, 2}, corner{x1, d.Front, 2}, corner{x1, d.Back - 1, 0},
		corner{x1 - 1, d.Back, 0}, corner{x0 + 1, d.Back, 0}, corner{x0, d.Back - 1, 0}))
	if err != nil {
		return nil, fmt.Errorf("body outline: %w", err)
	}
	body, err := b.extrude(outline, 0, top, 0)
	if err != nil {
		return nil, fmt.Errorf("extrude body: %w", err)
	}
	// The outlet's back corners are cut at 45 degrees, so it meets the lane's side without a square step.
	mouth := func(x float64) []edge {
		h, back, front := d.LaneWidth/2+0.05, 0.2*d.LaneWidth, d.Front-1
		return polygon(point{x - h, front}, point{x + h, front}, point{x + h, back - 0.2}, point{x + h - 0.2, back},
			point{x - h + 0.2, back}, point{x - h, back - 0.2})
	}
	outlets, err := b.flat(both(lanes(), mouth)...)
	if err != nil {
		return nil, fmt.Errorf("outlets: %w", err)
	}
	swingRoom, err := b.flat(leverSlot(d))
	if err != nil {
		return nil, fmt.Errorf("lever slot: %w", err)
	}
	// The nut slides in from the back slot; its sides stop it turning. The two thin steps under it print the slot's
	// roof as short bridges.
	nuts, err := b.flat(both(pivots(), func(x float64) []edge {
		return rounded(corner{x - 2.2, d.PivotY - 2.51, 1}, corner{x + 2.2, d.PivotY - 2.51, 1},
			corner{x + 2.2, d.Chamber + 1, 0}, corner{x - 2.2, d.Chamber + 1, 0})
	})...)
	if err != nil {
		return nil, fmt.Errorf("nut slots: %w", err)
	}
	bridges, err := b.flat(both(pivots(), func(x float64) []edge { return bridge(x, d.PivotY, 2.1, bridgeSlot) })...)
	if err != nil {
		return nil, fmt.Errorf("nut bridges: %w", err)
	}
	return b.cutAll(body,
		cut{"lanes", plan.lanes, 0, top + 1, 1},
		cut{"outlets", outlets, 0, d.LipZ, 1},
		cut{"lever slot", swingRoom, 0, SlotHeight, 1},
		cut{"band recess", plan.band, 0, 5, 1},
		cut{"back slot", plan.back, 0, math.Min(backSlotTop, top+1), 1},
		cut{"nut slots", nuts, 6, 2, 0},
		cut{"nut bridges", bridges, 5.6, 0.5, 0},
		cut{"nut bridge squares", plan.squares, 5.2, 0.5, 0},
		cut{"screw holes", plan.holes, 0, screwHoleTop, 1})
}

// lanes are the X positions of the two lanes' centres.
func lanes() [2]float64 { return [2]float64{0, Pitch} }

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
