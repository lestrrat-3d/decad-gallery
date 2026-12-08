package beartrap

import (
	"context"
	"fmt"
	"math"
	"sync"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/torsionspring"
	"github.com/lestrrat-3d/r3"
)

// The loop spring is a pair of bought torsion springs of 1.5 mm music wire, a left-hand coil on the +Y side of the
// loop's barrel and a right-hand coil on the -Y side, each on a printed hub over the loop pin. Each coil's inner leg
// presses up under the loop's frame; its outer leg sits in a seat bored into the base plate.
const (
	wireD     = 1.5
	coilOD    = 19.5
	coilTurns = 6
	// coilY0 is the |Y| of each coil's inner wire face, 0.75 mm clear of the loop's barrel end.
	coilY0 = 10.25
	// innerLeg is the inner leg's length from the coil; its tip ends under the frame bar.
	innerLeg = 24.0
	// legGap is the set gap between an inner leg and the frame's chamfer edge it bears on.
	legGap = 0.05
	// seatX is where each outer leg's axis passes the plate's top face; seatTipZ is its tip's height in the seat.
	seatX, seatTipZ = 96.0, 2.5
	// seatFit is the seat bore's radial clearance round the wire: Tight.
	seatFit = 0.2

	hubR        = 7.4 // the hub, inside the coil's 16.5 mm free bore, which only grows as the coil opens under load
	hubY0       = 10.0
	hubY1       = 22.0
	setTorque   = 380.0 // Nmm from both coils together at set
	wireModulus = 207000.0
)

// coilR is the coil's mean radius.
const coilR = (coilOD - wireD) / 2

// coilPitch is the pitch torsionspring winds the coil at.
var coilPitch = sync.OnceValue(func() float64 {
	m := mustPair(torsionspring.Build(context.Background(), decad.New(), springParams(0, 1)))
	return m.Pitch
})

// springRate is one coil's rate in Nmm per degree, by Shigley's form E d^4 / (10.8 D Na) per turn, where the active
// turns Na add the legs' bending, (L1 + L2) / (3 pi D), to the body turns.
func springRate() float64 {
	d := 2 * coilR
	active := coilTurns + (innerLeg+outerLegLength())/(3*math.Pi*d)
	return wireModulus * math.Pow(wireD, 4) / (10.8 * d * active) / 360
}

// SetDeflection is how far, in degrees, each coil is opened from its free shape when the trap is set.
func SetDeflection() float64 { return setTorque / 2 / springRate() }

// innerLegAngle is the angle about the loop pin, in the (X, Z) plane and in degrees from +X toward +Z, of the point
// where each inner leg leaves its coil with the loop at 0 degrees. The leg runs tangent from there toward -X and
// passes legGap under the frame's chamfered bottom edge over Y = coilY0..coilY0+wireD.
var innerLegAngle = sync.OnceValue(func() float64 {
	lead := coilPitch() / (2 * math.Pi * coilR)
	gap := func(alpha float64) float64 {
		a := alpha * math.Pi / 180
		p := r3.Vec{X: LoopHinge.X + coilR*math.Cos(a), Y: coilY0 + wireD/2, Z: LoopHinge.Z + coilR*math.Sin(a)}
		d, _ := r3.Vec{X: math.Sin(a), Y: -lead, Z: -math.Cos(a)}.Normalize()
		least := math.Inf(1)
		for _, c := range frameBottomEdge() {
			v := c.Sub(p)
			least = math.Min(least, v.Sub(d.Scale(v.Dot(d))).Len())
		}
		return least - wireD/2 - legGap
	}
	return bisect(270, 300, func(alpha float64) bool { return gap(alpha) >= 0 })
})

// frameBottomEdge samples the +Y side of the frame's bottom chamfer edge round the tongue: the R15 corner's
// chamfered edge at radius 14.5 and the 1 mm round's at radius 1.5, at Z = frameBot.
func frameBottomEdge() []r3.Vec {
	var out []r3.Vec
	fx := cornerX + math.Sqrt(16*16-(tongueHalf+cornerFill-5.5)*(tongueHalf+cornerFill-5.5))
	for y := 9.0; y <= 13; y += 0.01 {
		x := cornerX + math.Sqrt(14.5*14.5-(y-5.5)*(y-5.5))
		if dy := tongueHalf + cornerFill - y; dy > -1.5 && dy < 1.5 {
			x = math.Max(x, fx-math.Sqrt(1.5*1.5-dy*dy))
		}
		out = append(out, r3.Vec{X: x, Y: y, Z: frameBot})
	}
	return out
}

// outerLegAngle is where each outer leg leaves its coil, in the same measure as innerLegAngle: on the tangent from
// the coil through the point where the leg's axis passes the plate's top face.
func outerLegAngle() float64 {
	dx, dz := seatX-LoopHinge.X, plateT-LoopHinge.Z
	return (math.Atan2(dz, dx) - math.Acos(coilR/math.Hypot(dx, dz))) * 180 / math.Pi
}

// springTurn is the part turn, 0..1, each coil winds from its inner leg to its outer leg with the loop at th.
func springTurn(th float64) float64 {
	return math.Mod(outerLegAngle()-(innerLegAngle()-th)+720, 360) / 360
}

// springParams describes side's coil (0: -Y, 1: +Y) with part turn frac past the whole turns.
func springParams(frac float64, side int) torsionspring.Params {
	return torsionspring.Params{
		WireDiameter: wireD, OuterDiameter: coilOD, BodyTurns: coilTurns,
		LowerLegLength: innerLeg, UpperLegLength: outerLegLength(),
		LegAngleDegrees: 180 - 360*frac, LeftHand: side == 1,
	}
}

// outerLegLength runs each outer leg from its coil to seatTipZ, ignoring the 1.5 degree lead.
func outerLegLength() float64 {
	b := outerLegAngle() * math.Pi / 180
	return (LoopHinge.Z + coilR*math.Sin(b) - seatTipZ) / -math.Cos(b)
}

// springPose places a torsionspring coil built for side so its inner leg leaves the coil at angle alpha (degrees).
func springPose(side int, alpha float64) r3.Transform {
	a := alpha * math.Pi / 180
	axis := r3.Vec{Y: -1}
	if side == 1 {
		axis = r3.Vec{Y: 1}
	}
	radial := r3.Vec{X: math.Cos(a), Z: math.Sin(a)}
	origin := LoopHinge.Add(axis.Scale(coilY0 + wireD/2))
	return mustPair(r3.FromFrame(mustPair(r3.NewFrame(origin, radial, axis.Cross(radial)))))
}

// BuildSpring builds side's coil (0: -Y, 1: +Y) as it sits with the loop at th degrees.
func BuildSpring(ctx context.Context, doc *decad.Document, side int, th float64) *decad.Body {
	m, err := torsionspring.Build(ctx, doc, springParams(springTurn(th), side))
	if err != nil {
		panic(fmt.Errorf("build loop spring %d: %w", side, err))
	}
	return mustPair(decad.Transform(m.Body, springPose(side, innerLegAngle()-th)).Do(ctx))
}

// BuildHub builds side's spring hub, a printed sleeve round the loop pin inside the coil.
func BuildHub(ctx context.Context, doc *decad.Document, side int) *decad.Body {
	start := r3.Vec{X: LoopHinge.X, Y: hubY0, Z: LoopHinge.Z}
	if side == 0 {
		start.Y = -hubY1
	}
	return verified(ctx, tube(ctx, doc, start, r3.Vec{Y: 1}, hubY1-hubY0, loopBoreR, hubR, "spring hub"), "spring hub")
}
