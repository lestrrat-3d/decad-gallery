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
	for i := range 11 {
		angle := 85.5 + 14.4*float64(i-5)
		tooth, err := jawTooth(ctx, doc, angle, 0, 1)
		if err != nil {
			panic(fmt.Errorf("build jaw tooth %d: %w", i, err))
		}
		jaw, err = decad.Union(jaw, tooth).Do(ctx)
		if err != nil {
			panic(fmt.Errorf("join jaw tooth %d: %w", i, err))
		}
	}
	if _, err = jaw.Tessellate(ctx, units.Millimeters(.05), decad.WithVerification(decad.VerifyAll)); err != nil {
		panic(fmt.Errorf("verify jaw: %w", err))
	}
	return jaw
}

func mustPair[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

// PairPoses returns the measured pivot spacing and a 10.5-degree separated pose.
func PairPoses() (r3.Transform, r3.Transform) {
	a := mustPair(r3.Translation(r3.Vec{X: -4.25}))
	turn := mustPair(r3.RotationAround(r3.Vec{}, r3.Vec{Y: 1}, units.Degrees(180)))
	shift := mustPair(r3.Translation(r3.Vec{X: 4.25}))
	tilt := mustPair(r3.RotationAround(r3.Vec{Y: -8}, r3.Vec{X: 1}, units.Degrees(-10.5)))
	b := mustPair(turn.Then(shift))
	return a, mustPair(b.Then(tilt))
}

// BuildPair builds two identical jaws in the observed separated pose.
func BuildPair(ctx context.Context, doc *decad.Document) [2]*decad.Body {
	first := BuildJaw(ctx, doc)
	second := mustPair(decad.Copy(first).Do(ctx))
	a, b := PairPoses()
	first = mustPair(decad.Transform(first, a).Do(ctx))
	second = mustPair(decad.Transform(second, b).Do(ctx))
	group := mustPair(doc.Root().ChildNamed("Jaws"))
	for _, jaw := range []*decad.Body{first, second} {
		if err := group.AddBody(jaw); err != nil {
			panic(err)
		}
	}
	return [2]*decad.Body{first, second}
}
