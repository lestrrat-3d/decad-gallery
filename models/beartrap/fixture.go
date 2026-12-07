package beartrap

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
	"github.com/lestrrat-3d/decad-gallery/internal/m2fastener"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// Fixture holds the printed base, jaws, spring and spring anchor, and the purchased hardware.
type Fixture struct {
	Base    *decad.Body
	Jaws    [2]*decad.Body
	Pins    [2]*decad.Body
	Collars [4]*decad.Body
	Spring  *decad.Body // printed torsion spring round the positive outer collar
	Anchor  *decad.Body // printed anchor bolted to the moving jaw; it holds the spring's upper leg
	Bolt    *decad.Body // M2 x 10 bolt that clamps the anchor to the moving jaw
	Nut     *decad.Body // M2 nut in the moving jaw's open hex pocket
}

func fixtureBox(ctx context.Context, doc *decad.Document, x, y, z float64, pos r3.Vec) *decad.Body {
	w := sketch.NewWorld()
	s := mustPair(w.CreateSketch(w.XY()))
	r := s.CreateRectangle(0, 0, x, y)
	s.AddConstraint(sketch.NewCoincident(r.A, s.Origin()), sketch.NewHorizontalDistance(r.A, r.B, x),
		sketch.NewVerticalDistance(r.B, r.C, y))
	if _, err := s.Solve(ctx); err != nil {
		panic(err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		panic(err)
	}
	b := mustPair(decad.Extrude(doc, s, s.Profiles()[0], decad.Distance{D: units.Millimeters(z), Dir: decad.Along}).Do(ctx))
	t := mustPair(r3.Translation(pos))
	return mustPair(decad.Transform(b, t).Do(ctx))
}

func fixtureRound(ctx context.Context, doc *decad.Document, x, outer, inner, length float64) *decad.Body {
	w := sketch.NewWorld()
	f := mustPair(r3.NewFrame(r3.Vec{X: x, Z: 32}, r3.Vec{Y: 1}, r3.Vec{Z: 1}))
	p := mustPair(w.CreatePlaneFromFrame(f))
	s := mustPair(w.CreateSketch(p))
	a := s.CreateCircle(s.Origin(), outer)
	s.AddConstraint(sketch.NewRadius(a, outer))
	if inner > 0 {
		b := s.CreateCircle(s.Origin(), inner)
		s.AddConstraint(sketch.NewRadius(b, inner))
	}
	if _, err := s.Solve(ctx); err != nil {
		panic(err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		panic(err)
	}
	for _, profile := range s.Profiles() {
		if profile.Valid && ((inner == 0 && len(profile.Holes) == 0) || (inner > 0 && len(profile.Holes) == 1)) {
			return mustPair(decad.Extrude(doc, s, profile, decad.Distance{D: units.Millimeters(length), Dir: decad.Along}).Do(ctx))
		}
	}
	panic("fixture: no valid round profile")
}

// movingJawPose turns a copy of the jaw 180 degrees about Y, shifts it to X = 4.25 and turns it by angle about the
// pivot, then stands the pair upright.
func movingJawPose(angle float64) r3.Transform {
	turn := mustPair(r3.RotationAround(r3.Vec{}, r3.Vec{Y: 1}, units.Degrees(180)))
	b := mustPair(turn.Then(mustPair(r3.Translation(r3.Vec{X: 4.25}))))
	b = mustPair(b.Then(mustPair(r3.RotationAround(r3.Vec{Y: -8}, r3.Vec{X: 1}, units.Degrees(angle)))))
	return mustPair(b.Then(upright()))
}

// upright turns the pair's Z axis to -Y and lifts the pivot to Z = 32.
func upright() r3.Transform {
	turn := mustPair(r3.RotationAround(r3.Vec{}, r3.Vec{X: 1}, units.Degrees(90)))
	return mustPair(turn.Then(mustPair(r3.Translation(r3.Vec{Z: 40}))))
}

// BuildFixture builds the base, jaws, spring, spring anchor and hardware with the pair at the closed or set pose.
func BuildFixture(ctx context.Context, doc *decad.Document, set bool) *Fixture {
	plate := fixtureBox(ctx, doc, 240, 64, 6, r3.Vec{X: -120, Y: -32})
	plate, _, err := edgefinish.Chamfer(ctx, plate, r3.Vec{Z: 1}, []float64{0, 6}, edgefinish.Outer, .5)
	if err != nil {
		panic(fmt.Errorf("finish base edges: %w", err))
	}
	parts := []*decad.Body{plate}
	for _, x := range []float64{-77.75, -55.25, 50.25, 72.75} {
		p := fixtureBox(ctx, doc, 5, 20, 36, r3.Vec{X: x, Y: -10, Z: 4})
		p = mustPair(decad.Fillet(p, decad.Edges(decad.ParallelTo(r3.Vec{Z: 1})).Exactly(4), units.Millimeters(1)).Do(ctx))
		parts = append(parts, p)
	}
	stop := fixtureBox(ctx, doc, 4, 4, 50, r3.Vec{X: 58, Y: 13, Z: 4})
	stop = mustPair(decad.Fillet(stop, decad.Edges(decad.ParallelTo(r3.Vec{Z: 1})).Exactly(4), units.Millimeters(1)).Do(ctx))
	seat := fixtureBox(ctx, doc, 5, 5, 12, r3.Vec{X: 76, Y: -25, Z: 4})
	seat = mustPair(decad.Fillet(seat, decad.Edges(decad.ParallelTo(r3.Vec{Z: 1})).Exactly(4), units.Millimeters(1)).Do(ctx))
	parts = append(parts, stop, seat)
	base := mustPair(decad.Union(parts...).Do(ctx))
	base = mustPair(decad.Fillet(base, decad.Edges(decad.Concave()).Exactly(48), units.Millimeters(2)).TangentChain().Do(ctx))
	base = mustPair(decad.Cut(base, fixtureRound(ctx, doc, -120, 5, 0, 240)).Do(ctx))
	angle := closedAngle
	if set {
		angle = setAngle
	}
	spring, lower, upper := buildSpring(ctx, doc, angle)
	base = mustPair(decad.Cut(base, legBore(ctx, doc, lower, seatLegRadius, 7)).Do(ctx))
	if _, err := base.Tessellate(ctx, units.Millimeters(.05), decad.WithVerification(decad.VerifyAll)); err != nil {
		panic(fmt.Errorf("verify fixture base: %w", err))
	}
	if set {
		// The anchor is one part in both poses, so its bore follows the closed spring's leg.
		_, _, upper = buildSpring(ctx, decad.New(), closedAngle)
	}
	jaw := cutJawFastener(ctx, doc, BuildJaw(ctx, doc))
	if _, err := jaw.Tessellate(ctx, units.Millimeters(.05), decad.WithVerification(decad.VerifyAll)); err != nil {
		panic(fmt.Errorf("verify jaw with anchor bolt: %w", err))
	}
	other := mustPair(decad.Copy(jaw).Do(ctx))
	a := mustPair(mustPair(r3.Translation(r3.Vec{X: -4.25})).Then(upright()))
	b := movingJawPose(angle)
	toJaw := mustPair(movingJawPose(closedAngle).Inverse())
	anchor := buildAnchor(ctx, doc, upper.posed(toJaw))
	site := posedSite(anchorBolt(), b)
	out := &Fixture{
		Base: base, Jaws: [2]*decad.Body{mustPair(decad.Transform(jaw, a).Do(ctx)), mustPair(decad.Transform(other, b).Do(ctx))},
		Spring: spring, Anchor: mustPair(decad.Transform(anchor, b).Do(ctx)),
		Bolt: mustPair(m2fastener.PlaceBolt(ctx, doc, site)).Body, Nut: mustPair(m2fastener.PlaceNut(ctx, doc, site)).Body,
	}
	for i, x := range []float64{-89, 39} {
		out.Pins[i] = fixtureRound(ctx, doc, x, 4.5, 0, 50)
	}
	for i, x := range []float64{-88.1, -49.9, 39.9, 78.1} {
		out.Collars[i] = fixtureRound(ctx, doc, x, 9, 4.5, 10)
	}
	for _, group := range []struct {
		name   string
		bodies []*decad.Body
	}{
		{"Bases", []*decad.Body{out.Base}}, {"Jaws", out.Jaws[:]}, {"Pins", out.Pins[:]}, {"Collars", out.Collars[:]},
		{"Springs", []*decad.Body{out.Spring}}, {"Spring Anchors", []*decad.Body{out.Anchor}},
		{"Bolts", []*decad.Body{out.Bolt}}, {"Nuts", []*decad.Body{out.Nut}},
	} {
		container := mustPair(doc.Root().ChildNamed(group.name))
		for _, body := range group.bodies {
			if err := container.AddBody(body); err != nil {
				panic(err)
			}
		}
	}
	return out
}
