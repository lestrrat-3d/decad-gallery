package yosemune_test

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/decad-gallery/internal/yosemune"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func TestHipStock(t *testing.T) {
	ctx := t.Context()
	// The photo labels the section depth and backing drop without assigning their sizes.
	h := yosemune.HipStock{Depth: 95, BackingDrop: 9, Outboard: 120, Inboard: 220}
	reference := r3.Vec{X: 13, Y: 18, Z: 143}
	body, sk, err := yosemune.BuildHipStock(ctx, decad.New(), h, reference)
	require.NoError(t, err)
	require.NoError(t, sketchcheck.VerifyFullyConstrained(ctx, sk))
	require.True(t, body.IsSolid())

	volume, err := body.Volume()
	require.NoError(t, err)
	require.InDelta(t, (90*95-3*9*9)*340, volume.Value.Base(), volume.Bound.Base()+1e-6)

	var longEdges, bevelEdges int
	for _, edge := range body.Edges() {
		a, b := edge.Start().Position().Value, edge.End().Position().Value
		delta := b.Sub(a)
		switch {
		case math.Abs(delta.Len()-340) < 1e-7:
			longEdges++
			require.InDelta(t, 0, delta.X-delta.Y, 1e-7)
			require.InDelta(t, 0.5, delta.Z/delta.X, 1e-7)
		case math.Abs(delta.Len()-math.Hypot(27, 9)) < 1e-7:
			bevelEdges++
			horizontalAcross := math.Abs(delta.Y-delta.X) / math.Sqrt2
			require.InDelta(t, 27, horizontalAcross, 1e-7)
			require.InDelta(t, 9, 3*math.Abs(delta.Z)/(2*math.Sqrt2), 1e-7)
		}
	}
	require.Equal(t, 6, longEdges)
	require.Equal(t, 4, bevelEdges)
	_, err = body.Tessellate(ctx, units.Millimeters(.05), decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err)
}
