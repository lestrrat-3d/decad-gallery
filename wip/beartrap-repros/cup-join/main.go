package main

import (
	"context"
	"fmt"
	"math"
	"os"
	"github.com/lestrrat-3d/decad/export"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

const (
	cupInnerRadius = 6.3
	cupOuterRadius = 8.3
	cupBackRadius  = 8.8
	cupStartY      = 86.5
	cupFloorY      = 93.0
	cupBackY       = 95.0
	legOpening     = 106.0
)

func main() {
	ctx := context.Background()
	doc := decad.New()

	wall, wallSketch := buildWall(ctx, doc)
	disk, diskSketch := buildBackDisk(ctx, doc)
	combined, err := decad.Union(wall, disk).Do(ctx)
	if err != nil {
		panic(fmt.Errorf("join C wall and full back disk: %w", err))
	}
	if !combined.IsSolid() {
		panic("cup is not a solid")
	}
	mesh, err := combined.Tessellate(ctx, units.Millimeters(0.05), decad.WithVerification(decad.VerifyAll))
	if err != nil {
		panic(fmt.Errorf("verify cup tessellation: %w", err))
	}
	for _, kind := range []string{"step", "stl"} {
		f, e := os.Create(".tmp/beartrap-final-cup."+kind); if e != nil { panic(e) }
		if kind == "step" { e = export.STEP(ctx, f, combined, units.Millimeters(.05), export.WithSTEPName("toy cup"), export.WithSTEPAuthor("Decad"), export.WithSTEPOrganization("Decad")) } else { e = export.STL(ctx, f, combined, units.Millimeters(.05), decad.WithVerification(decad.VerifyAll)) }; if e != nil { panic(e) }; if e = f.Close(); e != nil { panic(e) }
	}
	fmt.Printf("cup solid=%v mesh=%v wallSketch=%v diskSketch=%v\n",
		combined.IsSolid(), mesh != nil, wallSketch != nil, diskSketch != nil)
}

// buildWall makes a 254-degree C wall. Its 106-degree opening covers the jaw
// leg's 96-degree travel with five degrees of clearance at either end.
func buildWall(ctx context.Context, doc *decad.Document) (*decad.Body, *sketch.Sketch) {
	// Positive rotation about +Y moves +X toward -Z. Starting at -5 degrees
	// therefore leaves the opening from -5 through +101 degrees in XZ.
	start := -5 * math.Pi / 180
	u := r3.Vec{X: math.Cos(start), Z: math.Sin(start)}
	f, err := r3.NewFrame(r3.Vec{}, u, r3.Vec{Y: 1})
	if err != nil {
		panic(fmt.Errorf("make C wall section plane: %w", err))
	}
	w := sketch.NewWorld()
	plane, err := w.CreatePlaneFromFrame(f)
	if err != nil {
		panic(fmt.Errorf("create C wall section plane: %w", err))
	}
	s, err := w.CreateSketch(plane)
	if err != nil {
		panic(fmt.Errorf("create C wall section: %w", err))
	}

	// The 0.5 mm radial toe overlaps the back disk by 0.5 mm in Y and avoids
	// a coplanar-only union. The inner floor transition is a true R1 arc.
	a := s.CreatePoint(cupInnerRadius, cupStartY)
	b := s.CreatePoint(cupOuterRadius, cupStartY)
	c := s.CreatePoint(cupOuterRadius, cupFloorY)
	d := s.CreatePoint(cupBackRadius, cupFloorY+0.5)
	e := s.CreatePoint(cupInnerRadius, cupFloorY+0.5)
	lower := s.CreateLine(a, b)
	outer := s.CreateLine(b, c)
	s.CreateLine(c, d)
	floor := s.CreateLine(d, e)
	inner := s.CreateLine(e, a)

	s.AddConstraint(
		sketch.NewHorizontal(lower),
		sketch.NewVertical(outer),
		sketch.NewHorizontal(floor),
		sketch.NewVertical(inner),
		sketch.NewHorizontalDistance(s.Origin(), a, cupInnerRadius),
		sketch.NewVerticalDistance(s.Origin(), a, cupStartY),
		sketch.NewHorizontalDistance(s.Origin(), b, cupOuterRadius),
		sketch.NewVerticalDistance(s.Origin(), c, cupFloorY),
		sketch.NewHorizontalDistance(s.Origin(), d, cupBackRadius),
		sketch.NewVerticalDistance(s.Origin(), d, cupFloorY+0.5),
	)
	root, err := sketch.CreateFillet(s, floor, inner, e, 1.0)
	if err != nil {
		panic(fmt.Errorf("round C wall floor root: %w", err))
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
		panic(fmt.Errorf("revolve C wall through %g degrees: %w", 360-legOpening, err))
	}
	if !body.IsSolid() {
		panic("C wall is not a solid")
	}
	if root == nil {
		panic("C wall root fillet is missing")
	}
	return body, s
}

// buildBackDisk makes the full annular floor, including the Ø2.7 mm pivot-pin
// clearance hole. Its two-millimeter thickness overlaps the C wall by 0.5 mm.
func buildBackDisk(ctx context.Context, doc *decad.Document) (*decad.Body, *sketch.Sketch) {
	f, err := r3.NewFrame(r3.Vec{Y: cupBackY}, r3.Vec{X: 1}, r3.Vec{Z: 1})
	if err != nil {
		panic(fmt.Errorf("make back disk plane: %w", err))
	}
	w := sketch.NewWorld()
	plane, err := w.CreatePlaneFromFrame(f)
	if err != nil {
		panic(fmt.Errorf("create back disk plane: %w", err))
	}
	s, err := w.CreateSketch(plane)
	if err != nil {
		panic(fmt.Errorf("create back disk sketch: %w", err))
	}
	outer := s.CreateCircle(s.Origin(), cupBackRadius)
	bore := s.CreateCircle(s.Origin(), 1.35)
	s.AddConstraint(sketch.NewDiameter(outer, 2*cupBackRadius), sketch.NewDiameter(bore, 2.7))
	if _, err := s.Solve(ctx); err != nil {
		panic(fmt.Errorf("solve back disk sketch: %w", err))
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		panic(fmt.Errorf("verify back disk sketch: %w", err))
	}
	profile := oneProfile(s, "back disk", 1)
	body, err := decad.Extrude(doc, s, profile,
		decad.Distance{D: units.Millimeters(cupBackY - cupFloorY), Dir: decad.Along},
	).Do(ctx)
	if err != nil {
		panic(fmt.Errorf("extrude back disk: %w", err))
	}
	if !body.IsSolid() {
		panic("back disk is not a solid")
	}
	return body, s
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
