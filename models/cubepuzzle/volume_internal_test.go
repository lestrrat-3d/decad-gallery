package cubepuzzle

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/stretchr/testify/require"
)

// V1: the three raw blocks at the default rounds match the Decad reference volumes within the mesh bound plus 5e-4.
func TestCubePuzzleRawBlockVolumes(t *testing.T) {
	p := DefaultParams()
	for _, tc := range []struct {
		name  string
		ref   float64
		faces int
	}{{"corner", refCornerBlockVolume, 26}, {"edge", refEdgeBlockVolume, 26}, {"center", refCenterBlockVolume, 18}} {
		doc := NewDocument()
		var b *decad.Body
		var err error
		switch tc.name {
		case "corner":
			b, _, err = cornerBlock(t.Context(), doc, p)
		case "edge":
			b, _, err = edgeBlock(t.Context(), doc, p)
		default:
			b, _, err = centerBlock(t.Context(), doc, p)
		}
		require.NoError(t, err, tc.name)
		bound := meshBound(t, tc.name+" block", b, 0.01)
		require.InDelta(t, tc.ref, volumeOf(t, tc.name+" block", b), bound+5e-4, "%s block, mesh bound %g", tc.name, bound)
		require.Len(t, b.Faces(), tc.faces, "%s block faces", tc.name)
	}
}

// V2: closed-form volumes against the measured ones, within the mesh bound plus 1e-3.
func TestCubePuzzleClosedFormVolumes(t *testing.T) {
	const slack = 1e-3

	t.Run("hemisphere blank", func(t *testing.T) {
		maxP := DefaultParams()
		maxP.RadialClearance = 0.60
		for _, p := range []Params{DefaultParams(), maxP} {
			dm, err := p.Derive()
			require.NoError(t, err)
			f, err := r3.NewFrame(r3.Vec{}, dirX, dirZ)
			require.NoError(t, err)
			for _, upper := range []bool{true, false} {
				doc := NewDocument()
				// The blank of hemisphere(): the profile of drawHemisphere revolved about Z, before any cut.
				b, _, err := revolveAbout(t.Context(), doc, f, r3.Vec{}, dirZ, func(sk *sketch.Sketch) error {
					drawHemisphere(sk, dm.RK, upper)
					return nil
				})
				require.NoError(t, err)
				bound := meshBound(t, "hemisphere blank", b, 0.02)
				require.InDelta(t, hemisphereBlankVolume(dm.RK), volumeOf(t, "hemisphere blank", b), bound+slack,
					"upper %v RK %g", upper, dm.RK)
			}
		}
	})

	t.Run("sleeve", func(t *testing.T) {
		doc := NewDocument()
		b, _, err := sleeveBody(t.Context(), doc, r3.Vec{Z: 1}, 0)
		require.NoError(t, err)
		bound := meshBound(t, "sleeve", b, 0.01)
		require.InDelta(t, sleeveVolume(), volumeOf(t, "sleeve", b), bound+slack)
	})

	t.Run("tile without bead", func(t *testing.T) {
		p := DefaultParams()
		p.TileBead = 0
		doc := NewDocument()
		b, _, err := tileBody(t.Context(), doc, p)
		require.NoError(t, err)
		bound := meshBound(t, "tile", b, 0.01)
		require.InDelta(t, plainTileVolume(), volumeOf(t, "tile", b), bound+slack)
	})
}

// V3: regression pins for every final canonical body at the defaults. They are measured volumes, not independent
// references (instructions.md "Representative cases"). The pin tolerance is the mesh bound plus 0.5.
func TestCubePuzzleVolumePins(t *testing.T) {
	p := DefaultParams()
	dm, err := p.Derive()
	require.NoError(t, err)
	ctx := t.Context()

	type built struct {
		name  string
		chord float64
		body  *decad.Body
	}
	var bodies []built
	{
		doc := NewDocument()
		corner, _, err := cornerPiece(ctx, doc, p, dm)
		require.NoError(t, err)
		edge, _, err := edgePiece(ctx, doc, p, dm)
		require.NoError(t, err)
		center, _, err := centerPiece(ctx, doc, p, dm)
		require.NoError(t, err)
		bodies = append(bodies, built{"corner", 0.025, corner}, built{"edge", chordEdge, edge}, built{"center", 0.01, center})
	}
	{
		doc := NewDocument()
		k, _, err := coreK(ctx, doc, p, dm)
		require.NoError(t, err)
		bodies = append(bodies, built{"upper half", 0.02, k.Halves[0]}, built{"lower half", 0.02, k.Halves[1]},
			built{"key", 0.01, k.Keys[0]})
	}
	{
		sp := p
		sp.Core = CoreSpider
		sdm, err := sp.Derive()
		require.NoError(t, err)
		doc := NewDocument()
		spider, _, err := coreS(ctx, doc, sp, sdm)
		require.NoError(t, err)
		bodies = append(bodies, built{"spider", 0.01, spider})
	}
	require.Len(t, bodies, len(pinnedVolumes))
	for _, b := range bodies {
		pin, ok := pinnedVolumes[b.name]
		require.True(t, ok, "no pin for %s", b.name)
		bound := meshBound(t, b.name, b.body, b.chord)
		v := volumeOf(t, b.name, b.body)
		t.Logf("VOLUME %s = %.4f (mesh bound %.6f)", b.name, v, bound)
		require.InDelta(t, pin, v, bound+0.5, "%s volume against its pin", b.name)
	}
}
