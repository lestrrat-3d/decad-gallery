package beartrap

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/units"
)

// BuildJaw builds the reference ring and its measured negative-X end. The teeth and the other end are pending.
func BuildJaw(ctx context.Context, doc *decad.Document) *decad.Body {
	ring, err := referenceJawRing(ctx, doc)
	if err != nil {
		panic(fmt.Errorf("build jaw ring: %w", err))
	}
	barrel, err := referenceJawBarrel(ctx, doc)
	if err != nil {
		panic(fmt.Errorf("build jaw barrel: %w", err))
	}
	jaw, err := decad.Union(ring, barrel).Do(ctx)
	if err != nil {
		panic(fmt.Errorf("join jaw barrel: %w", err))
	}
	if _, err = jaw.Tessellate(ctx, units.Millimeters(.05), decad.WithVerification(decad.VerifyAll)); err != nil {
		panic(fmt.Errorf("verify jaw: %w", err))
	}
	return jaw
}
