package cubepuzzle

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

// J1: at the defaults the corner piece carries the J1 round. None of the six J1 edges is left (each checked), and the
// round has one torus on each column flat: axis along that face axis, centre CornerInner - r from the origin, major
// sqrt((Rout + r)^2 - (CornerInner - r)^2), minor r. At MAX J1 is one closed edge between Rout and the R6 corner
// sphere, which decad cannot round: it stays sharp and the piece has no J1 torus. Above J1MaxInnerRound (InnerRound
// 5.5) decad refuses the round: J1 stays the sharp six-edge loop.
func TestCubePuzzleJ1Round(t *testing.T) {
	r := CornerRootRound
	tori := func(b *decad.Body) []decad.Torus {
		var out []decad.Torus
		for _, f := range b.Faces() {
			if s, ok := f.Surface().(decad.Torus); ok && math.Abs(s.Minor.Base()-r) <= 1e-9 {
				out = append(out, s)
			}
		}
		return out
	}
	t.Run("DEF", func(t *testing.T) {
		p := DefaultParams()
		dm, err := p.Derive()
		require.NoError(t, err)
		loop := j1Loop(p, dm)
		require.Len(t, loop, 6)
		corner, _, err := cornerPiece(t.Context(), NewDocument(), p, dm)
		require.NoError(t, err)
		for i, w := range loop {
			var left int
			for _, e := range corner.Edges() {
				a, b := e.Start().Position().Value, e.End().Position().Value
				if (near3(a, w.a) && near3(b, w.b)) || (near3(a, w.b) && near3(b, w.a)) {
					left++
				}
			}
			require.Zero(t, left, "J1 edge %d is left unrounded", i)
		}
		found := tori(corner)
		require.Len(t, found, 3, "one J1 torus on each column flat")
		major := math.Sqrt((dm.Rout+r)*(dm.Rout+r) - (CornerInner-r)*(CornerInner-r))
		for _, axis := range []r3.Vec{dirX, dirY, dirZ} {
			var hits int
			for _, s := range found {
				if math.Abs(math.Abs(s.Axis.Dot(axis))-s.Axis.Len()) > 1e-9 {
					continue
				}
				hits++
				require.InDelta(t, major, s.Major.Base(), 1e-9, "J1 torus major about %v", axis)
				require.InDelta(t, 0, s.Center.Add(axis.Scale(CornerInner-r)).Len(), 1e-9, "J1 torus centre about %v", axis)
			}
			require.Equal(t, 1, hits, "J1 tori about %v", axis)
		}
	})
	t.Run("InnerRound 5.5", func(t *testing.T) {
		// Above J1MaxInnerRound decad refuses the J1 round, so J1 stays the sharp six-edge loop and the piece builds.
		p := DefaultParams()
		p.InnerRound = 5.5
		dm, err := p.Derive()
		require.NoError(t, err)
		require.False(t, dm.J1Rounded, "J1Rounded above J1MaxInnerRound")
		loop := j1Loop(p, dm)
		require.Len(t, loop, 6)
		corner, _, err := cornerPiece(t.Context(), NewDocument(), p, dm)
		require.NoError(t, err)
		_, err = heldEdges(corner, loop, "J1 loop")
		require.NoError(t, err, "all six J1 edges stay sharp")
		require.Empty(t, tori(corner), "no J1 torus")
	})
	t.Run("MAX", func(t *testing.T) {
		p := Params{Core: CoreSphere, RadialClearance: 0.60, SideClearance: 0.60, FaceRound: 3.0, InnerRound: 6.0,
			CenterInnerRound: 6.0, CenterRadialGap: 0.40, CenterAxialGap: 0.40, TileBead: 0.20}
		dm, err := p.Derive()
		require.NoError(t, err)
		require.Nil(t, j1Loop(p, dm), "MAX's column cylinders lie outside Rout")
		corner, _, err := cornerPiece(t.Context(), NewDocument(), p, dm)
		require.NoError(t, err)
		require.Empty(t, tori(corner), "MAX's J1 stays sharp")
		centre, ri := r3.NewVec(-16, -16, -16), p.InnerRound
		var closed int
		for _, e := range corner.Edges() {
			s := e.Start().Position().Value
			if s == e.End().Position().Value && math.Abs(s.Len()-dm.Rout) <= junctionMatch &&
				math.Abs(s.Sub(centre).Len()-ri) <= junctionMatch {
				closed++
			}
		}
		require.Equal(t, 1, closed, "MAX's J1: one closed edge between Rout and the corner sphere")
	})
}
