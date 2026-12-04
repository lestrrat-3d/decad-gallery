package yosemunetwist

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

func TestLooseRaftersFitAllThreeSeats(t *testing.T) {
	roof := fitHipRoof(t)
	b := roof.builder
	const center, outboard = 415, 410
	keyed, err := b.fitInnerPost(roof.arms.hip, roof.under, roof.hip, center, roof.gap)
	require.NoError(t, err)
	keyed.post, err = b.cutInnerPostRafterSeats(keyed.post, roof.seats, roof.gap, center, outboard)
	require.NoError(t, err)
	fit, err := b.fitRoofRafters(keyed, roof.lap, roof.seats, center, outboard)
	require.NoError(t, err)
	require.Len(t, b.doc.Bodies(), 18)
	for _, sk := range b.sketches {
		require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), sk))
	}
	parts := append(roof.parts, fit.hip, fit.post, fit.key)
	requireClear(t, b.doc, append(parts, fit.rafters[:]...))

	for i, rafter := range fit.rafters {
		bearing := []float64{0, 205, 410}[i/2]
		ref := r3.Vec{X: -60, Y: bearing, Z: 140}
		along := r3.Vec{X: 2 / math.Sqrt(5), Z: 1 / math.Sqrt(5)}
		across := r3.Vec{Y: 1}
		upSlope := r3.Vec{X: 1}
		cheek := roof.under.U()
		if i%2 == 1 {
			ref.X, ref.Y = ref.Y, ref.X
			along.X, along.Y = along.Y, along.X
			across, upSlope = r3.Vec{X: -1}, r3.Vec{Y: 1}
			cheek = cheek.Scale(-1)
		}
		up := along.Cross(across)
		for _, width := range []float64{-22.5, 22.5} {
			for _, height := range []float64{0, 55} {
				section := ref.Add(across.Scale(width)).Add(up.Scale(height))
				requireVertex(t, rafter, section.Sub(along.Scale(outboard)))
				normal, stop := upSlope, -162.0
				switch i / 2 {
				case 1:
					normal = cheek
					stop = 45 - 10 + roof.gap
					if height == 55 {
						stop = 45 - 15 + roof.gap
					}
				case 2:
					stop = center - 52.5 + 12
				}
				travel := (stop - normal.Dot(section)) / normal.Dot(along)
				requireVertex(t, rafter, section.Add(along.Scale(travel)))
			}
		}
	}
}
