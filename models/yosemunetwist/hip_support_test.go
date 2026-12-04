package yosemunetwist

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

func TestShortSupportFitsBraceAndHip(t *testing.T) {
	doc := decad.New()
	b := builder{ctx: t.Context(), doc: doc}
	lap := lapParams{
		beamAOutboard: 180, beamAInboard: 690, beamBInboard: 700,
		postBelow: 105, postAbove: 100, clearance: .25,
	}
	h := hipParams{depth: 105, backingDrop: 9, outboard: 350, inboard: 540, rafterDrop: 20}
	hipFit, err := b.buildFrameWithHip(lap, h)
	require.NoError(t, err)
	posts := outerPostParams{endSetback: 60, tenonHeight: 25, firstSeat: 207, secondSeat: 414, rafterDrop: 20}
	frame, err := b.fitOuterPosts(hipFit.frameMembers, lap, posts)
	require.NoError(t, err)
	const station = 590
	braced, err := b.fitBrace(frame, lap, station)
	require.NoError(t, err)
	fit, err := b.fitHipSupport(hipFit, h, station, lap.clearance)
	require.NoError(t, err)
	require.Len(t, doc.Bodies(), 8)
	for _, sk := range b.sketches {
		require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), sk))
	}
	requireClear(t, doc, []*decad.Body{
		braced.beamA, braced.beamB, braced.cornerPost, braced.outerA, braced.outerB, braced.brace, fit.support, fit.hip,
	})

	const center = (station + 60) / 2.0
	o, up := hipFit.hipUnderside.Origin(), hipFit.hipUnderside.V()
	shoulder := o.Z + (2*center-o.X-o.Y)/4 - lap.clearance/up.Z
	bounds, err := fit.support.Bounds()
	require.NoError(t, err)
	require.InDelta(t, center-35, bounds.Min.X, 1e-6)
	require.InDelta(t, center+35, bounds.Max.X, 1e-6)
	require.InDelta(t, center-35, bounds.Min.Y, 1e-6)
	require.InDelta(t, center+35, bounds.Max.Y, 1e-6)
	require.InDelta(t, 160+lap.clearance, bounds.Min.Z, 1e-6)
	require.InDelta(t, shoulder+20, bounds.Max.Z, 1e-6)
	for _, a := range []float64{-1, 1} {
		for _, c := range []float64{-1, 1} {
			requireVertex(t, fit.support, r3.Vec{X: center + a*35, Y: center + c*35, Z: shoulder + 35*(a+c)/4})
			requireVertex(t, fit.support, r3.Vec{X: center + a*12.5, Y: center + c*12.5, Z: shoulder + 20})
			half := 12.5 + lap.clearance
			requireVertex(t, fit.hip, r3.Vec{X: center + a*half, Y: center + c*half, Z: shoulder + 20 + lap.clearance})
		}
	}
}
