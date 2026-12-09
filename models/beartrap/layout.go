package beartrap

import (
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

// Trap layout in mm. X runs along the jaw pivot, Z up from the base's underside. The loop hinges on a printed pin along
// Y at the +X end of the base, and its closed frame lies under both jaws.
const (
	// PivotZ is the height of the jaw pivot axis, which runs along X at Y = 0.
	PivotZ = 32.0
	// jawShift is how far each jaw's barrels stand off X = 0 along X: the -Y jaw's at -4.25, the +Y jaw's at +4.25.
	jawShift = 4.25
	// jawChamfer is the jaw barrels' end chamfer.
	jawChamfer = 1.0

	plateT     = 10.0  // base plate thickness, the owner's 10 mm
	frameBot   = 10.68 // underside of the loop's frame in the set pose
	frameTop   = 18.68 // top of the loop's frame in the set pose
	windowHalf = 17.0  // the frame window's long inner faces stand this far either side of Y = 0
	// frameChamfer is the chamfer on the frame's inner top edge, which bears on the jaws.
	frameChamfer       = 0.5
	windowX0, windowX1 = 42.25, 79.5 // X span of the window's straight long faces

	loopBoreR = 4.35 // the loop's bore on the loop pin: Regular fit
)

// LoopHinge is a point on the loop pin's axis, which runs along Y.
var LoopHinge = r3.Vec{X: 112.5, Z: 19.5}

// turnX turns about the line along X through at.
func turnX(at r3.Vec, deg float64) r3.Transform {
	return mustPair(r3.RotationAround(at, r3.Vec{X: 1}, units.Degrees(deg)))
}

// upright turns a jaw's local Z axis to -Y and lifts its pivot (local Y = -8) to Z = PivotZ.
func upright() r3.Transform {
	turn := mustPair(r3.RotationAround(r3.Vec{}, r3.Vec{X: 1}, units.Degrees(90)))
	return mustPair(turn.Then(mustPair(r3.Translation(r3.Vec{Z: 40}))))
}

// JawPose places a jaw built by BuildJaw as side's jaw (0: -Y, 1: +Y), lifted lift degrees from lying flat.
func JawPose(side int, lift float64) r3.Transform {
	pivot := r3.Vec{Z: PivotZ}
	if side == 0 {
		t := mustPair(mustPair(r3.Translation(r3.Vec{X: -jawShift})).Then(upright()))
		return mustPair(t.Then(turnX(pivot, FlatLift-lift)))
	}
	t := mustPair(r3.RotationAround(r3.Vec{}, r3.Vec{Y: 1}, units.Degrees(180)))
	t = mustPair(t.Then(mustPair(r3.Translation(r3.Vec{X: jawShift}))))
	t = mustPair(t.Then(upright()))
	return mustPair(t.Then(turnX(pivot, lift-FlatLift)))
}

// LoopPose turns the +X loop th degrees about its pin, raising its frame.
func LoopPose(th float64) r3.Transform {
	return mustPair(r3.RotationAround(LoopHinge, r3.Vec{Y: 1}, units.Degrees(th)))
}

// halfTurn turns a half turn about Z: it carries the +X loop, its spring, rod, lugs and cuts to the -X end, and the
// jaw pair onto itself.
func halfTurn() r3.Transform { return mustPair(r3.Rotation(r3.Vec{Z: 1}, units.Degrees(180))) }
