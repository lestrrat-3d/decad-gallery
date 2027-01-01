// Package bearingdispenser builds a two-lane honeycomb-wall dispenser for ball bearings.
//
// All sizes are in mm. X runs across the dispenser with the left lane's centre at 0, Y runs toward the wall and Z up,
// with the floor's top at Z 0. Everything is mirrored about X = Mid.
package bearingdispenser

import (
	"fmt"
	"math"
)

// Bearing is the size of the bearings a dispenser holds.
type Bearing struct {
	OD, Width, Bore float64
}

// The bearing sizes the dispenser is built and tested for.
var (
	Bearing605 = Bearing{OD: 14, Width: 5, Bore: 5}
	Bearing608 = Bearing{OD: 22, Width: 7, Bore: 8}
)

// Params selects the dispenser to build.
type Params struct {
	Bearing Bearing
	// LeverBump is the height of the bump on each lever's nose, 0 for none or from MinLeverBump to MaxLeverBump. Each mm
	// pushes a bearing 1 mm further. Nil means DefaultLeverBump.
	LeverBump *float64
}

func (p Params) leverBump() float64 {
	if p.LeverBump == nil {
		return DefaultLeverBump
	}
	return *p.LeverBump
}

// DefaultParams returns the dispenser for 605 bearings.
func DefaultParams() Params { return Params{Bearing: Bearing605} }

// Validate requires a bearing between the 605 and 608 sizes, which the fixed lane pitch and lever pivot allow.
func (p Params) Validate() error {
	b := p.Bearing
	if !(b.OD >= Bearing605.OD && b.OD <= Bearing608.OD) {
		return fmt.Errorf("bearingdispenser: bearing OD must be from %g to %g mm, got %g", Bearing605.OD, Bearing608.OD, b.OD)
	}
	if !(b.Width >= Bearing605.Width && b.Width <= Bearing608.Width) {
		return fmt.Errorf("bearingdispenser: bearing width must be from %g to %g mm, got %g", Bearing605.Width, Bearing608.Width, b.Width)
	}
	if !(b.Bore > 0 && b.Bore < b.OD) {
		return fmt.Errorf("bearingdispenser: bearing bore must be above 0 and below the OD, got %g", b.Bore)
	}
	if h := p.leverBump(); !(h == 0 || h >= MinLeverBump && h <= MaxLeverBump) {
		return fmt.Errorf("bearingdispenser: lever bump must be 0 or from %g to %g mm, got %g", MinLeverBump, MaxLeverBump, h)
	}
	return nil
}

// Sizes that do not change with the bearing.
const (
	// Pitch is the distance between the two lane centres, and Mid the mirror plane between them.
	Pitch = 25.7
	Mid   = Pitch / 2
	// BodyTop is the body's height above the floor, and SectionTop the height of the test-print section.
	BodyTop    = 100.0
	SectionTop = 30.0
	// PivotX is how far each lever's pivot lies from its lane's centre, toward Mid.
	PivotX = 7.65
	// LeverThickness is the lever's thickness, SlotHeight its slot's height, which is also the collar's length.
	LeverThickness = 3.0
	SlotHeight     = 3.2
	// BumpHeight is the height of the floor's bump.
	BumpHeight = 1.0
	// Travel is how far a lever without a bump pushes a bearing forward.
	Travel = 6.0
	// DefaultLeverBump, MinLeverBump and MaxLeverBump are the default, lowest and highest bump on a lever's nose. A
	// bump under 0.1 would be lost in printing.
	DefaultLeverBump = 2.0
	MinLeverBump     = 0.1
	MaxLeverBump     = 2.0

	floorThickness = 4.0
	// bridgeSlot is half the width of the slot and bridgeSquare half the width of the square that bridge a pocket's
	// floor in two layers round a screw hole. Both are wider than the hole, so no side touches its round.
	bridgeSlot   = 1.45
	bridgeSquare = 1.475
	bearingPlay  = 0.35
	swing        = 49.401 * math.Pi / 180 // the lever's full turn
	noseRadius   = 6.0
)

// Dimensions are the sizes that follow from the bearing.
type Dimensions struct {
	LaneWidth float64 // across the lane's flats
	Outer     float64 // from a lane's centre to the outer face
	Front     float64 // Y of the body's front face
	PivotY    float64
	Chamber   float64 // Y of the back slot's front face
	Back      float64 // Y of the body's back face
	LipZ      float64 // underside of the front lips
	HandleY   float64 // lever's handle front edge, from the pivot
	LeverEnd  float64 // lever's handle length, from the pivot
	LeverBump float64 // height of the bump on the lever's nose
	Push      float64 // how far a lever pushes a bearing forward
	PerLane   int
}

// Dimensions returns the sizes for p.
func (p Params) Dimensions() Dimensions {
	b := p.Bearing
	var d Dimensions
	d.LaneWidth = b.OD + 2*bearingPlay
	d.Outer = d.LaneWidth/2 + 2.4
	d.Front = -(d.LaneWidth/2 + 2)
	d.PivotY = b.OD/2 + 3.35
	d.Chamber = d.PivotY + 13.7
	d.Back = d.Chamber + 7.4
	d.LipZ = b.Width + BumpHeight + 0.5
	d.HandleY = -(d.PivotY+noseRadius)*math.Cos(swing) + PivotX*math.Sin(swing) + b.OD/2 + bearingPlay
	d.LeverEnd = PivotX + d.Outer + 12
	d.LeverBump = p.leverBump()
	d.Push = Travel + d.LeverBump
	d.PerLane = int(BodyTop / b.Width)
	return d
}
