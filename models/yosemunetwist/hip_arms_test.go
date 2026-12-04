package yosemunetwist

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

func TestHipArmsFitTheAssembledFrame(t *testing.T) {
	roof := fitHipRoof(t)
	b, fit, under := roof.builder, roof.arms, roof.under
	const station, outboard = -205, 410
	require.Len(t, b.doc.Bodies(), 10)
	for _, sk := range b.sketches {
		require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), sk))
	}
	requireClear(t, b.doc, append(roof.parts, fit.hip))

	end := under.Origin().Add(under.N().Scale(roof.hip.inboard))
	for _, width := range []float64{-15, 15} {
		for _, height := range []float64{20, 80} {
			requireVertex(t, fit.hip, end.Add(under.U().Scale(width)).Add(under.V().Scale(height)))
		}
	}

	for i, arm := range []struct{ ref, along, across, outward r3.Vec }{
		{r3.Vec{X: -60, Y: station, Z: 140}, r3.Vec{X: 2, Z: 1}, r3.Vec{Y: 1}, under.U()},
		{r3.Vec{X: station, Y: -60, Z: 140}, r3.Vec{Y: 2, Z: 1}, r3.Vec{X: -1}, under.U().Scale(-1)},
	} {
		along := arm.along.Scale(1 / math.Sqrt(5))
		up := along.Cross(arm.across)
		tail := arm.ref.Sub(along.Scale(outboard))
		for _, sign := range []float64{-1, 1} {
			for _, height := range []float64{0, 55} {
				point := tail.Add(arm.across.Scale(sign * 22.5)).Add(up.Scale(height))
				requireVertex(t, fit.arms[i], point)
				reach := (45 + roof.gap - point.Dot(arm.outward)) / along.Dot(arm.outward)
				requireVertex(t, fit.arms[i], point.Add(along.Scale(reach)))
			}
		}
		cheek := arm.ref.Add(up.Scale(27.5))
		reach := (45 - .1 - cheek.Dot(arm.outward)) / along.Dot(arm.outward)
		requirePoint(t, fit.hip, cheek.Add(along.Scale(reach)), decad.PointInside)
	}
}
