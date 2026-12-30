// Package hsw adds Honeycomb Storage Wall (HSW) knobs to a part: hexagonal snap-in plugs at the wall's cell spacing,
// placed only where they fit inside an outline.
//
// The wall and insert sizes come from RostaP's original Honeycomb Storage Wall,
// https://www.printables.com/model/152592-honeycomb-storage-wall, licensed CC BY-NC.
package hsw

import "math"

// Sizes of the original wall, in mm.
const (
	// CellAcrossFlats is the width of a wall cell between two opposite faces.
	CellAcrossFlats = 20.0
	// Pitch is the distance between the centres of neighbouring cells: CellAcrossFlats plus the 3.6 mm between cells.
	Pitch = 23.6
	// WallDepth is the wall's thickness.
	WallDepth = 8.0
)

// Sizes of a knob, in mm. The first five are the original insert's. z is measured from the face the knob stands on.
const (
	// KnobAcrossFlats leaves 0.15 mm each side in a cell.
	KnobAcrossFlats = 19.7
	// KnobLength is how far a knob stands from its face. It ends 0.5 mm short of the wall's back.
	KnobLength = 7.5

	// Each face carries a snap strip, attached to the knob at both ends, with a catch that hooks the wall's groove.
	slotInner     = 8.25  // inner face of the slot behind the strip, from the knob's axis
	slotOuter     = 9.05  // outer face of the slot, which is the inner face of the strip
	slotHalf      = 4.0   // half the slot's length
	catchReach    = 10.37 // how far the catch stands from the axis
	stripBottom   = 5.0   // z of the strip's lower edge
	windowBottom  = 4.0   // z of the floor of the window under the strip
	catchFlatFrom = 5.52  // z where the catch's 45 degree lower face ends
	catchFlatTo   = 6.2   // z where the catch starts to fall back
	catchTop      = 7.1   // z where the catch ends

	// windowHalf is half the width of the window under the strip. The original's window is 8 mm wide. Here it is 6 mm,
	// so the strip's underside prints as a 6 mm bridge.
	windowHalf = 3.0
	// boreRadius leaves 2 mm of wall behind each slot. The original's hexagonal bore leaves 1.55 mm.
	boreRadius = slotInner - 2.0
	// rootChamfer rounds off the corner between knob and face. It fits inside the 0.4 mm chamfer of the wall's cell.
	rootChamfer = 0.5
	// cornerRound is the radius of the window's inner corners.
	cornerRound = 0.6
	// slotDrop starts the slot this far below the strip, so its floor does not share a plane with the window's ceiling
	// and the catch's underside.
	slotDrop = 0.02
	// footSink starts the knob's foot this far inside the face it stands on, so the two overlap instead of touching.
	footSink = 0.01
)

// knobApothem is the reach of a knob's widest point from its axis, used to decide whether a knob fits an outline.
const knobApothem = catchReach

// Orientation is how the wall's cells sit when the wall hangs.
type Orientation int

const (
	// FlatTop is a wall whose cells have a flat face at the top. The frame's V axis points up the wall.
	FlatTop Orientation = iota
	// PointTop is a wall whose cells have a corner at the top.
	PointTop
)

// turn is the angle of the first face normal from the U axis, in radians.
func (o Orientation) turn() float64 {
	if o == PointTop {
		return 0
	}
	return math.Pi / 2
}
