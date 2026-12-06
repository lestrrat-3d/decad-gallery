package beartrap

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

// BuildJaw builds the reference-sized ring, two mirrored barrels and approximate teeth.
func BuildJaw(ctx context.Context, doc *decad.Document) *decad.Body {
	ring, err := referenceJawRing(ctx, doc)
	if err != nil {
		panic(fmt.Errorf("build jaw ring: %w", err))
	}
	barrel, err := referenceJawBarrel(ctx, doc)
	if err != nil {
		panic(fmt.Errorf("build jaw barrel: %w", err))
	}
	frame, err := r3.NewFrame(r3.Vec{}, r3.Vec{Y: 1}, r3.Vec{Z: 1})
	if err != nil {
		panic(err)
	}
	other, err := decad.MirroredCopy(barrel, decad.MirrorFrame{Frame: frame}).Do(ctx)
	if err != nil {
		panic(fmt.Errorf("mirror jaw barrel: %w", err))
	}
	jaw, err := decad.Union(ring, barrel).Do(ctx)
	if err != nil {
		panic(fmt.Errorf("join jaw barrel: %w", err))
	}
	jaw, err = decad.Union(jaw, other).Do(ctx)
	if err != nil {
		panic(fmt.Errorf("join opposite jaw barrel: %w", err))
	}
	for side, spec := range []struct{ middle, sense float64 }{{0, 1}, {20, -1}} {
		for i := range 11 {
			angle := 85.5 + 14.4*float64(i-5)
			tooth, err := jawTooth(ctx, doc, angle, spec.middle, spec.sense)
			if err != nil {
				panic(fmt.Errorf("build jaw tooth %d/%d: %w", side, i, err))
			}
			jaw, err = decad.Union(jaw, tooth).Do(ctx)
			if err != nil {
				panic(fmt.Errorf("join jaw tooth %d/%d: %w", side, i, err))
			}
		}
	}
	if _, err = jaw.Tessellate(ctx, units.Millimeters(.05), decad.WithVerification(decad.VerifyAll)); err != nil {
		panic(fmt.Errorf("verify jaw: %w", err))
	}
	return jaw
}
