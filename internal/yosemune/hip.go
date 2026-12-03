package yosemune

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// HipHalfWidth is half of the 90 mm hip stock section.
const HipHalfWidth = 45

var hipAxis = r3.Vec{X: 2.0 / 3, Y: 2.0 / 3, Z: 1.0 / 3}

// HipFrame places the normal section with transverse U, upward V, and N pointing inboard.
func HipFrame(origin r3.Vec) (r3.Frame, error) {
	across := r3.Vec{X: -math.Sqrt2 / 2, Y: math.Sqrt2 / 2}
	return r3.NewFrame(origin, across, hipAxis.Cross(across))
}

// HipStock defines the normal section and inclined run lengths in millimeters.
type HipStock struct {
	Depth, BackingDrop float64
	Outboard, Inboard  float64
}

// Validate checks that both sides and the crown flat have positive size.
func (h HipStock) Validate() error {
	if !(h.BackingDrop > 0 && h.BackingDrop < HipHalfWidth/3) {
		return fmt.Errorf("hip backing drop must be between 0 and %g mm, got %g", float64(HipHalfWidth)/3, h.BackingDrop)
	}
	if !(h.Depth > h.BackingDrop && !math.IsInf(h.Depth, 0)) {
		return fmt.Errorf("hip depth must be finite and greater than the backing drop, got %g", h.Depth)
	}
	if !(h.Outboard > 0 && h.Inboard > 0 && !math.IsInf(h.Outboard+h.Inboard, 0)) {
		return fmt.Errorf("hip stock runs must be finite and positive, got %g and %g", h.Outboard, h.Inboard)
	}
	return nil
}

// BuildHipStock extrudes the uncut backed hip about the given underside reference.
func BuildHipStock(ctx context.Context, doc *decad.Document, h HipStock, undersideRef r3.Vec) (
	*decad.Body, *sketch.Sketch, error,
) {
	if err := h.Validate(); err != nil {
		return nil, nil, err
	}
	frame, err := HipFrame(undersideRef.Sub(hipAxis.Scale(h.Outboard)))
	if err != nil {
		return nil, nil, fmt.Errorf("place hip section: %w", err)
	}
	sk, err := SectionSketch(frame)
	if err != nil {
		return nil, nil, fmt.Errorf("create hip section: %w", err)
	}

	run := 3 * h.BackingDrop
	sideHeight := h.Depth - h.BackingDrop
	leftBottom := sk.CreatePoint(-HipHalfWidth, 0)
	rightBottom := sk.CreatePoint(HipHalfWidth, 0)
	rightEave := sk.CreatePoint(HipHalfWidth, sideHeight)
	rightCrown := sk.CreatePoint(HipHalfWidth-run, h.Depth)
	leftCrown := sk.CreatePoint(-HipHalfWidth+run, h.Depth)
	leftEave := sk.CreatePoint(-HipHalfWidth, sideHeight)
	bottom := sk.CreateLine(leftBottom, rightBottom)
	rightSide := sk.CreateLine(rightBottom, rightEave)
	sk.CreateLine(rightEave, rightCrown)
	crown := sk.CreateLine(rightCrown, leftCrown)
	sk.CreateLine(leftCrown, leftEave)
	leftSide := sk.CreateLine(leftEave, leftBottom)
	sk.AddConstraint(
		sketch.NewHorizontalDistance(sk.Origin(), leftBottom, -HipHalfWidth),
		sketch.NewVerticalDistance(sk.Origin(), leftBottom, 0),
		sketch.NewHorizontal(bottom),
		sketch.NewVertical(rightSide),
		sketch.NewHorizontal(crown),
		sketch.NewVertical(leftSide),
		sketch.NewHorizontalDistance(leftBottom, rightBottom, 2*HipHalfWidth),
		sketch.NewVerticalDistance(rightBottom, rightEave, sideHeight),
		sketch.NewHorizontalDistance(rightCrown, rightEave, run),
		sketch.NewVerticalDistance(rightEave, rightCrown, h.BackingDrop),
		sketch.NewHorizontalDistance(leftEave, leftCrown, run),
		sketch.NewVerticalDistance(leftEave, leftCrown, h.BackingDrop),
	)
	body, err := ExtrudeSection(ctx, doc, sk, h.Outboard+h.Inboard)
	if err != nil {
		return nil, nil, fmt.Errorf("build hip stock: %w", err)
	}
	return body, sk, nil
}
