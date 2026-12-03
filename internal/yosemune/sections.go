// Package yosemune builds stock sections shared by the hip-roof corner models.
package yosemune

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// SectionSketch creates a sketch in a fresh world on the given frame.
func SectionSketch(frame r3.Frame) (*sketch.Sketch, error) {
	world := sketch.NewWorld()
	plane, err := world.CreatePlaneFromFrame(frame)
	if err != nil {
		return nil, err
	}
	return world.CreateSketch(plane)
}

// ExtrudeSection verifies and extrudes the sketch's single closed profile.
func ExtrudeSection(ctx context.Context, doc *decad.Document, sk *sketch.Sketch, length float64) (*decad.Body, error) {
	if _, err := sk.Solve(ctx); err != nil {
		return nil, fmt.Errorf("solve section: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, sk); err != nil {
		return nil, fmt.Errorf("verify section: %w", err)
	}
	var profile *sketch.Profile
	for _, candidate := range sk.Profiles() {
		if !candidate.Valid || len(candidate.Holes) != 0 {
			continue
		}
		if profile != nil {
			return nil, fmt.Errorf("multiple valid section profiles")
		}
		profile = candidate
	}
	if profile == nil {
		return nil, fmt.Errorf("no valid section profile")
	}
	return decad.Extrude(doc, sk, profile, decad.Distance{D: units.Millimeters(length), Dir: decad.Along}).Do(ctx)
}

// RectangularPrism builds and returns a dimensioned rectangle and its extrusion.
func RectangularPrism(ctx context.Context, doc *decad.Document, frame r3.Frame, x, y, width, height, length float64) (
	*decad.Body, *sketch.Sketch, error,
) {
	sk, err := SectionSketch(frame)
	if err != nil {
		return nil, nil, err
	}
	rect := sk.CreateRectangle(x, y, x+width, y+height)
	sk.AddConstraint(
		sketch.NewHorizontalDistance(sk.Origin(), rect.A, x),
		sketch.NewVerticalDistance(sk.Origin(), rect.A, y),
		sketch.NewHorizontalDistance(rect.A, rect.B, width),
		sketch.NewVerticalDistance(rect.B, rect.C, height),
	)
	body, err := ExtrudeSection(ctx, doc, sk, length)
	if err != nil {
		return nil, nil, err
	}
	return body, sk, nil
}
