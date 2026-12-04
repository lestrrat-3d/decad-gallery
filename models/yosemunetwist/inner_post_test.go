package yosemunetwist

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func TestKeyedInnerPostFitsTheHip(t *testing.T) {
	roof := fitHipRoof(t)
	b, under := roof.builder, roof.under
	const center = 415
	fit, err := b.fitInnerPost(roof.arms.hip, under, roof.hip, roof.seats, center, roof.gap)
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
	require.InDelta(t, zUnder+roof.hip.depth/v.Z+180, post.Max.Z, 1e-6)

	keyBox, err := fit.key.Bounds()
	require.NoError(t, err)
	mid := keyBox.Min.Add(keyBox.Max).Scale(.5)
	mid = mid.Sub(u.Scale(mid.Sub(o).Dot(u)))
	for _, width := range []float64{-1, 1} {
		keyFace := mid.Add(u.Scale(width * 18)).Sub(n.Scale(4.5))
		seat, err := fit.post.ClosestPoint(t.Context(), keyFace, units.Millimeters(.005))
		require.NoError(t, err)
		require.InDelta(t, roof.gap, seat.Distance.Value.Base(), 1e-4)
		require.Less(t, seat.Point.Sub(keyFace.Sub(n.Scale(roof.gap))).Len(), 1e-4)
		keyEnd := -30.0
		if width > 0 {
			keyEnd = 50
		}
		for _, along := range []float64{-1, 1} {
			for _, height := range []float64{-1, 1} {
				keyPoint := mid.Add(u.Scale(keyEnd)).Add(n.Scale(along * 4.5)).Add(v.Scale(height * 7.5))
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

	stop := center - 52.5 + 12 + roof.gap
	cheek := roof.seats.secondSeat + 22.5 + roof.gap
	roofZ := 160 - roof.seats.rafterDrop + (stop+60)/2 + (55+roof.gap+5)*math.Sqrt(5)/2
	requireVertex(t, fit.post, r3.Vec{X: stop, Y: cheek, Z: roofZ})
	requireVertex(t, fit.post, r3.Vec{X: cheek, Y: stop, Z: roofZ})
	for _, risesX := range []bool{true, false} {
		mid := stop - 5
		top := r3.Vec{X: mid, Y: cheek - 5, Z: roofZ - (stop-mid)/2}
		side := r3.Vec{X: mid, Y: cheek, Z: top.Z - 20}
		across := r3.Vec{Y: 1}
		if !risesX {
			top.X, top.Y = top.Y, top.X
			side.X, side.Y = side.Y, side.X
			across = r3.Vec{X: 1}
		}
		requirePoint(t, fit.post, top.Sub(r3.Vec{Z: .05}), decad.PointOutside)
		requirePoint(t, fit.post, top.Add(r3.Vec{Z: .05}), decad.PointInside)
		requirePoint(t, fit.post, side.Sub(across.Scale(.05)), decad.PointOutside)
		requirePoint(t, fit.post, side.Add(across.Scale(.05)), decad.PointInside)
		requirePoint(t, fit.post, side.Add(across.Scale(2)), decad.PointInside)
	}
}
