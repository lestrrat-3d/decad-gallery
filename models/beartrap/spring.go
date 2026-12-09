package beartrap

import (
	"context"
	"fmt"
	"math"
	"sync"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/torsionspring"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

// The loop spring follows the owner's design: one small bought torsion spring tucked into the pocket under the loop's
// tongue. Its coil runs along Y across the pocket. The lower leg leaves the coil's -Y end at its bottom and lies in
// the base's -Y leg groove; the upper leg leaves the +Y end at its top and presses up under the pocket roof. Both
// legs point toward the jaws (-X). Squeezed between groove floor and roof, the spring lifts the loop. The owner's file
// holds the casing but not the spring, so the wire, coil and legs are sized from the casing.
const (
	wireD = 0.8 // fits the 1 mm leg groove
	// coilOD is the coil's outside diameter: its legs' wires clear the groove floor and the pocket roof by legGap.
	coilOD = 7.5
	// coilTurns are the whole body turns; the legs, a half turn apart at set, add the rest.
	coilTurns = 10
	// coilX is the coil axis's X in the loop's rest pose, over the base's swing recess.
	coilX = 103.0
	// grooveY is the |Y| of each leg groove's centre; the lower leg's wire centre lies on the -Y one.
	grooveY = 4.65
	// lowerLeg runs along the groove; upperLeg along the pocket roof.
	lowerLeg, upperLeg = 10.4, 9.0
	// legGap is the gap each leg leaves to the face it bears on: groove floor below, pocket roof above.
	legGap = 0.05
	// freeSpread is the angle between the legs' directions in the spring's free shape, in degrees. At set the legs lie
	// parallel, so the spring is wound this far.
	freeSpread = 220.0

	// Music wire (ASTM A228), from Shigley's Mechanical Engineering Design, 10th ed., tables 10-4 and 10-5 and section 10-12.
	wireModulus   = 200000.0 // MPa, for 0.8 to 1.61 mm wire
	wireA, wireM  = 2211.0, 0.145
	bendYieldFrac = 0.78 // static bending yield of a torsion spring as a fraction of tensile strength (section 10-12)
)

// legTiltSign is the sense of the coil's tilt about its lower leg's start.
const legTiltSign = 1.0

// coilR is the coil's mean radius.
const coilR = (coilOD - wireD) / 2

// coilZ is the coil axis's height in the loop's rest pose: midway between the groove floor and the pocket roof.
const coilZ = (grooveFloor + pocketTop) / 2

// coilPitch is the pitch torsionspring winds the coil at.
var coilPitch = sync.OnceValue(func() float64 {
	m := mustPair(torsionspring.Build(context.Background(), decad.New(), springParams(0)))
	return m.Pitch
})

// springParams describes the coil with its legs spread by spread degrees.
func springParams(spread float64) torsionspring.Params {
	return torsionspring.Params{
		WireDiameter: wireD, OuterDiameter: coilOD, BodyTurns: coilTurns,
		LowerLegLength: lowerLeg, UpperLegLength: upperLeg, LegAngleDegrees: spread, LeftHand: true,
	}
}

// SpringRate is the coil's rate in Nmm per degree, by Shigley's form E d^4 / (10.8 D Na) per turn, where the active
// turns Na add the legs' bending, (L1 + L2) / (3 pi D), to the body turns.
func SpringRate() float64 {
	d := 2 * coilR
	active := coilTurns + .5 + (lowerLeg+upperLeg)/(3*math.Pi*d)
	return wireModulus * math.Pow(wireD, 4) / (10.8 * d * active) / 360
}

// SpringSpread is the angle, in degrees, between the legs' directions with the loop at th: the upper leg lies along
// the roof, so it is the lower leg's tilt down from the roof's direction, found where the lower leg's tip clears the
// groove floor by legGap.
func SpringSpread(th float64) float64 {
	clear := func(gamma float64) float64 {
		start, dir := lowerLegAxis(gamma)
		tip := LoopPose(th).Apply(start.Add(dir.Scale(lowerLeg)))
		return tip.Z - wireD/2 - grooveFloor - legGap
	}
	return bisect(-30, 120, func(gamma float64) bool { return clear(gamma) <= 0 })
}

// SpringTorque is the coil's torque in Nmm with the loop at th.
func SpringTorque(th float64) float64 { return SpringRate() * (freeSpread - SpringSpread(th)) }

// SpringStress is the coil's highest bending stress in MPa with the loop at th, at the inner fibre (Wahl's curvature
// factor for round wire), and the wire's static bending yield.
func SpringStress(th float64) (float64, float64) {
	c := 2 * coilR / wireD
	ki := (4*c*c - c - 1) / (4 * c * (c - 1))
	stress := ki * 32 * SpringTorque(th) / (math.Pi * wireD * wireD * wireD)
	return stress, bendYieldFrac * wireA / math.Pow(wireD, wireM)
}

// HingeTorque is the torque, in Nmm, the spring turns the loop up with at th: the coil's torque times how fast the
// legs spread as the loop turns.
func HingeTorque(th float64) float64 {
	const h = .25
	return SpringTorque(th) * (SpringSpread(th+h) - SpringSpread(th-h)) / (2 * h)
}

// lowerLegAxis returns, in the loop's rest pose, where the lower leg leaves the coil and its direction, with the leg
// tilted gamma degrees down from -X.
func lowerLegAxis(gamma float64) (r3.Vec, r3.Vec) {
	g := gamma * math.Pi / 180
	dir := r3.Vec{X: -math.Cos(g), Z: -math.Sin(g)}
	start := r3.Vec{X: coilX + coilR*math.Sin(g), Y: -grooveY, Z: coilZ - coilR*math.Cos(g)}
	// The coil's tilt (see BuildSpring) slides the lower leg along its own line.
	return start.Add(dir.Scale(coilLength(gamma) * math.Sin(coilLead()))), dir
}

// coilLead is the helix's lead angle, in radians.
func coilLead() float64 { return math.Atan(coilPitch() / (2 * math.Pi * coilR)) }

// coilLength is the axial distance from the lower leg's start to the upper leg's with the legs spread by spread
// degrees.
func coilLength(spread float64) float64 {
	return (coilTurns + (180-spread)/360) * coilPitch()
}

// LowerLegTip is the lower leg's tip, its wire centre, with the loop at th.
func LowerLegTip(th float64) r3.Vec {
	start, dir := lowerLegAxis(SpringSpread(th))
	return LoopPose(th).Apply(start.Add(dir.Scale(lowerLeg)))
}

// BuildSpring builds the coil as it sits with the loop at th degrees.
func BuildSpring(ctx context.Context, doc *decad.Document, th float64) *decad.Body {
	spread := SpringSpread(th)
	m, err := torsionspring.Build(ctx, doc, springParams(spread))
	if err != nil {
		panic(fmt.Errorf("build loop spring: %w", err))
	}
	// torsionspring winds about its +Z from (R, 0, 0). Map +Z to +Y and +X to the radius toward the lower leg's start.
	g := spread * math.Pi / 180
	origin := r3.Vec{X: coilX, Y: -grooveY, Z: coilZ}
	radial := r3.Vec{X: math.Sin(g), Z: -math.Cos(g)}
	axis := r3.Vec{Y: 1}
	pose := mustPair(r3.FromFrame(mustPair(r3.NewFrame(origin, radial, axis.Cross(radial)))))
	// torsionspring runs each leg on along the helix, so the lower leg climbs the coil's lead, 0.4 mm over its length,
	// and would leave its 1 mm groove. A bought spring's legs are bent square to its axis. Tilting the coil by its lead,
	// about a line along the start's radius through the upper leg's end of the coil, lays the lower leg square across Y
	// and leaves the upper leg under the roof; the lower leg only slides along its own line.
	tilt := mustPair(r3.RotationAround(r3.Vec{Z: coilLength(spread)}, r3.Vec{X: 1}, units.Radians(legTiltSign*coilLead())))
	return mustPair(decad.Transform(m.Body, mustPair(mustPair(tilt.Then(pose)).Then(LoopPose(th)))).Do(ctx))
}
