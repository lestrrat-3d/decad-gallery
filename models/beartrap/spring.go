package beartrap

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/decad-gallery/models/torsionspring"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// Spring placement in mm and degrees. The coil turns about the positive pivot axis outside the outer support post,
// round the outer shaft collar, and its legs reach the base seat and the moving jaw's anchor.
const (
	springStart    = 79.1  // X of the coil's first centerline point, 1.35 mm outside the support post
	springSpin     = -120  // turn of the spring about the pivot that points its lower leg at the base seat
	closedAngle    = -38.0 // moving jaw turn about the pivot in the closed pose
	setAngle       = -50.0 // moving jaw turn about the pivot in the set pose
	closedLegAngle = 150.0 // spring leg angle in the closed pose; the set pose winds it by the jaw's extra turn
	seatLegRadius  = 1.0   // radius of the base seat bore round the 1.2 mm wire
	jawLegRadius   = 1.05  // radius of the anchor bore round the 1.2 mm wire
)

// SpringParams returns the torsion spring at the given moving jaw angle. Its 9.35 mm bore clears the 9 mm collar.
func SpringParams(angle float64) torsionspring.Params {
	return torsionspring.Params{
		WireDiameter: 1.2, OuterDiameter: 21.1, BodyTurns: 6, LowerLegLength: 28, UpperLegLength: 28,
		LegAngleDegrees: closedLegAngle + angle - closedAngle, LeftHand: true,
	}
}

// springPose places the spring's Z axis on the positive pivot axis, starting at springStart.
func springPose() r3.Transform {
	turn := mustPair(r3.RotationAround(r3.Vec{}, r3.Vec{Y: 1}, units.Degrees(90)))
	pose := mustPair(turn.Then(mustPair(r3.Translation(r3.Vec{X: springStart, Z: 32}))))
	return mustPair(pose.Then(mustPair(r3.RotationAround(r3.Vec{Z: 32}, r3.Vec{X: 1}, units.Degrees(springSpin)))))
}

// springLeg is a leg tip and the unit direction from the coil out along the leg, in the spring's own frame.
type springLeg struct{ tip, dir r3.Vec }

// springLegs derives both legs from the built path: the helix starts at (r,0,0) and turns about +Z, against the
// right-hand sense for a left-hand coil. It panics when the derived ends do not match the leg lengths.
func springLegs(m *torsionspring.Model, p torsionspring.Params) (springLeg, springLeg) {
	r := (p.OuterDiameter - p.WireDiameter) / 2
	var helix *decad.Helix
	for _, segment := range m.Path.Segments() {
		if h, ok := segment.(decad.Helix); ok {
			helix = &h
		}
	}
	if helix == nil {
		panic("beartrap: spring path has no helix")
	}
	turns := helix.Turns.Base()
	angle := 2 * math.Pi * turns
	if helix.LeftHand {
		angle = -angle
	}
	end := r3.Vec{X: r * math.Cos(angle), Y: r * math.Sin(angle), Z: helix.Pitch.Base() * turns}
	lower := springLeg{tip: m.Path.Start(), dir: m.Path.Start().Sub(r3.Vec{X: r}).Scale(1 / p.LowerLegLength)}
	upper := springLeg{tip: m.Path.End(), dir: m.Path.End().Sub(end).Scale(1 / p.UpperLegLength)}
	for _, leg := range []springLeg{lower, upper} {
		if math.Abs(leg.dir.Len()-1) > 1e-6 {
			panic(fmt.Errorf("beartrap: spring leg direction length %g, want 1", leg.dir.Len()))
		}
	}
	return lower, upper
}

// posed returns the leg moved by xf.
func (l springLeg) posed(xf r3.Transform) springLeg {
	return springLeg{tip: xf.Apply(l.tip), dir: xf.ApplyDir(l.dir)}
}

// legBore builds a bore of the given radius along the leg, from 5 mm inside its tip to beyond mm past it.
func legBore(ctx context.Context, doc *decad.Document, leg springLeg, radius, beyond float64) *decad.Body {
	n := math.Hypot(leg.dir.X, leg.dir.Y)
	u := r3.Vec{X: -leg.dir.Y / n, Y: leg.dir.X / n}
	w := sketch.NewWorld()
	f := mustPair(r3.NewFrame(leg.tip.Sub(leg.dir.Scale(5)), u, leg.dir.Cross(u)))
	s := mustPair(w.CreateSketch(mustPair(w.CreatePlaneFromFrame(f))))
	c := s.CreateCircle(s.Origin(), radius)
	s.AddConstraint(sketch.NewRadius(c, radius))
	if _, err := s.Solve(ctx); err != nil {
		panic(err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		panic(err)
	}
	return mustPair(decad.Extrude(doc, s, s.Profiles()[0], decad.Distance{D: units.Millimeters(5 + beyond), Dir: decad.Along}).Do(ctx))
}

// buildSpring builds the spring for the jaw angle and returns it in place with its legs in the world frame.
func buildSpring(ctx context.Context, doc *decad.Document, angle float64) (*decad.Body, springLeg, springLeg) {
	p := SpringParams(angle)
	m, err := torsionspring.Build(ctx, doc, p)
	if err != nil {
		panic(fmt.Errorf("build spring: %w", err))
	}
	pose := springPose()
	lower, upper := springLegs(m, p)
	return mustPair(decad.Transform(m.Body, pose).Do(ctx)), lower.posed(pose), upper.posed(pose)
}
