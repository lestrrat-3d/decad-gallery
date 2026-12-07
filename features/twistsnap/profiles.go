package twistsnap

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

type vertex struct {
	x, y  float64
	round float64
}

func polar(radius, degrees float64) r3.Vec {
	sin, cos := math.Sincos(degrees * math.Pi / 180)
	return r3.Vec{X: radius * cos, Y: radius * sin}
}

func (b *builder) polygonPrism(name string, origin, u, v r3.Vec, length float64, outline []vertex) (*decad.Body, error) {
	return b.prism(name, origin, u, v, length, func(sk *sketch.Sketch) {
		drawPolygon(sk, b.p.Scale, outline)
	})
}

func (b *builder) prism(name string, origin, u, v r3.Vec, length float64, draw func(*sketch.Sketch)) (*decad.Body, error) {
	sk, profile, err := b.profile(name, origin, u, v, draw)
	if err != nil {
		return nil, err
	}
	body, err := decad.Extrude(b.doc, sk, profile, decad.Distance{
		D: units.Millimeters(length * b.p.Scale), Dir: decad.Along,
	}).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("twistsnap: extrude %s: %w", name, err)
	}
	return body, nil
}

func (b *builder) revolve(name string, origin r3.Vec, outline []vertex) (*decad.Body, error) {
	sk, profile, err := b.profile(name, origin, b.f.U(), b.f.N(), func(sk *sketch.Sketch) {
		drawPolygon(sk, b.p.Scale, outline)
	})
	if err != nil {
		return nil, err
	}
	axis := decad.ConstructionAxis{Origin: b.f.ToWorld(origin.Scale(b.p.Scale)), Dir: b.f.N()}
	body, err := decad.Revolve(b.doc, sk, profile, axis, decad.FullRevolution{}).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("twistsnap: revolve %s: %w", name, err)
	}
	return body, nil
}

func (b *builder) profile(name string, origin, u, v r3.Vec, draw func(*sketch.Sketch)) (*sketch.Sketch, *sketch.Profile, error) {
	frame, err := r3.NewFrame(b.f.ToWorld(origin.Scale(b.p.Scale)), u, v)
	if err != nil {
		return nil, nil, fmt.Errorf("twistsnap: %s frame: %w", name, err)
	}
	world := sketch.NewWorld()
	plane, err := world.CreatePlaneFromFrame(frame)
	if err != nil {
		return nil, nil, fmt.Errorf("twistsnap: %s plane: %w", name, err)
	}
	sk, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("twistsnap: %s sketch: %w", name, err)
	}
	draw(sk)
	if _, err := sk.Solve(b.ctx); err != nil {
		return nil, nil, fmt.Errorf("twistsnap: solve %s sketch: %w", name, err)
	}
	if err := sketchcheck.VerifyFullyConstrained(b.ctx, sk); err != nil {
		return nil, nil, fmt.Errorf("twistsnap: verify %s sketch: %w", name, err)
	}
	profiles := sk.Profiles()
	if len(profiles) != 1 || !profiles[0].Valid || len(profiles[0].Holes) != 0 {
		return nil, nil, fmt.Errorf("twistsnap: %s sketch needs one valid outer profile", name)
	}
	b.sketches = append(b.sketches, sk)
	return sk, profiles[0], nil
}

// drawPolygon constrains each edge by its supporting line. Marked right angles retain exact tangent arcs.
func drawPolygon(sk *sketch.Sketch, scale float64, outline []vertex) {
	type corner struct {
		in, out, center *sketch.Point
	}
	corners := make([]corner, len(outline))
	for i, v := range outline {
		if v.round == 0 {
			point := sk.CreatePoint(v.x*scale, v.y*scale)
			corners[i] = corner{in: point, out: point}
			continue
		}
		prev := outline[(i+len(outline)-1)%len(outline)]
		next := outline[(i+1)%len(outline)]
		backX, backY := prev.x-v.x, prev.y-v.y
		nextX, nextY := next.x-v.x, next.y-v.y
		backLength, nextLength := math.Hypot(backX, backY), math.Hypot(nextX, nextY)
		backX, backY = backX/backLength*v.round, backY/backLength*v.round
		nextX, nextY = nextX/nextLength*v.round, nextY/nextLength*v.round
		in := sk.CreatePoint((v.x+backX)*scale, (v.y+backY)*scale)
		out := sk.CreatePoint((v.x+nextX)*scale, (v.y+nextY)*scale)
		center := sk.CreatePoint((v.x+backX+nextX)*scale, (v.y+backY+nextY)*scale)
		start, end := in, out
		if backX*nextY-backY*nextX > 0 {
			start, end = end, start
		}
		sk.AddConstraint(sketch.NewRadius(sk.CreateArc(center, start, end), v.round*scale))
		corners[i] = corner{in: in, out: out, center: center}
	}
	lines := make([]*sketch.Line, len(outline))
	var datum *sketch.Line
	for i, a := range outline {
		j := (i + 1) % len(outline)
		z := outline[j]
		start := corners[i].out
		line := sk.CreateLine(start, corners[j].in)
		lines[i] = line
		switch {
		case a.y == z.y:
			sk.AddConstraint(sketch.NewHorizontal(line), sketch.NewVerticalDistance(sk.Origin(), start, a.y*scale))
		case a.x == z.x:
			sk.AddConstraint(sketch.NewVertical(line), sketch.NewHorizontalDistance(sk.Origin(), start, a.x*scale))
		default:
			if datum == nil {
				datum = sk.CreateLine(sk.Origin(), sketchcheck.DimensionPoint(sk, scale, 0))
				datum.SetConstruction(true)
			}
			dx, dy := z.x-a.x, z.y-a.y
			sk.AddConstraint(sketch.NewAngle(datum, line, math.Atan2(dy, dx)*180/math.Pi))
			// The preceding leg already fixes one coordinate of the diagonal's start.
			prev := outline[(i+len(outline)-1)%len(outline)]
			if prev.x == a.x {
				sk.AddConstraint(sketch.NewVerticalDistance(sk.Origin(), start, a.y*scale))
			} else {
				sk.AddConstraint(sketch.NewHorizontalDistance(sk.Origin(), start, a.x*scale))
			}
		}
	}
	for i, c := range corners {
		if c.center == nil {
			continue
		}
		inRadius, outRadius := sk.CreateLine(c.center, c.in), sk.CreateLine(c.center, c.out)
		inRadius.SetConstruction(true)
		outRadius.SetConstruction(true)
		sk.AddConstraint(
			sketch.NewPerpendicular(lines[(i+len(lines)-1)%len(lines)], inRadius),
			sketch.NewPerpendicular(lines[i], outRadius),
		)
	}
}

func drawFlange(sk *sketch.Sketch, scale float64) {
	const flangeRadius = 12.5
	const rootRadius = 1.5
	const halfWidth = 3
	const endX = 17
	var inner, ends [2][2]*sketch.Point
	centerDistance := flangeRadius + rootRadius
	centerY := halfWidth + rootRadius
	centerX := math.Sqrt(centerDistance*centerDistance - centerY*centerY)
	tangentY := centerY * flangeRadius / centerDistance
	for row, sy := range []float64{-1, 1} {
		for col, sx := range []float64{-1, 1} {
			center := sketchcheck.DimensionPoint(sk, sx*centerX*scale, sy*centerY*scale)
			inside := sk.CreatePoint(sx*centerX*flangeRadius/centerDistance*scale, sy*tangentY*scale)
			outside := sk.CreatePoint(sx*centerX*scale, sy*halfWidth*scale)
			sk.AddConstraint(
				sketch.NewVerticalDistance(sk.Origin(), inside, sy*tangentY*scale),
				sketch.NewHorizontalDistance(sk.Origin(), outside, sx*centerX*scale),
			)
			inner[row][col] = inside
			if sx*sy > 0 {
				sk.CreateArc(center, inside, outside)
			} else {
				sk.CreateArc(center, outside, inside)
			}
			end := sk.CreatePoint(sx*endX*scale, sy*halfWidth*scale)
			sk.AddConstraint(sketch.NewHorizontal(sk.CreateLine(outside, end)),
				sketch.NewHorizontalDistance(sk.Origin(), end, sx*endX*scale))
			ends[row][col] = end
		}
	}
	sk.AddConstraint(
		sketch.NewRadius(sk.CreateArc(sk.Origin(), inner[0][0], inner[0][1]), flangeRadius*scale),
		sketch.NewRadius(sk.CreateArc(sk.Origin(), inner[1][1], inner[1][0]), flangeRadius*scale),
	)
	left, right := sk.CreatePoint(-endX*scale, 0), sk.CreatePoint(endX*scale, 0)
	sk.CreateArc(left, ends[1][0], ends[0][0])
	sk.CreateArc(right, ends[0][1], ends[1][1])
	sk.AddConstraint(
		sketch.NewHorizontalDistance(sk.Origin(), left, -endX*scale),
		sketch.NewHorizontalDistance(sk.Origin(), right, endX*scale),
	)
}
