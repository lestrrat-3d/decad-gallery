package yosemunetwist

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

func TestKeyedInnerPostFitsTheHip(t *testing.T) {
	roof := fitHipRoof(t)
	b, under := roof.builder, roof.under
	const center = 415
	fit, err := b.fitInnerPost(roof.arms.hip, under, roof.hip, center, roof.gap)
	require.NoError(t, err)
	fit.post, err = b.cutInnerPostRafterSeats(fit.post, roof.seats, roof.gap, center, 410)
	require.NoError(t, err)
	require.Len(t, b.doc.Bodies(), 12)
	for _, sk := range b.sketches {
		require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), sk))
	}
	requireClear(t, b.doc, append(roof.parts, fit.hip, fit.post, fit.key))

	o, u, v, n := under.Origin(), under.U(), under.V(), under.N()
	zUnder := o.Z + (2*center-o.X-o.Y)/4
	post, err := fit.post.Bounds()
	require.NoError(t, err)
	require.InDelta(t, 105, post.Max.X-post.Min.X, 1e-6)
	require.InDelta(t, 105, post.Max.Y-post.Min.Y, 1e-6)
	require.InDelta(t, zUnder-52.5/2-80, post.Min.Z, 1e-6)
	require.InDelta(t, zUnder+roof.hip.depth/v.Z+130, post.Max.Z, 1e-6)

	keyStation := (center + 52.5 - o.X - v.X*57.5) / n.X
	mid := o.Add(n.Scale(keyStation + 12)).Add(v.Scale(50))
	for _, width := range []float64{-1, 1} {
		for _, along := range []float64{-1, 1} {
			for _, height := range []float64{-1, 1} {
				keyPoint := mid.Add(u.Scale(width * 25)).Add(n.Scale(along * 4.5)).Add(v.Scale(height * 7.5))
				requireVertex(t, fit.key, keyPoint)
				passage := mid.Add(u.Scale(width * 15)).
					Add(n.Scale(along * (4.5 + roof.gap))).Add(v.Scale(height * (7.5 + roof.gap)))
				requireVertex(t, fit.hip, passage)
			}
		}
	}
	entry := center - 52.5 + 15 + roof.gap
	entryFloor := r3.Vec{X: entry, Y: entry, Z: o.Z + (2*entry-o.X-o.Y)/4 - roof.gap/v.Z}
	requireVertex(t, fit.post, entryFloor)
}
