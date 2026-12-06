package meshgap_test

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad-gallery/internal/meshgap"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

func TestTranslatedUsingMatchesRebuild(t *testing.T) {
	otherVertices, otherFaces := cubeSurface(r3.Vec{X: 4, Y: 1, Z: 1}, 2, 3)
	other, err := meshgap.New(otherVertices, otherFaces, .02)
	require.NoError(t, err)
	var buffer meshgap.TranslationBuffer
	for _, n := range []int{1, 6, 3, 8, 2} {
		vertices, faces := cubeSurface(r3.Vec{X: 1, Y: 1, Z: 1}, 2, n)
		base, err := meshgap.New(vertices, faces, .01)
		require.NoError(t, err)
		for _, offset := range []r3.Vec{{}, {X: .25, Y: .1}, {X: 1.001, Z: -.5}, {X: -5, Y: 6}} {
			got, ok := base.TranslatedUsing(offset, &buffer)
			require.True(t, ok)
			want, err := meshgap.New(translateVertices(vertices, offset), faces, .01)
			require.NoError(t, err)
			lo, hi := got.Bounds()
			wantLo, wantHi := want.Bounds()
			require.Equal(t, wantLo, lo)
			require.Equal(t, wantHi, hi)
			require.Equal(t, want.Bound(), got.Bound())
			for _, clearance := range []float64{0, .05, .5, 1, 10} {
				g, err := got.ExceedsClearance(other, clearance)
				require.NoError(t, err)
				w, err := want.ExceedsClearance(other, clearance)
				require.NoError(t, err)
				require.Equal(t, w, g, "size %d offset %v clearance %g", n, offset, clearance)
			}
			distance, err := got.PointDistance(r3.Vec{X: 8})
			require.NoError(t, err)
			wantDistance, err := want.PointDistance(r3.Vec{X: 8})
			require.NoError(t, err)
			require.Equal(t, math.Float64bits(wantDistance), math.Float64bits(distance))
		}
	}
}

func TestTranslatedUsingRejectsIneligibleInputs(t *testing.T) {
	vertices, faces := cubeSurface(r3.Vec{}, 2, 2)
	// The rebuild checks even an input vertex that no triangle references.
	vertices = append(vertices, r3.Vec{X: 1 << 16})
	base, err := meshgap.New(vertices, faces, .01)
	require.NoError(t, err)
	var buffer meshgap.TranslationBuffer
	translated, ok := base.TranslatedUsing(r3.Vec{}, &buffer)
	require.True(t, ok)
	_, ok = translated.TranslatedUsing(r3.Vec{}, &buffer)
	require.False(t, ok)
	for _, offset := range []r3.Vec{{X: 1}, {Y: math.NaN()}, {Z: math.Inf(1)}} {
		_, ok := base.TranslatedUsing(offset, &buffer)
		require.False(t, ok)
	}
	outside, err := meshgap.New(vertices, faces, (1<<16)+1)
	require.NoError(t, err)
	_, ok = outside.TranslatedUsing(r3.Vec{}, &buffer)
	require.False(t, ok)
	_, ok = base.TranslatedUsing(r3.Vec{}, nil)
	require.False(t, ok)
}
