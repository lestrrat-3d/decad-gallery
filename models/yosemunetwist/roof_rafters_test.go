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
		bearing := []float64{0, 205, 435}[i/2]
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
					stop = 45 - 24 + roof.gap
					if height == 55 {
						stop = 45 + roof.gap
					}
				case 2:
					normal, stop = cheek, 45+roof.gap
					if (i%2 == 0 && width > 0) || (i%2 == 1 && width < 0) {
						// The outer edge reaches the square stop in the post.
						normal, stop = upSlope, center-52.5+12
					}
				}
				travel := (stop - normal.Dot(section)) / normal.Dot(along)
				requireVertex(t, rafter, section.Add(along.Scale(travel)))
			}
		}
		if i/2 == 1 {
			point := ref.Add(up.Scale(14))
			travel := (45 - 24 - cheek.Dot(point)) / along.Dot(cheek)
			wall := point.Add(along.Scale(travel))
			requirePoint(t, fit.hip, wall.Sub(cheek.Scale(.05)), decad.PointInside)
			requirePoint(t, fit.hip, wall.Add(cheek.Scale(.05)), decad.PointOutside)
		}
		if i < 4 {
			continue
		}
		// The square tip is about 19 mm wide at its deepest point.
		// The opposite side of the old notch was cut into the hip.
		stop := center - 52.5 + 12
		innerEdge := stop + (45+roof.gap)*math.Sqrt2
		outerEdge := bearing + 22.5
		require.InDelta(t, 19, outerEdge-innerEdge, .1)
		for _, height := range []float64{0, 55} {
			atStop := r3.Vec{X: stop, Y: innerEdge, Z: 140 + (stop+60)/2 + height*math.Sqrt(5)/2}
			if i%2 == 1 {
				atStop.X, atStop.Y = atStop.Y, atStop.X
			}
			requireVertex(t, rafter, atStop)
		}
		atCheek := ref.Add(up.Scale(35))
		reach := (45 - .1 - atCheek.Dot(cheek)) / along.Dot(cheek)
		requirePoint(t, fit.hip, atCheek.Add(along.Scale(reach)), decad.PointInside)
	}
}
