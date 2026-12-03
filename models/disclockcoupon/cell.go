// Package disclockcoupon builds printable gauges for the disc lock's working fits and motion.
package disclockcoupon

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

const (
	discRadius    = 18.0
	discThickness = 4.0
	gateFloor     = 13.6
	gateWidth     = 8.4
	barWidth      = 3.2
	barLength     = 6.9
	barStart      = 19.1
	barStroke     = 4.0
)

// Cell holds the working surfaces of one disc and sidebar.
type Cell struct {
	Disc, Bar *decad.Body
}

// BuildCell adds one gauge cell's gate disc and locked sidebar to doc. The context and document must be non-nil.
func BuildCell(ctx context.Context, doc *decad.Document) (*Cell, error) {
	disc, err := buildDisc(ctx, doc, 0, 0, 0.6, 0)
	if err != nil {
		return nil, fmt.Errorf("build gate disc: %w", err)
	}
	bar, err := buildBar(ctx, doc, 0, discThickness)
	if err != nil {
		return nil, fmt.Errorf("build sidebar: %w", err)
	}
	for _, part := range []struct {
		name string
		body *decad.Body
	}{{"Discs", disc}, {"Sidebars", bar}} {
		if err := addBody(doc, part.name, part.body); err != nil {
			return nil, err
		}
	}
	return &Cell{Disc: disc, Bar: bar}, nil
}

func buildBar(ctx context.Context, doc *decad.Document, z, height float64) (*decad.Body, error) {
	s, err := sketchAt(r3.Vec{X: barStart + barLength/2, Z: z}, 0)
	if err != nil {
		return nil, err
	}
	roundedRectangle(s, barLength, barWidth, 0.6)
	return extrude(ctx, doc, s, 0, height)
}

func buildDisc(ctx context.Context, doc *decad.Document, z, advance, lead float64, marks int) (*decad.Body, error) {
	takeUp := 2 * math.Asin((slotRadius-drivePinRadius)/(2*driveRadius)) * 180 / math.Pi
	firstCap := homeAngle + takeUp
	s, err := sketchAt(r3.Vec{Z: z}, firstCap)
	if err != nil {
		return nil, err
	}
	circle(s, s.Origin(), discRadius)
	circle(s, s.Origin(), 3)
	holes := 1
	if marks > 0 {
		driveSlot(s, settingAngle-advance-takeUp-firstCap)
		for i := range marks {
			holeAt(s, direction(135+float64(i)*25-firstCap).Scale(7.5), 0.75)
		}
		holes += 1 + marks
	}
	disc, err := extrude(ctx, doc, s, holes, discThickness)
	if err != nil {
		return nil, err
	}
	disc, err = finishRim(ctx, disc, z, discThickness)
	if err != nil {
		return nil, fmt.Errorf("finish disc rim: %w", err)
	}
	return cutGate(ctx, disc, z, -advance, lead)
}

func cutGate(ctx context.Context, disc *decad.Body, z, angle, lead float64) (*decad.Body, error) {
	center := direction(angle).Scale(gateFloor)
	center.Z = z - 1
	s, err := sketchAt(center, angle)
	if err != nil {
		return nil, err
	}
	const round = 0.6
	const half = gateWidth / 2
	bend := math.Sqrt(discRadius*discRadius-half*half) - gateFloor - lead
	end := 20 - gateFloor
	endY := half + end - bend
	seeds := [8][2]float64{
		{0, -half + round}, {round, -half}, {bend, -half}, {end, -endY},
		{end, endY}, {bend, half}, {round, half}, {0, half - round},
	}
	var p [8]*sketch.Point
	for i, v := range seeds {
		p[i] = s.CreatePoint(v[0], v[1])
	}
	lower := s.CreateArc(s.CreatePoint(round, -half+round), p[0], p[1])
	upper := s.CreateArc(s.CreatePoint(round, half-round), p[6], p[7])
	base, top := s.CreateLine(p[1], p[2]), s.CreateLine(p[5], p[6])
	lo, hi := s.CreateLine(p[2], p[3]), s.CreateLine(p[4], p[5])
	inner, outer := s.CreateLine(p[7], p[0]), s.CreateLine(p[3], p[4])
	o := s.Origin()
	s.AddConstraint(
		sketch.NewRadius(lower, round), sketch.NewRadius(upper, round),
		sketch.NewTangent(inner, lower), sketch.NewTangent(base, lower),
		sketch.NewTangent(inner, upper), sketch.NewTangent(top, upper),
		sketch.NewHorizontal(base), sketch.NewHorizontal(top), sketch.NewVertical(inner), sketch.NewVertical(outer),
		sketch.NewPointOnLine(o, inner), sketch.NewDistancePointLine(o, outer, end),
		sketch.NewDistancePointLine(o, base, half), sketch.NewDistancePointLine(o, top, half),
		sketch.NewAngle(base, lo, -45), sketch.NewAngle(top, hi, 45),
		sketch.NewHorizontalDistance(o, p[2], bend), sketch.NewHorizontalDistance(o, p[5], bend),
	)
	pr, err := verifiedProfile(ctx, s, 0)
	if err != nil {
		return nil, fmt.Errorf("verify gate: %w", err)
	}
	return decad.CutExtrude(disc, s, []*sketch.Profile{pr}, distance(discThickness+2)).Do(ctx)
}

func finishRim(ctx context.Context, body *decad.Body, z, height float64) (*decad.Body, error) {
	finished, _, err := edgefinish.Chamfer(ctx, body, r3.Vec{Z: 1}, []float64{z, z + height},
		edgefinish.Long(edgefinish.All), 0.5)
	return finished, err
}

func cutSlot(ctx context.Context, body *decad.Body, z, height, angle, inside, outside, width float64) (*decad.Body, error) {
	center := direction(angle).Scale((inside + outside) / 2)
	center.Z = z - 1
	s, err := sketchAt(center, angle)
	if err != nil {
		return nil, err
	}
	roundedRectangle(s, outside-inside, width, 0.6)
	profile, err := verifiedProfile(ctx, s, 0)
	if err != nil {
		return nil, fmt.Errorf("verify gate: %w", err)
	}
	cut, err := decad.CutExtrude(body, s, []*sketch.Profile{profile}, distance(height+2)).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("cut rounded slot: %w", err)
	}
	return cut, nil
}

func addBody(doc *decad.Document, name string, body *decad.Body) error {
	container, err := doc.Root().ChildNamed(name)
	if err != nil {
		return err
	}
	return container.AddBody(body)
}

func holeAt(s *sketch.Sketch, at r3.Vec, radius float64) {
	center := s.CreatePoint(at.X, at.Y)
	s.AddConstraint(sketch.NewHorizontalDistance(s.Origin(), center, at.X),
		sketch.NewVerticalDistance(s.Origin(), center, at.Y))
	circle(s, center, radius)
}

func direction(angle float64) r3.Vec {
	sine, cosine := math.Sincos(angle * math.Pi / 180)
	return r3.Vec{X: cosine, Y: sine}
}

func sketchAt(origin r3.Vec, angle float64) (*sketch.Sketch, error) {
	u := direction(angle)
	frame, err := r3.NewFrame(origin, u, r3.Vec{X: -u.Y, Y: u.X})
	if err != nil {
		return nil, err
	}
	world := sketch.NewWorld()
	plane, err := world.CreatePlaneFromFrame(frame)
	if err != nil {
		return nil, err
	}
	return world.CreateSketch(plane)
}

func circle(s *sketch.Sketch, center *sketch.Point, radius float64) {
	s.AddConstraint(sketch.NewRadius(s.CreateCircle(center, radius), radius))
}

func verifiedProfile(ctx context.Context, s *sketch.Sketch, holes int) (*sketch.Profile, error) {
	if _, err := s.Solve(ctx); err != nil {
		return nil, err
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, err
	}
	var profile *sketch.Profile
	for _, candidate := range s.Profiles() {
		if !candidate.Valid || len(candidate.Holes) != holes {
			continue
		}
		if profile != nil {
			return nil, fmt.Errorf("several profiles with %d holes", holes)
		}
		profile = candidate
	}
	if profile == nil {
		return nil, fmt.Errorf("no valid profile with %d holes", holes)
	}
	return profile, nil
}

func distance(length float64) decad.Distance {
	return decad.Distance{D: units.Millimeters(length), Dir: decad.Along}
}

func extrude(ctx context.Context, doc *decad.Document, s *sketch.Sketch, holes int, length float64) (*decad.Body, error) {
	profile, err := verifiedProfile(ctx, s, holes)
	if err != nil {
		return nil, err
	}
	return decad.Extrude(doc, s, profile, distance(length)).Do(ctx)
}

func roundedRectangle(s *sketch.Sketch, width, height, radius float64) {
	w, h, r := width/2, height/2, radius
	starts := [8][2]float64{
		{-w + r, -h}, {w - r, -h}, {w, -h + r}, {w, h - r},
		{w - r, h}, {-w + r, h}, {-w, h - r}, {-w, -h + r},
	}
	centers := [4][2]float64{{w - r, -h + r}, {w - r, h - r}, {-w + r, h - r}, {-w + r, -h + r}}
	var points [8]*sketch.Point
	for i, p := range starts {
		points[i] = s.CreatePoint(p[0], p[1])
	}
	var lines [4]*sketch.Line
	var arcs [4]*sketch.Arc
	for i, c := range centers {
		lines[i] = s.CreateLine(points[2*i], points[2*i+1])
		arcs[i] = s.CreateArc(s.CreatePoint(c[0], c[1]), points[2*i+1], points[(2*i+2)%len(points)])
	}
	for i, arc := range arcs {
		s.AddConstraint(sketch.NewRadius(arc, r), sketch.NewTangent(lines[i], arc),
			sketch.NewTangent(lines[(i+1)%len(lines)], arc))
	}
	o := s.Origin()
	s.AddConstraint(
		sketch.NewHorizontal(lines[0]), sketch.NewVertical(lines[1]),
		sketch.NewHorizontal(lines[2]), sketch.NewVertical(lines[3]),
		sketch.NewDistancePointLine(o, lines[0], h), sketch.NewDistancePointLine(o, lines[1], w),
		sketch.NewDistancePointLine(o, lines[2], h), sketch.NewDistancePointLine(o, lines[3], w),
	)
}
