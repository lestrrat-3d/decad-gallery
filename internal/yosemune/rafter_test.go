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

func TestJackRafterHead(t *testing.T) {
	for _, risesX := range []bool{false, true} {
		r := yosemune.JackRafter{Station: 180, Drop: 20, Outboard: 85, Clearance: .25, RisesX: risesX}
		body, sketches, err := yosemune.BuildJackRafter(t.Context(), decad.New(), r)
		require.NoError(t, err)
		require.True(t, body.IsSolid())
		for _, sk := range sketches {
			require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), sk))
		}
		along := r3.Vec{Y: 2 / math.Sqrt(5), Z: 1 / math.Sqrt(5)}
		if risesX {
			along.X, along.Y = along.Y, along.X
		}
		headVertices := make(map[r3.Vec]struct{})
		minStation, maxStation := math.Inf(1), math.Inf(-1)
		var longRuns int
		for _, edge := range body.Edges() {
			start, end := edge.Start().Position().Value, edge.End().Position().Value
			delta := end.Sub(start)
			if delta.Cross(along).Len() < 1e-7 {
				longRuns++
				require.InDelta(t, .5, math.Abs(delta.Z)/math.Hypot(delta.X, delta.Y), 1e-7)
			}
			for _, vertex := range []r3.Vec{start, end} {
				side := (vertex.X - vertex.Y) / math.Sqrt2
				if risesX {
					side = -side
				}
				require.GreaterOrEqual(t, side, 45+r.Clearance-1e-7)
				if math.Abs(side-(45+r.Clearance)) < 1e-7 {
					headVertices[vertex] = struct{}{}
					station := vertex.Dot(along)
					minStation = math.Min(minStation, station)
					maxStation = math.Max(maxStation, station)
				}
			}
		}
		require.Equal(t, 4, len(headVertices))
		require.Equal(t, 4, longRuns)
		require.InDelta(t, 45*math.Sqrt(5)/2+55.0/2, maxStation-minStation, 1e-7)
		_, err = body.Tessellate(t.Context(), units.Millimeters(.05), decad.WithVerification(decad.VerifyAll))
		require.NoError(t, err)
	}
}
