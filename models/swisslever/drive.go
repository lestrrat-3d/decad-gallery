package swisslever

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// Winding Crank and Crank Collar heights and dimensions in mm. The crank's arm runs along local +Y from the escape
// arbor to the handle, which stands forward (+Z) from the arm's front face.
const (
	crankHubRadius   = 11.0
	crankEndRadius   = 9.0
	crankThrow       = 30.0
	crankLow         = 34.30
	crankHigh        = 37.30
	handleRadius     = 6.0
	handleLength     = 20.0
	handleRootRound  = 1.5
	keyedCounterLow  = 33.30
	keyedCounterLong = 3.0
	keyedCounterR    = 3.75
	keyedCounterFlat = 3.35
	crankSocketLong  = 5.0
	collarLow        = 33.25
	collarLong       = 3.0
	collarRadius     = 3.7
	collarFlat       = 3.3
	collarBoreLow    = 32.25
	collarBoreLong   = 5.0
)

// crankHandleTop is the height of the handle's top face.
const crankHandleTop = crankHigh + handleLength

// crankArmSketch draws the arm's outline at height z: the hub arc about the escape arbor, the end arc about the
// handle's axis at (0, crankThrow), and the two straight sides tangent to both.
func (b *builder) crankArmSketch(z float64) (*sketch.Sketch, error) {
	s, err := b.flat("winding crank", 0, 0, z)
	if err != nil {
		return nil, err
	}
	o := s.Origin()
	end := s.CreatePoint(0, crankThrow)
	s.AddConstraint(sketch.NewVerticalPoints(o, end), sketch.NewVerticalDistance(o, end, crankThrow))
	// The sides touch both arcs at angle β above the arm's cross line: sin β = (r_hub - r_end) / throw.
	beta := math.Asin((crankHubRadius - crankEndRadius) / crankThrow)
	at := func(c Pt, r, a float64) *sketch.Point { p := c.Add(Polar(r, a)); return s.CreatePoint(p.X, p.Y) }
	top := Pt{0, crankThrow}
	p1 := at(Pt{}, crankHubRadius, beta)
	p2 := at(Pt{}, crankHubRadius, math.Pi-beta)
	q1 := at(top, crankEndRadius, beta)
	q2 := at(top, crankEndRadius, math.Pi-beta)
	hub := s.CreateArc(o, p2, p1)
	tip := s.CreateArc(end, q1, q2)
	right := s.CreateLine(p1, q1)
	left := s.CreateLine(q2, p2)
	s.AddConstraint(
		sketch.NewRadius(hub, crankHubRadius), sketch.NewRadius(tip, crankEndRadius),
		sketch.NewTangent(right, hub), sketch.NewTangent(right, tip),
		sketch.NewTangent(left, hub), sketch.NewTangent(left, tip),
	)
	return s, nil
}

// buildCrank builds the winding crank about the origin: the arm with the keyed rear counterbore that takes the Crank
// Collar and the end-family D socket through its floor, and the round handle standing on the arm's far end with a root
// round. The large faces of the arm are chamfered; the handle's root round ends 1.5 mm inside the arm's outline, so no
// chamfered loop touches it.
func (b *builder) buildCrank() (*decad.Body, error) {
	s, err := b.crankArmSketch(crankLow)
	if err != nil {
		return nil, err
	}
	arm, err := b.extrude(s, 0, crankHigh-crankLow, "winding crank arm")
	if err != nil {
		return nil, err
	}
	face := decad.Faces(decad.FaceCreatedBy(decad.CapEnd(arm))).Exactly(1)
	arm, err = decad.Boss(arm, face, r3.NewVec(0, crankThrow, crankHigh), units.Millimeters(2*handleRadius),
		units.Millimeters(handleLength)).RootFillet(units.Millimeters(handleRootRound)).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("winding crank handle: boss: %w", err)
	}
	counter, err := b.dTool("crank counterbore", 0, 0, keyedCounterLow, keyedCounterR, keyedCounterFlat, keyedCounterLong)
	if err != nil {
		return nil, err
	}
	if arm, err = b.cut(arm, counter, "crank counterbore"); err != nil {
		return nil, err
	}
	socket, err := b.dTool("crank socket", 0, 0, keyedCounterLow, EndBoreRadius, EndBoreFlat, crankSocketLong)
	if err != nil {
		return nil, err
	}
	if arm, err = b.cut(arm, socket, "crank socket"); err != nil {
		return nil, err
	}
	out, err := b.finish(arm, []float64{crankLow, crankHigh}, crankChamferLoops)
	if err != nil {
		return nil, fmt.Errorf("winding crank edges: %w", err)
	}
	return out, nil
}

// crankChamferLoops keeps the arm's outline on both faces and the counterbore's rim on the rear face. The socket's rim
// on the front face is 11.6 mm long, under the 20 mm of a long edge run, and stays sharp.
func crankChamferLoops(l *decad.Loop, e []*decad.Edge) bool {
	if l.IsOuter() {
		return true
	}
	return math.Abs(e[0].Start().Position().Value.Z-crankLow) < 1e-3
}

// buildCrankCollar builds the keyed D ring that holds the crank clear of the front plate, about the origin, with the
// end-family D bore through it.
func (b *builder) buildCrankCollar() (*decad.Body, error) {
	ring, err := b.dTool("crank collar", 0, 0, collarLow, collarRadius, collarFlat, collarLong)
	if err != nil {
		return nil, err
	}
	bore, err := b.dTool("crank collar bore", 0, 0, collarBoreLow, EndBoreRadius, EndBoreFlat, collarBoreLong)
	if err != nil {
		return nil, err
	}
	return b.cut(ring, bore, "crank collar bore")
}
