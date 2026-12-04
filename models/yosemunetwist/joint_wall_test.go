package yosemunetwist

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

func TestMiddleRafterMortisesRetainAtLeast25MillimetersAboveThem(t *testing.T) {
	ctx := t.Context()
	doc := decad.New()
	params := DefaultParams()
	roof, err := Build(ctx, doc, params)
	require.NoError(t, err)
	b := &builder{ctx: ctx, doc: doc}

	for _, risesX := range []bool{true, false} {
		ref := r3.Vec{X: -60, Y: 205, Z: 140}
		along := r3.Vec{X: 2 / math.Sqrt(5), Z: 1 / math.Sqrt(5)}
		across := r3.Vec{Y: 1}
		out := r3.Vec{X: -1 / math.Sqrt2, Y: 1 / math.Sqrt2}
		if !risesX {
			ref.X, ref.Y = ref.Y, ref.X
			along.X, along.Y = along.Y, along.X
			across = r3.Vec{X: -1}
			out = out.Scale(-1)
		}
		up := along.Cross(across)
		const reach = 800
		const inset = .01
		const thickness = 25
		gap := params.FitClearance
		frame, err := r3.NewFrame(ref.Sub(along.Scale(reach)), across, up)
		require.NoError(t, err)
		strip, err := b.prism(frame, -22.5-gap+inset, 27.5+gap+inset, 45+2*gap-2*inset, thickness, 2*reach)
		require.NoError(t, err)

		// U and both cheek planes bound the footprint at the socket ceiling.
		// Inset the witness slightly from each boundary to avoid tangential booleans.
		start := out.Scale(45 - 24 + inset)
		start.Z = -reach
		frame, err = r3.NewFrame(start, out.Cross(r3.Vec{Z: 1}), out)
		require.NoError(t, err)
		band, err := b.prism(frame, -reach, 0, 2*reach, 24-2*inset, 2*reach)
		require.NoError(t, err)
		probe, err := decad.Intersect(strip, band).Do(ctx)
		require.NoError(t, err)
		expected, err := probe.Volume()
		require.NoError(t, err)
		require.Greater(t, expected.Value.Base(), 1000.0)
		actual, err := doc.IntersectionVolume(ctx, roof.Hip, probe)
		require.NoError(t, err)
		coveredThickness := thickness * actual.Value.Base() / expected.Value.Base()
		require.InDelta(t, float64(thickness), coveredThickness, .0001,
			"solid wall above the middle mortise, X-rising %t", risesX)
	}
}
