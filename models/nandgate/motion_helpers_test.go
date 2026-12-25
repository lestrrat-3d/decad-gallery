package nandgate

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
)

// posed is one assembled tree with its parts by name.
type posed struct {
	doc   *decad.Document
	parts map[string]*decad.Body
}

func assemblePose(ctx context.Context, pose Tree) (posed, []Part, error) {
	p := posed{doc: decad.New(), parts: map[string]*decad.Body{}}
	parts, err := Assemble(ctx, p.doc, pose)
	for _, part := range parts {
		p.parts[part.Name] = part.Body
	}
	return p, parts, err
}

// overlaps reports whether a and b share any volume.
func (p posed) overlaps(ctx context.Context, a, b *decad.Body) (bool, error) {
	volume, err := p.doc.IntersectionVolume(ctx, a, b)
	var empty *decad.BooleanError
	if errors.As(err, &empty) && empty.Code == decad.BooleanEmpty {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return volume.Value.Base() > 0, nil
}

// drive is a driven part that must be touching its driver: moving it by `by` runs it into the driver.
type drive struct {
	driven, driver string
	by             r3.Vec
}

// barGap is how far both inputs stand clear of the bar, by the gate's own positions.
func barGap(g Gate) float64 { return g.Carrier - (g.A+g.B)/2 - barRest }

// drives lists the contacts that carry the pose's motion from the inputs people press to the last output.
func drives(pose Tree) []drive {
	const into = 0.05
	var out []drive
	for i, g := range []Gate{pose.First, pose.Second, pose.Third} {
		n := func(s string) string { return fmt.Sprintf("%s %d", s, i+1) }
		// The bar touches both inputs until the carrier has met its stop and the inputs go on back. Closer than backOff they
		// count as touching: that is too near for the meshes to measure.
		if barGap(g) < backOff {
			out = append(out, drive{n("bar"), n("input A"), r3.Vec{X: -into}}, drive{n("bar"), n("input B"), r3.Vec{X: -into}})
		}
		if g.Lever > 2*contact {
			out = append(out, drive{n("carrier"), n("lever"), r3.Vec{X: into}})
		}
		// The lever's long pin bears on the front or the rear of its slot, or is crossing between them.
		pin := drivePin(g.Lever)
		if g.Carriage-(pin+leverPin-slotFront) < backOff {
			out = append(out, drive{n("carriage"), n("lever"), r3.Vec{X: -into}})
		} else if pin-leverPin-slotRear-g.Carriage < backOff {
			out = append(out, drive{n("carriage"), n("lever"), r3.Vec{X: into}})
		}
		// Forward, the carriage rests against its stop. A pose sampled within backOff of it is too near for the meshes to
		// measure, so it counts as resting there.
		if g.Carriage > stroke-backOff {
			out = append(out, drive{n("carriage"), n("base"), r3.Vec{X: into}})
		}
	}
	// The link touches whichever side of its play it was last moved from, or neither.
	for _, l := range []struct {
		drive
		play float64
	}{
		{drive{driven: "link A", driver: "carriage 1"}, pose.LinkA - pose.First.Carriage},
		{drive{driven: "input A 3", driver: "link A"}, pose.Third.A - pose.LinkA},
		{drive{driven: "link B", driver: "carriage 2"}, pose.LinkB - pose.Second.Carriage},
		{drive{driven: "input B 3", driver: "link B"}, pose.Third.B - pose.LinkB},
	} {
		if math.Abs(l.play) > linkPlay-2*contact {
			l.by = r3.Vec{X: math.Copysign(into, l.play)}
			out = append(out, l.drive)
		}
	}
	return out
}

// atBody is a copy of the named part moved by v.
func atBody(ctx context.Context, p posed, name string, v r3.Vec) (*decad.Body, error) {
	return at(ctx, p.parts[name], v)
}

// pressed is the tree's four inputs, bit i of state for input i.
func pressed(state int) Inputs {
	var in Inputs
	for i := range in {
		in[i] = Released
		if state>>i&1 != 0 {
			in[i] = Pressed
		}
	}
	return in
}

// strokes lists poses through every way one input can change, from each of the 16 states: steps poses per change.
func strokes(steps int) []Tree {
	var out []Tree
	for state := range 16 {
		for input := range 4 {
			from, to := pressed(state), pressed(state^1<<input)
			pose := SolveTree(from)
			for k := 1; k <= steps; k++ {
				in := from
				in[input] += float64(k) / float64(steps) * (to[input] - from[input])
				pose = pose.Move(in)
				out = append(out, pose)
			}
		}
	}
	return out
}

// atStops is the 16 states with each input at a hard stop: 0, or stroke.
func atStops() []Tree {
	var out []Tree
	for state := range 16 {
		var in Inputs
		for i := range in {
			in[i] = float64(state>>i&1) * stroke
		}
		out = append(out, SolveTree(pressed(state)).Move(in))
	}
	return out
}

// nand is the output a gate must give.
func nand(a, b bool) bool { return !a || !b }
