// Command cup-keyed prototypes the separate torsion-spring retainer parts.
// It intentionally does not render or write gallery model files.
package main

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

const (
	cupInnerRadius = 6.35
	cupOuterRadius = 8.35
	cupStartY      = 86.35
	cupEndY        = 93.15
	capStartY      = 93.15
	capEndY        = 95.15
	capOuterRadius = 10.7
	capInnerRadius = 1.35
	keyRadius      = 7.35
	keySide        = 2.0
	keyLength      = 2.0
	keyOverlap     = 0.2
	legOpening     = 106.0
	springEnvelope = 4.666
	pivotHeight    = 17.2
)

var keyAngles = []float64{130, 180, 230}

func main() {
	ctx := context.Background()
	doc := decad.New()

	wall := buildWall(ctx, doc)
	for _, angle := range keyAngles {
		key := buildKey(ctx, doc, angle)
		var err error
		wall, err = decad.Union(wall, key).Do(ctx)
		if err != nil {
			panic(fmt.Errorf("join key at %g degrees to C wall: %w", angle, err))
		}
	}
	if !wall.IsSolid() {
		panic("keyed C wall is not solid")
	}

	cap := buildCap(ctx, doc)
	for _, angle := range keyAngles {
		slot := buildSlotTool(ctx, doc, angle)
		var err error
		cap, err = decad.Cut(cap, slot).Do(ctx)
		if err != nil {
			panic(fmt.Errorf("cut cap slot at %g degrees: %w", angle, err))
		}
	}
	postKey := buildPostKey(ctx, doc)
	cap, err := decad.Union(cap, postKey).Do(ctx)
	if err != nil {
		panic(fmt.Errorf("join post antirotation key to cap: %w", err))
	}
	if !cap.IsSolid() {
		panic("slotted cap is not solid")
	}
	placement, err := r3.Translation(r3.Vec{X: 22, Z: pivotHeight})
	if err != nil {
		panic(fmt.Errorf("place retainer at pivot: %w", err))
	}
	wall, err = decad.Transform(wall, placement).Do(ctx)
	if err != nil {
		panic(fmt.Errorf("place keyed C wall: %w", err))
	}
	cap, err = decad.Transform(cap, placement).Do(ctx)
	if err != nil {
		panic(fmt.Errorf("place slotted cap: %w", err))
	}

	wallMesh, err := wall.Tessellate(ctx, units.Millimeters(0.001), decad.WithVerification(decad.VerifyAll))
	if err != nil {
		panic(fmt.Errorf("verify keyed C wall: %w", err))
	}
	capMesh, err := cap.Tessellate(ctx, units.Millimeters(0.001), decad.WithVerification(decad.VerifyAll))
	if err != nil {
		panic(fmt.Errorf("verify slotted cap: %w", err))
	}
	fmt.Printf("keyed wall solid=%t mesh=%t; cap solid=%t mesh=%t; spring envelope=%.3f mm\n",
		wall.IsSolid(), wallMesh != nil, cap.IsSolid(), capMesh != nil, springEnvelope)
	fmt.Printf("axial wall %.2f mm; spring side clearance %.3f mm each; cap %.2f mm\n",
		cupEndY-cupStartY, (cupEndY-cupStartY-springEnvelope)/2, capEndY-capStartY)
	fmt.Printf("cap bottom %.2f mm above the base top at z=6 mm\n", pivotHeight-capOuterRadius-6)
	fmt.Println("Key-to-wall and post-key R1 junction rounds remain unmodeled; see prototype notes.")
}

// buildWall makes the 254-degree C wall around the pivot axis. The opening
// covers the six-turn spring leg's 96-degree sweep with five degrees of margin.
func buildWall(ctx context.Context, doc *decad.Document) *decad.Body {
	start := -5 * math.Pi / 180
	radial := r3.Vec{X: math.Cos(start), Z: math.Sin(start)}
	frame, err := r3.NewFrame(r3.Vec{}, radial, r3.Vec{Y: 1})
	if err != nil {
		panic(fmt.Errorf("make C wall section frame: %w", err))
	}
	world := sketch.NewWorld()
	plane, err := world.CreatePlaneFromFrame(frame)
	if err != nil {
		panic(fmt.Errorf("create C wall section plane: %w", err))
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		panic(fmt.Errorf("create C wall section: %w", err))
	}

	a := s.CreatePoint(cupInnerRadius, cupStartY)
	b := s.CreatePoint(cupOuterRadius, cupStartY)
	c := s.CreatePoint(cupOuterRadius, cupEndY)
	d := s.CreatePoint(cupInnerRadius, cupEndY)
	lower := s.CreateLine(a, b)
	outer := s.CreateLine(b, c)
	upper := s.CreateLine(c, d)
	inner := s.CreateLine(d, a)
	s.AddConstraint(
		sketch.NewHorizontal(lower), sketch.NewVertical(outer),
		sketch.NewHorizontal(upper), sketch.NewVertical(inner),
		sketch.NewHorizontalDistance(s.Origin(), a, cupInnerRadius),
		sketch.NewVerticalDistance(s.Origin(), a, cupStartY),
		sketch.NewHorizontalDistance(s.Origin(), b, cupOuterRadius),
		sketch.NewVerticalDistance(s.Origin(), c, cupEndY),
	)
	if _, err := sketch.CreateFillet(s, upper, inner, d, 1.0); err != nil {
		panic(fmt.Errorf("round C wall inside root R1: %w", err))
	}
	if _, err := s.Solve(ctx); err != nil {
		panic(fmt.Errorf("solve C wall section: %w", err))
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		panic(fmt.Errorf("verify C wall section: %w", err))
	}
	profile := oneProfile(s, "C wall", 0)
	body, err := decad.Revolve(doc, s, profile,
		decad.ConstructionAxis{Dir: r3.Vec{Y: 1}},
		decad.AngleExtent{A: units.Degrees(360 - legOpening), Dir: decad.Along},
	).Do(ctx)
	if err != nil {
		panic(fmt.Errorf("revolve C wall: %w", err))
	}
	return body
}

// buildKey adds a rounded 2 mm square key at the C wall's open end. The key
// starts 0.2 mm inside the wall to give the union positive volume.
func buildKey(ctx context.Context, doc *decad.Document, degrees float64) *decad.Body {
	a := degrees * math.Pi / 180
	radial := r3.Vec{X: math.Cos(a), Z: math.Sin(a)}
	center := r3.Vec{X: keyRadius * radial.X, Y: cupEndY - keyOverlap, Z: keyRadius * radial.Z}
	tangent := r3.Vec{X: -radial.Z, Z: radial.X}
	frame, err := r3.NewFrame(center, radial, tangent)
	if err != nil {
		panic(fmt.Errorf("make key frame at %g degrees: %w", degrees, err))
	}
	world := sketch.NewWorld()
	plane, err := world.CreatePlaneFromFrame(frame)
	if err != nil {
		panic(fmt.Errorf("create key plane: %w", err))
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		panic(fmt.Errorf("create key sketch: %w", err))
	}
	rect := s.CreateRectangle(-keySide/2, -keySide/2, keySide/2, keySide/2)
	lines := [4]*sketch.Line{rect.AB, rect.BC, rect.CD, rect.DA}
	corners := [4]*sketch.Point{rect.A, rect.B, rect.C, rect.D}
	s.AddConstraint(
		sketch.NewDistancePointLine(s.Origin(), lines[0], keySide/2),
		sketch.NewDistancePointLine(s.Origin(), lines[1], keySide/2),
		sketch.NewDistancePointLine(s.Origin(), lines[2], keySide/2),
		sketch.NewDistancePointLine(s.Origin(), lines[3], keySide/2),
	)
	for i := range corners {
		if _, err := sketch.CreateFillet(s, lines[(i+3)%4], lines[i], corners[i], 0.5); err != nil {
			panic(fmt.Errorf("round key corner %d R0.5: %w", i, err))
		}
	}
	// The face-to-face junction with the C wall needs a body R1 fillet. This
	// prototype does not claim that a profile corner round substitutes for it.
	if _, err := s.Solve(ctx); err != nil {
		panic(fmt.Errorf("solve key sketch: %w", err))
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		panic(fmt.Errorf("verify key sketch: %w", err))
	}
	profile := oneProfile(s, "key", 0)
	body, err := decad.Extrude(doc, s, profile,
		decad.Distance{D: units.Millimeters(keyLength), Dir: decad.Against},
	).Do(ctx)
	if err != nil {
		panic(fmt.Errorf("extrude key at %g degrees: %w", degrees, err))
	}
	return body
}

func buildCap(ctx context.Context, doc *decad.Document) *decad.Body {
	frame, err := r3.NewFrame(r3.Vec{Y: capEndY}, r3.Vec{X: 1}, r3.Vec{Z: 1})
	if err != nil {
		panic(fmt.Errorf("make cap plane frame: %w", err))
	}
	world := sketch.NewWorld()
	plane, err := world.CreatePlaneFromFrame(frame)
	if err != nil {
		panic(fmt.Errorf("create cap plane: %w", err))
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		panic(fmt.Errorf("create cap sketch: %w", err))
	}
	outer := s.CreateCircle(s.Origin(), capOuterRadius)
	bore := s.CreateCircle(s.Origin(), capInnerRadius)
	s.AddConstraint(sketch.NewRadius(outer, capOuterRadius), sketch.NewRadius(bore, capInnerRadius))
	if _, err := s.Solve(ctx); err != nil {
		panic(fmt.Errorf("solve cap sketch: %w", err))
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		panic(fmt.Errorf("verify cap sketch: %w", err))
	}
	profile := oneProfile(s, "cap", 1)
	body, err := decad.Extrude(doc, s, profile,
		decad.Distance{D: units.Millimeters(capEndY - capStartY), Dir: decad.Along},
	).Do(ctx)
	if err != nil {
		panic(fmt.Errorf("extrude cap: %w", err))
	}
	return body
}

// buildSlotTool makes one R0.5-cornered 2.7 mm square through-slot. The 2 mm
// key leaves 0.35 mm clearance on each of its four faces.
func buildSlotTool(ctx context.Context, doc *decad.Document, degrees float64) *decad.Body {
	a := degrees * math.Pi / 180
	radial := r3.Vec{X: math.Cos(a), Z: math.Sin(a)}
	center := r3.Vec{X: keyRadius * radial.X, Y: capEndY, Z: keyRadius * radial.Z}
	tangent := r3.Vec{X: -radial.Z, Z: radial.X}
	frame, err := r3.NewFrame(center, radial, tangent)
	if err != nil {
		panic(fmt.Errorf("make slot frame at %g degrees: %w", degrees, err))
	}
	world := sketch.NewWorld()
	plane, err := world.CreatePlaneFromFrame(frame)
	if err != nil {
		panic(fmt.Errorf("create slot plane: %w", err))
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		panic(fmt.Errorf("create slot sketch: %w", err))
	}
	h := 1.35
	rect := s.CreateRectangle(-h, -h, h, h)
	lines := [4]*sketch.Line{rect.AB, rect.BC, rect.CD, rect.DA}
	corners := [4]*sketch.Point{rect.A, rect.B, rect.C, rect.D}
	s.AddConstraint(
		sketch.NewDistancePointLine(s.Origin(), lines[0], h),
		sketch.NewDistancePointLine(s.Origin(), lines[1], h),
		sketch.NewDistancePointLine(s.Origin(), lines[2], h),
		sketch.NewDistancePointLine(s.Origin(), lines[3], h),
	)
	for i := range corners {
		if _, err := sketch.CreateFillet(s, lines[(i+3)%4], lines[i], corners[i], 0.5); err != nil {
			panic(fmt.Errorf("round slot corner %d R0.5: %w", i, err))
		}
	}
	if _, err := s.Solve(ctx); err != nil {
		panic(fmt.Errorf("solve slot sketch: %w", err))
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		panic(fmt.Errorf("verify slot sketch: %w", err))
	}
	profile := oneProfile(s, "slot tool", 0)
	body, err := decad.Extrude(doc, s, profile,
		decad.Distance{D: units.Millimeters(capEndY - capStartY + 0.2), Dir: decad.Along},
	).Do(ctx)
	if err != nil {
		panic(fmt.Errorf("extrude slot tool: %w", err))
	}
	return body
}

// buildPostKey adds a 2 mm square key at radius 4.9 mm, 270 degrees around
// the pivot. It enters a matching 2.7 mm pocket in an outer-post cheek flange.
// The key bridges the 0.35 mm axial gap and engages the 2 mm-deep pocket.
func buildPostKey(ctx context.Context, doc *decad.Document) *decad.Body {
	const angle = 270.0
	a := angle * math.Pi / 180
	radial := r3.Vec{X: math.Cos(a), Z: math.Sin(a)}
	tangent := r3.Vec{X: -radial.Z, Z: radial.X}
	center := r3.Vec{X: 4.9 * radial.X, Y: capEndY - 0.15, Z: 4.9 * radial.Z}
	frame, err := r3.NewFrame(center, radial, tangent)
	if err != nil {
		panic(fmt.Errorf("make post-key frame: %w", err))
	}
	world := sketch.NewWorld()
	plane, err := world.CreatePlaneFromFrame(frame)
	if err != nil {
		panic(fmt.Errorf("create post-key plane: %w", err))
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		panic(fmt.Errorf("create post-key sketch: %w", err))
	}
	rect := s.CreateRectangle(-keySide/2, -keySide/2, keySide/2, keySide/2)
	lines := [4]*sketch.Line{rect.AB, rect.BC, rect.CD, rect.DA}
	corners := [4]*sketch.Point{rect.A, rect.B, rect.C, rect.D}
	s.AddConstraint(
		sketch.NewDistancePointLine(s.Origin(), lines[0], keySide/2),
		sketch.NewDistancePointLine(s.Origin(), lines[1], keySide/2),
		sketch.NewDistancePointLine(s.Origin(), lines[2], keySide/2),
		sketch.NewDistancePointLine(s.Origin(), lines[3], keySide/2),
	)
	for i := range corners {
		if _, err := sketch.CreateFillet(s, lines[(i+3)%4], lines[i], corners[i], 0.5); err != nil {
			panic(fmt.Errorf("round post-key corner %d R0.5: %w", i, err))
		}
	}
	if _, err := s.Solve(ctx); err != nil {
		panic(fmt.Errorf("solve post-key sketch: %w", err))
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		panic(fmt.Errorf("verify post-key sketch: %w", err))
	}
	profile := oneProfile(s, "post antirotation key", 0)
	body, err := decad.Extrude(doc, s, profile,
		decad.Distance{D: units.Millimeters(2.5), Dir: decad.Against},
	).Do(ctx)
	if err != nil {
		panic(fmt.Errorf("extrude post antirotation key: %w", err))
	}
	return body
}

func oneProfile(s *sketch.Sketch, name string, holes int) *sketch.Profile {
	var found *sketch.Profile
	for _, profile := range s.Profiles() {
		if !profile.Valid || len(profile.Holes) != holes {
			continue
		}
		if found != nil {
			panic(fmt.Sprintf("%s has multiple valid profiles with %d holes", name, holes))
		}
		found = profile
	}
	if found == nil {
		panic(fmt.Sprintf("%s has no valid profile with %d holes", name, holes))
	}
	return found
}
