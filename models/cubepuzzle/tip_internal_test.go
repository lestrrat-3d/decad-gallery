package cubepuzzle

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

func TestCubePuzzleTipRoundSection(t *testing.T) {
	const radius = 0.75
	p := DefaultParams()
	dm, err := p.Derive()
	require.NoError(t, err)
	b, _, err := edgePiece(t.Context(), NewDocument(), p, dm)
	require.NoError(t, err)
	for _, sign := range []float64{-1, 1} {
		for _, swap := range []bool{false, true} {
			for _, tc := range []struct {
				x, tip float64
				want   bool
			}{
				{dm.TongueHalfWidth - 0.1, -TongueTip - 0.1, false},
				{dm.TongueHalfWidth - radius - 0.1, -TongueTip - 0.1, true},
				{dm.TongueHalfWidth - 0.1, -TongueTip - radius - 0.1, true},
				{dm.TongueHalfWidth - radius + (radius-0.1)/math.Sqrt2,
					-TongueTip - radius + (radius-0.1)/math.Sqrt2, true},
				{dm.TongueHalfWidth - radius + (radius+0.1)/math.Sqrt2,
					-TongueTip - radius + (radius+0.1)/math.Sqrt2, false},
			} {
				q := r3.NewVec(sign*tc.x, tc.tip, -21.4)
				if swap {
					q.Y, q.Z = q.Z, q.Y
				}
				inside, decided := meshSide(t, "tip section", b, chordEdge, q)
				require.True(t, decided, "tip section at %v", q)
				require.Equal(t, tc.want, inside, "tip section at %v", q)
			}
		}
	}
}

func TestCubePuzzleTipEnvelope(t *testing.T) {
	p := DefaultParams()
	dm, err := p.Derive()
	require.NoError(t, err)
	b, _, err := edgePiece(t.Context(), NewDocument(), p, dm)
	require.NoError(t, err)
	for _, sign := range []float64{-1, 1} {
		for _, q := range []r3.Vec{
			{X: sign * (dm.TongueHalfWidth + 0.1), Y: -6, Z: -21.4},
			{X: sign * (dm.TongueHalfWidth + 0.1), Y: -21.4, Z: -6},
			{X: sign * (dm.TongueHalfWidth - 0.5), Y: -TongueTip + 0.1, Z: -21.4},
			{X: sign * (dm.TongueHalfWidth - 0.5), Y: -21.4, Z: -TongueTip + 0.1},
		} {
			inside, decided := meshSide(t, "outside original tip envelope", b, chordEdge, q)
			require.True(t, decided, "outside original tip envelope at %v", q)
			require.False(t, inside, "outside original tip envelope at %v", q)
		}
	}
}
