package cubepuzzle

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

// J1: the corner piece carries the J1 round. None of the J1 edges that the core holds before the round is left, and
// the round's torus faces are there: at the defaults one about each axis on the column flats (major
// sqrt((Rout + r)^2 - (CornerInner - r)^2), centre CornerInner - r along the axis), at MAX one about the three-fold
// axis where Rout meets the R6 corner sphere.
func TestCubePuzzleJ1Round(t *testing.T) {
	maxCase := Params{Core: CoreSphere, RadialClearance: 0.60, SideClearance: 0.60, FaceRound: 3.0, InnerRound: 6.0,
		CenterInnerRound: 6.0, CenterRadialGap: 0.40, CenterAxialGap: 0.40, TileBead: 0.20}
	r := CornerRootRound
	for _, tc := range []struct {
		name string
		p    Params
	}{{"DEF", DefaultParams()}, {"MAX", maxCase}} {
		t.Run(tc.name, func(t *testing.T) {
			dm, err := tc.p.Derive()
			require.NoError(t, err)
			j1 := j1Junction(tc.p, dm)
			corner, _, err := cornerPiece(t.Context(), NewDocument(), tc.p, dm)
			require.NoError(t, err)
			_, err = j1.selector(corner)
			require.Error(t, err, "a J1 edge is left unrounded")

			var tori []decad.Torus
			for _, f := range corner.Faces() {
				if s, ok := f.Surface().(decad.Torus); ok && math.Abs(s.Minor.Base()-r) <= 1e-9 {
					tori = append(tori, s)
				}
			}
			if len(j1.loop) == 0 {
				require.Len(t, tori, 1, "the J1 torus about the three-fold axis")
				diag := r3.NewVec(1, 1, 1).Scale(1 / math.Sqrt(3))
				require.InDelta(t, 1, math.Abs(tori[0].Axis.Dot(diag))/tori[0].Axis.Len(), 1e-9, "J1 torus axis")
				return
			}
			require.Len(t, tori, 3, "one J1 torus on each column flat")
			major := math.Sqrt((dm.Rout+r)*(dm.Rout+r) - (CornerInner-r)*(CornerInner-r))
			for _, axis := range []r3.Vec{dirX, dirY, dirZ} {
				var hits int
				for _, s := range tori {
					if math.Abs(math.Abs(s.Axis.Dot(axis))-s.Axis.Len()) > 1e-9 {
						continue
					}
					hits++
					require.InDelta(t, major, s.Major.Base(), 1e-9, "J1 torus major about %v", axis)
					require.InDelta(t, 0, s.Center.Add(axis.Scale(CornerInner-r)).Len(), 1e-9,
						"J1 torus centre about %v", axis)
				}
				require.Equal(t, 1, hits, "J1 tori about %v", axis)
			}
		})
	}
}
