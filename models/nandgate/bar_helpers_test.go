package nandgate

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
)

// nearBar is three poses that differ in how the third gate's inputs stand to its bar: they push it, they have only just
// gone back from it, and they stand part of the clearance away.
func nearBar() []Tree {
	var out []Tree
	for _, gap := range [][2]float64{{0, contact * 1.5}, {contact * 1.5, backOff}, {backOff, 0.35}} {
		for _, p := range strokes(32) {
			if b := barGap(p.Third); b >= gap[0] && b < gap[1] {
				out = append(out, p)
				break
			}
		}
	}
	return out
}

// shifted is places with the named part moved x along X.
func shifted(places []Placement, name string, x float64) []Placement {
	for i, p := range places {
		if p.Name == name {
			places[i].At, _ = p.At.Then(shiftBy(x, 0, 0))
		}
	}
	return places
}

// barPoses lists every different way the inputs and the bar of one gate stand to each other in the poses.
func barPoses(poses []Tree) []Gate {
	seen := map[[3]float64]bool{}
	var out []Gate
	for _, p := range poses {
		for _, g := range []Gate{p.First, p.Second, p.Third} {
			at := [3]float64{g.A - g.Carrier, g.B - g.Carrier, g.Bar}
			for i := range at {
				at[i] = math.Round(at[i]*1e6) / 1e6
			}
			if !seen[at] {
				seen[at] = true
				out = append(out, g)
			}
		}
	}
	return out
}

// overlapsUnmoved reports whether a and b share any volume, and fails when Decad found none only after it shifted a body.
// Such a shift is up to 0.01, so it could hide an overlap of that size.
func (p posed) overlapsUnmoved(ctx context.Context, a, b *decad.Body) (bool, error) {
	volume, err := p.doc.IntersectionVolume(ctx, a, b)
	var empty *decad.BooleanError
	if errors.As(err, &empty) && empty.Code == decad.BooleanEmpty {
		for _, d := range empty.OperationDiagnostics() {
			if d.Code == decad.OpDiagGapShiftApplied {
				return false, fmt.Errorf("found apart only after a shift: %s", d.Message)
			}
		}
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return volume.Value.Base() > 0, nil
}

// barOverlaps names the inputs that share volume with the gate's bar, with both inputs moved x toward it.
func barOverlaps(ctx context.Context, g Gate, x float64) ([]string, error) {
	var places []Placement
	for _, p := range module(g, 1, r3.Vec{}, WithA) {
		if p.Source == "input" || p.Source == "bar" {
			places = append(places, p)
		}
	}
	places = shifted(shifted(places, "input A 1", x), "input B 1", x)
	p := posed{doc: decad.New(), parts: map[string]*decad.Body{}}
	parts, err := assemble(ctx, p.doc, places)
	if err != nil {
		return nil, err
	}
	for _, part := range parts {
		p.parts[part.Name] = part.Body
	}
	var out []string
	for _, input := range []string{"input A 1", "input B 1"} {
		hit, err := p.overlapsUnmoved(ctx, p.parts[input], p.parts["bar 1"])
		if err != nil {
			return nil, err
		}
		if hit {
			out = append(out, input+" overlaps the bar")
		}
	}
	return out, nil
}
