package nandgate

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
)

// posed is one assembled pair with its parts by name.
type posed struct {
	doc   *decad.Document
	parts map[string]*decad.Body
}

func assemblePose(ctx context.Context, pose Pair) (posed, []Part, error) {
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

// collisions assembles the pose and names every pair of bodies that overlap. Verify decides the pairs; the touching
// drive faces it leaves undecided are settled by their overlap volume.
func collisions(ctx context.Context, pose Pair) ([]string, error) {
	p, parts, err := assemblePose(ctx, pose)
	if err != nil {
		return nil, err
	}
	if n := len(p.doc.Bodies()); n != len(parts) {
		return nil, fmt.Errorf("%d bodies for %d parts", n, len(parts))
	}
	names := map[*decad.Body]string{}
	for _, part := range parts {
		names[part.Body] = part.Name
	}
	report, err := p.doc.Verify(ctx)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, x := range report.Interferences {
		out = append(out, fmt.Sprintf("%s / %s: %v", names[x.A], names[x.B], x.Volume.Value))
	}
	for _, d := range report.Diagnostics {
		if d.Pair == nil || fmt.Sprint(d.Code) != "undecided_pair" {
			continue
		}
		hit, err := p.overlaps(ctx, d.Pair.A, d.Pair.B)
		if err != nil {
			return nil, fmt.Errorf("%s / %s: %w", names[d.Pair.A], names[d.Pair.B], err)
		}
		if hit {
			out = append(out, fmt.Sprintf("%s / %s: undecided pair overlaps", names[d.Pair.A], names[d.Pair.B]))
		}
	}
	for _, skipped := range report.SkippedPairs {
		out = append(out, fmt.Sprintf("%s / %s: not checked", names[skipped.A], names[skipped.B]))
	}
	return out, nil
}

// drive is a driven part that must be touching its driver: moving it by `by` runs it into the driver.
type drive struct {
	driven, driver string
	by             r3.Vec
}

// drives lists the contacts that carry the pose's motion from the first gate's inputs to the second gate's output.
func drives(pose Pair) []drive {
	const into = 0.05
	var out []drive
	for i, g := range []Gate{pose.First, pose.Second} {
		n := func(s string) string { return fmt.Sprintf("%s %d", s, i+1) }
		out = append(out, drive{n("bar"), n("input A"), r3.Vec{X: -into}}, drive{n("bar"), n("input B"), r3.Vec{X: -into}})
		if g.Lever > 0 {
			out = append(out, drive{n("carrier"), n("lever"), r3.Vec{X: into}})
		}
		// The bias band pulls the shuttle toward +X against the lever's pin.
		out = append(out, drive{n("shuttle"), n("lever"), r3.Vec{X: into}})
		if g.Shuttle > 0 && g.Shuttle < stroke {
			out = append(out, drive{n("carriage"), n("shuttle"), r3.Vec{X: -into}})
		}
		// At each end of its stroke the carriage rests against its stop post.
		if g.Carriage < 2*contact {
			out = append(out, drive{n("carriage"), n("base"), r3.Vec{X: -into}})
		} else if g.Carriage > stroke-2*contact {
			out = append(out, drive{n("carriage"), n("base"), r3.Vec{X: into}})
		}
	}
	// The link touches whichever side of its play it was last moved from, or neither.
	for _, l := range []struct {
		drive
		play float64
	}{{drive{driven: "link", driver: "carriage 1"}, pose.Link - pose.First.Carriage},
		{drive{driven: "input A 2", driver: "link"}, pose.Second.A - pose.Link}} {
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
